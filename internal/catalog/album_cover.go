package catalog

import (
	"context"
	"net/url"
	"regexp"
	"strings"
)

var dzcdnSize = regexp.MustCompile(`/\d+x\d+(-[^/]*\.(?:jpg|png))$`)

// RecordCover downloads the sleeve of a song: the address a catalogue already
// gave for it, else the record or the song with exactly those names.
// ErrNoPicture means there is none; any other error is worth retrying.
func (c *Client) RecordCover(ctx context.Context, artist, album, title, hint string) ([]byte, string, error) {
	if isCoverURL(hint) {
		if data, contentType, err := c.downloadPicture(ctx, largeCover(hint), isCoverURL); err == nil {
			return data, contentType, nil
		}
	}
	artist, album, title = strings.TrimSpace(artist), strings.TrimSpace(album), strings.TrimSpace(title)
	if artist == "" {
		return nil, "", ErrNoPicture
	}
	matches := func(name, wanted, by string) bool {
		return strings.EqualFold(strings.TrimSpace(name), wanted) && strings.EqualFold(strings.TrimSpace(by), artist)
	}
	if album != "" {
		params := url.Values{"q": {artist + " " + album}, "limit": {"10"}}
		albums, _, err := searchJSON[rawAlbum](c, ctx, "/search/album?"+params.Encode())
		if err != nil {
			return nil, "", err
		}
		for _, item := range albums {
			if matches(item.Title, album, item.Artist.Name) && isPictureURL(item.CoverBig) {
				return c.downloadPicture(ctx, largeCover(item.CoverBig), isCoverURL)
			}
		}
	}
	if title != "" {
		params := url.Values{"q": {artist + " " + title}, "limit": {"10"}}
		tracks, _, err := searchJSON[rawTrack](c, ctx, "/search/track?"+params.Encode())
		if err != nil {
			return nil, "", err
		}
		for _, item := range tracks {
			if matches(item.Title, title, item.Artist.Name) && isPictureURL(item.Album.CoverBig) {
				return c.downloadPicture(ctx, largeCover(item.Album.CoverBig), isCoverURL)
			}
		}
	}
	return nil, "", ErrNoPicture
}

// isCoverURL accepts the image hosts of the catalogues, and the archive that
// Cover Art Archive redirects to.
func isCoverURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return strings.HasSuffix(host, ".dzcdn.net") || host == "coverartarchive.org" ||
		host == "archive.org" || strings.HasSuffix(host, ".archive.org")
}

// largeCover asks Deezer's image host for the big size of a sleeve.
func largeCover(value string) string {
	if !isPictureURL(value) {
		return value
	}
	return dzcdnSize.ReplaceAllString(value, "/1000x1000$1")
}
