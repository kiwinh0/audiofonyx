package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := Load(func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg, Default(); got != want {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		EnvHTTPAddr: "0.0.0.0:9000",
		EnvDataDir:  "/srv/audiofonyx",
		EnvLogLevel: "DEBUG",
	}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPAddr != "0.0.0.0:9000" || cfg.DataDir != "/srv/audiofonyx" || cfg.LogLevel != "debug" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRejectsInvalidLogLevel(t *testing.T) {
	t.Parallel()

	_, err := Load(func(key string) string {
		if key == EnvLogLevel {
			return "verbose"
		}
		return ""
	})
	if err == nil {
		t.Fatal("Load() with invalid log level returned nil error")
	}
}

func TestLoadPrivateFeedHostsFlag(t *testing.T) {
	cfg, err := Load(func(key string) string {
		if key == EnvAllowPrivateFeedHosts {
			return "yes"
		}
		return ""
	})
	if err != nil || !cfg.AllowPrivateFeedHosts {
		t.Fatalf("Load private hosts = %+v err=%v", cfg, err)
	}
	if _, err := Load(func(key string) string {
		if key == EnvAllowPrivateFeedHosts {
			return "sometimes"
		}
		return ""
	}); err == nil {
		t.Fatal("invalid boolean was accepted")
	}
}

func TestSlogLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		level string
		want  slog.Level
	}{
		{level: "debug", want: slog.LevelDebug},
		{level: "info", want: slog.LevelInfo},
		{level: "warn", want: slog.LevelWarn},
		{level: "error", want: slog.LevelError},
	}
	for _, tt := range tests {
		if got := (Config{LogLevel: tt.level}).SlogLevel(); got != tt.want {
			t.Errorf("SlogLevel(%q) = %v, want %v", tt.level, got, tt.want)
		}
	}
}

func TestAcquisitionAttemptTimeoutSetting(t *testing.T) {
	for _, test := range []struct {
		value string
		want  time.Duration
		valid bool
	}{
		{"", 0, true}, {"30m", 30 * time.Minute, true}, {"1h", time.Hour, true},
		{"0s", 0, false}, {"-1m", 0, false}, {"600", 0, false},
	} {
		cfg, err := Load(func(key string) string {
			if key == EnvAcquisitionAttemptTimeout {
				return test.value
			}
			return ""
		})
		if (err == nil) != test.valid || cfg.AcquisitionAttemptTimeout != test.want {
			t.Errorf("timeout %q: cfg=%+v err=%v", test.value, cfg, err)
		}
	}
}
