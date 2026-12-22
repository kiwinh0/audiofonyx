package config

import "testing"

func TestProxyHops(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want int
		bad  bool
	}{
		{env: nil, want: 0},
		{env: map[string]string{EnvTrustProxy: "true"}, want: 1},
		{env: map[string]string{EnvTrustProxy: "true", EnvTrustProxyHops: "2"}, want: 2},
		{env: map[string]string{EnvTrustProxy: "false", EnvTrustProxyHops: "2"}, want: 0},
		{env: map[string]string{EnvPublicOrigin: "https://audio.example.test", EnvTrustedProxyIP: "192.0.2.7"}, want: 1},
		{env: map[string]string{EnvPublicOrigin: "https://audio.example.test", EnvTrustedProxyIP: "192.0.2.7", EnvTrustProxy: "false"}, want: 0},
		{env: map[string]string{EnvPublicOrigin: "https://audio.example.test"}, want: 0},
		{env: map[string]string{EnvTrustProxy: "perhaps"}, bad: true},
		{env: map[string]string{EnvTrustProxy: "true", EnvTrustProxyHops: "0"}, bad: true},
	} {
		cfg, err := Load(func(name string) string { return tc.env[name] })
		if (err != nil) != tc.bad || cfg.ProxyHops != tc.want {
			t.Fatalf("%v: hops %d, error %v", tc.env, cfg.ProxyHops, err)
		}
	}
}
