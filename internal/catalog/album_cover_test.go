package catalog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRecordCover(t *testing.T) {
	const png = "\x89PNG\r\n\x1a\n0000"
	const sleeve = "https://cdn.dzcdn.net/images/cover/ab/500x500-000000-80-0-0.jpg"
	var fetched []string
	client := NewClient("https://api.test", &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		body := png
		switch {
		case r.URL.Path == "/search/album":
			body = `{"data":[{"id":1,"title":"Record","cover_big":"` + sleeve + `","artist":{"name":"Someone"}}]}`
		case r.URL.Path == "/search/track":
			body = `{"data":[{"id":2,"title":"Song","artist":{"name":"Another"},"album":{"cover_big":"` + sleeve + `"}}]}`
		default:
			fetched = append(fetched, r.URL.String())
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})})
	ctx := context.Background()
	if _, _, err := client.RecordCover(ctx, "someone", "record", "song", ""); err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(sleeve, "500x500", "1000x1000", 1); len(fetched) != 1 || fetched[0] != want {
		t.Fatalf("fetched %v", fetched)
	}
	if _, _, err := client.RecordCover(ctx, "Someone", "", "Song", ""); !errors.Is(err, ErrNoPicture) {
		t.Fatalf("the song of another artist: err = %v", err)
	}
	fetched = nil
	if _, _, err := client.RecordCover(ctx, "", "", "", "https://example.com/a.jpg"); !errors.Is(err, ErrNoPicture) || len(fetched) != 0 {
		t.Fatalf("a foreign address was fetched: %v %v", err, fetched)
	}
}
