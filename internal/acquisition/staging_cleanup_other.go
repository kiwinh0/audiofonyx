//go:build !darwin && !linux

package acquisition

import "context"

// Without a supported no-follow implementation, keep the staged files.
func removeAbandonedImport(context.Context, string, abandonedImport) error { return nil }
