package config

import "testing"

func TestPasskeyOriginConfiguration(t *testing.T) {
	for _, tc := range []struct {
		rp, origin     string
		valid, enabled bool
	}{
		{"", "", true, false},
		{"audio.example.test", "https://audio.example.test", true, true},
		{"audio.example.test", "https://audio.example.test:8443", true, true},
		{"localhost", "http://localhost:8080", true, true},
		{"localhost", "", false, false},
		{"", "https://audio.example.test", false, false},
		{"audio.example.test", "http://audio.example.test", false, false},
		{"example.test", "https://audio.example.test", false, false},
		{"127.0.0.1", "http://127.0.0.1:8080", false, false},
		{"audio.example.test", "https://audio.example.test:70000", false, false},
		{"audio.example.test", "https://audio.example.test:443", false, false},
		{"audio.example.test", "https://audio.example.test:", false, false},
		{"audio.example.test", "https://user@audio.example.test", false, false},
		{"audio.example.test", "https://audio.example.test/", false, false},
		{"audio.example.test", "https://audio.example.test#secret", false, false},
		{"audio.example.test", "https://AUDIO.example.test", false, false},
		{"AUDIO.example.test", "https://AUDIO.example.test", false, false},
	} {
		t.Run(tc.rp+"/"+tc.origin, func(t *testing.T) {
			env := map[string]string{EnvPasskeyRPID: tc.rp, EnvPasskeyOrigin: tc.origin}
			got, err := Load(func(k string) string { return env[k] })
			if (err == nil) != tc.valid || got.Passkeys.Enabled() != tc.enabled {
				t.Fatalf("enabled=%v err=%v", got.Passkeys.Enabled(), err)
			}
		})
	}
}
