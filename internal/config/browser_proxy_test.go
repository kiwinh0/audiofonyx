package config

import "testing"

func TestBrowserProxyOptIn(t *testing.T) {
	for _, tc := range []struct {
		origin, peer   string
		valid, enabled bool
	}{
		{"", "", true, false},
		{"https://audio.example.test", "127.0.0.1", true, true},
		{"https://audio.example.test:8443", "192.0.2.7", true, true},
		{"https://[fd00::10]:8443", "fd00::20", true, true},
		{"https://audio.example.test", "", false, false},
		{"", "192.0.2.7", false, false},
		{"http://audio.example.test", "192.0.2.7", false, false},
		{"https://audio.example.test/path", "192.0.2.7", false, false},
		{"https://audio.example.test", "192.0.2.0/24", false, false},
	} {
		p, err := (BrowserProxy{Origin: tc.origin, PeerIP: tc.peer}).Policy()
		if (err == nil) != tc.valid || (p != nil) != tc.enabled {
			t.Fatalf("unexpected result for %q %q: %v %v", tc.origin, tc.peer, p, err)
		}
	}
}
