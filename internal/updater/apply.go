package updater

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const pendingApplyMarker = "apply-pending.json"

var (
	ErrApplyUnavailable    = errors.New("managed native apply unavailable")
	ErrInvalidApplyVersion = errors.New("invalid staged release version")
	ErrApplyAlreadyQueued  = errors.New("an update apply is already queued")
	ErrInstall             = errors.New("the update could not be installed")
	ErrInvalidStaging      = errors.New("staged release does not match signed contents")
)

type applyMarker struct {
	Schema  int    `json:"schema"`
	Version string `json:"version"`
}

// ScheduleApply produces a private launcher request. It does not update a
// binary or database, signal the server, or claim successful installation.
func (s *Service) ScheduleApply(ctx context.Context, tag string) (Result, error) {
	return s.scheduleApply(ctx, tag, 1)
}

// ScheduleMigration queues a separate opt-in request understood only by the
// upgraded launcher. A legacy apply request never acquires migration authority.
func (s *Service) ScheduleMigration(ctx context.Context, tag string) (Result, error) {
	return s.scheduleApply(ctx, tag, 2)
}

func (s *Service) scheduleApply(ctx context.Context, tag string, protocol int) (Result, error) {
	out := s.Status()
	if !out.CanApply || (protocol == 2 && !out.CanMigrate) {
		return out, ErrApplyUnavailable
	}
	channel := releaseChannel(tag)
	if channel == "" || (channel == channelBeta && !out.Betas) {
		return out, ErrInvalidApplyVersion
	}
	next, _ := parseVersion(tag)
	current, ok := parseVersion(s.current)
	if !ok || !next.newer(current) {
		return out, ErrInvalidApplyVersion
	}
	if !s.launcherAccepts(tag) {
		return out, ErrLauncherOutdated
	}
	if !s.mu.TryLock() {
		return out, ErrBusy
	}
	defer s.mu.Unlock()
	var err error
	if err = ctx.Err(); err != nil {
		return out, err
	}
	dir := filepath.Join(s.dataDir, "updates")
	pending := filepath.Join(dir, pendingApplyMarker)
	if s.installed.Load() != nil {
		return out, ErrApplyAlreadyQueued
	}
	if !privateUpdateDir(dir) || !privateUpdateDir(filepath.Join(dir, tag)) {
		return out, ErrInvalidStaging
	}
	if s.self != nil {
		// A request left by an earlier launcher means nothing here.
	} else if _, err = os.Lstat(pending); err == nil {
		return s.Status(), ErrApplyAlreadyQueued
	} else if !errors.Is(err, os.ErrNotExist) {
		return out, err
	}
	staged := filepath.Join(dir, tag)
	raw, err := readPrivateStageFile(staged, manifestName, 32<<10)
	if err != nil {
		return out, ErrInvalidStaging
	}
	sig, err := readPrivateStageFile(staged, manifestName+".sig", ed25519.SignatureSize)
	if err != nil {
		return out, ErrInvalidStaging
	}
	m, err := s.signedManifest(tag, raw, sig)
	if err != nil {
		return out, ErrInvalidStaging
	}
	a := m.Assets[s.assetName]
	if !stagedMatches(staged, s.assetName, a.Size, a.SHA) {
		return out, ErrInvalidStaging
	}
	out.ApplyReadiness, err = s.classify(ctx, staged, a)
	if err != nil {
		return out, err
	}
	if protocol == 1 && out.ApplyReadiness == readinessMigration {
		return out, ErrMigrationRequired
	}
	if protocol == 2 && out.ApplyReadiness != readinessMigration {
		return out, ErrMigrationNotRequired
	}
	if err = ctx.Err(); err != nil {
		return out, err
	}
	if s.self != nil {
		// Leaving the page must not stop an installation half way.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
		defer cancel()
		defer s.step.Store("")
		if err = s.self.install(ctx, filepath.Join(staged, s.assetName), tag, func(step string) { s.step.Store(step) }); err != nil {
			return out, fmt.Errorf("%w: %w", ErrInstall, err)
		}
		s.installed.Store(&tag)
		s.self.restart()
		return s.Status(), nil
	}
	temp, err := os.CreateTemp(dir, ".apply-request-*")
	if err != nil {
		return out, err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	err = json.NewEncoder(temp).Encode(applyMarker{Schema: protocol, Version: tag})
	if err = errors.Join(err, temp.Sync(), temp.Close()); err != nil {
		return out, err
	}
	if err = os.Link(temp.Name(), pending); errors.Is(err, os.ErrExist) {
		return s.Status(), ErrApplyAlreadyQueued
	} else if err != nil {
		return out, err
	}
	out.Version = tag
	out.StagedFile = tag + "/" + s.assetName
	out.QueuedVersion = tag
	return out, nil
}

func privateUpdateDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode().Perm()&0077 == 0
}

func readPrivateStageFile(dir, name string, limit int64) ([]byte, error) {
	path := filepath.Join(dir, name)
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode().Perm()&0077 != 0 || before.Size() > limit {
		return nil, ErrInvalidStaging
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return nil, ErrInvalidStaging
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) != before.Size() || int64(len(data)) > limit {
		return nil, ErrInvalidStaging
	}
	return data, nil
}

func (s *Service) pendingVersion() string {
	if s.self != nil {
		if tag := s.installed.Load(); tag != nil {
			return *tag
		}
		return ""
	}
	dir := filepath.Join(s.dataDir, "updates")
	if !privateUpdateDir(dir) {
		return ""
	}
	raw, err := readPrivateStageFile(dir, pendingApplyMarker, 256)
	if err != nil {
		return ""
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var marker applyMarker
	if decoder.Decode(&marker) != nil || (marker.Schema != 1 && (marker.Schema != 2 || !s.schemaMigration)) || releaseChannel(marker.Version) == "" || decoder.Decode(new(any)) != io.EOF {
		return ""
	}
	canonical, err := json.Marshal(marker)
	if err != nil || !bytes.Equal(append(canonical, '\n'), raw) {
		return ""
	}
	return marker.Version
}

func (s *Service) signedManifest(tag string, raw, sig []byte) (manifest, error) {
	if len(sig) != ed25519.SignatureSize || !ed25519.Verify(s.key, raw, sig) {
		return manifest{}, errors.New("release signature is invalid")
	}
	var m manifest
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return manifest{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return manifest{}, errors.New("invalid trailing release manifest data")
	}
	if m.Schema != 1 || m.Version != tag || m.Channel != releaseChannel(tag) || len(m.Assets) != 2 {
		return manifest{}, errors.New("release manifest does not match the selected version")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		a, ok := m.Assets["audiofonyx-linux-"+arch+".tar.gz"]
		if !ok || a.Size < 1 || a.Size > maxAsset || !lowercaseHash.MatchString(a.SHA) {
			return manifest{}, errors.New("invalid release asset entry")
		}
	}
	m.raw, m.signature = raw, sig
	return m, nil
}

func stageFileMatches(dir, name string, payload []byte) bool {
	return stagedMatches(dir, name, int64(len(payload)), fmt.Sprintf("%x", sha256.Sum256(payload)))
}
