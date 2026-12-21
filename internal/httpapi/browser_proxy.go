package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

// Only direct TLS or a configured immediate peer at the canonical authority
// may attest to TLS. Origin is used only to avoid downgrading an HTTPS browser.
func (a *api) browserCookieTransport(w http.ResponseWriter, r *http.Request) (secure, ok bool) {
	if r.TLS != nil {
		return true, true
	}
	peerHost, _, _ := net.SplitHostPort(r.RemoteAddr)
	peer, _ := netip.ParseAddr(peerHost)
	if a.browserProxy != nil && peer.Unmap() == a.browserProxy.Peer {
		proto := r.Header.Values("X-Forwarded-Proto")
		if strings.EqualFold(r.Host, a.browserProxy.Host) && len(proto) == 1 && proto[0] == "https" {
			return true, true
		}
		writeError(w, 503, "https_proxy_configuration", "comprueba la configuración HTTPS del servidor")
		return false, false
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	if (err == nil && origin.Scheme == "https") || (a.browserProxy != nil && strings.EqualFold(r.Host, a.browserProxy.Host)) {
		writeError(w, 503, "https_proxy_configuration", "comprueba la configuración HTTPS del servidor")
		return false, false
	}
	return false, true
}
