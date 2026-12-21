//go:build unix

package acquisition

import (
	"os/exec"
	"syscall"
	"time"
)

// configureProcess puts yt-dlp into its own process group and makes context
// cancellation kill the whole group (yt-dlp may spawn ffmpeg children).
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 2 * time.Second
}
