package catalog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ErrNoPicture means the catalogue answered and has no picture of that artist.
var ErrNoPicture = errors.New("catalog: no artist picture")

const maxPictureBytes = 4 << 20

// ArtistPicture downloads the photo of the artist with exactly that name.
// ErrNoPicture is a lasting answer; any other error is worth retrying.
func (c *Client) ArtistPicture(ctx context.Context, name string) ([]byte, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "", ErrNoPicture
	}
	params := url.Values{"q": {name}, "limit": {"5"}}
	artists, _, err := searchJSON[rawArtist](c, ctx, "/search/artist?"+params.Encode())
	if err != nil {
		return nil, "", err
	}
	for _, raw := range artists {
		artist := mapArtist(raw)
		if !strings.EqualFold(strings.TrimSpace(artist.Name), name) {
			continue
		}
		picture := artist.PictureBig
		if picture == "" {
			picture = artist.PictureMedium
		}
		// An empty hash is the grey silhouette of an artist without a photo.
		if !isPictureURL(picture) || strings.Contains(picture, "/artist//") {
			continue
		}
		return c.downloadPicture(ctx, picture, isPictureURL)
	}
	return nil, "", ErrNoPicture
}

func isPictureURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme == "https" && strings.HasSuffix(parsed.Hostname(), ".dzcdn.net")
}

func (c *Client) downloadPicture(ctx context.Context, picture string, allowed func(string) bool) ([]byte, string, error) {
	client := *c.provider.client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !allowed(next.URL.String()) {
			return fmt.Errorf("%w: picture redirected elsewhere", ErrUpstream)
		}
		return nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, picture, nil)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	request.Header.Set("User-Agent", c.provider.userAgent)
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%w: picture answered %d", ErrUpstream, response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxPictureBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	contentType := http.DetectContentType(data)
	if len(data) > maxPictureBytes || !strings.HasPrefix(contentType, "image/") {
		return nil, "", fmt.Errorf("%w: not a usable picture", ErrUpstream)
	}
	return data, contentType, nil
}
