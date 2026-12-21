package podcast

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrBlockedHost is returned when a feed/enclosure points at a local, private
// or otherwise non-public destination.
var ErrBlockedHost = errors.New("podcast: host is not allowed")

func validateRemoteURL(ctx context.Context, rawURL string, allowPrivate bool) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%w: la URL debe ser http o https", ErrInvalidInput)
	}
	if allowPrivate {
		return nil
	}
	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("%w: la URL no tiene host", ErrInvalidInput)
	}
	if ip := net.ParseIP(host); ip != nil {
		if blockedIP(ip) {
			return fmt.Errorf("%w: %s es una dirección local o privada", ErrBlockedHost, host)
		}
		return nil
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return fmt.Errorf("%w: no se pudo resolver %q: %v", ErrFeed, host, err)
	}
	if len(addresses) == 0 {
		return fmt.Errorf("%w: %q no tiene direcciones", ErrFeed, host)
	}
	for _, address := range addresses {
		if blockedIP(address.IP) {
			return fmt.Errorf("%w: %s apunta a una dirección local o privada", ErrBlockedHost, host)
		}
	}
	return nil
}

func blockedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		// 100.64.0.0/10 (carrier-grade NAT) and 0.0.0.0/8 are not covered by
		// net.IP's classification helpers.
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
		if ip4[0] == 0 {
			return true
		}
	}
	return false
}

// guardHTTPClient clones the supplied client so redirects go through the same
// host policy as the initial request. The transport (and any supplied
// CheckRedirect) is preserved.
func guardHTTPClient(base *http.Client, allowPrivate bool) *http.Client {
	if base == nil {
		base = &http.Client{Timeout: 30 * time.Second}
	}
	client := *base
	previous := base.CheckRedirect
	client.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("demasiadas redirecciones")
		}
		if err := validateRemoteURL(request.Context(), request.URL.String(), allowPrivate); err != nil {
			return err
		}
		if previous != nil {
			return previous(request, via)
		}
		return nil
	}
	return &client
}
