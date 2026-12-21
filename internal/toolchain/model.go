// Package toolchain manages versioned media tool binaries under the data
// directory: download, SHA-256 verification, activation, pinning, rollback,
// doctor checks and updates.
package toolchain

import (
	"errors"
	"time"
)

var (
	ErrUnknownTool         = errors.New("toolchain: unknown tool")
	ErrUnsupportedPlatform = errors.New("toolchain: unsupported platform")
	ErrNoAsset             = errors.New("toolchain: no release asset for this platform")
	ErrVersionNotFound     = errors.New("toolchain: release version not found")
	ErrNotInstalled        = errors.New("toolchain: version not installed")
	ErrPinned              = errors.New("toolchain: tool is pinned to another version")
	ErrNoPrevious          = errors.New("toolchain: no previous version")
	ErrInvalidVersion      = errors.New("toolchain: invalid version")
)

// InstalledVersion is one version directory with its manifest metadata.
type InstalledVersion struct {
	Version     string    `json:"version"`
	Asset       string    `json:"asset"`
	SourceURL   string    `json:"source_url"`
	SHA256      string    `json:"sha256"`
	Size        int64     `json:"size"`
	InstalledAt time.Time `json:"installed_at"`
	Active      bool      `json:"active"`
	Pinned      bool      `json:"pinned"`
}

// ToolInfo is the API-facing state of one tool (managed or external baseline).
type ToolInfo struct {
	Name               string             `json:"name"`
	DisplayName        string             `json:"display_name"`
	Description        string             `json:"description"`
	Managed            bool               `json:"managed"`
	ActiveVersion      string             `json:"active_version,omitempty"`
	ActiveSource       string             `json:"active_source"` // managed | system | missing
	PinnedVersion      string             `json:"pinned_version,omitempty"`
	PreviousVersion    string             `json:"previous_version,omitempty"`
	RecommendedVersion string             `json:"recommended_version,omitempty"`
	LatestVersion      string             `json:"latest_version,omitempty"`
	LatestCheckedAt    string             `json:"latest_checked_at,omitempty"`
	SystemPath         string             `json:"system_path,omitempty"`
	Installed          []InstalledVersion `json:"installed"`
	BinaryName         string             `json:"binary_name,omitempty"`
	Repository         string             `json:"repository,omitempty"`
}

// Status is the complete toolchain view returned by GET /api/v1/tools.
type Status struct {
	Tools []ToolInfo `json:"tools"`
}

// ToolDiagnostic is one entry of the doctor report.
type ToolDiagnostic struct {
	Tool    string `json:"tool"`
	OK      bool   `json:"ok"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
	Source  string `json:"source"` // managed | system | missing
	Error   string `json:"error,omitempty"`
}

// DoctorReport is returned by GET /api/v1/tools/doctor.
type DoctorReport struct {
	CheckedAt time.Time        `json:"checked_at"`
	OK        bool             `json:"ok"`
	Tools     []ToolDiagnostic `json:"tools"`
}
