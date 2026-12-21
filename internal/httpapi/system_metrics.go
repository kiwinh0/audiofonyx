package httpapi

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type bytesMetric struct {
	Scope string  `json:"scope"`
	Used  *uint64 `json:"usedBytes"`
	Free  *uint64 `json:"freeBytes"`
	Total *uint64 `json:"totalBytes"`
}
type cpuMetric struct {
	Scope   string   `json:"scope"`
	Percent *float64 `json:"percent"`
}
type metricsResult struct {
	Platform      string      `json:"platform"`
	SampledAt     *time.Time  `json:"sampledAt"`
	UptimeSeconds *uint64     `json:"uptimeSeconds"`
	CPU           cpuMetric   `json:"cpu"`
	Memory        bytesMetric `json:"memory"`
	Disk          bytesMetric `json:"disk"`
}
type metricsSampler struct {
	dataDir   string
	startedAt time.Time
	mu        sync.Mutex
	value     metricsResult
	next      time.Time
	running   bool
}

func (s *metricsSampler) snapshot() metricsResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.value.CPU.Scope == "" {
		s.value = metricsResult{CPU: cpuMetric{Scope: "system"}, Memory: bytesMetric{Scope: "system"}, Disk: bytesMetric{Scope: "data-filesystem"}}
	}
	if !s.running && !time.Now().Before(s.next) {
		s.running = true
		go s.sample()
	}
	current := s.value
	current.Platform = runtime.GOOS + "/" + runtime.GOARCH
	if !s.startedAt.IsZero() {
		if elapsed := time.Since(s.startedAt); elapsed >= 0 {
			seconds := uint64(elapsed / time.Second)
			current.UptimeSeconds = &seconds
		}
	}
	return current
}
func (s *metricsSampler) sample() {
	result := metricsResult{CPU: cpuMetric{Scope: "system", Percent: systemCPU()}, Memory: systemMemory(), Disk: diskMetric(s.dataDir)}
	s.mu.Lock()
	defer s.mu.Unlock()
	completed := time.Now().UTC()
	result.SampledAt = &completed
	s.value = result
	s.running = false
	s.next = completed.Add(4 * time.Second)
}
func measuredBytes(scope string, total, free uint64) bytesMetric {
	result := bytesMetric{Scope: scope}
	if total == 0 || free > total {
		return result
	}
	used := total - free
	result.Total, result.Free, result.Used = &total, &free, &used
	return result
}
func scaled(n, scale uint64) uint64 {
	if scale == 0 || n > ^uint64(0)/scale {
		return 0
	}
	return n * scale
}
func readLimitedProc(path string, limit int) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, limit)
	n, _ := io.ReadFull(f, b)
	return b[:n]
}
func procCPU(b []byte) (total, idle uint64, ok bool) {
	line, _, complete := bytes.Cut(b, []byte("\n"))
	f := strings.Fields(string(line))
	if !complete || len(f) < 9 || f[0] != "cpu" {
		return
	}
	for i, s := range f[1:9] {
		v, e := strconv.ParseUint(s, 10, 64)
		if e != nil || v > ^uint64(0)-total {
			return 0, 0, false
		}
		total += v
		if i == 3 || i == 4 {
			idle += v
		}
	}
	return total, idle, total > 0
}
func procMemory(b []byte) bytesMetric {
	var total, avail uint64
	haveAvail := false
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		v, e := strconv.ParseUint(f[1], 10, 64)
		if e != nil || v > ^uint64(0)/1024 {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total = v * 1024
		case "MemAvailable:":
			avail = v * 1024
			haveAvail = true
		}
	}
	if !haveAvail {
		return bytesMetric{Scope: "system"}
	}
	return measuredBytes("system", total, avail)
}
