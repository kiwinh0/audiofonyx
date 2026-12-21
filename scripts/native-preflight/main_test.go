package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNativePreflightSelectsCanonicalLinuxArtifacts(t *testing.T) {
	for cpu, expected := range map[string]string{"amd64": "amd64", "x86_64": "amd64", "arm64": "arm64", "aarch64": "arm64"} {
		t.Run(cpu, func(t *testing.T) {
			env := environment{os: "linux", arch: cpu, hasTool: func(string) bool { return false }}
			plan, err := preflight(env, "auto")
			if err != nil || plan.Platform != "linux/"+expected || plan.Artifact != "audiofonyx-linux-"+expected+".tar.gz" {
				t.Fatalf("plan = %+v, error = %v", plan, err)
			}
			if plan.ServiceMode != "manual" || plan.SystemdUnit != "" || plan.ServiceUser != "audiofonyx" || plan.Listen != "127.0.0.1:8080" {
				t.Fatalf("unsafe or unexpected service plan: %+v", plan)
			}
			if len(plan.MissingMedia) != 4 {
				t.Fatalf("missing tools must be reported without failing preflight: %+v", plan)
			}
		})
	}
}

func TestUnsupportedPlatformStopsEvenBeforeCheckingTools(t *testing.T) {
	for _, platform := range []environment{{os: "darwin", arch: "arm64"}, {os: "linux", arch: "386"}, {os: "linux", arch: "riscv64"}} {
		platform.hasTool = func(name string) bool {
			t.Fatalf("looked up %s despite unsupported platform", name)
			return false
		}
		if _, err := preflight(platform, "auto"); err == nil || !strings.Contains(err.Error(), "Plataforma no compatible") {
			t.Fatalf("unsupported preflight %s/%s: %v", platform.os, platform.arch, err)
		}
	}
}

func TestSystemdIsOptionalAndExplicitModeIsHonored(t *testing.T) {
	env := environment{os: "linux", arch: "arm64", hasTool: func(name string) bool { return name == "ffprobe" }}
	if _, err := preflight(env, "systemd"); err == nil || !strings.Contains(err.Error(), "-service manual") {
		t.Fatalf("systemd requested without systemd: %v", err)
	}
	env.systemd = true
	for _, mode := range []string{"auto", "systemd", "manual"} {
		plan, err := preflight(env, mode)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "manual" && (plan.SystemdUnit != "" || plan.ServiceMode != "manual") {
			t.Fatalf("manual request unexpectedly uses systemd: %+v", plan)
		}
		if mode != "manual" && (plan.SystemdUnit != "/etc/systemd/system/audiofonyx.service" || plan.ServiceMode != "systemd") {
			t.Fatalf("systemd not selected: %+v", plan)
		}
		if !reflect.DeepEqual(plan.MissingMedia, []string{"ffmpeg", "yt-dlp", "qjs"}) {
			t.Fatalf("unexpected tool report: %v", plan.MissingMedia)
		}
	}
}

func TestPlannedLayoutSeparatesBundleConfigAndPersistentStateInFixture(t *testing.T) {
	env := environment{os: "linux", arch: "amd64", systemd: true, hasTool: func(string) bool { return true }}
	plan, err := preflight(env, "auto")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Binary != "/usr/local/bin/audiofonyx" || plan.Config != "/etc/audiofonyx/audiofonyx.env" || plan.Data != "/var/lib/audiofonyx" {
		t.Fatalf("unexpected layout: %+v", plan)
	}
	root := t.TempDir()
	markers := map[string]string{
		plan.Binary:                   "inert fixture – not a binary",
		plan.Config:                   "configured-by-fixture",
		plan.Data + "/audiofonyx.db":  "test database marker",
		plan.Data + "/music/tone.mp3": "test library marker",
		plan.SystemdUnit:              "inert fixture – not a unit",
	}
	for path, content := range markers {
		rel := strings.TrimPrefix(path, "/")
		if !filepath.IsLocal(rel) {
			t.Fatalf("nonlocal fixture path %q", path)
		}
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Repeating preflight with an existing layout never reads or changes its state.
	repeat, err := preflight(env, "auto")
	if err != nil || !reflect.DeepEqual(plan, repeat) {
		t.Fatalf("repeat plan = %+v, err = %v", repeat, err)
	}
	for path, want := range markers {
		data, err := os.ReadFile(filepath.Join(root, strings.TrimPrefix(path, "/")))
		if err != nil || string(data) != want {
			t.Fatalf("%s changed: %q, err=%v", path, data, err)
		}
	}
}
