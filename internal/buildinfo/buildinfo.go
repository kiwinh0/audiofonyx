// Package buildinfo exposes the immutable identity of an audiofonyx build.
package buildinfo

import (
	"fmt"
	"runtime"
)

// Name is the product name used in API responses and CLI output.
const Name = "Audiofonyx"

// These values are overridden at build time with -ldflags "-X ...".
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

// Info describes the build of the running binary.
type Info struct {
	Name      string
	Version   string
	Commit    string
	BuildDate string
	GoVersion string
}

// Current returns the build metadata of this binary.
func Current() Info {
	return Info{
		Name:      Name,
		Version:   Version,
		Commit:    Commit,
		BuildDate: Date,
		GoVersion: runtime.Version(),
	}
}

// String renders a short, human-readable identity for CLI output.
func String() string {
	return fmt.Sprintf("%s %s (commit %s, built %s, %s)", Name, Version, Commit, Date, runtime.Version())
}
