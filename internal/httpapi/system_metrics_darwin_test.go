package httpapi

import "testing"

func TestDarwinAggregateParsing(t *testing.T) {
	if got := darwinCPU([]byte("CPU usage: 15.0% user, 10.0% sys, 75.0% idle\nCPU usage: 7.0% user, 8.0% sys, 85.0% idle\n")); got == nil || *got != 15 {
		t.Fatalf("second sample missing: %v", got)
	}
	if darwinCPU([]byte("CPU usage: 5.0% user, 2.0% sys, 93.0% idle\n")) != nil {
		t.Fatal("first sample only")
	}
	m := darwinMemory(204800, []byte("Mach Virtual Memory Statistics: (page size of 4096 bytes)\nPages free: 2.\nPages inactive: 4.\nPages speculative: 5.\n"))
	if m.Free == nil || *m.Free != 11*4096 {
		t.Fatalf("incorrect available size: %+v", m)
	}
	if darwinMemory(204800, []byte("bad")).Free != nil {
		t.Fatal("unknown memory must be null")
	}
}
