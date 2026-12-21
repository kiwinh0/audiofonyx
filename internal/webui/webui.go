// Package webui serves the compiled Svelte single-page application that is
// embedded into the Go binary at build time.
package webui

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// dist contains the SvelteKit static build. The directory always exists in
// source control because .gitkeep is tracked; before `make web-build` the
// handler returns a clear 503 instead of pretending the UI exists.
//
//go:embed all:dist
var embedded embed.FS

// Available reports whether a compiled web build was embedded in the binary.
func Available() bool {
	_, err := fs.Stat(embedded, "dist/index.html")
	return err == nil
}

// Handler returns the SPA handler backed by the embedded production build.
func Handler() http.Handler {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		return missingBuildHandler()
	}
	return newHandler(sub)
}

func missingBuildHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Web UI is not embedded in this build. Run `make web-build` and rebuild.", http.StatusServiceUnavailable)
	})
}

type spaHandler struct {
	assets fs.FS
}

func newHandler(assets fs.FS) http.Handler {
	return &spaHandler{assets: assets}
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}

	if h.serveAsset(w, r, name) {
		return
	}
	// A missing file with an extension is a real 404, not a client-side route.
	if name != "index.html" && path.Ext(name) != "" {
		http.NotFound(w, r)
		return
	}
	if h.serveAsset(w, r, "index.html") {
		return
	}
	http.Error(w, "Web UI is not embedded in this build. Run `make web-build` and rebuild.", http.StatusServiceUnavailable)
}

// serveAsset reports whether the named asset existed and was served.
func (h *spaHandler) serveAsset(w http.ResponseWriter, r *http.Request, name string) bool {
	info, err := fs.Stat(h.assets, name)
	if err != nil || info.IsDir() {
		return false
	}
	data, err := fs.ReadFile(h.assets, name)
	if err != nil {
		return false
	}

	if contentType := contentTypeFor(name); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if strings.Contains(name, "/immutable/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	return true
}

func contentTypeFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".webmanifest":
		return "application/manifest+json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	default:
		return ""
	}
}
