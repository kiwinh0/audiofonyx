package updater

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	readinessSame         = "same_schema"
	readinessMigration    = "schema_migration"
	readinessRequired     = "schema_migration_required"
	readinessIncompatible = "schema_history_incompatible"
	readinessUnavailable  = "compatibility_unavailable"
)

var (
	ErrMigrationNotRequired = errors.New("schema migration is not required")
	ErrMigrationRequired    = errors.New("schema migration is required")
	ErrMigrationHistory     = errors.New("candidate migration history is incompatible")
	ErrCompatibility        = errors.New("staged update compatibility could not be verified")
)

type verifiedIdentity struct{ digest, prefix string }

func (s *Service) WithMigrationIdentity(schema int, digest string) *Service {
	s.migrationSchema, s.migrationDigest = schema, digest
	return s
}

func (s *Service) classify(ctx context.Context, dir string, a Asset) (string, error) {
	if s.self != nil {
		return readinessSame, nil // migrations run when the new version starts
	}
	if s.migrationSchema < 1 || !lowercaseHash.MatchString(s.migrationDigest) {
		return readinessUnavailable, ErrCompatibility
	}
	inspect := s.inspectMigration
	if inspect == nil {
		inspect = probeVerifiedMigration
	}
	identity, err := inspect(ctx, dir, s.assetName, a, s.migrationSchema, s.migrationDigest, s.schemaMigration)
	if err != nil {
		if errors.Is(err, ErrInvalidStaging) {
			return readinessUnavailable, err
		}
		return readinessUnavailable, ErrCompatibility
	}
	if identity.digest == s.migrationDigest {
		return readinessSame, nil
	}
	if !s.schemaMigration {
		return readinessRequired, ErrMigrationRequired
	}
	if identity.prefix != s.migrationDigest {
		return readinessIncompatible, ErrMigrationHistory
	}
	return readinessMigration, nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

type smallProbeOutput []byte

func (o *smallProbeOutput) Write(p []byte) (int, error) {
	if len(*o)+len(p) > 128 {
		return 0, ErrCompatibility
	}
	*o = append(*o, p...)
	return len(p), nil
}

// Extract the executable to a fresh private directory and authenticate the
// exact compressed stream used for extraction before running any code.
func probeVerifiedMigration(ctx context.Context, staged, name string, a Asset, schema int, current string, allowMigration bool) (verifiedIdentity, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var out verifiedIdentity
	work, err := os.MkdirTemp(filepath.Dir(staged), ".readiness-*")
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(work)
	path := filepath.Join(staged, name)
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode().Perm()&0077 != 0 || before.Size() != a.Size {
		return out, ErrInvalidStaging
	}
	source, err := os.Open(path)
	if err != nil {
		return out, ErrInvalidStaging
	}
	defer source.Close()
	after, err := source.Stat()
	if err != nil || !os.SameFile(before, after) {
		return out, ErrInvalidStaging
	}
	hash := sha256.New()
	compressed := &io.LimitedReader{R: contextReader{ctx, source}, N: a.Size + 1}
	verified := io.TeeReader(compressed, hash)
	archive, err := gzip.NewReader(verified)
	if err != nil {
		return out, ErrInvalidStaging
	}
	defer archive.Close()
	unpacked := &io.LimitedReader{R: archive, N: maxAsset + 1}
	entries := tar.NewReader(unpacked)
	binary := filepath.Join(work, "audiofonyx")
	for _, file := range []struct {
		name  string
		limit int64
		mode  int64
	}{{"audiofonyx", maxAsset, 0755}, {"LICENSE", 1 << 20, 0644}} {
		h, err := entries.Next()
		if err != nil || h.Name != file.name || h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > file.limit || h.Mode != file.mode {
			return out, ErrInvalidStaging
		}
		if file.name == "audiofonyx" {
			dst, err := os.OpenFile(binary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
			if err != nil {
				return out, err
			}
			_, err = io.Copy(dst, entries)
			if err = errors.Join(err, dst.Close()); err != nil {
				return out, err
			}
		} else if _, err = io.Copy(io.Discard, entries); err != nil {
			return out, ErrInvalidStaging
		}
	}
	if _, err = entries.Next(); err != io.EOF {
		return out, ErrInvalidStaging
	}
	if _, err = io.Copy(io.Discard, unpacked); err != nil || unpacked.N == 0 {
		return out, ErrInvalidStaging
	}
	if _, err = io.Copy(io.Discard, verified); err != nil || compressed.N != 1 || hex.EncodeToString(hash.Sum(nil)) != a.SHA {
		return out, ErrInvalidStaging
	}
	output := func(args ...string) (string, error) {
		call, stop := context.WithTimeout(ctx, 8*time.Second)
		defer stop()
		cmd := exec.CommandContext(call, binary, args...)
		cmd.Dir = work
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
		var result smallProbeOutput
		cmd.Stdout = &result
		cmd.WaitDelay = time.Second
		if err := cmd.Run(); err != nil {
			return "", ErrCompatibility
		}
		return strings.TrimSpace(string(result)), nil
	}
	out.digest, err = output("--migration-digest")
	if err != nil || !lowercaseHash.MatchString(out.digest) {
		return out, ErrCompatibility
	}
	if allowMigration && out.digest != current {
		out.prefix, err = output("migration-prefix-digest", strconv.Itoa(schema))
		if err != nil || !lowercaseHash.MatchString(out.prefix) {
			return out, ErrCompatibility
		}
	}
	return out, nil
}
