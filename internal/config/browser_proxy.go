package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

const EnvPublicOrigin = "AUDIOFONYX_PUBLIC_ORIGIN"
const EnvTrustedProxyIP = "AUDIOFONYX_TRUSTED_PROXY_IP"

// BrowserProxy opts into HTTPS termination by one immediate proxy peer.
type BrowserProxy struct{ Origin, PeerIP string }

type BrowserProxyPolicy struct {
	Host string
	Peer netip.Addr
}

func (c BrowserProxy) Policy() (*BrowserProxyPolicy, error) {
	if c.Origin == "" && c.PeerIP == "" {
		return nil, nil
	}
	peer, err := netip.ParseAddr(c.PeerIP)
	if err != nil || peer.Zone() != "" || peer.IsUnspecified() || peer.IsMulticast() {
		return nil, fmt.Errorf("%s must be the immediate proxy’s exact IP address", EnvTrustedProxyIP)
	}
	origin, err := url.Parse(c.Origin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil || origin.Opaque != "" || c.Origin != "https://"+origin.Host || origin.Host != strings.ToLower(origin.Host) || strings.HasSuffix(origin.Host, ":") {
		return nil, fmt.Errorf("%s must be a canonical HTTPS origin without a path", EnvPublicOrigin)
	}
	if p := origin.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || n == 443 || strconv.Itoa(n) != p {
			return nil, fmt.Errorf("%s must omit the default port or specify a valid port", EnvPublicOrigin)
		}
	}
	return &BrowserProxyPolicy{Host: origin.Host, Peer: peer.Unmap()}, nil
}
