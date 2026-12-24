package catalog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestArtistPicture(t *testing.T) {
	const png = "\x89PNG\r\n\x1a\n0000"
	cases := []struct {
		name, found, picture string
		want                 error
	}{
		{"exact name", "Nerea Solano", "https://cdn.dzcdn.net/images/artist/ab/500.jpg", nil},
		{"another artist", "Nerea Solano Band", "https://cdn.dzcdn.net/images/artist/ab/500.jpg", ErrNoPicture},
		{"silhouette", "Nerea Solano", "https://cdn.dzcdn.net/images/artist//500.jpg", ErrNoPicture},
		{"foreign host", "Nerea Solano", "https://example.com/a.jpg", ErrNoPicture},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("https://api.test", &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				body := png
				if r.URL.Host == "api.test" {
					body = `{"data":[{"id":1,"name":"` + tc.found + `","picture_big":"` + tc.picture + `"}]}`
				}
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})})
			data, contentType, err := client.ArtistPicture(context.Background(), "nerea solano")
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if tc.want == nil && (string(data) != png || contentType != "image/png") {
				t.Fatalf("got %q %q", data, contentType)
			}
		})
	}
}
