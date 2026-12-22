package httpapi

import (
	"net/http"
	"net/url"
	"strings"
)

// isSecureRequest reports whether the visitor used HTTPS, directly or up to a
// proxy or tunnel in front. The proxy's word is taken without any setting: all
// that a made-up header changes is that the caller's own cookie is Secure.
// Addresses are another matter; see clientAddress.
func isSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	// A chain of proxies writes a list, and the first is the visitor's.
	first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(first), "https")
}

// forwardedSameOrigin accepts a browser without Sec-Fetch-Site when a proxy
// rewrote Host and says in X-Forwarded-Host which address was opened. A page on
// another site cannot add that header without a preflight, which is refused.
func forwardedSameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") != "" {
		return false
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Host"), ",")
	return err == nil && origin.Host != "" && strings.EqualFold(origin.Host, strings.TrimSpace(first))
}
