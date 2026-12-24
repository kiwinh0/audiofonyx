package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/updater"
)

type releaseHost func(*http.Request) (*http.Response, error)

func (f releaseHost) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOnlyAdministratorsAreToldOfANewVersion(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const tag = "v0.1.0-beta.2"
	asset := fmt.Sprintf(`{"sha256":"%s","size":1}`, strings.Repeat("a", 64))
	manifest := fmt.Appendf(nil, `{"schema":1,"version":%q,"channel":"beta","assets":{"audiofonyx-linux-amd64.tar.gz":%s,"audiofonyx-linux-arm64.tar.gz":%s}}`, tag, asset, asset)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = releaseHost(func(r *http.Request) (*http.Response, error) {
		body := manifest
		switch {
		case r.URL.Host == "api.github.com":
			body = fmt.Appendf(nil, `[{"tag_name":%q,"prerelease":true}]`, tag)
		case strings.HasSuffix(r.URL.Path, ".sig"):
			body = ed25519.Sign(key, manifest)
		}
		return &http.Response{StatusCode: 200, ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body)), Header: http.Header{}}, nil
	})

	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Updater = updater.New(pub, "v0.1.0-beta.1", t.TempDir(), false, false)
	admin := personalFixtureSession(t, opts.Auth, "notice-admin", auth.RoleAdmin)
	listener := personalFixtureSession(t, opts.Auth, "notice-listener", auth.RoleListener)
	h := New(opts)
	told := func(session string) string {
		t.Helper()
		w := personalFixtureCall(t, h, session, "GET", "/api/v1/auth/notifications", "", 200)
		return decodePersonalFixture[notificationsPage](t, w).UpdateVersion
	}
	if got := told(listener); got != "" || opts.Updater.Available() != "" {
		t.Fatalf("a listener was told of %q or caused a check", got)
	}
	// Opening a page is enough: nobody has to press "check".
	if got := told(admin); got != tag {
		t.Fatalf("administrator told of %q, want %q", got, tag)
	}
	if got := told(listener); got != "" {
		t.Fatalf("a listener was told of %q", got)
	}
}
