package acquisition

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/library"
)

// ErrRepairRunning means the covers are already being repaired.
var ErrRepairRunning = errors.New("acquisition: cover repair already running")

// CoverRepair is the progress of the last repair of the covers.
type CoverRepair struct {
	Running  bool `json:"running"`
	Total    int  `json:"total"`
	Done     int  `json:"done"`
	Repaired int  `json:"repaired"`
	Failed   int  `json:"failed"`
	// Joined counts the songs that went back to the album of their record.
	Joined int `json:"joined"`
}

type coverCandidate struct {
	path, hint, artist, album, title string
	downloaded                       bool
}

func (s *Store) coverCandidates(ctx context.Context) ([]coverCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.file_path, COALESCE(MAX(w.cover_url), ''), ar.name, al.title, t.title, COUNT(w.id) > 0
		FROM music_tracks t
		JOIN albums al ON al.id = t.album_id
		JOIN artists ar ON ar.id = al.artist_id
		LEFT JOIN wanted_tracks w ON w.track_id = t.id
		WHERE t.missing_at IS NULL AND t.has_cover = 1
		GROUP BY t.id`)
	if err != nil {
		return nil, fmt.Errorf("list covers: %w", err)
	}
	defer rows.Close()
	var out []coverCandidate
	for rows.Next() {
		var item coverCandidate
		if err := rows.Scan(&item.path, &item.hint, &item.artist, &item.album, &item.title, &item.downloaded); err != nil {
			return nil, fmt.Errorf("list covers: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// CoverRepairStatus reports the repair under way, or the last one.
func (m *Manager) CoverRepairStatus() CoverRepair {
	m.repairMu.Lock()
	defer m.repairMu.Unlock()
	return m.repair
}

// StartCoverRepair replaces, in the background, the video pictures of the
// files already in the library.
func (m *Manager) StartCoverRepair(ctx context.Context) (CoverRepair, error) {
	items, err := m.store.coverCandidates(ctx)
	if err != nil {
		return CoverRepair{}, err
	}
	m.repairMu.Lock()
	defer m.repairMu.Unlock()
	if m.repair.Running {
		return m.repair, ErrRepairRunning
	}
	run := m.runCtx
	if run == nil {
		run = context.WithoutCancel(ctx)
	}
	m.repair = CoverRepair{Running: true, Total: len(items)}
	go m.repairCovers(run, items)
	return m.repair, nil
}

func (m *Manager) repairCovers(ctx context.Context, items []coverCandidate) {
	defer func() {
		m.repairMu.Lock()
		m.repair.Running = false
		m.repairMu.Unlock()
	}()
	for _, item := range items {
		if ctx.Err() != nil {
			return
		}
		repaired, err := m.repairCover(ctx, item)
		if err != nil {
			m.logger.Warn("repair cover", "path", item.path, "error", err)
		}
		m.repairMu.Lock()
		m.repair.Done++
		switch {
		case err != nil:
			m.repair.Failed++
		case repaired:
			m.repair.Repaired++
		}
		m.repairMu.Unlock()
	}
	// After the covers, because the sleeve is what tells one record from another.
	m.joinRecords(ctx)
}

// repairCover replaces the picture of one file when it is that of a video.
func (m *Manager) repairCover(ctx context.Context, item coverCandidate) (bool, error) {
	if rewriteFormat(item.path) == "" {
		return false, nil
	}
	current, _, err := library.EmbeddedCover(item.path)
	if err != nil {
		return false, nil // No picture to repair.
	}
	width, height, ok := coverShape(current)
	// A file that was not downloaded here is touched only when its picture
	// has the exact shape of a video.
	if !ok || (!isOwnCrop(current) && (isSquare(width, height) || (!item.downloaded && !isVideoShape(width, height)))) {
		return false, nil
	}
	data := m.betterCover(ctx, item.artist, item.album, item.title, item.hint, current)
	if data == nil {
		return false, nil
	}
	staging := filepath.Join(m.dataDir, "staging")
	if err := os.MkdirAll(staging, 0o750); err != nil {
		return false, err
	}
	work, err := os.MkdirTemp(staging, "cover-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(work)
	cover, err := writeCover(work, data)
	if err != nil {
		return false, err
	}
	if err := m.rewriteTags(ctx, item.path, TagMetadata{CoverPath: cover}); err != nil {
		return false, err
	}
	return true, nil
}

// rewriteFormat is the container a file is rewritten in, empty for the kinds
// that are left alone.
func rewriteFormat(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".m4a":
		return "ipod"
	case ".mp3":
		return "mp3"
	}
	return ""
}

// rewriteTags changes the given tags of a file and keeps the others, through a
// copy that takes its place only after it has been checked.
func (m *Manager) rewriteTags(ctx context.Context, path string, tags TagMetadata) error {
	tags.KeepTags, tags.Format = true, rewriteFormat(path)
	before, err := os.Stat(path)
	if err != nil {
		return err
	}
	// Next to the file, so that the rename is atomic; a scan ignores the name.
	temp, err := os.CreateTemp(filepath.Dir(path), ".cover-*.part")
	if err != nil {
		return err
	}
	temp.Close()
	defer os.Remove(temp.Name()) // Gone already after the rename.
	if err := m.media.Tag(ctx, path, temp.Name(), tags); err != nil {
		return err
	}
	old, err := m.media.Probe(ctx, path)
	if err != nil {
		return err
	}
	written, err := m.media.Probe(ctx, temp.Name())
	if err != nil {
		return err
	}
	if difference := written.DurationMs - old.DurationMs; max(difference, -difference) > 1000 || written.Codec != old.Codec {
		return errors.New("the rewritten file does not match the original")
	}
	if err := os.Chmod(temp.Name(), before.Mode().Perm()); err != nil {
		return err
	}
	if now, err := os.Stat(path); err != nil || now.Size() != before.Size() || !now.ModTime().Equal(before.ModTime()) {
		return errors.New("the file changed while it was being repaired")
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return err
	}
	if m.scanner != nil {
		if _, err := m.scanner.IndexFile(ctx, path); err != nil {
			return err
		}
	}
	return nil
}

// isVideoShape reports the 16:9 of a video picture.
func isVideoShape(width, height int) bool {
	difference := width*9 - height*16
	return max(difference, -difference)*50 <= width*9
}
