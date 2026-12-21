package httpapi

import (
	"golang.org/x/sys/unix"
	"time"
)

func systemCPU() *float64 {
	t1, i1, ok := procCPU(readLimitedProc("/proc/stat", 512))
	if !ok {
		return nil
	}
	time.Sleep(500 * time.Millisecond)
	t2, i2, ok := procCPU(readLimitedProc("/proc/stat", 512))
	if !ok || t2 <= t1 || i2 < i1 || i2-i1 > t2-t1 {
		return nil
	}
	percent := 100 * (1 - float64(i2-i1)/float64(t2-t1))
	return &percent
}
func systemMemory() bytesMetric { return procMemory(readLimitedProc("/proc/meminfo", 4096)) }
func diskMetric(dir string) bytesMetric {
	var st unix.Statfs_t
	if dir == "" || unix.Statfs(dir, &st) != nil || st.Bsize <= 0 || st.Bfree > st.Blocks {
		return bytesMetric{Scope: "data-filesystem"}
	}
	return measuredBytes("data-filesystem", scaled(st.Blocks, uint64(st.Bsize)), scaled(st.Bfree, uint64(st.Bsize)))
}
