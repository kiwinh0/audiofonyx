package httpapi

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func boundedDarwinCommand(path string, args ...string) []byte {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	return out
}

var idlePercent = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)% idle`)

func systemCPU() *float64 {
	// No process rows. Use the second aggregate snapshot, never the first boot average.
	out := boundedDarwinCommand("/usr/bin/top", "-l", "2", "-s", "1", "-n", "0")
	return darwinCPU(out)
}
func darwinCPU(out []byte) *float64 {
	var matches [][]string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "CPU usage:") {
			matches = append(matches, idlePercent.FindStringSubmatch(line))
		}
	}
	if len(matches) < 2 || len(matches[len(matches)-1]) != 2 {
		return nil
	}
	f, e := strconv.ParseFloat(matches[len(matches)-1][1], 64)
	if e != nil || f < 0 || f > 100 {
		return nil
	}
	used := 100 - f
	return &used
}

var pageSize = regexp.MustCompile(`page size of ([0-9]+) bytes`)

func systemMemory() bytesMetric {
	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return bytesMetric{Scope: "system"}
	}
	return darwinMemory(total, boundedDarwinCommand("/usr/bin/vm_stat"))
}
func darwinMemory(total uint64, out []byte) bytesMetric {
	missing := bytesMetric{Scope: "system"}
	lines := strings.Split(string(out), "\n")
	f := pageSize.FindStringSubmatch(lines[0])
	if len(f) != 2 {
		return missing
	}
	sz, e := strconv.ParseUint(f[1], 10, 64)
	if e != nil || sz == 0 {
		return missing
	}
	fields := map[string]bool{"Pages free": false, "Pages inactive": false, "Pages speculative": false}
	var pages uint64
	for _, line := range lines[1:] {
		key, val, ok := strings.Cut(line, ":")
		seen, known := fields[key]
		if !ok || !known || seen {
			continue
		}
		n, e := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(val), "."), 10, 64)
		if e != nil || n > ^uint64(0)-pages {
			return missing
		}
		fields[key] = true
		pages += n
	}
	for _, seen := range fields {
		if !seen {
			return missing
		}
	}
	if pages > ^uint64(0)/sz {
		return missing
	}
	return measuredBytes("system", total, pages*sz)
}
func diskMetric(dir string) bytesMetric {
	var st unix.Statfs_t
	if dir == "" || unix.Statfs(dir, &st) != nil || st.Bsize <= 0 || st.Bfree > st.Blocks {
		return bytesMetric{Scope: "data-filesystem"}
	}
	return measuredBytes("data-filesystem", scaled(st.Blocks, uint64(st.Bsize)), scaled(st.Bfree, uint64(st.Bsize)))
}
