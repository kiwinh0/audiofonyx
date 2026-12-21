package httpapi

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestAvatarAPIPrivacyAndLifecycle(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	handler := New(opts)
	call := func(method, path, session, mime string, body []byte, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		req.Header.Set("Content-Type", mime)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s: %d != %d, %s", method, path, out.Code, want, out.Body)
		}
		return out
	}
	const route = "/api/v1/auth/avatar"
	call("GET", route, "", "", nil, 401)
	call("PUT", route, "", "image/png", nil, 401)
	create := func(name, role string) (auth.User, string) {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "fixture-password-123", role)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return user, session
	}
	admin, adminSession := create("avatar-admin", auth.RoleAdmin)
	listener, listenSession := create("avatar-listener", auth.RoleListener)
	img := image.NewRGBA(image.Rect(0, 0, 500, 250))
	img.Set(10, 10, color.RGBA{R: 255, A: 255})
	var raw bytes.Buffer
	if err := png.Encode(&raw, img); err != nil {
		t.Fatal(err)
	}
	input := append(raw.Bytes(), []byte("trailing metadata must be discarded")...)
	call("GET", route, listenSession, "", nil, 404)
	call("PUT", route, listenSession, "image/png", input, 204)
	for _, media := range []string{"image/svg+xml", "image/gif", "text/html"} {
		call("PUT", route, listenSession, media, input, 415)
	}
	call("PUT", route, listenSession, "image/png", []byte("not an image"), 400)
	call("PUT", route, listenSession, "image/png", make([]byte, maxAvatarBytes+1), 413)
	tooWide := image.NewRGBA(image.Rect(0, 0, maxAvatarSide+1, 1))
	var wide bytes.Buffer
	if err := png.Encode(&wide, tooWide); err != nil {
		t.Fatal(err)
	}
	call("PUT", route, listenSession, "image/png", wide.Bytes(), 400)
	handler = New(opts) // Recreate the HTTP handler; the image is persisted in SQLite.
	get := call("GET", route, listenSession, "", nil, 200)
	if get.Header().Get("Content-Type") != "image/png" || get.Header().Get("Cache-Control") != "private, no-store" || get.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" || bytes.Contains(get.Body.Bytes(), []byte("trailing metadata")) {
		t.Fatal("avatar response was not a private normalized PNG")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(get.Body.Bytes()))
	if err != nil || cfg.Width != 256 || cfg.Height != 128 {
		t.Fatalf("output size: %+v %v", cfg, err)
	}
	if got := call("HEAD", route, listenSession, "", nil, 200); got.Body.Len() != 0 {
		t.Fatal("HEAD unexpectedly returned image bytes")
	}
	call("GET", route, adminSession, "", nil, 404)
	call("GET", route, "", "", nil, 401)
	call("GET", route+"/"+listener.ID, adminSession, "", nil, 404)
	var second bytes.Buffer
	if err := jpeg.Encode(&second, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	call("PUT", route, listenSession, "image/png", second.Bytes(), 400)
	call("PUT", route, listenSession, "image/jpeg", second.Bytes(), 204)
	get = call("GET", route, listenSession, "", nil, 200)
	cfg, err = png.DecodeConfig(bytes.NewReader(get.Body.Bytes()))
	if err != nil || cfg.Width != 12 {
		t.Fatalf("replacement not saved as PNG: %+v %v", cfg, err)
	}
	call("PUT", route, adminSession, "image/png", input, 204)
	call("DELETE", route, listenSession, "", nil, 204)
	call("DELETE", route, listenSession, "", nil, 204)
	call("GET", route, listenSession, "", nil, 404)
	call("GET", route, adminSession, "", nil, 200)
	call("PUT", route, listenSession, "image/png", input, 204)
	call("DELETE", "/api/v1/users/"+listener.ID, adminSession, "", nil, 200)
	var count int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM user_avatars WHERE user_id = ?", listener.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("deleted account avatar: %d %v", count, err)
	}
	if _, err = opts.Auth.Avatar(ctx, admin.ID); err != nil {
		t.Fatal(err)
	}
}

func TestAdminResourceReadsAndWrites(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Directories = library.NewDirectoryStore(settings.New(db.DB))
	handler := New(opts)
	check := func(method, path, session string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(`{"directories":[]}`))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s status=%d want=%d: %s", method, path, out.Code, want, out.Body)
		}
	}
	create := func(name, role string) string {
		t.Helper()
		u, err := opts.Auth.CreateUser(ctx, name, "fixture-password-123", role)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, u.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	check("GET", "/api/v1/system/info", "", 200)
	check("GET", "/api/v1/auth/status", "", 200)
	check("GET", "/api/v1/settings/library", "", 401) // First-run setup does not grant anonymous access.
	admin := create("fixture-admin", auth.RoleAdmin)
	listener := create("fixture-listener", auth.RoleListener)
	for _, p := range []string{"/api/v1/settings/library", "/api/v1/settings/subsonic", "/api/v1/tools", "/api/v1/tools/doctor", "/api/v1/maintenance/storage", "/api/v1/maintenance/backups", "/api/v1/maintenance/backups/fixture/download"} {
		check("GET", p, listener, 403)
		check("HEAD", p, listener, 403)
		check("GET", p, "", 401)
	}
	check("PUT", "/api/v1/settings/library", listener, 403)
	check("POST", "/api/v1/tools/check", listener, 403)
	check("POST", "/api/v1/maintenance/optimize", listener, 403)
	check("GET", "/api/v1/settings/library", admin, 200)
	check("PUT", "/api/v1/settings/library", admin, 200)
	check("GET", "/api/v1/system/info", listener, 200)
}
