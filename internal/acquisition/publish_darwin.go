package acquisition

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func publishNoReplace(source, destination string) error {
	err := unix.RenameatxNp(unix.AT_FDCWD, source, unix.AT_FDCWD, destination, unix.RENAME_EXCL)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOTSUP) {
		return os.Link(source, destination)
	}
	return err
}
