package toolchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

type fakeReleaseSource struct {
	latest map[string]Release
	tags   map[string]map[string]Release
}

func (f *fakeReleaseSource) Latest(_ context.Context, repo string) (Release, error) {
	release, ok := f.latest[repo]
	if !ok {
		return Release{}, ErrVersionNotFound
	}
	return release, nil
}

func (f *fakeReleaseSource) ByTag(_ context.Context, repo, tag string) (Release, error) {
	release, ok := f.tags[repo][tag]
	if !ok {
		return Release{}, ErrVersionNotFound
	}
	return release, nil
}

type testAssets struct {
	mu       sync.Mutex
	contents map[string][]byte
}

func (a *testAssets) put(path string, data []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.contents[path] = data
}

func (a *testAssets) get(path string) ([]byte, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	data, ok := a.contents[path]
	return data, ok
}

type toolchainTestEnv struct {
	manager *Manager
	root    string
	source  *fakeReleaseSource
	server  *httptest.Server
	assets  *testAssets
}

func newToolchainTestEnv(t *testing.T) *toolchainTestEnv {
	t.Helper()
	ctx := context.Background()
	dataDir := t.TempDir()
	db, err := database.Open(ctx, filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	assets := &testAssets{contents: map[string][]byte{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := assets.get(r.URL.Path)
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)

	source := &fakeReleaseSource{
		latest: map[string]Release{},
		tags:   map[string]map[string]Release{},
	}
	manager, err := New(ctx, Config{
		Settings: settings.New(db.DB), DataDir: dataDir, Releases: source,
		HTTPClient: server.Client(), AllowedDownloadHosts: []string{"127.0.0.1"},
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	env := &toolchainTestEnv{
		manager: manager, root: filepath.Join(dataDir, "tools"), source: source,
		server: server, assets: assets,
	}
	env.addRelease(t, "yt-dlp", "2026.12.12")
	env.addRelease(t, "quickjs", "v0.18.0")
	return env
}

func (e *toolchainTestEnv) addRelease(t *testing.T, tool, version string) Release {
	t.Helper()
	return e.addReleaseWithDigest(t, tool, version, false)
}

func (e *toolchainTestEnv) addReleaseWithDigest(t *testing.T, tool, version string, badDigest bool) Release {
	t.Helper()
	spec, ok := managedSpec(tool)
	if !ok {
		t.Fatalf("unknown managed tool %q", tool)
	}
	assetName, _, err := assetNameFor(tool, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatalf("asset for current platform: %v", err)
	}
	versionOutput := strings.TrimPrefix(version, "v")
	content := []byte("#!/bin/sh\necho " + versionOutput + "\n")
	path := "/assets/" + tool + "/" + version + "/" + assetName
	e.assets.put(path, content)
	sum := sha256.Sum256(content)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	if badDigest {
		digest = "sha256:" + strings.Repeat("0", 64)
	}
	release := Release{
		Tag: version,
		Assets: []ReleaseAsset{{
			Name: assetName, URL: e.server.URL + path, Digest: digest, Size: int64(len(content)),
		}},
	}
	if e.source.tags[spec.Repo] == nil {
		e.source.tags[spec.Repo] = map[string]Release{}
	}
	e.source.tags[spec.Repo][version] = release
	if _, exists := e.source.latest[spec.Repo]; !exists {
		e.source.latest[spec.Repo] = release
	}
	return release
}

func findTool(t *testing.T, status Status, name string) ToolInfo {
	t.Helper()
	for _, tool := range status.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %q not present in %+v", name, status.Tools)
	return ToolInfo{}
}

func TestPrepareRecommendedInstallsMissingToolsAndPreservesManagedSelection(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	bin := t.TempDir()
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho "+name+" version fixture\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	report, err := env.manager.PrepareRecommended(ctx)
	if err != nil || !report.OK {
		t.Fatalf("prepare tools: %+v %v", report, err)
	}
	for name, version := range recommendedVersions {
		path := env.manager.ActiveExecutable(name)
		if !strings.Contains(path, version) {
			t.Fatalf("recommended %s inactive: %s", name, path)
		}
	}
	env.addRelease(t, "yt-dlp", "2025.01.01")
	if _, err := env.manager.Install(ctx, "yt-dlp", "2025.01.01"); err != nil {
		t.Fatal(err)
	}
	if err := env.manager.Pin(ctx, "yt-dlp", "2025.01.01"); err != nil {
		t.Fatal(err)
	}
	// A repeated preparation with healthy installed versions needs no network.
	env.source.tags = nil
	report, err = env.manager.PrepareRecommended(ctx)
	if err != nil || !report.OK || !strings.Contains(env.manager.ActiveExecutable("yt-dlp"), "2025.01.01") {
		t.Fatalf("existing pin was not preserved: %+v %v", report, err)
	}
}

func TestInstallActivatePinRollbackAndDoctor(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	manager := env.manager

	installed, err := manager.Install(ctx, "yt-dlp", "")
	if err != nil {
		t.Fatalf("install yt-dlp: %v", err)
	}
	if installed.Version != "2026.12.12" || installed.Active {
		t.Fatalf("installed = %+v", installed)
	}
	activePath := filepath.Join(env.root, "yt-dlp", "2026.12.12", "yt-dlp")
	if info, err := os.Stat(activePath); err != nil || info.Mode()&0o111 == 0 {
		t.Fatalf("installed binary missing or not executable: %v", err)
	}

	if err := manager.Activate(ctx, "yt-dlp", "2026.12.12"); err != nil {
		t.Fatalf("activate yt-dlp: %v", err)
	}
	if got := manager.ActiveExecutable("yt-dlp"); got != activePath {
		t.Fatalf("ActiveExecutable = %q, want %q", got, activePath)
	}

	env.addRelease(t, "yt-dlp", "2025.01.01")
	if _, err := manager.Install(ctx, "yt-dlp", "2025.01.01"); err != nil {
		t.Fatalf("install previous yt-dlp: %v", err)
	}
	if err := manager.Pin(ctx, "yt-dlp", "2026.12.12"); err != nil {
		t.Fatalf("pin yt-dlp: %v", err)
	}
	if err := manager.Activate(ctx, "yt-dlp", "2025.01.01"); !errors.Is(err, ErrPinned) {
		t.Fatalf("activate while pinned error = %v, want ErrPinned", err)
	}
	if err := manager.Rollback(ctx, "yt-dlp"); !errors.Is(err, ErrPinned) {
		t.Fatalf("rollback while pinned error = %v, want ErrPinned", err)
	}
	if err := manager.Unpin(ctx, "yt-dlp"); err != nil {
		t.Fatalf("unpin: %v", err)
	}
	if err := manager.Activate(ctx, "yt-dlp", "2025.01.01"); err != nil {
		t.Fatalf("activate old version: %v", err)
	}
	status, err := manager.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	yt := findTool(t, status, "yt-dlp")
	if yt.ActiveVersion != "2025.01.01" || yt.PreviousVersion != "2026.12.12" || len(yt.Installed) != 2 {
		t.Fatalf("yt-dlp status = %+v", yt)
	}
	if err := manager.Rollback(ctx, "yt-dlp"); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	status, _ = manager.Status(ctx)
	yt = findTool(t, status, "yt-dlp")
	if yt.ActiveVersion != "2026.12.12" || yt.PreviousVersion != "2025.01.01" {
		t.Fatalf("status after rollback = %+v", yt)
	}
	if yt.ActiveSource != "managed" {
		t.Fatalf("active source = %q", yt.ActiveSource)
	}

	status, err = manager.CheckUpdates(ctx)
	if err != nil {
		t.Fatalf("check updates: %v", err)
	}
	yt = findTool(t, status, "yt-dlp")
	quick := findTool(t, status, "quickjs")
	if yt.LatestVersion != "2026.12.12" || quick.LatestVersion != "v0.18.0" || yt.LatestCheckedAt == "" {
		t.Fatalf("latest info yt=%+v quickjs=%+v", yt, quick)
	}

	quickInstalled, err := manager.Install(ctx, "quickjs", "latest")
	if err != nil {
		t.Fatalf("install quickjs: %v", err)
	}
	if quickInstalled.Version != "v0.18.0" {
		t.Fatalf("quickjs installed = %+v", quickInstalled)
	}
	if err := manager.Activate(ctx, "quickjs", "v0.18.0"); err != nil {
		t.Fatalf("activate quickjs: %v", err)
	}
	if got := manager.ActiveExecutable("quickjs"); !strings.HasSuffix(got, filepath.Join("v0.18.0", "qjs")) {
		t.Fatalf("quickjs active = %q", got)
	}

	doctor := manager.Doctor(ctx)
	for _, name := range []string{"yt-dlp", "quickjs"} {
		found := false
		for _, diagnostic := range doctor.Tools {
			if diagnostic.Tool == name && diagnostic.OK && diagnostic.Source == "managed" {
				found = true
			}
		}
		if !found {
			t.Fatalf("doctor missing healthy managed %s: %+v", name, doctor.Tools)
		}
	}
}

func TestMaybeAutoUpdateInstallsAndActivatesLatest(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	manager := env.manager
	if err := manager.SetAutoUpdate(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := manager.MaybeAutoUpdate(ctx); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"yt-dlp", "quickjs"} {
		tool := findTool(t, status, name)
		if tool.ActiveVersion == "" || tool.ActiveVersion != tool.LatestVersion {
			t.Fatalf("tool %s active=%q latest=%q", name, tool.ActiveVersion, tool.LatestVersion)
		}
	}
}

func TestMaybeAutoUpdateRespectsPin(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	manager := env.manager
	if _, err := manager.Install(ctx, "yt-dlp", ""); err != nil {
		t.Fatal(err)
	}
	if err := manager.Activate(ctx, "yt-dlp", "2026.12.12"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Pin(ctx, "yt-dlp", "2026.12.12"); err != nil {
		t.Fatal(err)
	}
	spec, _ := managedSpec("yt-dlp")
	newer := env.addRelease(t, "yt-dlp", "2026.12.13")
	env.source.latest[spec.Repo] = newer
	if err := manager.SetAutoUpdate(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := manager.MaybeAutoUpdate(ctx); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tool := findTool(t, status, "yt-dlp")
	if tool.ActiveVersion != "2026.12.12" {
		t.Fatalf("pinned tool active = %q, want 2026.12.12", tool.ActiveVersion)
	}
}

func TestInstallPrunesOldVersions(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	manager := env.manager
	for _, version := range []string{"2026.11.0", "2026.11.1", "2026.11.2", "2026.11.3", "2026.11.4", "2026.11.5"} {
		env.addRelease(t, "yt-dlp", version)
		if _, err := manager.Install(ctx, "yt-dlp", version); err != nil {
			t.Fatalf("install %s: %v", version, err)
		}
	}
	status, err := manager.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tool := findTool(t, status, "yt-dlp")
	if len(tool.Installed) > maxToolVersions {
		t.Fatalf("installed versions = %d, want <= %d", len(tool.Installed), maxToolVersions)
	}
}

func TestInstallRejectsBadDigestAndLeavesNoVersion(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	env.addReleaseWithDigest(t, "yt-dlp", "2025.06.06", true)
	if _, err := env.manager.Install(ctx, "yt-dlp", "2025.06.06"); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("install error = %v, want SHA-256 mismatch", err)
	}
	if _, err := os.Stat(filepath.Join(env.root, "yt-dlp", "2025.06.06")); !os.IsNotExist(err) {
		t.Fatalf("bad version directory was left behind: %v", err)
	}
	status, err := env.manager.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if yt := findTool(t, status, "yt-dlp"); len(yt.Installed) != 0 || yt.ActiveVersion != "" {
		t.Fatalf("status after failed install = %+v", yt)
	}
}

func TestInstallRejectsNonAllowlistedHost(t *testing.T) {
	for _, platform := range []struct {
		os, arch, asset string
	}{
		{"darwin", "amd64", "yt-dlp_macos"},
		{"darwin", "arm64", "yt-dlp_macos"},
		{"linux", "amd64", "yt-dlp_linux"},
		{"linux", "arm64", "yt-dlp_linux_aarch64"},
	} {
		t.Run(platform.os+"/"+platform.arch, func(t *testing.T) {
			env := newToolchainTestEnv(t)
			env.manager.os, env.manager.arch = platform.os, platform.arch
			const version = "2025.07.07"
			env.source.tags["yt-dlp/yt-dlp"][version] = Release{
				Tag: version,
				Assets: []ReleaseAsset{{
					Name: platform.asset, URL: "https://not-allowlisted.invalid/yt-dlp",
					Digest: "sha256:" + strings.Repeat("a", 64), Size: 10,
				}},
			}
			if _, err := env.manager.Install(context.Background(), "yt-dlp", version); err == nil || !strings.Contains(err.Error(), "allowlisted") {
				t.Fatalf("host allowlist error = %v", err)
			}
		})
	}
}

func TestAssetNameForPlatforms(t *testing.T) {
	cases := []struct {
		tool, goos, goarch string
		wantAsset, wantBin string
		wantErr            bool
	}{
		{"yt-dlp", "darwin", "arm64", "yt-dlp_macos", "yt-dlp", false},
		{"yt-dlp", "linux", "amd64", "yt-dlp_linux", "yt-dlp", false},
		{"yt-dlp", "linux", "arm64", "yt-dlp_linux_aarch64", "yt-dlp", false},
		{"quickjs", "darwin", "arm64", "qjs-darwin-arm64", "qjs", false},
		{"quickjs", "linux", "amd64", "qjs-linux-x86_64", "qjs", false},
		{"quickjs", "linux", "arm64", "qjs-linux-aarch64", "qjs", false},
		{"yt-dlp", "plan9", "mips", "", "", true},
		{"unknown", "linux", "amd64", "", "", true},
	}
	for _, tc := range cases {
		asset, binary, err := assetNameFor(tc.tool, tc.goos, tc.goarch)
		if (err != nil) != tc.wantErr || asset != tc.wantAsset || binary != tc.wantBin {
			t.Errorf("assetNameFor(%q,%q,%q) = %q,%q,%v want %q,%q,err=%v",
				tc.tool, tc.goos, tc.goarch, asset, binary, err, tc.wantAsset, tc.wantBin, tc.wantErr)
		}
	}
}

func TestCheckUpdatesFailsCleanlyWhenReleaseSourceFails(t *testing.T) {
	env := newToolchainTestEnv(t)
	delete(env.source.latest, "yt-dlp/yt-dlp")
	if _, err := env.manager.CheckUpdates(context.Background()); !errors.Is(err, ErrVersionNotFound) {
		t.Fatalf("check updates error = %v, want ErrVersionNotFound", err)
	}
}

func TestProbeVersionQuickJSHelpCanExitNonZero(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qjs")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo \"unknown option\"; exit 1; fi\necho \"QuickJS version 2026-06-04\"\nexit 1\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Skipf("cannot create shell script on this platform: %v", err)
	}
	version, err := probeVersion(context.Background(), "quickjs", path)
	if err != nil {
		t.Fatalf("probeVersion: %v", err)
	}
	if !strings.Contains(version, "QuickJS") {
		t.Fatalf("version = %q", version)
	}
}

func TestProbeVersionRejectsFailedYtDlpOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yt-dlp")
	script := "#!/bin/sh\necho \"ERROR: this is not a version\"\nexit 1\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Skipf("cannot create shell script on this platform: %v", err)
	}
	if _, err := probeVersion(context.Background(), "yt-dlp", path); err == nil {
		t.Fatal("failed yt-dlp probe was accepted")
	}
}

func TestSnapshotKeepsActiveVersionFromPruningUntilRelease(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := t.Context()
	m := env.manager
	const oldVersion = "2026.10.0"
	env.addRelease(t, "yt-dlp", oldVersion)
	for _, tool := range []struct{ name, version string }{{"yt-dlp", oldVersion}, {"quickjs", "v0.18.0"}} {
		if _, err := m.Install(ctx, tool.name, tool.version); err != nil {
			t.Fatal(err)
		}
		if err := m.Activate(ctx, tool.name, tool.version); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := m.AcquireSnapshot()
	defer snapshot.Release()
	old := snapshot.Path("yt-dlp")
	for i := 1; i <= 7; i++ {
		version := fmt.Sprintf("2026.12.%d", i)
		env.addRelease(t, "yt-dlp", version)
		if _, err := m.Install(ctx, "yt-dlp", version); err != nil {
			t.Fatal(err)
		}
		if err := m.Activate(ctx, "yt-dlp", version); err != nil {
			t.Fatal(err)
		}
	}
	next := m.AcquireSnapshot()
	defer next.Release()
	if old == "" || next.Path("yt-dlp") == old || snapshot.Path("yt-dlp") != old {
		t.Fatalf("snapshot old = %q, live = %q", old, next.Path("yt-dlp"))
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("leased version got pruned: %v", err)
	}
	snapshot.Release()
	if err := m.pruneVersions("yt-dlp", maxToolVersions); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("released version was not pruned: %v", err)
	}
}

func TestAutoUpdateDoesNotUndoARollback(t *testing.T) {
	env := newToolchainTestEnv(t)
	ctx := context.Background()
	manager := env.manager
	env.addRelease(t, "yt-dlp", "2025.01.01")
	for _, version := range []string{"2025.01.01", "2026.12.12"} {
		if _, err := manager.Install(ctx, "yt-dlp", version); err != nil {
			t.Fatal(err)
		}
		if err := manager.Activate(ctx, "yt-dlp", version); err != nil {
			t.Fatal(err)
		}
	}
	if err := manager.SetAutoUpdate(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := manager.Rollback(ctx, "yt-dlp"); err != nil {
		t.Fatal(err)
	}
	if err := manager.MaybeAutoUpdate(ctx); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if tool := findTool(t, status, "yt-dlp"); tool.ActiveVersion != "2025.01.01" || tool.PinnedVersion != "2025.01.01" {
		t.Fatalf("after rollback and update: active %q, pinned %q", tool.ActiveVersion, tool.PinnedVersion)
	}
	if err := manager.Unpin(ctx, "yt-dlp"); err != nil {
		t.Fatal(err)
	}
	if err := manager.MaybeAutoUpdate(ctx); err != nil {
		t.Fatal(err)
	}
	if status, err = manager.Status(ctx); err != nil || findTool(t, status, "yt-dlp").ActiveVersion != "2026.12.12" {
		t.Fatalf("updates did not resume after unpinning: %+v, %v", status, err)
	}
}
