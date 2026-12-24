// Package updater checks, stages and installs signed official native releases.
// An installation with an external launcher only leaves it a request.
package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kiwinho/audiofonyx/internal/settings"
)

const (
	releaseAPI   = "https://api.github.com/repos/kiwinh0/audiofonyx/releases"
	releaseRoot  = "https://github.com/kiwinh0/audiofonyx/releases"
	manifestName = "audiofonyx-release.json"
	maxAsset     = 256 << 20
)

var (
	ErrDisabled         = errors.New("release verification not configured")
	ErrNotNew           = errors.New("no newer verified release")
	ErrStageUnavailable = errors.New("native staging unavailable")
	ErrLauncherOutdated = errors.New("the installed launcher cannot apply a stable release")
	ErrBusy             = errors.New("release operation already underway")
	ErrUntrusted        = errors.New("the release does not match its signature")
	betaTag             = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.([1-9][0-9]{0,8})$`)
	stableTag           = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)
	lowercaseHash       = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

type version [5]int

func parseVersion(s string) (version, bool) {
	var v version
	if m := betaTag.FindStringSubmatch(s); m != nil {
		for i := 0; i < 3; i++ {
			v[i], _ = strconv.Atoi(m[i+1])
		}
		v[4], _ = strconv.Atoi(m[4])
		return v, true
	}
	// A stable outranks all betas of the same version.
	if m := stableTag.FindStringSubmatch(s); m != nil {
		for i := 0; i < 3; i++ {
			v[i], _ = strconv.Atoi(m[i+1])
		}
		v[3] = 1
		return v, true
	}
	return v, false
}
func (v version) newer(o version) bool {
	for i := range v {
		if v[i] != o[i] {
			return v[i] > o[i]
		}
	}
	return false
}

type Asset struct {
	SHA  string `json:"sha256"`
	Size int64  `json:"size"`
}
type manifest struct {
	raw, signature []byte
	Schema         int              `json:"schema"`
	Version        string           `json:"version"`
	Channel        string           `json:"channel"`
	Assets         map[string]Asset `json:"assets"`
}
type Result struct {
	ApplyReadiness string `json:"apply_readiness,omitempty"`
	Configured     bool   `json:"configured"`
	CanApply       bool   `json:"can_apply"`
	CanMigrate     bool   `json:"can_migrate,omitempty"`
	QueuedVersion  string `json:"queued_version,omitempty"`
	CanStage       bool   `json:"can_stage"`
	Current        string `json:"current"`
	Version        string `json:"version,omitempty"`
	URL            string `json:"release_url,omitempty"`
	StagedFile     string `json:"staged_file,omitempty"`
	// Betas is the preference: offer betas as well as stables.
	Betas bool `json:"betas"`
	// CanInstall means that the server replaces its own program and restarts.
	CanInstall bool `json:"can_install,omitempty"`
	// Notes is what the release says of itself, as published. It is not signed.
	Notes string `json:"notes,omitempty"`
	// CheckedAt is when the last check that got an answer ended.
	CheckedAt *time.Time `json:"checked_at,omitempty"`
	// Step is what the operation underway is doing.
	Step string `json:"step,omitempty"`
	// LauncherOutdated means that this version needs a newer launcher first.
	LauncherOutdated bool `json:"launcher_outdated,omitempty"`
}

// The steps of an update, in order. The restart that follows them is seen from
// outside, when the new version answers.
const (
	stepSignature = "signature"
	stepDownload  = "download"
	stepCheck     = "check"
	stepInstall   = "install"
)

type Service struct {
	migrationSchema             int
	migrationDigest             string
	inspectMigration            func(context.Context, string, string, Asset, int, string, bool) (verifiedIdentity, error)
	managedApply                bool
	schemaMigration             bool
	stableApply                 bool
	settings                    *settings.Store
	betas                       atomic.Bool
	key                         ed25519.PublicKey
	current, dataDir, assetName string
	canStage                    bool
	self                        *selfInstall
	installed                   atomic.Pointer[string]
	step                        atomic.Value
	found                       atomic.Pointer[offer]
	checked                     atomic.Pointer[time.Time]
	attempted                   atomic.Pointer[time.Time]
	client                      *http.Client
	mu                          sync.Mutex
}

func containerMarker(path string) bool { _, err := os.Lstat(path); return err == nil }
func New(key ed25519.PublicKey, current, dataDir string, native, managed bool) *Service {
	asset := ""
	if runtime.GOARCH == "arm64" || runtime.GOARCH == "amd64" {
		asset = "audiofonyx-linux-" + runtime.GOARCH + ".tar.gz"
	}
	s := &Service{key: key, managedApply: managed, current: current, dataDir: dataDir, assetName: asset,
		canStage: native && runtime.GOOS == "linux" && asset != "" && dataDir != "" && !containerMarker("/.dockerenv") && !containerMarker("/run/.containerenv"),
		// No Timeout: Check and Stage each set how long their requests may take.
		client: &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 3 || !allowedURL(r.URL) {
				return errors.New("release redirected to an unapproved host")
			}
			return nil
		}},
	}
	s.betas.Store(releaseChannel(current) == channelBeta)
	return s
}

// WithSchemaMigration records the opt-in from the installed supervisor at startup.
func (s *Service) WithSchemaMigration(enabled bool) *Service {
	s.schemaMigration = enabled && s.managedApply
	return s
}
func allowedURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Host {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}
func (s *Service) get(ctx context.Context, address string) (*http.Response, error) {
	u, err := url.Parse(address)
	if err != nil || !allowedURL(u) {
		return nil, errors.New("invalid official release URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Audiofonyx-Updater")
	if u.Host == "api.github.com" {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("official release HTTP status %d", resp.StatusCode)
	}
	return resp, nil
}
func (s *Service) bytes(ctx context.Context, address string, limit int64) ([]byte, error) {
	r, err := s.get(ctx, address)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.ContentLength > limit {
		return nil, errors.New("official release response exceeds limit")
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		return nil, errors.New("official release response exceeds limit")
	}
	return b, err
}

// latest finds the newest published stable, and the newest beta if it is newer
// and betas are on. The tag and the prerelease mark on GitHub have to agree.
func (s *Service) latest(ctx context.Context) (tag, notes string, err error) {
	betas := s.betas.Load()
	const pageSize = 50
	var best version
	for p := 1; p <= 4; p++ {
		raw, err := s.bytes(ctx, fmt.Sprintf("%s?per_page=%d&page=%d", releaseAPI, pageSize, p), 2<<20)
		if err != nil {
			return "", "", err
		}
		var releases []struct {
			Tag        string `json:"tag_name"`
			Draft      bool   `json:"draft"`
			Prerelease bool   `json:"prerelease"`
			Body       string `json:"body"`
		}
		if err = json.Unmarshal(raw, &releases); err != nil || releases == nil || len(releases) > pageSize {
			return "", "", errors.New("invalid official release list")
		}
		for _, r := range releases {
			channel := releaseChannel(r.Tag)
			if r.Draft || channel == "" || r.Prerelease != (channel == channelBeta) || (r.Prerelease && !betas) {
				continue
			}
			v, _ := parseVersion(r.Tag)
			if tag == "" || v.newer(best) {
				tag, notes = r.Tag, r.Body
				best = v
			}
		}
		if len(releases) < pageSize {
			return tag, notes, nil
		}
	}
	return "", "", errors.New("official release list exceeds discovery limit")
}
func downloadURL(tag, name string) string { return releaseRoot + "/download/" + tag + "/" + name }
func (s *Service) verify(ctx context.Context) (Result, manifest, error) {
	report := s.Status()
	if !report.Configured {
		return report, manifest{}, ErrDisabled
	}
	current, ok := parseVersion(s.current)
	if !ok {
		return report, manifest{}, errors.New("installed version is not a supported release version")
	}
	tag, notes, err := s.latest(ctx)
	if err != nil {
		return report, manifest{}, err
	}
	target, ok := parseVersion(tag)
	if !ok || !target.newer(current) {
		s.found.Store(nil)
		s.noteCheck()
		return report, manifest{}, ErrNotNew
	}
	raw, err := s.bytes(ctx, downloadURL(tag, manifestName), 32<<10)
	if err != nil {
		return report, manifest{}, err
	}
	sig, err := s.bytes(ctx, downloadURL(tag, manifestName+".sig"), ed25519.SignatureSize)
	if err != nil {
		return report, manifest{}, err
	}
	m, err := s.signedManifest(tag, raw, sig)
	if err != nil {
		return report, manifest{}, fmt.Errorf("%w: %w", ErrUntrusted, err)
	}
	found := offer{tag: tag, notes: notes}
	s.found.Store(&found)
	s.noteCheck()
	return s.withOffer(report, found), m, nil
}

// Report is the status with the version that the last check found, if any.
func (s *Service) Report() Result {
	report := s.Status()
	report.CheckedAt = s.checked.Load()
	if found := s.offered(); found != nil {
		return s.withOffer(report, *found)
	}
	return report
}
func (s *Service) withOffer(report Result, found offer) Result {
	report.Version = found.tag
	report.Notes = found.notes
	report.URL = releaseRoot + "/tag/" + found.tag
	if report.CanApply && !s.launcherAccepts(found.tag) {
		report.LauncherOutdated = true
		report.CanStage, report.CanApply, report.CanMigrate, report.CanInstall = false, false, false, false
	}
	return report
}
func (s *Service) Status() Result {
	configured := len(s.key) == ed25519.PublicKeySize
	out := Result{Configured: configured, CanStage: s.canStage && configured, Current: s.current, Betas: s.betas.Load()}
	out.CanApply = out.CanStage && s.managedApply
	out.CanMigrate = out.CanApply && s.schemaMigration
	out.CanInstall = out.CanApply && s.self != nil
	out.Step, _ = s.step.Load().(string)
	if out.CanApply {
		out.QueuedVersion = s.pendingVersion()
	}
	return out
}
func (s *Service) Check(ctx context.Context) (Result, error) {
	if !s.mu.TryLock() {
		return s.Status(), ErrBusy
	}
	defer s.mu.Unlock()
	now := time.Now()
	s.attempted.Store(&now)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	result, _, err := s.verify(ctx)
	return result, err
}
func (s *Service) Stage(ctx context.Context) (Result, error) {
	if !s.canStage {
		return s.Status(), ErrStageUnavailable
	}
	if !s.mu.TryLock() {
		return s.Status(), ErrBusy
	}
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	s.step.Store(stepSignature)
	defer s.step.Store("")
	result, m, err := s.verify(ctx)
	if err != nil {
		return result, err
	}
	result.Step = ""
	s.step.Store(stepDownload)
	if result.LauncherOutdated {
		return result, ErrLauncherOutdated
	}
	a := m.Assets[s.assetName]
	dir := filepath.Join(s.dataDir, "updates")
	if err = os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return result, err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return result, errors.New("update staging directory is not private")
	}
	destination := filepath.Join(dir, result.Version)
	if existing, err := os.Lstat(destination); err == nil {
		if !existing.IsDir() || existing.Mode().Perm()&0077 != 0 ||
			!stageFileMatches(destination, manifestName, m.raw) ||
			!stageFileMatches(destination, manifestName+".sig", m.signature) ||
			!stagedMatches(destination, s.assetName, a.Size, a.SHA) {
			return result, errors.New("existing staged release does not match the verified release")
		}
		result.StagedFile = result.Version + "/" + s.assetName
		if result.CanApply {
			result.ApplyReadiness, _ = s.classify(ctx, destination, a)
		}
		return result, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return result, err
	}
	r, err := s.get(ctx, downloadURL(result.Version, s.assetName))
	if err != nil {
		return result, err
	}
	defer r.Body.Close()
	if r.ContentLength >= 0 && r.ContentLength != a.Size {
		return result, errors.New("release asset content length differs from manifest")
	}
	candidate, err := os.MkdirTemp(dir, ".download-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(candidate)
	temp, err := os.OpenFile(filepath.Join(candidate, s.assetName), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return result, err
	}
	defer temp.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(temp, h), io.LimitReader(r.Body, a.Size+1))
	if err != nil {
		return result, err
	}
	if n != a.Size || hex.EncodeToString(h.Sum(nil)) != a.SHA {
		return result, fmt.Errorf("%w: asset size or checksum differs from the signed manifest", ErrUntrusted)
	}
	if err = temp.Sync(); err != nil {
		return result, err
	}
	if err = temp.Close(); err != nil {
		return result, err
	}
	for _, f := range []struct {
		name string
		data []byte
	}{
		{manifestName, m.raw}, {manifestName + ".sig", m.signature},
	} {
		handle, err := os.OpenFile(filepath.Join(candidate, f.name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return result, err
		}
		_, writeErr := handle.Write(f.data)
		if err := errors.Join(writeErr, handle.Sync(), handle.Close()); err != nil {
			return result, err
		}
	}
	if err := os.Rename(candidate, destination); err != nil {
		return result, err
	}
	result.StagedFile = result.Version + "/" + s.assetName
	if result.CanApply {
		result.ApplyReadiness, _ = s.classify(ctx, destination, a)
	}
	return result, nil
}

// stagedMatches does not follow a symlink or trust old staged metadata. Only
// a regular private file with the exact current signed digest is reusable.
func stagedMatches(dir, name string, size int64, checksum string) bool {
	path := filepath.Join(dir, name)
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode().Perm()&0077 != 0 || before.Size() != size {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, size+1))
	return err == nil && n == size && hex.EncodeToString(h.Sum(nil)) == checksum
}
