package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/settings"
)

// DirectoryKey is the settings key holding the JSON array of library folders.
const DirectoryKey = "library.directories"

// ErrNotDirectory means that a configured path points to a file.
var ErrNotDirectory = errors.New("path is not a directory")

// DirectoryKind determines how a folder is used. Both kinds are walked by the
// scanner; acquisitions import into music folders and podcast episodes into
// podcast folders.
type DirectoryKind string

const (
	DirectoryMusic    DirectoryKind = "music"
	DirectoryPodcasts DirectoryKind = "podcasts"
)

// Valid reports whether the kind is one of the supported folder types.
func (k DirectoryKind) Valid() bool {
	return k == DirectoryMusic || k == DirectoryPodcasts
}

// Directory is one configured root folder.
type Directory struct {
	Path      string        `json:"path"`
	Kind      DirectoryKind `json:"kind"`
	Automatic bool          `json:"automatic,omitempty"`
}

// DirectoryStore persists the folders that the scanner walks.
type DirectoryStore struct {
	settings *settings.Store
}

func NewDirectoryStore(s *settings.Store) *DirectoryStore {
	return &DirectoryStore{settings: s}
}

// Get returns the configured folders, always as a non-nil slice. Older
// installations stored a plain JSON array of paths; those are read as music
// folders so no migration step is required before the app is usable.
func (d *DirectoryStore) Get(ctx context.Context) ([]Directory, error) {
	raw, ok, err := d.settings.Get(ctx, DirectoryKey)
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return []Directory{}, nil
	}
	dirs, err := decodeDirectories(raw)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", DirectoryKey, err)
	}
	return dirs, nil
}

func decodeDirectories(raw string) ([]Directory, error) {
	var entries []Directory
	if err := json.Unmarshal([]byte(raw), &entries); err == nil {
		if entries == nil {
			entries = []Directory{}
		}
		for i := range entries {
			if entries[i].Kind == "" {
				entries[i].Kind = DirectoryMusic
			}
			if !entries[i].Kind.Valid() {
				return nil, fmt.Errorf("directory %q has unknown kind %q", entries[i].Path, entries[i].Kind)
			}
		}
		return entries, nil
	}

	var legacy []string
	if err := json.Unmarshal([]byte(raw), &legacy); err != nil {
		return nil, err
	}
	entries = make([]Directory, 0, len(legacy))
	for _, path := range legacy {
		if strings.TrimSpace(path) == "" {
			continue
		}
		entries = append(entries, Directory{Path: path, Kind: DirectoryMusic})
	}
	return entries, nil
}

// Set validates, normalizes and stores the folder list. It returns the
// normalized list that was persisted.
func (d *DirectoryStore) Set(ctx context.Context, dirs []Directory) ([]Directory, error) {
	normalized, err := NormalizeDirectories(dirs)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("encode directories: %w", err)
	}
	if err := d.settings.Set(ctx, DirectoryKey, string(raw)); err != nil {
		return nil, err
	}
	return normalized, nil
}

// EnsureDefaults creates and registers the managed music and podcast folders.
// Existing user folders are kept; the generated folders are always present and
// flagged as automatic.
func (d *DirectoryStore) EnsureDefaults(ctx context.Context, dataDir string) ([]Directory, error) {
	entries, err := d.Get(ctx)
	if err != nil {
		return nil, err
	}
	absDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve data directory: %w", err)
	}
	defaults := []Directory{
		{Path: filepath.Join(absDataDir, "music"), Kind: DirectoryMusic},
		{Path: filepath.Join(absDataDir, "podcasts"), Kind: DirectoryPodcasts},
	}
	changed := false
	for _, def := range defaults {
		found := false
		for i := range entries {
			if entries[i].Kind == def.Kind && sameDirectory(entries[i].Path, def.Path) && !entries[i].Automatic {
				entries[i].Automatic = true
				changed = true
			}
			if entries[i].Kind == def.Kind && sameDirectory(entries[i].Path, def.Path) {
				found = true
			}
		}
		if found {
			continue
		}
		if err := ensureDirectory(def.Path); err != nil {
			return nil, fmt.Errorf("create default %s directory: %w", def.Kind, err)
		}
		entries = append(entries, Directory{Path: def.Path, Kind: def.Kind, Automatic: true})
		changed = true
	}
	for _, entry := range entries {
		if entry.Automatic {
			if err := ensureDirectory(entry.Path); err != nil {
				return nil, fmt.Errorf("create automatic %s directory: %w", entry.Kind, err)
			}
		}
	}
	if changed {
		return d.Set(ctx, entries)
	}
	return entries, nil
}

func sameDirectory(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return filepath.Clean(aa) == filepath.Clean(bb)
}

func ensureDirectory(path string) error {
	info, err := os.Stat(path)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%q is not a directory", path)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}
	return os.MkdirAll(path, 0o750)
}

// NormalizeDirectories makes paths absolute, checks that they exist and are
// directories, removes duplicates and preserves the caller's order. When the
// same path is supplied twice, the first entry wins.
func NormalizeDirectories(dirs []Directory) ([]Directory, error) {
	out := make([]Directory, 0, len(dirs))
	seen := make(map[string]struct{}, len(dirs))
	for _, data := range dirs {
		trimmed := strings.TrimSpace(data.Path)
		if trimmed == "" {
			continue
		}
		kind := data.Kind
		if kind == "" {
			kind = DirectoryMusic
		}
		if !kind.Valid() {
			return nil, fmt.Errorf("directory %q: unknown kind %q", trimmed, data.Kind)
		}
		abs, err := filepath.Abs(trimmed)
		if err != nil {
			return nil, fmt.Errorf("directory %q: %w", trimmed, err)
		}
		abs = filepath.Clean(abs)
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("directory %q: %w", trimmed, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("directory %q: %w", trimmed, ErrNotDirectory)
		}
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}
		out = append(out, Directory{Path: abs, Kind: kind, Automatic: data.Automatic})
	}
	return out, nil
}

// PathsForKind returns the configured paths for one folder kind.
func PathsForKind(dirs []Directory, kind DirectoryKind) []string {
	out := make([]string, 0, len(dirs))
	for _, entry := range dirs {
		if entry.Kind == kind {
			out = append(out, entry.Path)
		}
	}
	return out
}

// AllPaths returns every configured folder path, regardless of kind.
func AllPaths(dirs []Directory) []string {
	out := make([]string, 0, len(dirs))
	for _, entry := range dirs {
		out = append(out, entry.Path)
	}
	return out
}
