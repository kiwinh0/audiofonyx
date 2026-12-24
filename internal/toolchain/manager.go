package toolchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kiwinho/audiofonyx/internal/settings"

	"github.com/kiwinho/audiofonyx/internal/scratch"
)

type toolSpec struct {
	Name        string
	DisplayName string
	Description string
	Repo        string
	Binary      string
}

var managedSpecs = []toolSpec{
	{
		Name: "yt-dlp", DisplayName: "yt-dlp",
		Description: "Búsqueda de candidatos y descarga de audio",
		Repo:        "yt-dlp/yt-dlp", Binary: "yt-dlp",
	},
	{
		Name: "quickjs", DisplayName: "QuickJS-ng",
		Description: "Runtime JavaScript para resolver los retos de YouTube",
		Repo:        "quickjs-ng/quickjs", Binary: "qjs",
	},
}

// recommendedVersions is the pair validated together by this Audiofonyx build.
// It moves when the compatibility suite has been run against a newer release.
var recommendedVersions = map[string]string{
	"yt-dlp":  "2026.12.12",
	"quickjs": "v0.18.0",
}

var defaultAllowedDownloadHosts = []string{
	"github.com",
	"objects.githubusercontent.com",
	"release-assets.githubusercontent.com",
	"github-releases.githubusercontent.com",
}

const manifestFileName = "manifest.json"
const autoUpdateSetting = "toolchain.auto_update"
const maxToolVersions = 5

type manifest struct {
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Asset       string    `json:"asset"`
	SourceURL   string    `json:"source_url"`
	SHA256      string    `json:"sha256"`
	Size        int64     `json:"size"`
	InstalledAt time.Time `json:"installed_at"`
	Binary      string    `json:"binary"`
}

// Config configures a Manager. Tests can replace the release source, HTTP
// client, platform and allowed download hosts.
type Config struct {
	Settings             *settings.Store
	DataDir              string
	Logger               *slog.Logger
	Releases             ReleaseSource
	HTTPClient           *http.Client
	AllowedDownloadHosts []string
	OS                   string
	Arch                 string
}

// Manager owns tool versions under <data-dir>/tools and the active/pinned
// pointers in the settings store.
type Manager struct {
	settings *settings.Store
	root     string
	logger   *slog.Logger
	releases ReleaseSource
	client   *http.Client
	hosts    map[string]struct{}
	os       string
	arch     string

	opMu sync.Mutex

	mu            sync.RWMutex
	active        map[string]string
	pinned        map[string]string
	previous      map[string]string
	latest        map[string]string
	latestChecked map[string]string
	leases        map[string]int // Installed-version directories held by running attempts.
}

func New(ctx context.Context, cfg Config) (*Manager, error) {
	if cfg.Settings == nil {
		return nil, errors.New("toolchain: settings store is required")
	}
	if strings.TrimSpace(cfg.DataDir) == "" {
		return nil, errors.New("toolchain: data directory is required")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if cfg.Releases == nil {
		cfg.Releases = NewGitHubReleases(nil)
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 15 * time.Minute}
	}
	osName := cfg.OS
	if osName == "" {
		osName = runtime.GOOS
	}
	arch := cfg.Arch
	if arch == "" {
		arch = runtime.GOARCH
	}
	hosts := cfg.AllowedDownloadHosts
	if len(hosts) == 0 {
		hosts = defaultAllowedDownloadHosts
	}
	allowed := make(map[string]struct{}, len(hosts))
	for _, host := range hosts {
		allowed[strings.ToLower(strings.TrimSpace(host))] = struct{}{}
	}
	m := &Manager{
		settings:      cfg.Settings,
		root:          filepath.Join(cfg.DataDir, "tools"),
		logger:        logger,
		releases:      cfg.Releases,
		client:        cfg.HTTPClient,
		hosts:         allowed,
		os:            osName,
		arch:          arch,
		active:        make(map[string]string),
		pinned:        make(map[string]string),
		previous:      make(map[string]string),
		latest:        make(map[string]string),
		latestChecked: make(map[string]string),
	}
	// The production and test clients both enforce the asset host policy
	// at every redirect, before requesting a redirected URL.
	client := *m.client
	originalRedirect := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := m.ensureHostAllowed(req.URL.String()); err != nil {
			return err
		}
		if len(via) >= 10 {
			return errors.New("too many release asset redirects")
		}
		if originalRedirect != nil {
			return originalRedirect(req, via)
		}
		return nil
	}
	m.client = &client
	for _, spec := range managedSpecs {
		keys := []struct {
			suffix string
			mapPtr map[string]string
		}{
			{"active", m.active}, {"pinned", m.pinned}, {"previous", m.previous},
			{"latest", m.latest}, {"latest_checked_at", m.latestChecked},
		}
		for _, item := range keys {
			value, ok, err := cfg.Settings.Get(ctx, "toolchain."+item.suffix+"."+spec.Name)
			if err != nil {
				return nil, err
			}
			if ok {
				item.mapPtr[spec.Name] = value
			}
		}
	}
	return m, nil
}

func managedSpec(name string) (toolSpec, bool) {
	for _, spec := range managedSpecs {
		if spec.Name == name {
			return spec, true
		}
	}
	return toolSpec{}, false
}

func settingKey(prefix, name string) string {
	return "toolchain." + prefix + "." + name
}

func (m *Manager) versionDir(name, version string) string {
	return filepath.Join(m.root, name, version)
}

func (m *Manager) manifestPath(name, version string) string {
	return filepath.Join(m.versionDir(name, version), manifestFileName)
}

func (m *Manager) readManifest(name, version string) (manifest, error) {
	data, err := os.ReadFile(m.manifestPath(name, version))
	if err != nil {
		return manifest{}, err
	}
	var result manifest
	if err := json.Unmarshal(data, &result); err != nil {
		return manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	if result.Name != name || result.Version != version || result.Binary == "" {
		return manifest{}, errors.New("manifest does not match version directory")
	}
	info, err := os.Stat(filepath.Join(m.versionDir(name, version), result.Binary))
	if err != nil || info.IsDir() {
		return manifest{}, errors.New("manifest binary is missing")
	}
	return result, nil
}

// ActiveExecutable returns the path of the active managed binary, or "" when
// no managed version is active (the app may then fall back to PATH).
func (m *Manager) ActiveExecutable(name string) string {
	m.mu.RLock()
	version := m.active[name]
	m.mu.RUnlock()
	if version == "" {
		return ""
	}
	result, err := m.readManifest(name, version)
	if err != nil {
		return ""
	}
	return filepath.Join(m.versionDir(name, version), result.Binary)
}

func (m *Manager) listInstalled(name string) ([]InstalledVersion, error) {
	entries, err := os.ReadDir(filepath.Join(m.root, name))
	if errors.Is(err, os.ErrNotExist) {
		return []InstalledVersion{}, nil
	}
	if err != nil {
		return nil, err
	}
	m.mu.RLock()
	active := m.active[name]
	pinned := m.pinned[name]
	m.mu.RUnlock()
	versions := make([]InstalledVersion, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		result, err := m.readManifest(name, entry.Name())
		if err != nil {
			continue
		}
		versions = append(versions, InstalledVersion{
			Version: result.Version, Asset: result.Asset, SourceURL: result.SourceURL,
			SHA256: result.SHA256, Size: result.Size, InstalledAt: result.InstalledAt,
			Active: result.Version == active, Pinned: result.Version == pinned,
		})
	}
	sort.SliceStable(versions, func(i, j int) bool {
		return versions[i].InstalledAt.After(versions[j].InstalledAt)
	})
	return versions, nil
}

func (m *Manager) activeSource(name, binary string) (source, systemPath string) {
	if path := m.ActiveExecutable(name); path != "" {
		if pathOnPath, err := exec.LookPath(binary); err == nil {
			return "managed", pathOnPath
		}
		return "managed", ""
	}
	if path, err := exec.LookPath(binary); err == nil {
		return "system", path
	}
	return "missing", ""
}

// Status returns installed versions (including active/pin flags), system
// fallback and the last update check for every tool.
func (m *Manager) Status(ctx context.Context) (Status, error) {
	_ = ctx
	status := Status{Tools: make([]ToolInfo, 0, len(managedSpecs)+1)}
	for _, spec := range managedSpecs {
		installed, err := m.listInstalled(spec.Name)
		if err != nil {
			return Status{}, fmt.Errorf("list %s versions: %w", spec.Name, err)
		}
		m.mu.RLock()
		active := m.active[spec.Name]
		pinned := m.pinned[spec.Name]
		previous := m.previous[spec.Name]
		latest := m.latest[spec.Name]
		checkedAt := m.latestChecked[spec.Name]
		m.mu.RUnlock()
		if active != "" {
			if _, err := m.readManifest(spec.Name, active); err != nil {
				active = ""
			}
		}
		source, systemPath := m.activeSource(spec.Name, spec.Binary)
		info := ToolInfo{
			Name: spec.Name, DisplayName: spec.DisplayName, Description: spec.Description,
			Managed: true, ActiveVersion: active, ActiveSource: source, PinnedVersion: pinned,
			PreviousVersion: previous, RecommendedVersion: recommendedVersions[spec.Name],
			LatestVersion: latest, LatestCheckedAt: checkedAt, SystemPath: systemPath,
			Installed: installed, BinaryName: spec.Binary, Repository: spec.Repo,
		}
		status.Tools = append(status.Tools, info)
	}
	ffmpegPath, _ := exec.LookPath("ffmpeg")
	_, ffprobeErr := exec.LookPath("ffprobe")
	source := "missing"
	if ffmpegPath != "" && ffprobeErr == nil {
		source = "system"
	}
	status.Tools = append(status.Tools, ToolInfo{
		Name: "ffmpeg", DisplayName: "FFmpeg + ffprobe",
		Description: "Verificación, etiquetado y versiones del sistema",
		Managed:     false, ActiveSource: source, SystemPath: ffmpegPath,
		Installed: []InstalledVersion{}, BinaryName: "ffmpeg",
	})
	return status, nil
}

// PrepareRecommended installs and activates missing managed tools using the
// release pair validated for this build. Healthy active versions and user
// pins are preserved; the caller runs this while the server is stopped.
func (m *Manager) PrepareRecommended(ctx context.Context) (DoctorReport, error) {
	var failures []error
	for _, spec := range managedSpecs {
		if active := m.ActiveExecutable(spec.Name); active != "" {
			if _, err := probeVersion(ctx, spec.Name, active); err == nil {
				continue
			}
		}
		m.mu.RLock()
		target := m.pinned[spec.Name]
		m.mu.RUnlock()
		if target == "" {
			target = recommendedVersions[spec.Name]
		}
		if _, err := m.readManifest(spec.Name, target); err != nil {
			version, installErr := m.Install(ctx, spec.Name, target)
			if installErr != nil {
				failures = append(failures, fmt.Errorf("install %s %s: %w", spec.Name, target, installErr))
				continue
			}
			if version.Version != target {
				failures = append(failures, fmt.Errorf("unexpected %s release version %s", spec.Name, version.Version))
				continue
			}
		}
		result, err := m.readManifest(spec.Name, target)
		if err == nil {
			_, err = probeVersion(ctx, spec.Name, filepath.Join(m.versionDir(spec.Name, target), result.Binary))
		}
		if err == nil {
			err = m.Activate(ctx, spec.Name, target)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("activate %s %s: %w", spec.Name, target, err))
		}
	}
	report := m.Doctor(ctx)
	for _, diagnostic := range report.Tools {
		if !diagnostic.OK {
			failures = append(failures, fmt.Errorf("%s: %s", diagnostic.Tool, diagnostic.Error))
		}
	}
	return report, errors.Join(failures...)
}

// CheckUpdates queries the release source for the newest tag of every managed
// tool and persists the result.
func (m *Manager) CheckUpdates(ctx context.Context) (Status, error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	type found struct{ name, tag string }
	results := make([]found, 0, len(managedSpecs))
	for _, spec := range managedSpecs {
		release, err := m.releases.Latest(ctx, spec.Repo)
		if err != nil {
			return Status{}, fmt.Errorf("check %s updates: %w", spec.Name, err)
		}
		if _, _, err := selectAsset(spec.Name, m.os, m.arch, release); err != nil {
			return Status{}, fmt.Errorf("check %s updates: %w", spec.Name, err)
		}
		results = append(results, found{spec.Name, release.Tag})
	}
	checkedAt := time.Now().UTC().Format(time.RFC3339)
	for _, result := range results {
		if err := m.settings.Set(ctx, settingKey("latest", result.name), result.tag); err != nil {
			return Status{}, err
		}
		if err := m.settings.Set(ctx, settingKey("latest_checked_at", result.name), checkedAt); err != nil {
			return Status{}, err
		}
		m.mu.Lock()
		m.latest[result.name] = result.tag
		m.latestChecked[result.name] = checkedAt
		m.mu.Unlock()
	}
	return m.Status(ctx)
}

func (m *Manager) AutoUpdateEnabled(ctx context.Context) bool {
	raw, ok, err := m.settings.Get(ctx, autoUpdateSetting)
	return err == nil && ok && raw == "true"
}

func (m *Manager) SetAutoUpdate(ctx context.Context, enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return m.settings.Set(ctx, autoUpdateSetting, value)
}

// MaybeAutoUpdate checks for updates and, when enabled, installs and activates
// the latest version of every tool that is not pinned. It never overwrites a
// pinned version and only logs individual failures.
func (m *Manager) MaybeAutoUpdate(ctx context.Context) error {
	if !m.AutoUpdateEnabled(ctx) {
		return nil
	}
	if _, err := m.CheckUpdates(ctx); err != nil {
		return err
	}
	for _, spec := range managedSpecs {
		m.mu.RLock()
		active := m.active[spec.Name]
		pinned := m.pinned[spec.Name]
		latest := m.latest[spec.Name]
		m.mu.RUnlock()
		if pinned != "" || latest == "" || active == latest {
			continue
		}
		if _, err := m.Install(ctx, spec.Name, "latest"); err != nil {
			m.logger.Warn("toolchain auto-update install failed", "tool", spec.Name, "error", err)
			continue
		}
		if err := m.Activate(ctx, spec.Name, latest); err != nil {
			m.logger.Warn("toolchain auto-update activate failed", "tool", spec.Name, "error", err)
			continue
		}
		m.logger.Info("toolchain auto-updated", "tool", spec.Name, "version", latest)
	}
	return nil
}

func validVersion(value string) bool {
	if value == "" || len(value) > 64 || strings.HasPrefix(value, ".") {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-', r == '+':
		default:
			return false
		}
	}
	return true
}

// assetNameFor maps the current platform to the official release asset and
// the local binary name inside a version directory.
func assetNameFor(tool, goos, goarch string) (asset, binary string, err error) {
	switch tool {
	case "yt-dlp":
		switch {
		case goos == "darwin" && (goarch == "arm64" || goarch == "amd64"):
			return "yt-dlp_macos", "yt-dlp", nil
		case goos == "linux" && goarch == "amd64":
			return "yt-dlp_linux", "yt-dlp", nil
		case goos == "linux" && goarch == "arm64":
			return "yt-dlp_linux_aarch64", "yt-dlp", nil
		case goos == "windows" && goarch == "amd64":
			return "yt-dlp.exe", "yt-dlp", nil
		case goos == "windows" && goarch == "arm64":
			return "yt-dlp_arm64.exe", "yt-dlp", nil
		}
	case "quickjs":
		switch {
		case goos == "darwin" && goarch == "arm64":
			return "qjs-darwin-arm64", "qjs", nil
		case goos == "darwin" && goarch == "amd64":
			return "qjs-darwin-x86_64", "qjs", nil
		case goos == "linux" && goarch == "amd64":
			return "qjs-linux-x86_64", "qjs", nil
		case goos == "linux" && goarch == "arm64":
			return "qjs-linux-aarch64", "qjs", nil
		case goos == "windows" && goarch == "amd64":
			return "qjs-windows-x86_64.exe", "qjs", nil
		}
	}
	return "", "", ErrUnsupportedPlatform
}

func selectAsset(tool, goos, goarch string, release Release) (ReleaseAsset, string, error) {
	assetName, binaryName, err := assetNameFor(tool, goos, goarch)
	if err != nil {
		return ReleaseAsset{}, "", err
	}
	for _, asset := range release.Assets {
		if asset.Name == assetName {
			return asset, binaryName, nil
		}
	}
	return ReleaseAsset{}, "", ErrNoAsset
}

// Install downloads a release version, checks its SHA-256, smoke tests it and
// moves it atomically into <data-dir>/tools/<tool>/<version>/.
// version may be "" or "latest" to resolve the latest release.
func (m *Manager) Install(ctx context.Context, name, version string) (InstalledVersion, error) {
	spec, ok := managedSpec(name)
	if !ok {
		return InstalledVersion{}, ErrUnknownTool
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()

	var release Release
	var err error
	if version == "" || version == "latest" {
		release, err = m.releases.Latest(ctx, spec.Repo)
	} else {
		if !validVersion(version) {
			return InstalledVersion{}, ErrInvalidVersion
		}
		release, err = m.releases.ByTag(ctx, spec.Repo, version)
	}
	if err != nil {
		return InstalledVersion{}, err
	}
	tag := release.Tag
	if !validVersion(tag) {
		return InstalledVersion{}, ErrInvalidVersion
	}
	if result, err := m.readManifest(name, tag); err == nil {
		return installedFromManifest(result, m.isActive(name, tag), m.isPinned(name, tag)), nil
	}
	asset, binaryName, err := selectAsset(name, m.os, m.arch, release)
	if err != nil {
		return InstalledVersion{}, err
	}
	expectedDigest, err := digestFromAsset(asset)
	if err != nil {
		return InstalledVersion{}, err
	}
	if err := m.ensureHostAllowed(asset.URL); err != nil {
		return InstalledVersion{}, err
	}

	toolDir := filepath.Join(m.root, name)
	if err := os.MkdirAll(toolDir, 0o750); err != nil {
		return InstalledVersion{}, fmt.Errorf("create tools directory: %w", err)
	}
	staging, err := os.MkdirTemp(toolDir, ".staging-")
	if err != nil {
		return InstalledVersion{}, fmt.Errorf("create staging directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(staging) }()
	binaryPath := filepath.Join(staging, binaryName)
	if err := m.downloadAsset(ctx, asset, binaryPath, expectedDigest); err != nil {
		return InstalledVersion{}, err
	}
	if err := os.Chmod(binaryPath, 0o755); err != nil {
		return InstalledVersion{}, fmt.Errorf("chmod tool: %w", err)
	}
	if _, err := probeVersion(ctx, name, binaryPath); err != nil {
		return InstalledVersion{}, fmt.Errorf("smoke test: %w", err)
	}
	newManifest := manifest{
		Name: name, Version: tag, Asset: asset.Name, SourceURL: asset.URL,
		SHA256: expectedDigest, Size: asset.Size, InstalledAt: time.Now().UTC(),
		Binary: binaryName,
	}
	manifestBytes, err := json.MarshalIndent(newManifest, "", "  ")
	if err != nil {
		return InstalledVersion{}, err
	}
	if err := os.WriteFile(filepath.Join(staging, manifestFileName), manifestBytes, 0o644); err != nil {
		return InstalledVersion{}, fmt.Errorf("write manifest: %w", err)
	}
	target := m.versionDir(name, tag)
	if err := os.Rename(staging, target); err != nil {
		// Another install may have won the race while we were downloading.
		if result, readErr := m.readManifest(name, tag); readErr == nil {
			return installedFromManifest(result, m.isActive(name, tag), m.isPinned(name, tag)), nil
		}
		return InstalledVersion{}, fmt.Errorf("activate installed version: %w", err)
	}
	if err := m.pruneVersions(name, maxToolVersions); err != nil {
		m.logger.Warn("prune tool versions", "tool", name, "error", err)
	}
	return installedFromManifest(newManifest, m.isActive(name, tag), m.isPinned(name, tag)), nil
}

// pruneVersions removes old installed versions beyond maxKeep, always keeping
// the active, pinned, previous and latest pointers.
func (m *Manager) pruneVersions(name string, maxKeep int) error {
	versions, err := m.listInstalled(name)
	if err != nil {
		return err
	}
	if len(versions) <= maxKeep {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := map[string]bool{}
	for _, version := range []string{m.active[name], m.pinned[name], m.previous[name], m.latest[name]} {
		if version != "" {
			keep[version] = true
		}
	}
	for _, installed := range versions[:maxKeep] {
		keep[installed.Version] = true
	}
	for _, installed := range versions[maxKeep:] {
		if keep[installed.Version] || m.leases[m.versionDir(name, installed.Version)] > 0 {
			continue
		}
		if err := os.RemoveAll(m.versionDir(name, installed.Version)); err != nil {
			return err
		}
	}
	return nil
}

func installedFromManifest(result manifest, active, pinned bool) InstalledVersion {
	return InstalledVersion{
		Version: result.Version, Asset: result.Asset, SourceURL: result.SourceURL,
		SHA256: result.SHA256, Size: result.Size, InstalledAt: result.InstalledAt,
		Active: active, Pinned: pinned,
	}
}

func (m *Manager) isActive(name, version string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active[name] == version
}

func (m *Manager) isPinned(name, version string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pinned[name] == version
}

func digestFromAsset(asset ReleaseAsset) (string, error) {
	digest := strings.ToLower(strings.TrimPrefix(asset.Digest, "sha256:"))
	if len(digest) != sha256.Size*2 {
		return "", errors.New("release asset has no valid sha256 digest")
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return "", errors.New("release asset digest is not hexadecimal")
	}
	return digest, nil
}

func (m *Manager) ensureHostAllowed(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid asset URL: %w", err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return errors.New("asset URL must use http(s)")
	}
	if _, ok := m.hosts[strings.ToLower(parsed.Hostname())]; !ok {
		return fmt.Errorf("asset host %q is not allowlisted", parsed.Hostname())
	}
	return nil
}

func (m *Manager) downloadAsset(ctx context.Context, asset ReleaseAsset, destination, expectedDigest string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "Audiofonyx")
	response, err := m.client.Do(request)
	if err != nil {
		return fmt.Errorf("download %s: %w", asset.Name, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", asset.Name, response.StatusCode)
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create downloaded tool: %w", err)
	}
	hasher := sha256.New()
	const maximumDownload = 512 << 20
	written, copyErr := io.Copy(io.MultiWriter(file, hasher), io.LimitReader(response.Body, maximumDownload+1))
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("download %s: %w", asset.Name, copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close downloaded tool: %w", closeErr)
	}
	if written > maximumDownload {
		return errors.New("downloaded file exceeds the size limit")
	}
	if asset.Size > 0 && written != asset.Size {
		return fmt.Errorf("downloaded size %d does not match release size %d", written, asset.Size)
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if actual != expectedDigest {
		return fmt.Errorf("SHA-256 mismatch for %s", asset.Name)
	}
	return nil
}

// Activate switches the managed binary pointer to an installed version.
func (m *Manager) Activate(ctx context.Context, name, version string) error {
	if _, ok := managedSpec(name); !ok {
		return ErrUnknownTool
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()
	if _, err := m.readManifest(name, version); err != nil {
		return ErrNotInstalled
	}
	m.mu.RLock()
	pinned := m.pinned[name]
	active := m.active[name]
	m.mu.RUnlock()
	if pinned != "" && pinned != version {
		return ErrPinned
	}
	if active == version {
		return nil
	}
	return m.switchActive(ctx, name, version, active)
}

// switchActive assumes opMu is held. It records the previous managed version.
func (m *Manager) switchActive(ctx context.Context, name, version, current string) error {
	if current != "" {
		if _, err := m.readManifest(name, current); err == nil {
			if err := m.settings.Set(ctx, settingKey("previous", name), current); err != nil {
				return err
			}
			m.mu.Lock()
			m.previous[name] = current
			m.mu.Unlock()
		}
	}
	if err := m.settings.Set(ctx, settingKey("active", name), version); err != nil {
		return err
	}
	m.mu.Lock()
	m.active[name] = version
	m.mu.Unlock()
	return nil
}

// Pin activates version and locks the tool to it. While pinned, Activate and
// Rollback refuse to move away.
func (m *Manager) Pin(ctx context.Context, name, version string) error {
	if _, ok := managedSpec(name); !ok {
		return ErrUnknownTool
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()
	if _, err := m.readManifest(name, version); err != nil {
		return ErrNotInstalled
	}
	m.mu.RLock()
	active := m.active[name]
	m.mu.RUnlock()
	if active != version {
		if err := m.switchActive(ctx, name, version, active); err != nil {
			return err
		}
	}
	return m.setPinned(ctx, name, version)
}

// setPinned assumes opMu is held. An empty version releases the tool.
func (m *Manager) setPinned(ctx context.Context, name, version string) error {
	if err := m.settings.Set(ctx, settingKey("pinned", name), version); err != nil {
		return err
	}
	m.mu.Lock()
	m.pinned[name] = version
	m.mu.Unlock()
	return nil
}

func (m *Manager) Unpin(ctx context.Context, name string) error {
	if _, ok := managedSpec(name); !ok {
		return ErrUnknownTool
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()
	return m.setPinned(ctx, name, "")
}

// Rollback switches to the previous managed version and pins it, so that an
// automatic update does not undo it. It refuses while pinned.
func (m *Manager) Rollback(ctx context.Context, name string) error {
	if _, ok := managedSpec(name); !ok {
		return ErrUnknownTool
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.RLock()
	pinned := m.pinned[name]
	previous := m.previous[name]
	active := m.active[name]
	m.mu.RUnlock()
	if pinned != "" {
		return ErrPinned
	}
	if previous == "" {
		return ErrNoPrevious
	}
	if _, err := m.readManifest(name, previous); err != nil {
		return ErrNoPrevious
	}
	if err := m.settings.Set(ctx, settingKey("active", name), previous); err != nil {
		return err
	}
	m.mu.Lock()
	m.active[name] = previous
	m.mu.Unlock()
	if active != "" {
		if _, err := m.readManifest(name, active); err == nil {
			if err := m.settings.Set(ctx, settingKey("previous", name), active); err != nil {
				return err
			}
			m.mu.Lock()
			m.previous[name] = active
			m.mu.Unlock()
		}
	}
	return m.setPinned(ctx, name, previous)
}

// Doctor checks that the active (or PATH fallback) binaries exist, respond and
// report a version. It never downloads anything.
func (m *Manager) Doctor(ctx context.Context) DoctorReport {
	report := DoctorReport{CheckedAt: time.Now().UTC(), OK: true, Tools: make([]ToolDiagnostic, 0, len(managedSpecs)+2)}
	for _, spec := range managedSpecs {
		path := m.ActiveExecutable(spec.Name)
		source := "managed"
		if path == "" {
			if found, err := exec.LookPath(spec.Binary); err == nil {
				path, source = found, "system"
			} else {
				source = "missing"
			}
		}
		diagnostic := ToolDiagnostic{Tool: spec.Name, Path: path, Source: source}
		if path == "" {
			diagnostic.Error = "not found in managed tools or PATH"
			report.OK = false
		} else if version, err := probeVersion(ctx, spec.Name, path); err != nil {
			diagnostic.Error = err.Error()
			report.OK = false
		} else {
			diagnostic.OK = true
			diagnostic.Version = version
		}
		report.Tools = append(report.Tools, diagnostic)
	}
	for _, external := range []struct{ name, binary string }{{"ffmpeg", "ffmpeg"}, {"ffprobe", "ffprobe"}} {
		diagnostic := ToolDiagnostic{Tool: external.name, Source: "missing"}
		path, err := exec.LookPath(external.binary)
		if err != nil {
			diagnostic.Error = "not found in PATH"
			report.OK = false
		} else {
			diagnostic.Path = path
			diagnostic.Source = "system"
			if version, probeErr := probeVersion(ctx, external.name, path); probeErr != nil {
				diagnostic.Error = probeErr.Error()
				report.OK = false
			} else {
				diagnostic.OK = true
				diagnostic.Version = version
			}
		}
		report.Tools = append(report.Tools, diagnostic)
	}
	return report
}

var versionCommands = map[string][][]string{
	"yt-dlp":  {{"--version"}},
	"quickjs": {{"--version"}, {"-h"}},
	"ffmpeg":  {{"-version"}},
	"ffprobe": {{"-version"}},
}

func probeVersion(ctx context.Context, tool, path string) (string, error) {
	commands := versionCommands[tool]
	if len(commands) == 0 {
		return "", fmt.Errorf("no version command for %s", tool)
	}
	var lastErr error
	for _, args := range commands {
		commandCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		cmd := exec.CommandContext(commandCtx, path, args...)
		done, err := scratch.Use(cmd, "")
		if err != nil {
			cancel()
			return "", err
		}
		output, err := cmd.CombinedOutput()
		done()
		cancel()
		// qjs (the original QuickJS build) exits non-zero after printing "QuickJS
		// version ..." with the help flag. For other tools a failed command must
		// not be interpreted as a valid version.
		if err != nil && tool != "quickjs" {
			lastErr = err
			continue
		}
		if version := extractVersion(tool, string(output)); version != "" {
			return version, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = errors.New("empty version output")
		}
	}
	if lastErr == nil {
		lastErr = errors.New("version command failed")
	}
	return "", lastErr
}

func extractVersion(tool, output string) string {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		switch tool {
		case "quickjs":
			lower := strings.ToLower(line)
			if strings.Contains(lower, "quickjs") && strings.Contains(lower, "version") {
				return line
			}
			if isVersionToken(line) {
				return line
			}
		case "yt-dlp":
			return line
		default:
			return line
		}
	}
	return ""
}

func isVersionToken(line string) bool {
	if line == "" {
		return false
	}
	for _, r := range line {
		if (r < '0' || r > '9') && r != '.' && r != '-' && r != '+' {
			return false
		}
	}
	return true
}
