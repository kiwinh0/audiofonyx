package updater

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// slowBody delivers its data only after a while, or fails with its request.
type slowBody struct {
	request *http.Request
	wait    time.Duration
	data    *bytes.Reader
}

func (b *slowBody) Read(p []byte) (int, error) {
	select {
	case <-time.After(b.wait):
		b.wait = 0
		return b.data.Read(p)
	case <-b.request.Context().Done():
		return 0, b.request.Context().Err()
	}
}

func (b *slowBody) Close() error { return nil }

// Downloading may take all the time that Stage allows, and no more.
func TestSlowDownloadHasTheTimeOfTheWholeOperation(t *testing.T) {
	for name, test := range map[string]struct {
		wait time.Duration
		ok   bool
	}{
		"slow":    {80 * time.Second, true},
		"stalled": {time.Hour, false},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, replies := fixture(t, false, false)
				s.client = New(s.key, s.current, s.dataDir, false, false).client
				s.client.Transport = roundtrip(func(r *http.Request) (*http.Response, error) {
					data := replies[r.URL.String()]
					var body io.ReadCloser = io.NopCloser(bytes.NewReader(data))
					if strings.HasSuffix(r.URL.Path, ".tar.gz") {
						body = &slowBody{request: r, wait: test.wait, data: bytes.NewReader(data)}
					}
					return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(data)), Body: body, Header: make(http.Header)}, nil
				})
				if _, err := s.Stage(t.Context()); (err == nil) != test.ok {
					t.Fatalf("stage: %v", err)
				}
			})
		})
	}
}
