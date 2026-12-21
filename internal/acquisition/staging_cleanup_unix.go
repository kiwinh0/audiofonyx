//go:build darwin || linux

package acquisition

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const stagingDirFlags = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_DIRECTORY | unix.O_CLOEXEC

func removeAbandonedImport(ctx context.Context, dataDir string, item abandonedImport) error {
	if !strings.HasPrefix(item.id, "wt_") || len(item.id) != 19 {
		return nil
	}
	if _, err := hex.DecodeString(item.id[3:]); err != nil {
		return nil
	}
	var rawName string
	switch item.taggedName {
	case "tagged.m4a":
		rawName = "audio.m4a"
	case "tagged.mp3":
		rawName = "audio.mp3"
	default:
		return nil
	}
	if len(item.digest) != sha256.Size*2 {
		return nil
	}
	root, err := unix.Open(dataDir, stagingDirFlags, 0)
	if err != nil {
		return cleanupDirectoryError(err)
	}
	defer unix.Close(root)
	staging, err := unix.Openat(root, "staging", stagingDirFlags, 0)
	if err != nil {
		return cleanupDirectoryError(err)
	}
	defer unix.Close(staging)
	job, err := unix.Openat(staging, item.id, stagingDirFlags, 0)
	if err != nil {
		return cleanupDirectoryError(err)
	}
	defer unix.Close(job)

	var rootInfo, stagingInfo, jobInfo unix.Stat_t
	for _, dir := range []struct {
		fd   int
		info *unix.Stat_t
	}{{root, &rootInfo}, {staging, &stagingInfo}, {job, &jobInfo}} {
		if err := unix.Fstat(dir.fd, dir.info); err != nil {
			return err
		}
	}
	// Mounted or separately owned staging trees are not eligible for cleanup.
	if rootInfo.Dev != stagingInfo.Dev || stagingInfo.Dev != jobInfo.Dev || stagingInfo.Uid != jobInfo.Uid {
		return nil
	}

	tagged, ok, err := eligibleStageFile(job, item.taggedName, jobInfo)
	if err != nil || !ok {
		return err
	}
	if matched, err := matchesStagedDigest(ctx, job, item.taggedName, tagged, item.digest); err != nil || !matched {
		return err
	}
	raw, rawOK, err := eligibleStageFile(job, rawName, jobInfo)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if rawOK {
		if err := unlinkOwnedStageFile(job, rawName, raw, jobInfo); err != nil {
			return err
		}
	}
	if err := unlinkOwnedStageFile(job, item.taggedName, tagged, jobInfo); err != nil {
		return err
	}
	var currentJob unix.Stat_t
	if err := unix.Fstatat(staging, item.id, &currentJob, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return cleanupDirectoryError(err)
	}
	if currentJob.Dev != jobInfo.Dev || currentJob.Ino != jobInfo.Ino || currentJob.Mode != jobInfo.Mode {
		return nil
	}
	// This only removes an empty job directory; unknown files, symlinks and
	// subdirectories are intentionally neither removed nor traversed.
	if err := unix.Unlinkat(staging, item.id, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOTEMPTY) &&
		!errors.Is(err, unix.EEXIST) && !errors.Is(err, unix.ENOENT) && !errors.Is(err, unix.ENOTDIR) {
		return err
	}
	return nil
}

func cleanupDirectoryError(err error) error {
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ENOTDIR) || errors.Is(err, unix.ELOOP) {
		return nil
	}
	return err
}

func eligibleStageFile(dir int, name string, owner unix.Stat_t) (unix.Stat_t, bool, error) {
	var file unix.Stat_t
	err := unix.Fstatat(dir, name, &file, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return file, false, nil
	}
	if err != nil {
		return file, false, err
	}
	return file, file.Mode&unix.S_IFMT == unix.S_IFREG && file.Nlink == 1 &&
		file.Uid == owner.Uid && file.Dev == owner.Dev, nil
}

func sameStageFile(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Size == b.Size && a.Mode == b.Mode &&
		a.Nlink == b.Nlink && a.Uid == b.Uid && a.Mtim == b.Mtim && a.Ctim == b.Ctim
}

func matchesStagedDigest(ctx context.Context, dir int, name string, expected unix.Stat_t, digest string) (bool, error) {
	fd, err := unix.Openat(dir, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return false, cleanupDirectoryError(err)
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil || !sameStageFile(opened, expected) {
		return false, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, importReader{ctx, file}); err != nil {
		return false, err
	}
	return hex.EncodeToString(h.Sum(nil)) == digest, nil
}

func unlinkOwnedStageFile(dir int, name string, expected, owner unix.Stat_t) error {
	current, eligible, err := eligibleStageFile(dir, name, owner)
	if err != nil || !eligible || !sameStageFile(current, expected) {
		return err
	}
	err = unix.Unlinkat(dir, name, 0)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	return err
}
