// Package scratch gives a child process a temporary folder that is removed
// however the process ends.
//
// yt-dlp unpacks some 85 MB into the temporary folder each time it starts and
// removes them only when it ends on its own. Stopping it early left them behind,
// and where /tmp lives in memory the downloads filled the machine up.
package scratch

import (
	"fmt"
	"os"
	"os/exec"
)

// Use points cmd at a new temporary folder under root, or under the system one
// when root is empty. done removes it and is called once cmd has ended.
func Use(cmd *exec.Cmd, root string) (done func(), err error) {
	if root != "" {
		if err := os.MkdirAll(root, 0o700); err != nil {
			return nil, fmt.Errorf("create temporary folder: %w", err)
		}
	}
	dir, err := os.MkdirTemp(root, "run-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary folder: %w", err)
	}
	cmd.Env = append(cmd.Environ(), "TMPDIR="+dir, "TMP="+dir, "TEMP="+dir)
	return func() { _ = os.RemoveAll(dir) }, nil
}
