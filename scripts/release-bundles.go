// Build unsigned local packages with make release-bundles, not directly from
// this command: the Make target first updates the embedded Svelte build.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/elf"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/buildinfo"
)

const buildInfo = "github.com/kiwinho/audiofonyx/internal/buildinfo"

var metadataPattern = regexp.MustCompile(`^[A-Za-z0-9._+:-]+$`)

type target struct {
	arch    string
	machine elf.Machine
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "release-bundles:", err)
		os.Exit(1)
	}
}

func run() error {
	out := os.Getenv("RELEASE_DIR")
	if out == "" {
		return errors.New("set RELEASE_DIR to a new output directory")
	}
	out, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	var ldflags []string
	for _, field := range []struct{ key, env string }{
		{"Version", "RELEASE_VERSION"}, {"Commit", "RELEASE_COMMIT"}, {"Date", "RELEASE_BUILD_DATE"},
	} {
		value := os.Getenv(field.env)
		if len(value) > 128 || !metadataPattern.MatchString(value) {
			return fmt.Errorf("%s must be nonempty and contain only simple metadata characters", field.env)
		}
		ldflags = append(ldflags, "-X", buildInfo+"."+field.key+"="+value)
	}
	if info, err := os.Stat("internal/webui/dist/index.html"); err != nil || !info.Mode().IsRegular() {
		return errors.New("embedded UI is missing; use make release-bundles")
	}
	launcher, err := releaseLauncher("scripts")
	if err != nil {
		return fmt.Errorf("package release launcher: %w", err)
	}
	// Ordinary go build and the development Dockerfile do not receive this
	// linker value, and no generated source file is written into the checkout.
	ldflags = append(ldflags, "-X", buildInfo+".releaseLauncherBase64="+base64.StdEncoding.EncodeToString(launcher))
	staging, err := os.MkdirTemp(filepath.Dir(out), ".audiofonyx-release-")
	if err != nil {
		return fmt.Errorf("create workspace beside output: %w", err)
	}
	defer os.RemoveAll(staging)
	output := filepath.Join(staging, "packages")
	if err := os.Mkdir(output, 0o755); err != nil {
		return err
	}

	var manifest strings.Builder
	names := []string{"SHA256SUMS"}
	for _, t := range []target{{"amd64", elf.EM_X86_64}, {"arm64", elf.EM_AARCH64}} {
		binary := filepath.Join(staging, "audiofonyx-"+t.arch)
		if err := compileLinux(t, binary, strings.Join(ldflags, " ")); err != nil {
			return err
		}
		asset := "audiofonyx-linux-" + t.arch + ".tar.gz"
		sum, err := archive(filepath.Join(output, asset), binary)
		if err != nil {
			return fmt.Errorf("package %s: %w", t.arch, err)
		}
		fmt.Fprintf(&manifest, "%s  %s\n", sum, asset)
		names = append(names, asset)
	}
	if err := os.WriteFile(filepath.Join(output, "SHA256SUMS"), []byte(manifest.String()), 0o644); err != nil {
		return err
	}
	return publishLocal(out, output, names)
}

func releaseLauncher(source string) ([]byte, error) {
	const sourceLimit = 128 << 10
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, entry := range []struct{ name, file string }{
		{"__main__.py", "native-install.py"},
		{"native_update_apply.py", "native_update_apply.py"},
		{"native_update_snapshot.py", "native_update_snapshot.py"},
	} {
		path := filepath.Join(source, entry.file)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > sourceLimit {
			return nil, fmt.Errorf("%s is not a bounded regular Python module", entry.file)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if len(body) < 1 || len(body) > sourceLimit {
			return nil, fmt.Errorf("%s exceeds source limit", entry.file)
		}
		h := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		h.SetMode(0644)
		h.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		w, err := archive.CreateHeader(h)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(body); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	if out.Len() > buildinfo.MaxReleaseLauncherSize {
		return nil, errors.New("launcher exceeds release size limit")
	}
	return out.Bytes(), nil
}

func compileLinux(t target, binary, ldflags string) error {
	cmd := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w "+ldflags, "-o", binary, "./cmd/audiofonyx")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+t.arch, "CGO_ENABLED=0", "GOAMD64=v1", "GOARM64=v8.0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build linux/%s: %w", t.arch, err)
	}
	f, err := elf.Open(binary)
	if err != nil {
		return fmt.Errorf("inspect linux/%s ELF: %w", t.arch, err)
	}
	defer f.Close()
	if f.Machine != t.machine || f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB {
		return fmt.Errorf("unexpected ELF format for linux/%s: %s %s %s", t.arch, f.Machine, f.Class, f.Data)
	}
	for _, program := range f.Progs {
		if program.Type == elf.PT_INTERP || program.Type == elf.PT_DYNAMIC {
			return fmt.Errorf("linux/%s binary is dynamically linked", t.arch)
		}
	}
	return nil
}

func archive(path, binary string) (string, error) {
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	gz := gzip.NewWriter(io.MultiWriter(out, hash))
	tw := tar.NewWriter(gz)
	var writeErr error
	for _, entry := range []struct {
		name, path string
		mode       int64
	}{{"audiofonyx", binary, 0o755}, {"LICENSE", "LICENSE", 0o644}} {
		if writeErr = writeArchiveFile(tw, entry.name, entry.path, entry.mode); writeErr != nil {
			break
		}
	}
	if err := errors.Join(writeErr, tw.Close(), gz.Close(), out.Close()); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func writeArchiveFile(w *tar.Writer, name, path string, mode int64) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", name)
	}
	// Archive paths, modes, owner and timestamp never depend on the checkout.
	if err := w.WriteHeader(&tar.Header{
		Name: name, Typeflag: tar.TypeReg, Mode: mode, Size: info.Size(),
		ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR,
	}); err != nil {
		return err
	}
	_, err = io.Copy(w, in)
	return err
}

func publishLocal(out, staged string, names []string) error {
	info, err := os.Lstat(out)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(staged, out); err != nil {
			return fmt.Errorf("save bundles: %w", err)
		}
		fmt.Printf("Unsigned Linux bundles and SHA256SUMS: %s\n", out)
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("output exists and is not a directory: %s", out)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		return err
	}
	if len(entries) != len(names) {
		return fmt.Errorf("output already exists; choose an unused path instead: %s", out)
	}
	for _, name := range names {
		old, err := sumFile(filepath.Join(out, name))
		if err != nil {
			return fmt.Errorf("refusing to alter existing output: %w", err)
		}
		expected, err := sumFile(filepath.Join(staged, name))
		if err != nil {
			return err
		}
		if old != expected {
			return fmt.Errorf("existing %s differs; choose another RELEASE_DIR", name)
		}
	}
	fmt.Printf("Existing unsigned bundles match; left unchanged: %s\n", out)
	return nil
}

func sumFile(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("not a regular file: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
