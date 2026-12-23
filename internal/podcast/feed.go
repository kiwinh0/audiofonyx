package podcast

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	maxFeedBytes    = 8 << 20
	feedFetchWindow = 30 * time.Second
)

var htmlTagRE = regexp.MustCompile(`<[^>]+>`)
var spaceBeforePunctuationRE = regexp.MustCompile(`\s+([.,;:!?…])`)

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title          string        `xml:"title"`
	Link           string        `xml:"link"`
	Description    string        `xml:"description"`
	ManagingEditor string        `xml:"managingEditor"`
	Author         string        `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd author"`
	Image          rssImage      `xml:"image"`
	Items          []rssFeedItem `xml:"item"`
}

type rssImage struct {
	URL  string `xml:"url"`
	Href string `xml:"href,attr"`
}

type rssFeedItem struct {
	Title       string       `xml:"title"`
	Link        string       `xml:"link"`
	Description string       `xml:"description"`
	GUID        string       `xml:"guid"`
	PubDate     string       `xml:"pubDate"`
	Duration    string       `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd duration"`
	Enclosure   rssEnclosure `xml:"enclosure"`
}

type rssEnclosure struct {
	URL    string `xml:"url,attr"`
	Type   string `xml:"type,attr"`
	Length int64  `xml:"length,attr"`
}

// ParseFeed parses an RSS 2.0 podcast feed. Descriptions are reduced to plain
// text because the UI renders them as text, never as HTML.
func ParseFeed(data []byte) (Feed, error) {
	var document rssDocument
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = westernReader
	if err := decoder.Decode(&document); err != nil {
		return Feed{}, fmt.Errorf("parse RSS feed: %w", err)
	}
	channel := document.Channel
	feed := Feed{
		Title:       plainText(channel.Title, 500),
		Author:      plainText(firstNonEmpty(channel.Author, channel.ManagingEditor), 500),
		Description: plainText(channel.Description, 4000),
		SiteURL:     strings.TrimSpace(channel.Link),
	}
	feed.ImageURL = strings.TrimSpace(firstNonEmpty(channel.Image.URL, channel.Image.Href))

	seen := make(map[string]struct{}, len(channel.Items))
	for _, item := range channel.Items {
		enclosureURL := strings.TrimSpace(item.Enclosure.URL)
		if enclosureURL == "" {
			continue
		}
		guid := strings.TrimSpace(item.GUID)
		if guid == "" {
			guid = strings.TrimSpace(item.Link)
		}
		if guid == "" {
			guid = enclosureURL
		}
		if _, duplicate := seen[guid]; duplicate {
			continue
		}
		seen[guid] = struct{}{}
		title := plainText(item.Title, 500)
		if title == "" {
			title = "Episodio sin título"
		}
		feed.Episodes = append(feed.Episodes, FeedEpisode{
			GUID:         guid,
			Title:        title,
			Description:  plainText(item.Description, 4000),
			EnclosureURL: enclosureURL,
			MimeType:     strings.TrimSpace(item.Enclosure.Type),
			DurationMs:   parseDuration(item.Duration),
			PublishedAt:  parsePubDate(item.PubDate),
		})
	}
	return feed, nil
}

// windows1252 maps the bytes 0x80 to 0x9F; the others equal their code point.
const windows1252 = "€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ"

// westernReader decodes the single-byte encodings that older feeds declare.
// As browsers do, it reads ISO-8859-1 as its superset windows-1252.
func westernReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "iso-8859-1", "latin1", "us-ascii", "windows-1252", "cp1252":
	default:
		return nil, fmt.Errorf("unsupported feed encoding %q", charset)
	}
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}
	high := []rune(windows1252)
	var text strings.Builder
	for _, b := range data {
		if b >= 0x80 && b < 0xA0 {
			text.WriteRune(high[b-0x80])
		} else {
			text.WriteRune(rune(b))
		}
	}
	return strings.NewReader(text.String()), nil
}

// FetchFeed downloads and parses one RSS document. It only accepts http(s)
// URLs and caps the response size.
func FetchFeed(ctx context.Context, client *http.Client, rawURL string) (Feed, error) {
	return fetchFeed(ctx, guardHTTPClient(client, false), rawURL, false)
}

func fetchFeed(ctx context.Context, client *http.Client, rawURL string, allowPrivate bool) (Feed, error) {
	feedURL := strings.TrimSpace(rawURL)
	if err := validateRemoteURL(ctx, feedURL, allowPrivate); err != nil {
		return Feed{}, err
	}
	parsed, _ := url.Parse(feedURL)
	if client == nil {
		client = guardHTTPClient(nil, allowPrivate)
	}
	requestCtx, cancel := context.WithTimeout(ctx, feedFetchWindow)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, feedURL, nil)
	if err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrFeed, err)
	}
	request.Header.Set("User-Agent", "Audiofonyx")
	request.Header.Set("Accept", "application/rss+xml, application/xml, text/xml;q=0.9, */*;q=0.1")
	response, err := client.Do(request)
	if err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrFeed, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Feed{}, fmt.Errorf("%w: HTTP %d", ErrFeed, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxFeedBytes+1))
	if err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrFeed, err)
	}
	if len(body) > maxFeedBytes {
		return Feed{}, fmt.Errorf("%w: feed is larger than %d MiB", ErrFeed, maxFeedBytes>>20)
	}
	feed, err := ParseFeed(body)
	if err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrFeed, err)
	}
	if feed.Title == "" {
		feed.Title = parsed.Hostname()
	}
	return feed, nil
}

func plainText(value string, maximum int) string {
	value = html.UnescapeString(value)
	value = htmlTagRE.ReplaceAllString(value, " ")
	value = strings.Join(strings.Fields(value), " ")
	value = spaceBeforePunctuationRE.ReplaceAllString(value, "$1")
	runes := []rune(value)
	if maximum > 0 && len(runes) > maximum {
		value = strings.TrimSpace(string(runes[:maximum]))
	}
	return value
}

func parseDuration(raw string) int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	parts := strings.Split(raw, ":")
	if len(parts) > 3 {
		return 0
	}
	totalSeconds := 0.0
	for index, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || value < 0 {
			return 0
		}
		position := len(parts) - 1 - index
		switch position {
		case 0:
			totalSeconds += value
		case 1:
			totalSeconds += value * 60
		case 2:
			totalSeconds += value * 3600
		}
	}
	if totalSeconds <= 0 {
		return 0
	}
	return int64(math.Round(totalSeconds * 1000))
}

func parsePubDate(raw string) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if parsed, err := mail.ParseDate(raw); err == nil {
		utc := parsed.UTC()
		return &utc
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		utc := parsed.UTC()
		return &utc
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
