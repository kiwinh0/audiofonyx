package config

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	EnvTrustProxy     = "AUDIOFONYX_TRUST_PROXY"
	EnvTrustProxyHops = "AUDIOFONYX_TRUST_PROXY_HOPS"
	// Named one proxy and one address before EnvTrustProxy existed. Both set
	// still mean that there is a proxy in front.
	EnvPublicOrigin   = "AUDIOFONYX_PUBLIC_ORIGIN"
	EnvTrustedProxyIP = "AUDIOFONYX_TRUSTED_PROXY_IP"
)

// proxyHops is how many proxies or tunnels a request passes through before it
// gets here, or zero when visitors connect directly. It only decides whose
// address a visitor has: any address can be used to open the server.
func proxyHops(getenv func(string) string) (int, error) {
	value := strings.TrimSpace(getenv(EnvTrustProxy))
	trust := value == "" && strings.TrimSpace(getenv(EnvPublicOrigin)) != "" && strings.TrimSpace(getenv(EnvTrustedProxyIP)) != ""
	if value != "" {
		var err error
		if trust, err = parseBool(value); err != nil {
			return 0, fmt.Errorf("%s: %w", EnvTrustProxy, err)
		}
	}
	hops := 1
	if value := strings.TrimSpace(getenv(EnvTrustProxyHops)); value != "" {
		var err error
		if hops, err = strconv.Atoi(value); err != nil || hops < 1 || hops > 9 {
			return 0, fmt.Errorf("%s: expected a number from 1 to 9", EnvTrustProxyHops)
		}
	}
	if !trust {
		return 0, nil
	}
	return hops, nil
}
