//go:build !linux && !darwin

package acquisition

import "os"

func publishNoReplace(source, destination string) error { return os.Link(source, destination) }
