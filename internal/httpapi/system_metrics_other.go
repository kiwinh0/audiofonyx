//go:build !linux && !darwin

package httpapi

func systemCPU() *float64           { return nil }
func systemMemory() bytesMetric     { return bytesMetric{Scope: "system"} }
func diskMetric(string) bytesMetric { return bytesMetric{Scope: "data-filesystem"} }
