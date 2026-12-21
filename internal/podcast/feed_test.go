package podcast

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const sampleFeed = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd">
<channel>
  <title>Una Historia</title>
  <link>https://example.test/show</link>
  <description><![CDATA[<p>Un podcast <b>de prueba</b>.</p>]]></description>
  <itunes:author>Radio Ejemplo</itunes:author>
  <itunes:image href="https://example.test/cover.jpg"/>
  <item>
    <title>Episodio uno</title>
    <guid isPermaLink="false">ep-1</guid>
    <pubDate>Mon, 01 Dec 2025 10:30:00 +0100</pubDate>
    <description><![CDATA[<p>Primer episodio &amp; amigos</p>]]></description>
    <enclosure url="https://example.test/ep1.mp3" type="audio/mpeg" length="123"/>
    <itunes:duration>01:02:03</itunes:duration>
  </item>
  <item>
    <title>Sin guid</title>
    <pubDate>bad date</pubDate>
    <enclosure url="https://example.test/ep2.mp3" type="audio/mpeg"/>
    <itunes:duration>90</itunes:duration>
  </item>
  <item>
    <title>Duplicado</title>
    <guid>ep-1</guid>
    <enclosure url="https://example.test/duplicate.mp3" type="audio/mpeg"/>
  </item>
  <item>
    <title>Sin audio</title>
    <guid>ep-no-audio</guid>
  </item>
</channel>
</rss>`

func TestParseFeedMapsPodcastAndEpisodeMetadata(t *testing.T) {
	feed, err := ParseFeed([]byte(sampleFeed))
	if err != nil {
		t.Fatalf("ParseFeed: %v", err)
	}
	if feed.Title != "Una Historia" || feed.Author != "Radio Ejemplo" {
		t.Fatalf("feed = %+v", feed)
	}
	if feed.Description != "Un podcast de prueba." {
		t.Fatalf("description = %q", feed.Description)
	}
	if feed.ImageURL != "https://example.test/cover.jpg" || feed.SiteURL != "https://example.test/show" {
		t.Fatalf("links = %q %q", feed.ImageURL, feed.SiteURL)
	}
	if len(feed.Episodes) != 2 {
		t.Fatalf("episodes = %d, want 2 (duplicate/no-audio skipped): %+v", len(feed.Episodes), feed.Episodes)
	}
	first := feed.Episodes[0]
	if first.GUID != "ep-1" || first.Title != "Episodio uno" || first.DurationMs != 3723000 {
		t.Fatalf("first episode = %+v", first)
	}
	if first.Description != "Primer episodio & amigos" || first.MimeType != "audio/mpeg" {
		t.Fatalf("first description/mime = %q %q", first.Description, first.MimeType)
	}
	if first.PublishedAt == nil || first.PublishedAt.Year() != 2025 || first.PublishedAt.Month() != 12 {
		t.Fatalf("first published = %v", first.PublishedAt)
	}
	second := feed.Episodes[1]
	if second.GUID != "https://example.test/ep2.mp3" || second.DurationMs != 90000 || second.PublishedAt != nil {
		t.Fatalf("second episode = %+v", second)
	}
}

func TestParseFeedRejectsNonRSS(t *testing.T) {
	if _, err := ParseFeed([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title>x</title></feed>`)); err == nil {
		t.Fatal("Atom feed was parsed as RSS")
	}
}

func TestParseDuration(t *testing.T) {
	cases := map[string]int64{
		"":           0,
		"90":         90000,
		"01:02":      62000,
		"01:02:03":   3723000,
		"01:02:03.5": 3723500,
		"nope":       0,
		"1:2:3:4":    0,
	}
	for input, want := range cases {
		if got := parseDuration(input); got != want {
			t.Errorf("parseDuration(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestFetchFeedRejectsInvalidScheme(t *testing.T) {
	if _, err := FetchFeed(context.Background(), nil, "file:///etc/passwd"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("FetchFeed error = %v, want ErrInvalidInput", err)
	}
}

func TestPlainTextRemovesTagsAndCollapsesSpace(t *testing.T) {
	got := plainText("<p>Hola   <strong>mundo</strong> &amp; más</p>", 100)
	if got != "Hola mundo & más" {
		t.Fatalf("plainText = %q", got)
	}
	if strings.Contains(plainText("<script>alert(1)</script>", 100), "<") {
		t.Fatal("plainText left markup behind")
	}
}
