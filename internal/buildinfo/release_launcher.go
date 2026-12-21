package buildinfo

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"io"
)

// MaxReleaseLauncherSize bounds the standard Python zip application supplied
// by release builds. The linker value is left empty in every other build.
const MaxReleaseLauncherSize = 32 << 10

var releaseLauncherBase64 string

// WriteReleaseLauncher writes opaque launcher bytes and does not execute them.
func WriteReleaseLauncher(out io.Writer) error {
	if releaseLauncherBase64 == "" {
		return errors.New("this build has no embedded release launcher")
	}
	if len(releaseLauncherBase64) > base64.StdEncoding.EncodedLen(MaxReleaseLauncherSize) {
		return errors.New("invalid embedded release launcher")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(releaseLauncherBase64)
	if err != nil || len(raw) > MaxReleaseLauncherSize {
		return errors.New("invalid embedded release launcher")
	}
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(archive.File) != 3 {
		return errors.New("invalid embedded release launcher")
	}
	entries := map[string]bool{"__main__.py": false, "native_update_apply.py": false, "native_update_snapshot.py": false}
	for _, f := range archive.File {
		if seen, ok := entries[f.Name]; !ok || seen || !f.Mode().IsRegular() || f.UncompressedSize64 == 0 {
			return errors.New("invalid embedded release launcher")
		}
		entries[f.Name] = true
	}
	_, err = io.Copy(out, bytes.NewReader(raw))
	return err
}
