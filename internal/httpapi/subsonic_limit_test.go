package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

func TestSubsonicPasswordsCannotBeGuessedWithoutLimit(t *testing.T) {
	opts, db := testOptions(t)
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "key"))
	if err != nil {
		t.Fatal(err)
	}
	opts.Library = library.NewStore(db.DB)
	opts.SubsonicCredentials = subsonic.NewCredentialStore(settings.New(db.DB), keyring)
	if err := opts.SubsonicCredentials.Set(t.Context(), "player", "fixture-right"); err != nil {
		t.Fatal(err)
	}
	opts.Subsonic = subsonic.NewHandler(opts.Library, opts.SubsonicCredentials, "test", nil, nil)
	handler := New(opts)
	works := func(address, user, password string) bool {
		t.Helper()
		query := url.Values{"u": {user}, "p": {password}, "v": {"1.16.1"}, "c": {"test"}, "f": {"json"}}
		r := httptest.NewRequest(http.MethodGet, "/rest/ping.view?"+query.Encode(), nil)
		r.RemoteAddr = address + ":4000"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return strings.Contains(w.Body.String(), `"status":"ok"`)
	}

	// A player that signs in correctly does not suffer from another with an old password.
	for range 60 {
		if works("192.0.2.1", "player", "fixture-old") || !works("192.0.2.1", "player", "fixture-right") {
			t.Fatal("a correct password must keep working next to a wrong one")
		}
	}
	for range 20 {
		works("192.0.2.2", "Player ", "fixture-old")
	}
	if works("192.0.2.2", "player", "fixture-right") {
		t.Fatal("twenty wrong passwords in a row must block that address")
	}
	if !works("192.0.2.1", "player", "fixture-right") {
		t.Fatal("another address must not be blocked")
	}
}
