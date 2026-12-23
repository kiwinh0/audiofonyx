package httpapi

import (
	"crypto/md5" // Wire compatibility with legacy Subsonic token auth.
	"encoding/hex"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

func TestOpenSubsonicAcceptsTheAccountPasswordOnlyWhenItIsSentItself(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.Playback = playback.New()
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "key"))
	if err != nil {
		t.Fatal(err)
	}
	opts.SubsonicCredentials = subsonic.NewCredentialStore(settings.New(db.DB), keyring).WithAccountDB(db.DB)
	opts.Subsonic = subsonic.NewHandler(opts.Library, opts.SubsonicCredentials, "test", nil, opts.Playback)
	const password = "synthetic-account-password"
	user, err := opts.Auth.CreateUser(ctx, "account-listener", password, auth.RoleListener)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	status := func(values url.Values) string {
		t.Helper()
		values.Set("v", "1.16.1")
		values.Set("c", "fixture")
		values.Set("f", "json")
		w := personalFixtureCall(t, handler, "", "GET", "/rest/ping.view?"+values.Encode(), "", 200)
		response := decodePersonalFixture[map[string]map[string]any](t, w)["subsonic-response"]
		result, _ := response["status"].(string)
		return result
	}
	plain := func(user, secret string) string { return status(url.Values{"u": {user}, "p": {secret}}) }

	if got := plain("account-listener", password); got != "ok" {
		t.Fatalf("plain password = %q", got)
	}
	if got := plain("Account-Listener", "enc:"+hex.EncodeToString([]byte(password))); got != "ok" {
		t.Fatalf("hex password = %q", got)
	}
	if got := plain("account-listener", "not-the-password"); got != "failed" {
		t.Fatalf("wrong password = %q", got)
	}
	// Token sign-in needs a readable password, which accounts do not keep.
	sum := md5.Sum([]byte(password + "salt"))
	if got := status(url.Values{"u": {"account-listener"}, "t": {hex.EncodeToString(sum[:])}, "s": {"salt"}}); got != "failed" {
		t.Fatalf("token sign-in = %q", got)
	}
	if _, err := db.ExecContext(ctx, `UPDATE users SET totp_enabled = 1 WHERE id = ?`, user.ID); err != nil {
		t.Fatal(err)
	}
	if got := plain("account-listener", password); got != "failed" {
		t.Fatalf("two-factor account = %q", got)
	}
}
