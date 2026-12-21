// native-preflight describes a possible Linux installation. This dev helper
// never downloads/verifies a package, writes files or starts a service.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type environment struct {
	os, arch string
	systemd  bool
	hasTool  func(string) bool
}

type layout struct {
	Platform     string   `json:"platform"`
	Artifact     string   `json:"artifact_name"`
	Binary       string   `json:"binary"`
	Config       string   `json:"config"`
	Data         string   `json:"data"`
	ServiceUser  string   `json:"service_user"`
	Listen       string   `json:"listen"`
	ServiceMode  string   `json:"service_mode"`
	SystemdUnit  string   `json:"systemd_unit,omitempty"`
	MissingMedia []string `json:"missing_optional_media_tools"`
}

func main() {
	service := flag.String("service", "auto", "auto, systemd or manual (preflight only)")
	flag.Parse()
	if flag.NArg() != 0 {
		exit(errors.New("Esta comprobación no admite paquetes ni rutas de instalación."))
	}
	env := environment{os: runtime.GOOS, arch: runtime.GOARCH, hasTool: hasTool}
	if runtime.GOOS == "linux" {
		env.systemd = systemdPresent()
	}
	plan, err := preflight(env, *service)
	if err != nil {
		exit(err)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	if err := out.Encode(plan); err != nil {
		exit(err)
	}
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func preflight(env environment, mode string) (layout, error) {
	arch := ""
	switch env.arch {
	case "amd64", "x86_64":
		arch = "amd64"
	case "arm64", "aarch64":
		arch = "arm64"
	}
	if env.os != "linux" || arch == "" {
		return layout{}, fmt.Errorf("Plataforma no compatible: %s/%s. Audiofonyx Server requiere Linux AMD64 o ARM64.", env.os, env.arch)
	}
	switch mode {
	case "auto":
		mode = "manual"
		if env.systemd {
			mode = "systemd"
		}
	case "systemd":
		if !env.systemd {
			return layout{}, errors.New("No se detectó systemd activo. Repite con -service manual para preparar un inicio sin systemd.")
		}
	case "manual":
	default:
		return layout{}, errors.New("Modo de servicio no válido. Usa auto, systemd o manual.")
	}

	plan := layout{
		Platform: "linux/" + arch, Artifact: "audiofonyx-linux-" + arch + ".tar.gz",
		Binary: "/usr/local/bin/audiofonyx", Config: "/etc/audiofonyx/audiofonyx.env", Data: "/var/lib/audiofonyx",
		ServiceUser: "audiofonyx", Listen: "127.0.0.1:8080", ServiceMode: mode,
		MissingMedia: []string{},
	}
	if mode == "systemd" {
		plan.SystemdUnit = "/etc/systemd/system/audiofonyx.service"
	}
	for _, name := range []string{"ffmpeg", "ffprobe", "yt-dlp", "qjs"} {
		if !env.hasTool(name) {
			plan.MissingMedia = append(plan.MissingMedia, name)
		}
	}
	return plan, nil
}

func hasTool(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// A conservative hint only; no systemctl command is executed here.
func systemdPresent() bool {
	pid1, err := os.ReadFile("/proc/1/comm")
	if err != nil || strings.TrimSpace(string(pid1)) != "systemd" || !hasTool("systemctl") {
		return false
	}
	state, err := os.Stat("/run/systemd/system")
	return err == nil && state.IsDir()
}
