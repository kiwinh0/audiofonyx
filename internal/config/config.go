// Package config resolves the runtime configuration of Audiofonyx from the
// environment. Keeping configuration explicit here makes the server easy to
// test and keeps flag parsing in cmd/audiofonyx.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"time"
)

// Environment variables understood by the server. They are documented in
// .env.example and docs/development.md.
const (
	EnvHTTPAddr                  = "AUDIOFONYX_HTTP_ADDR"
	EnvDataDir                   = "AUDIOFONYX_DATA_DIR"
	EnvLogLevel                  = "AUDIOFONYX_LOG_LEVEL"
	EnvAcquisitionAttemptTimeout = "AUDIOFONYX_ACQUISITION_ATTEMPT_TIMEOUT"
	EnvAllowPrivateFeedHosts     = "AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS"
	EnvRequireSetupCode          = "AUDIOFONYX_REQUIRE_SETUP_CODE"
)

// Config holds the runtime configuration of the server.
type Config struct {
	// HTTPAddr is the TCP address the HTTP server listens on.
	HTTPAddr string
	// Passkeys optionally enables one explicitly configured browser origin.
	Passkeys Passkeys
	// ProxyHops counts the proxies in front of the server; zero is none.
	ProxyHops             int
	UpdatePublicKey       string
	UpdateMode            string
	UpdateManagedApply    bool
	UpdateSchemaMigration bool
	UpdateStable          bool
	// UpdateSelf lets the server replace its own binary and restart.
	UpdateSelf       bool
	RequireSetupCode bool
	// DataDir contains the SQLite database, caches and other server state.
	DataDir string
	// LogLevel is one of debug, info, warn or error.
	LogLevel string
	// AllowPrivateFeedHosts lets podcast feeds/enclosures use loopback/private
	// destinations. It is off by default to prevent SSRF.
	AllowPrivateFeedHosts bool
	// AcquisitionAttemptTimeout is the whole-attempt override; zero uses the worker default.
	AcquisitionAttemptTimeout time.Duration
}

// Default returns safe defaults: listen on loopback only, keep data in
// ./data and log at info level.
func Default() Config {
	return Config{
		HTTPAddr: "127.0.0.1:8080",
		DataDir:  "data",
		LogLevel: "info",
	}
}

// FromEnv loads configuration from the process environment.
func FromEnv() (Config, error) {
	return Load(os.Getenv)
}

// Load applies environment variables on top of Default. It takes getenv as a
// parameter so tests do not have to mutate the process environment.
func Load(getenv func(string) string) (Config, error) {
	cfg := Default()
	cfg.UpdatePublicKey = strings.TrimSpace(getenv("AUDIOFONYX_UPDATE_PUBLIC_KEY"))
	cfg.UpdateMode = strings.TrimSpace(getenv("AUDIOFONYX_UPDATE_MODE"))
	cfg.UpdateManagedApply = getenv("AUDIOFONYX_UPDATE_MANAGED_APPLY") == "1"
	cfg.UpdateStable = cfg.UpdateManagedApply && getenv("AUDIOFONYX_UPDATE_STABLE") == "1"
	cfg.UpdateSchemaMigration = cfg.UpdateManagedApply && getenv("AUDIOFONYX_UPDATE_SCHEMA_MIGRATION") == "migrate-clone-v2"
	cfg.UpdateSelf = getenv("AUDIOFONYX_UPDATE_SELF") == "1"
	hops, err := proxyHops(getenv)
	if err != nil {
		return Config{}, err
	}
	cfg.ProxyHops = hops
	cfg.Passkeys = Passkeys{RPID: strings.TrimSpace(getenv(EnvPasskeyRPID)), Origin: strings.TrimSpace(getenv(EnvPasskeyOrigin))}
	if v := strings.TrimSpace(getenv(EnvRequireSetupCode)); v != "" {
		required, err := parseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvRequireSetupCode, err)
		}
		cfg.RequireSetupCode = required
	}
	if v := strings.TrimSpace(getenv(EnvHTTPAddr)); v != "" {
		cfg.HTTPAddr = v
	}
	if v := strings.TrimSpace(getenv(EnvDataDir)); v != "" {
		cfg.DataDir = v
	}
	if v := strings.ToLower(strings.TrimSpace(getenv(EnvLogLevel))); v != "" {
		cfg.LogLevel = v
	}
	if v := strings.TrimSpace(getenv(EnvAllowPrivateFeedHosts)); v != "" {
		allow, err := parseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAllowPrivateFeedHosts, err)
		}
		cfg.AllowPrivateFeedHosts = allow
	}
	if v := strings.TrimSpace(getenv(EnvAcquisitionAttemptTimeout)); v != "" {
		timeout, err := time.ParseDuration(v)
		if err != nil || timeout <= 0 {
			return Config{}, fmt.Errorf("%s: expected a positive duration such as 15m", EnvAcquisitionAttemptTimeout)
		}
		cfg.AcquisitionAttemptTimeout = timeout
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean %q: want true/false", value)
	}
}

// Validate fails fast on values that would otherwise break the server later.
func (c Config) Validate() error {
	if _, err := c.UpdateKey(); err != nil {
		return err
	}
	if err := c.Passkeys.Validate(); err != nil {
		return err
	}
	if strings.HasPrefix(c.Passkeys.Origin, "http://") {
		host, _, err := net.SplitHostPort(c.HTTPAddr)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("HTTP passkeys require a loopback-only listen address")
		}
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("HTTP listen address must not be empty")
	}
	if strings.TrimSpace(c.DataDir) == "" {
		return fmt.Errorf("data directory must not be empty")
	}
	if c.AcquisitionAttemptTimeout < 0 {
		return fmt.Errorf("acquisition attempt timeout must not be negative")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log level %q: want debug, info, warn or error", c.LogLevel)
	}
	return nil
}

// SlogLevel maps the validated log level to a slog.Level.
func (c Config) SlogLevel() slog.Level {
	switch c.LogLevel {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
