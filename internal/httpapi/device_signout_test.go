package httpapi

import (
	"net/http/httptest"
	"testing"
)

func mediaTokenAllowedFor(method, path string) bool {
	return mediaTokenAllowed(httptest.NewRequest(method, path, nil))
}

func TestMediaTokenReachesItsPictureAndNothingElseOfTheAccount(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		if !mediaTokenAllowedFor(method, "/api/v1/auth/avatar") {
			t.Fatalf("%s picture refused", method)
		}
	}
	for _, path := range []string{"/api/v1/auth/password", "/api/v1/auth/totp/setup", "/api/v1/auth/tokens", "/api/v1/auth/sessions", "/api/v1/auth/subsonic-credentials", "/api/v1/users"} {
		for _, method := range []string{"GET", "POST", "DELETE"} {
			if mediaTokenAllowedFor(method, path) {
				t.Fatalf("%s %s allowed", method, path)
			}
		}
	}
}
