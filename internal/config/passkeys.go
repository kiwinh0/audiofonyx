package config

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	EnvPasskeyRPID   = "AUDIOFONYX_PASSKEY_RP_ID"
	EnvPasskeyOrigin = "AUDIOFONYX_PASSKEY_ORIGIN"
)

// Passkeys is opt-in. Prefer one canonical browser hostname for a local server.
type Passkeys struct {
	RPID   string
	Origin string
}

func (p Passkeys) Enabled() bool { return p.RPID != "" && p.Origin != "" }

var dnsLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// Validate rejects unsafe or incomplete relying-party configuration.
func (p Passkeys) Validate() error {
	if p.RPID == "" && p.Origin == "" {
		return nil
	}
	if !p.Enabled() {
		return fmt.Errorf("specify both %s and %s", EnvPasskeyRPID, EnvPasskeyOrigin)
	}
	if len(p.RPID) > 253 || net.ParseIP(p.RPID) != nil || (p.RPID != "localhost" && !strings.Contains(p.RPID, ".")) {
		return fmt.Errorf("%s must be the canonical DNS hostname", EnvPasskeyRPID)
	}
	for _, segment := range strings.Split(p.RPID, ".") {
		if !dnsLabel.MatchString(segment) {
			return fmt.Errorf("%s must be a lowercase ASCII DNS hostname", EnvPasskeyRPID)
		}
	}
	u, err := url.Parse(p.Origin)
	if err != nil || u.Host == "" || u.User != nil || u.Opaque != "" || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(p.Origin, "#") || u.Hostname() != p.RPID {
		return fmt.Errorf("%s must match the RP hostname and contain only scheme, host and optional port", EnvPasskeyOrigin)
	}
	if u.Host != strings.ToLower(u.Host) || strings.HasSuffix(u.Host, ":") {
		return fmt.Errorf("%s must use a canonical lowercase hostname and valid port", EnvPasskeyOrigin)
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port || (u.Scheme == "https" && n == 443) || (u.Scheme == "http" && n == 80) {
			return fmt.Errorf("%s must use a valid non-default port or omit it", EnvPasskeyOrigin)
		}
	}
	if u.Scheme != "https" && (u.Scheme != "http" || p.RPID != "localhost") {
		return fmt.Errorf("%s requires HTTPS, except http://localhost for local development", EnvPasskeyOrigin)
	}
	if p.Origin != u.Scheme+"://"+u.Host {
		return fmt.Errorf("%s must be a canonical origin", EnvPasskeyOrigin)
	}
	return nil
}
