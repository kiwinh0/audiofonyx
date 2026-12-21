package toolchain

import (
	"context"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type snapshotTool struct {
	name, path, source string
}

// Snapshot holds the executable paths selected for one acquisition attempt.
// Release its managed-version leases when the attempt ends.
type Snapshot struct {
	tools   []snapshotTool
	release func()
}

func (s Snapshot) Path(name string) string {
	for _, tool := range s.tools {
		if tool.name == name {
			return tool.path
		}
	}
	return ""
}

func (s Snapshot) Release() {
	if s.release != nil {
		s.release()
	}
}

func (s Snapshot) Doctor(ctx context.Context) DoctorReport {
	report := DoctorReport{CheckedAt: time.Now().UTC(), OK: true}
	for _, tool := range s.tools {
		d := ToolDiagnostic{Tool: tool.name, Path: tool.path, Source: tool.source}
		switch {
		case tool.path == "":
			d.Error = "not found in managed tools or PATH"
		default:
			version, err := probeVersion(ctx, tool.name, tool.path)
			if err == nil {
				d.OK, d.Version = true, version
			} else {
				d.Error = err.Error()
			}
		}
		report.OK = report.OK && d.OK
		report.Tools = append(report.Tools, d)
	}
	return report
}

func (m *Manager) AcquireSnapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	var tools []snapshotTool
	var leased []string
	for _, spec := range managedSpecs {
		tool := snapshotTool{name: spec.Name, source: "missing"}
		if version := m.active[spec.Name]; version != "" {
			if manifest, err := m.readManifest(spec.Name, version); err == nil {
				key := m.versionDir(spec.Name, version)
				tool.path, tool.source = filepath.Join(key, manifest.Binary), "managed"
				if m.leases == nil {
					m.leases = make(map[string]int)
				}
				m.leases[key]++
				leased = append(leased, key)
			}
		}
		if tool.path == "" {
			tool.path, tool.source = snapshotSystemExecutable(spec.Binary)
		}
		tools = append(tools, tool)
	}
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		path, source := snapshotSystemExecutable(name)
		tools = append(tools, snapshotTool{name: name, path: path, source: source})
	}

	var once sync.Once
	return Snapshot{tools: tools, release: func() {
		once.Do(func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			for _, key := range leased {
				m.leases[key]--
				if m.leases[key] == 0 {
					delete(m.leases, key)
				}
			}
		})
	}}
}

func snapshotSystemExecutable(binary string) (path, source string) {
	path, err := exec.LookPath(binary)
	if err != nil {
		return "", "missing"
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", "missing"
	}
	// Keep the real target, not a symlink an OS package manager may switch.
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", "missing"
	}
	return path, "system"
}
