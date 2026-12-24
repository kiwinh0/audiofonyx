package catalog

import (
	"context"
	"net/url"
	"regexp"
	"strings"
)

var dzcdnSize = regexp.MustCompile(`/\d+x\d+(-[^/]*\.(?:jpg|png))$`)

// RecordCover downloads the sleeve of a song: the address a catalogue already
// gave for it, else the record or the song with those names, leaving out what
// video titles and reissues add to them.
// ErrNoPicture means there is none; any other error is worth retrying.
func (c *Client) RecordCover(ctx context.Context, artist, album, title, hint string) ([]byte, string, error) {
	if isCoverURL(hint) {
		if data, contentType, err := c.downloadPicture(ctx, largeCover(hint), isCoverURL); err == nil {
			return data, contentType, nil
		}
	}
	artist = strings.TrimSpace(channelTail.ReplaceAllString(artist, ""))
	album, title = strings.TrimSpace(album), strings.TrimSpace(title)
	if album != "" && artist != "" {
		if cover, err := c.albumCover(ctx, artist, album); err != nil || cover != "" {
			return c.sleeve(ctx, cover, err)
		}
	}
	if title != "" && artist != "" {
		if cover, err := c.songCover(ctx, artist, title); err != nil || cover != "" {
			return c.sleeve(ctx, cover, err)
		}
	}
	// Videos are often called "Artist - Song", whoever uploaded them.
	if parts := titleSplit.Split(withoutNoise(title), 2); len(parts) == 2 {
		if cover, err := c.songCover(ctx, parts[0], parts[1]); err != nil || cover != "" {
			return c.sleeve(ctx, cover, err)
		}
	}
	return nil, "", ErrNoPicture
}

func (c *Client) sleeve(ctx context.Context, cover string, err error) ([]byte, string, error) {
	if err != nil {
		return nil, "", err
	}
	return c.downloadPicture(ctx, largeCover(cover), isCoverURL)
}

// albumCover prefers the record with exactly that name to its reissues.
func (c *Client) albumCover(ctx context.Context, artist, album string) (string, error) {
	params := url.Values{"q": {mainArtist(artist) + " " + withoutNoise(album)}, "limit": {"25"}}
	albums, _, err := searchJSON[rawAlbum](c, ctx, "/search/album?"+params.Encode())
	if err != nil {
		return "", err
	}
	loose := ""
	for _, item := range albums {
		if !isPictureURL(item.CoverBig) || !sameArtist(artist, item.Artist.Name) || !sameName(album, item.Title) {
			continue
		}
		if plainName(album) == plainName(item.Title) {
			return item.CoverBig, nil
		}
		if loose == "" {
			loose = item.CoverBig
		}
	}
	return loose, nil
}

func (c *Client) songCover(ctx context.Context, artist, title string) (string, error) {
	params := url.Values{"q": {mainArtist(artist) + " " + withoutNoise(title)}, "limit": {"25"}}
	tracks, _, err := searchJSON[rawTrack](c, ctx, "/search/track?"+params.Encode())
	if err != nil {
		return "", err
	}
	for _, item := range tracks {
		if isPictureURL(item.Album.CoverBig) && sameArtist(artist, item.Artist.Name) && sameName(title, item.Title) {
			return item.Album.CoverBig, nil
		}
	}
	return "", nil
}

// mainArtist is the first of several credited artists: the search finds
// nothing when it is given them all.
func mainArtist(credited string) string {
	return strings.TrimSpace(artistSplit.Split(credited, 2)[0])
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
