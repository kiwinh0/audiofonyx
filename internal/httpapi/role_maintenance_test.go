package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/maintenance"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/toolchain"
)

func TestMaintenanceAndToolRoutesUseExplicitRole(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	temp := t.TempDir()
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.Maintenance = maintenance.New(temp, db.DB)
	var err error
	opts.Toolchain, err = toolchain.New(ctx, toolchain.Config{DataDir: temp, Settings: settings.New(db.DB)})
	if err != nil {
		t.Fatal(err)
	}
	backup, err := opts.Maintenance.CreateBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session := func(role string) string {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, "fixture-"+role, "fixture-test-password", role)
		if err != nil {
			t.Fatal(err)
		}
		cookie, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return cookie
	}
	admin, member := session(auth.RoleAdmin), session(auth.RoleListener)
	handler := New(opts)
	call := func(method, path, cookie, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d", method, path, w.Code, want)
		}
		return w
	}
	bp := "/api/v1/maintenance/backups/" + backup.Name
	for _, tc := range []struct{ method, path, body string }{
		{"GET", bp + "/verify", ""}, {"GET", bp + "/download", ""},
		{"POST", bp + "/restore", `{"confirm":true}`}, {"DELETE", "/api/v1/maintenance/restore-pending", ""},
		{"GET", "/api/v1/tools", ""}, {"PUT", "/api/v1/tools/auto-update", `{"enabled":false}`},
		{"GET", "/api/v1/settings/library", ""}, {"GET", "/api/v1/users", ""},
	} {
		t.Run(fmt.Sprintf("%s %s", tc.method, tc.path), func(t *testing.T) {
			call(tc.method, tc.path, "", tc.body, http.StatusUnauthorized)
			call(tc.method, tc.path, member, tc.body, http.StatusForbidden)
		})
	}
	call("GET", "/api/v1/playlists", member, "", http.StatusOK)
	call("GET", "/api/v1/library/history", member, "", http.StatusOK)
	call("GET", "/api/v1/library/starred", member, "", http.StatusOK)
	call("GET", "/api/v1/tools", admin, "", http.StatusOK)
	call("GET", bp+"/verify", admin, "", http.StatusOK)
	w := call("POST", bp+"/restore", admin, `{"confirm":false}`, http.StatusBadRequest)
	if !strings.Contains(w.Body.String(), "confirmation_required") {
		t.Fatal("missing confirmation status")
	}
	if pending, err := maintenance.PendingRestoreName(temp); err != nil || pending != "" {
		t.Fatalf("unconfirmed restore scheduled: %q, %v", pending, err)
	}
	call("POST", bp+"/restore", admin, `{"confirm":true}`, http.StatusOK)
	if pending, err := maintenance.PendingRestoreName(temp); err != nil || pending != backup.Name {
		t.Fatalf("confirmed restore not scheduled: %q, %v", pending, err)
	}
	call("DELETE", "/api/v1/maintenance/restore-pending", admin, "", http.StatusOK)
}
