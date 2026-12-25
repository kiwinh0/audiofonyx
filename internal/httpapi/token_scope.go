package httpapi

import (
	"net/http"
	"strings"
)

// Media tokens retain ordinary account ownership checks and additionally
// cannot manage users, credentials, ingestion, maintenance or server settings.
func mediaTokenAllowed(r *http.Request) bool {
	path, method := r.URL.Path, r.Method
	read := method == http.MethodGet || method == http.MethodHead
	if strings.HasPrefix(path, "/api/v1/library/") {
		if read {
			return path != "/api/v1/library/scan"
		}
		if strings.HasPrefix(path, "/api/v1/library/starred/") {
			return method == http.MethodPut || method == http.MethodDelete
		}
		return method == http.MethodPost && strings.HasPrefix(path, "/api/v1/library/tracks/") &&
			strings.HasSuffix(path, "/played") || path == "/api/v1/library/history" && (method == http.MethodDelete || method == http.MethodPost)
	}
	if path == "/api/v1/playlists" || strings.HasPrefix(path, "/api/v1/playlists/") {
		return read || method == http.MethodPost || method == http.MethodPut || method == http.MethodDelete
	}
	if path == "/api/v1/playback/devices" {
		return read
	}
	if path == "/api/v1/playback/devices/copy" {
		return method == http.MethodPost
	}
	if path == "/api/v1/playback/queue" || path == "/api/v1/playback/now-playing" {
		return read || method == http.MethodPost
	}
	if path == "/api/v1/podcasts" || strings.HasPrefix(path, "/api/v1/podcasts/") {
		return read || method == http.MethodPut && strings.HasPrefix(path, "/api/v1/podcasts/episodes/") &&
			strings.HasSuffix(path, "/progress")
	}
	// The picture of the account the token belongs to. Its password, sessions
	// and credentials stay with the browser.
	if path == "/api/v1/auth/avatar" {
		return read || method == http.MethodPut || method == http.MethodDelete
	}
	// Feed visibility and read receipts remain scoped to the authenticated user.
	if path == "/api/v1/auth/notifications" {
		return read
	}
	if path == "/api/v1/auth/notifications/read" || path == "/api/v1/auth/notifications/dismiss" {
		return method == http.MethodPost
	}
	if path == "/api/v1/acquisition/requests" {
		return read || method == http.MethodPost
	}
	return read && strings.HasPrefix(path, "/api/v1/catalog/")
}
