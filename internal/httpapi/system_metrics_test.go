package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestProtectedSystemMetrics(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.DataDir = t.TempDir()
	opts.StartedAt = time.Now().Add(-75 * time.Second)
	handler := New(opts)
	check := func(s string, code int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/settings/system-metrics", nil)
		if s != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: s})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, r)
		if out.Code != code {
			t.Fatalf("status=%d want %d: %s", out.Code, code, out.Body)
		}
		return out
	}
	check("", 401)
	userSession := func(name, role string) string {
		u, e := opts.Auth.CreateUser(t.Context(), name, "test-fixture-password", role)
		if e != nil {
			t.Fatal(e)
		}
		s, e := opts.Auth.CreateSession(t.Context(), u.ID, time.Hour)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	admin := userSession("metrics-admin", auth.RoleAdmin)
	listener := userSession("metrics-listener", auth.RoleListener)
	check("", 401)
	check(listener, 403)
	out := check(admin, 200)
	var data metricsResult
	if e := json.Unmarshal(out.Body.Bytes(), &data); e != nil {
		t.Fatal(e)
	}
	if data.Platform == "" || data.UptimeSeconds == nil || *data.UptimeSeconds < 75 ||
		data.CPU.Scope != "system" || data.Memory.Scope != "system" || data.Disk.Scope != "data-filesystem" ||
		out.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("bad contract: %s", out.Body)
	}
	if data.CPU.Percent != nil || data.Memory.Total != nil || data.Disk.Total != nil {
		t.Fatal("request should not wait for sampling")
	}
}
func TestMetricParsing(t *testing.T) {
	total, idle, ok := procCPU([]byte("cpu  10 2 3 12 4 5 6 7 100 200\n"))
	if total != 49 || idle != 16 || !ok {
		t.Fatalf("got %d %d %t", total, idle, ok)
	}
	m := procMemory([]byte("MemTotal: 100 kB\nMemFree: 3 kB\nMemAvailable: 45 kB\n"))
	if m.Used == nil || *m.Used != 55*1024 || *m.Free != 45*1024 || *m.Total != 100*1024 {
		t.Fatalf("got %+v", m)
	}
	if m := procMemory([]byte("MemTotal: 100 kB\nMemFree: 3 kB\n")); m.Used != nil {
		t.Fatalf("cannot label unavailable memory as measured: %+v", m)
	}
	if m := diskMetric(t.TempDir() + "/missing"); m.Total != nil {
		t.Fatal("unknown filesystem must not silently use the working directory")
	}
}

// A cold request carries platform and uptime, but is not a recorded measurement.
func TestMetricSampleTimestampLifecycle(t *testing.T) {
	sampler := metricsSampler{dataDir: t.TempDir(), startedAt: time.Now().Add(-time.Minute)}
	started := time.Now()
	cold := sampler.snapshot()
	if cold.SampledAt != nil || cold.UptimeSeconds == nil {
		t.Fatalf("cold reading: %+v", cold)
	}
	deadline := time.After(8 * time.Second)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-deadline:
			t.Fatal("sampling did not complete")
		case <-tick.C:
			completed := sampler.snapshot()
			if completed.SampledAt == nil {
				continue
			}
			if completed.SampledAt.Before(started) || completed.SampledAt.After(time.Now()) {
				t.Fatalf("invalid measurement time: %v", completed.SampledAt)
			}
			cached := sampler.snapshot()
			if cached.SampledAt == nil || !cached.SampledAt.Equal(*completed.SampledAt) {
				t.Fatalf("cached read changed sample identity: %v vs %v", cached.SampledAt, completed.SampledAt)
			}
			return
		}
	}
}
