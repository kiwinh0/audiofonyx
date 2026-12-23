package library

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ScanReport is the outcome of one library scan.
type ScanReport struct {
	Found     int `json:"found"`
	Added     int `json:"added"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Missing   int `json:"missing"`
	Failed    int `json:"failed"`
	// EmptyFolders lists configured roots that had tracks and now hold nothing.
	EmptyFolders []string `json:"empty_folders,omitempty"`
}

// Scanner walks the configured folders and keeps the catalogue in sync.
// Scans must not run concurrently; ScanManager enforces that in the app.
type Scanner struct {
	db            *sql.DB
	inspector     Inspector
	fingerprinter *Fingerprinter
}

func NewScanner(db *sql.DB, inspector Inspector) *Scanner {
	return &Scanner{db: db, inspector: inspector}
}

// SetFingerprinter attaches an optional Chromaprint fingerprinter. When nil or
// when fpcalc is unavailable, fingerprints are skipped.
func (s *Scanner) SetFingerprinter(fingerprinter *Fingerprinter) {
	s.fingerprinter = fingerprinter
}

func (s *Scanner) computeFingerprint(ctx context.Context, path string) string {
	if s.fingerprinter == nil || !s.fingerprinter.Available() {
		return ""
	}
	fingerprint, err := s.fingerprinter.Fingerprint(ctx, path)
	if err != nil {
		return ""
	}
	return fingerprint
}

// IndexFile indexes a single file (normally just imported from an acquisition
// job) and returns its track ID. It uses the same metadata and catalog rules
// as a full scan, so it is safe to call after a file was moved into a library
// folder.
// WithProber copies the scanner with a per-operation ffprobe override.
func (s *Scanner) WithProber(prober Prober) *Scanner {
	if _, ok := s.inspector.(LocalInspector); !ok {
		return s
	}
	copy := *s
	copy.inspector = LocalInspector{Prober: prober}
	return &copy
}

func (s *Scanner) IndexFile(ctx context.Context, path string) (string, error) {
	return s.indexFile(ctx, path, "")
}

// IndexPodcastFile marks the imported track before it becomes visible.
func (s *Scanner) IndexPodcastFile(ctx context.Context, path string) (string, error) {
	return s.indexFile(ctx, path, "podcast")
}

func (s *Scanner) indexFile(ctx context.Context, path, kind string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("stat imported file: %w", err)
	}
	var previous existingTrack
	err = s.db.QueryRowContext(ctx, `
		SELECT t.id, t.file_path, t.file_size, t.file_mtime, COALESCE(t.missing_at, ''), t.content_hash, t.fingerprint,
		       t.metadata_locked, t.title, ar.name, al.title, aar.name, t.year, t.genre, t.track_number, t.disc_number
		FROM tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		JOIN artists aar ON aar.id = al.artist_id
		WHERE t.file_path = ?`, path,
	).Scan(&previous.id, &previous.path, &previous.size, &previous.mtime, &previous.missingAt, &previous.hash,
		&previous.fingerprint, &previous.locked, &previous.title, &previous.artist, &previous.albumTitle,
		&previous.albumArtist, &previous.year, &previous.genre, &previous.trackNumber, &previous.discNumber)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("look up imported file: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		previous = existingTrack{}
	}
	metadata, err := s.inspector.Inspect(ctx, path)
	if err != nil {
		return "", fmt.Errorf("inspect imported file: %w", err)
	}
	previous.hash, err = fileContentHashContext(ctx, path)
	if err != nil {
		return "", fmt.Errorf("hash imported file: %w", err)
	}
	previous.fingerprint = s.computeFingerprint(ctx, path)
	previous.path = path
	previous.retagged = true
	// The file was put here on purpose, whatever was removed from this path before.
	if _, err := s.db.ExecContext(ctx, `DELETE FROM library_exclusions WHERE path = ?`, path); err != nil {
		return "", fmt.Errorf("clear library exclusion: %w", err)
	}
	trackID, _, err := s.persist(ctx, path, info.Size(), info.ModTime().UnixNano(), metadata, previous, kind, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return "", err
	}
	return trackID, nil
}

type existingTrack struct {
	id          string
	path        string
	size        int64
	mtime       int64
	missingAt   string
	hash        string
	fingerprint string
	mediaKind   string
	locked      bool
	title       string
	artist      string
	albumTitle  string
	albumArtist string
	year        string
	genre       string
	trackNumber int
	discNumber  int
	retagged    bool // the file may say something new about its artist and album
}

type persistOutcome int

const (
	outcomeAdded persistOutcome = iota
	outcomeUpdated
)

// Scan inspects all audio files under dirs, updates the catalogue and marks
// tracks whose files disappeared as missing. Per-file failures are counted
// and skipped; a failure to walk a configured root aborts the scan. Tracks in
// folders that could not be read, or in a root that is suddenly empty (usually
// an unmounted drive), are kept because their files are not known to be gone.
func (s *Scanner) Scan(ctx context.Context, dirs []string) (ScanReport, error) {
	directories := make([]Directory, 0, len(dirs))
	for _, path := range dirs {
		directories = append(directories, Directory{Path: path, Kind: DirectoryMusic})
	}
	return s.ScanDirectories(ctx, directories)
}

// ScanDirectories classifies files using their deepest configured directory.
func (s *Scanner) ScanDirectories(ctx context.Context, dirs []Directory) (ScanReport, error) {
	report := ScanReport{}
	now := time.Now().UTC().Format(time.RFC3339Nano)

	existing, err := s.loadExisting(ctx)
	if err != nil {
		return report, err
	}
	excluded, err := s.loadExclusions(ctx)
	if err != nil {
		return report, err
	}
	seen := make(map[string]struct{})
	pending := make([]pendingFile, 0)
	unreadable := make([]string, 0)
	emptyRoots := make([]string, 0)

	for _, directory := range dirs {
		root := directory.Path
		empty := true
		// The separator makes the walk enter a root that is itself a symbolic
		// link while paths stay under the configured one. Links to folders
		// inside it are not followed, because they can form loops.
		walkRoot := root + string(filepath.Separator)
		err := filepath.WalkDir(walkRoot, func(path string, entry fs.DirEntry, walkErr error) error {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			if walkErr != nil {
				if path == walkRoot {
					return walkErr
				}
				report.Failed++
				unreadable = append(unreadable, path)
				if entry != nil && entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if path != walkRoot && !strings.HasPrefix(entry.Name(), ".") {
				empty = false
			}
			if entry.IsDir() {
				if path != walkRoot && strings.HasPrefix(entry.Name(), ".") {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasPrefix(entry.Name(), ".") || !isAudioFile(path) {
				return nil
			}
			if _, skip := excluded[path]; skip {
				return nil
			}
			if _, duplicate := seen[path]; duplicate {
				return nil
			}
			seen[path] = struct{}{}
			report.Found++

			info, err := entry.Info()
			if err != nil {
				report.Failed++
				return nil
			}
			previous := previousOrZero(existing, path)
			kind := mediaKindForPath(path, dirs)
			if previous.id != "" && previous.missingAt == "" &&
				previous.size == info.Size() && previous.mtime == info.ModTime().UnixNano() {
				if previous.hash == "" {
					contentHash, hashErr := fileContentHash(path)
					if hashErr != nil {
						report.Failed++
						return nil
					}
					if _, updateErr := s.db.ExecContext(ctx,
						`UPDATE tracks SET content_hash = ? WHERE id = ?`, contentHash, previous.id,
					); updateErr != nil {
						report.Failed++
						return nil
					}
					previous.hash = contentHash
					existing[path] = previous
				}
				if previous.mediaKind != kind {
					if _, err := s.db.ExecContext(ctx, `UPDATE tracks SET media_kind = `+classifyTrackSQL+` WHERE id = ?`, kind, previous.id); err != nil {
						report.Failed++
						return nil
					}
				}
				report.Unchanged++
				return nil
			}
			pending = append(pending, pendingFile{
				path: path, size: info.Size(), mtime: info.ModTime().UnixNano(), previous: previous, kind: kind,
			})
			return nil
		})
		if err != nil {
			return report, fmt.Errorf("scan %q: %w", root, err)
		}
		if empty {
			emptyRoots = append(emptyRoots, root)
		}
	}

	results := s.inspectPending(ctx, pending)
	for index, item := range pending {
		result := results[index]
		if result.err != nil {
			report.Failed++
			continue
		}
		previous := item.previous
		if previous.id == "" {
			if moved, ok := takeMovedTrack(existing, result.hash, item.path); ok {
				previous = moved
			}
		}
		previous.retagged = previous.hash != result.hash
		previous.hash = result.hash
		previous.fingerprint = result.fingerprint
		previous.path = item.path
		_, outcome, err := s.persist(ctx, item.path, item.size, item.mtime, result.metadata, previous, item.kind, now)
		if err != nil {
			report.Failed++
			continue
		}
		if outcome == outcomeAdded {
			report.Added++
		} else {
			report.Updated++
		}
	}

	// Checked after moves are matched: a root emptied by moving its files to
	// another library folder no longer owns any track.
	for _, root := range emptyRoots {
		if hasVisibleTrackUnder(existing, root) {
			report.EmptyFolders = append(report.EmptyFolders, root)
			unreadable = append(unreadable, root)
		}
	}

	missingIDs := make([]string, 0)
	for path, track := range existing {
		if _, ok := seen[path]; !ok && track.missingAt == "" && !underAny(path, unreadable) {
			missingIDs = append(missingIDs, track.id)
		}
	}
	if err := s.markMissing(ctx, missingIDs, now); err != nil {
		return report, err
	}
	report.Missing = len(missingIDs)
	if len(report.EmptyFolders) > 0 {
		return report, fmt.Errorf("%w: %s", ErrFolderEmpty, strings.Join(report.EmptyFolders, ", "))
	}
	return report, nil
}

func hasVisibleTrackUnder(existing map[string]existingTrack, root string) bool {
	for path, track := range existing {
		if track.missingAt == "" && isUnder(path, root) {
			return true
		}
	}
	return false
}

func underAny(path string, roots []string) bool {
	for _, root := range roots {
		if isUnder(path, root) {
			return true
		}
	}
	return false
}

// isUnder reports whether path is root itself or lies inside it.
func isUnder(path, root string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// A linked episode or known provenance is authoritative even after a move.
const classifyTrackSQL = `CASE WHEN EXISTS (SELECT 1 FROM podcast_episodes e WHERE e.track_id = tracks.id)
	OR EXISTS (SELECT 1 FROM track_sources p WHERE p.track_id = tracks.id AND p.provider = 'podcast')
	THEN 'podcast' ELSE ? END`

func defaultMediaKind(kind string) string {
	if kind == "podcast" {
		return kind
	}
	return "music"
}

func mediaKindForPath(path string, dirs []Directory) string {
	kind, depth := "music", -1
	for _, dir := range dirs {
		root := filepath.Clean(dir.Path)
		if len(root) <= depth {
			continue
		}
		if !isUnder(path, root) {
			continue
		}
		depth, kind = len(root), "music"
		if dir.Kind == DirectoryPodcasts {
			kind = "podcast"
		}
	}
	return kind
}

type pendingFile struct {
	path     string
	size     int64
	mtime    int64
	previous existingTrack
	kind     string
}

type inspectResult struct {
	metadata    AudioMetadata
	hash        string
	fingerprint string
	err         error
}

// inspectPending runs the expensive metadata inspection and content hashing
// across a worker pool. The shared catalogue state (existing map, seen set,
// SQLite writes) stays in the sequential Scan loop, so results are identical to
// the sequential scanner.
func (s *Scanner) inspectPending(ctx context.Context, pending []pendingFile) []inspectResult {
	results := make([]inspectResult, len(pending))
	if len(pending) == 0 {
		return results
	}
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	if workers > 8 {
		workers = 8
	}
	jobs := make(chan int)
	var wait sync.WaitGroup
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				metadata, err := s.inspector.Inspect(ctx, pending[index].path)
				var hash string
				if err == nil {
					hash, err = fileContentHash(pending[index].path)
				}
				fingerprint := ""
				if err == nil {
					fingerprint = s.computeFingerprint(ctx, pending[index].path)
				}
				results[index] = inspectResult{metadata: metadata, hash: hash, fingerprint: fingerprint, err: err}
			}
		}()
	}
	for index := range pending {
		jobs <- index
	}
	close(jobs)
	wait.Wait()
	return results
}

func previousOrZero(existing map[string]existingTrack, path string) existingTrack {
	if previous, ok := existing[path]; ok {
		return previous
	}
	return existingTrack{}
}

func (s *Scanner) loadExisting(ctx context.Context) (map[string]existingTrack, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.file_path, t.file_size, t.file_mtime, COALESCE(t.missing_at, ''), t.content_hash, t.fingerprint,
		       t.metadata_locked, t.title, ar.name, al.title, aar.name, t.year, t.genre, t.track_number, t.disc_number, t.media_kind
		FROM tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		JOIN artists aar ON aar.id = al.artist_id`)
	if err != nil {
		return nil, fmt.Errorf("load existing tracks: %w", err)
	}
	defer rows.Close()

	existing := make(map[string]existingTrack)
	for rows.Next() {
		var path string
		var track existingTrack
		if err := rows.Scan(&track.id, &path, &track.size, &track.mtime, &track.missingAt, &track.hash, &track.fingerprint,
			&track.locked, &track.title, &track.artist, &track.albumTitle, &track.albumArtist, &track.year, &track.genre,
			&track.trackNumber, &track.discNumber, &track.mediaKind); err != nil {
			return nil, fmt.Errorf("scan existing track: %w", err)
		}
		track.path = path
		existing[path] = track
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate existing tracks: %w", err)
	}
	return existing, nil
}

func (s *Scanner) loadExclusions(ctx context.Context) (map[string]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT path FROM library_exclusions`)
	if err != nil {
		return nil, fmt.Errorf("load library exclusions: %w", err)
	}
	defer rows.Close()
	excluded := make(map[string]struct{})
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, fmt.Errorf("scan library exclusion: %w", err)
		}
		excluded[path] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate library exclusions: %w", err)
	}
	return excluded, nil
}

func (s *Scanner) persist(
	ctx context.Context,
	path string,
	size, mtime int64,
	meta AudioMetadata,
	previous existingTrack,
	kind string,
	now string,
) (string, persistOutcome, error) {
	hasExisting := previous.id != ""
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", outcomeUpdated, fmt.Errorf("begin track transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if previous.locked {
		// Manual metadata edits win over the tags in the file.
		meta.Title = previous.title
		meta.Artist = previous.artist
		meta.Album = previous.albumTitle
		meta.AlbumArtist = previous.albumArtist
		meta.Year = previous.year
		meta.Genre = previous.genre
		meta.TrackNumber = previous.trackNumber
		meta.DiscNumber = previous.discNumber
	}

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = strings.TrimSpace(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	}
	if title == "" {
		title = "Unknown Title"
	}
	artistName := strings.TrimSpace(meta.Artist)
	if artistName == "" {
		artistName = UnknownArtist
	}
	albumArtistName := strings.TrimSpace(meta.AlbumArtist)
	if albumArtistName == "" {
		albumArtistName = artistName
	}
	albumTitle := strings.TrimSpace(meta.Album)
	if albumTitle == "" {
		albumTitle = UnknownAlbum
	}

	artistID, err := ensureArtist(ctx, tx, artistName, now)
	if err != nil {
		return "", outcomeUpdated, err
	}
	albumArtistID, err := ensureArtist(ctx, tx, albumArtistName, now)
	if err != nil {
		return "", outcomeUpdated, err
	}
	albumID, err := ensureAlbum(ctx, tx, albumArtistID, albumTitle, strings.TrimSpace(meta.Year), now)
	if err != nil {
		return "", outcomeUpdated, err
	}

	trackID := previous.id
	if !hasExisting {
		trackID, err = newTrackID()
		if err != nil {
			return "", outcomeUpdated, err
		}
	}

	trackNumber := max(meta.TrackNumber, 0)
	discNumber := max(meta.DiscNumber, 0)
	durationMs := max(meta.DurationMs, 0)
	bitrate := max(meta.Bitrate, 0)
	sampleRate := max(meta.SampleRate, 0)
	channels := max(meta.Channels, 0)
	hasCover := 0
	if meta.HasCover {
		hasCover = 1
	}

	if hasExisting {
		_, err = tx.ExecContext(ctx, `
			UPDATE tracks SET
				file_path = ?, file_size = ?, file_mtime = ?, content_hash = ?, title = ?,
				artist_id = ?, album_id = ?,
				track_number = ?, disc_number = ?, year = ?, genre = ?, duration_ms = ?, codec = ?,
				bitrate = ?, sample_rate = ?, channels = ?, has_cover = ?, fingerprint = ?, updated_at = ?, missing_at = NULL,
				media_kind = COALESCE(NULLIF(`+classifyTrackSQL+`, ''), media_kind)
			WHERE id = ?`,
			path, size, mtime, previous.hash, title, artistID, albumID,
			trackNumber, discNumber, strings.TrimSpace(meta.Year), strings.TrimSpace(meta.Genre), durationMs, meta.Codec,
			bitrate, sampleRate, channels, hasCover, previous.fingerprint, now, kind, trackID,
		)
		if err != nil {
			return "", outcomeUpdated, fmt.Errorf("update track %s: %w", trackID, err)
		}
		if previous.retagged && !previous.locked {
			if err := correctNames(ctx, tx, artistID, artistName, albumArtistID, albumArtistName,
				albumID, albumTitle, strings.TrimSpace(meta.Year)); err != nil {
				return "", outcomeUpdated, err
			}
		}
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO tracks (
				id, file_path, file_size, file_mtime, content_hash, title, artist_id, album_id,
				track_number, disc_number, year, genre, duration_ms, codec,
				bitrate, sample_rate, channels, has_cover, fingerprint, added_at, updated_at, media_kind
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			trackID, path, size, mtime, previous.hash, title, artistID, albumID,
			trackNumber, discNumber, strings.TrimSpace(meta.Year), strings.TrimSpace(meta.Genre), durationMs, meta.Codec,
			bitrate, sampleRate, channels, hasCover, previous.fingerprint, now, now, defaultMediaKind(kind),
		)
		if err != nil {
			return "", outcomeUpdated, fmt.Errorf("insert track %s: %w", trackID, err)
		}
	}

	// track_id is not indexed in the search table, so this delete reads all of
	// it. New tracks have no old row; skipping it keeps first scans linear.
	if hasExisting {
		if _, err := tx.ExecContext(ctx, `DELETE FROM tracks_fts WHERE track_id = ?`, trackID); err != nil {
			return "", outcomeUpdated, fmt.Errorf("delete old search row: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tracks_fts (track_id, title, artist, album) VALUES (?, ?, ?, ?)`,
		trackID, title, artistName, albumTitle,
	); err != nil {
		return "", outcomeUpdated, fmt.Errorf("insert search row: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", outcomeUpdated, fmt.Errorf("commit track: %w", err)
	}
	if hasExisting {
		return trackID, outcomeUpdated, nil
	}
	return trackID, outcomeAdded, nil
}

func ensureArtist(ctx context.Context, tx *sql.Tx, name, now string) (string, error) {
	key := normalizeKey(name)
	if key == "" {
		name = UnknownArtist
		key = normalizeKey(name)
	}
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM artists WHERE name_key = ?`, key).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("look up artist %q: %w", name, err)
	}
	id = "ar_" + shortHash(key)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO artists (id, name, name_key, created_at) VALUES (?, ?, ?, ?)`,
		id, name, key, now,
	); err != nil {
		return "", fmt.Errorf("insert artist %q: %w", name, err)
	}
	return id, nil
}

func ensureAlbum(ctx context.Context, tx *sql.Tx, artistID, title, year, now string) (string, error) {
	key := normalizeKey(title)
	if key == "" {
		title = UnknownAlbum
		key = normalizeKey(title)
	}
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM albums WHERE artist_id = ? AND title_key = ?`, artistID, key,
	).Scan(&id)
	if err == nil {
		if year != "" {
			if _, err := tx.ExecContext(ctx, `UPDATE albums SET year = ? WHERE id = ? AND year = ''`, year, id); err != nil {
				return "", fmt.Errorf("update album year: %w", err)
			}
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("look up album %q: %w", title, err)
	}
	id = "al_" + shortHash(artistID+"\x00"+key)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO albums (id, title, title_key, artist_id, year, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, title, key, artistID, year, now,
	); err != nil {
		return "", fmt.Errorf("insert album %q: %w", title, err)
	}
	return id, nil
}

// correctNames takes the spelling of an artist and album, and the album year,
// from a file whose tags changed. Tracks edited by hand keep what they show, and
// the year only changes once every track of the album agrees.
func correctNames(ctx context.Context, tx *sql.Tx, artistID, artist, albumArtistID, albumArtist, albumID, album, year string) error {
	const renameArtist = `
		UPDATE artists SET name = ? WHERE id = ? AND name <> ?
		AND NOT EXISTS (SELECT 1 FROM tracks WHERE artist_id = artists.id AND metadata_locked = 1)
		AND NOT EXISTS (SELECT 1 FROM albums JOIN tracks ON tracks.album_id = albums.id
			WHERE albums.artist_id = artists.id AND tracks.metadata_locked = 1)`
	if _, err := tx.ExecContext(ctx, renameArtist, artist, artistID, artist); err != nil {
		return fmt.Errorf("correct artist name: %w", err)
	}
	if _, err := tx.ExecContext(ctx, renameArtist, albumArtist, albumArtistID, albumArtist); err != nil {
		return fmt.Errorf("correct album artist name: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE albums SET title = ? WHERE id = ? AND title <> ?
		AND NOT EXISTS (SELECT 1 FROM tracks WHERE album_id = albums.id AND metadata_locked = 1)`,
		album, albumID, album); err != nil {
		return fmt.Errorf("correct album title: %w", err)
	}
	if year == "" {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE albums SET year = ? WHERE id = ? AND year <> ?
		AND NOT EXISTS (SELECT 1 FROM tracks WHERE album_id = albums.id AND missing_at IS NULL
			AND (metadata_locked = 1 OR year <> ?))`,
		year, albumID, year, year); err != nil {
		return fmt.Errorf("correct album year: %w", err)
	}
	return nil
}

func (s *Scanner) markMissing(ctx context.Context, ids []string, now string) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin missing transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx,
			`UPDATE tracks SET missing_at = ?, updated_at = ? WHERE id = ? AND missing_at IS NULL`,
			now, now, id,
		); err != nil {
			return fmt.Errorf("mark track %s missing: %w", id, err)
		}
	}
	// One pass over the search table for all tracks instead of one pass each.
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM tracks_fts WHERE track_id IN (SELECT id FROM tracks WHERE missing_at = ?)`, now,
	); err != nil {
		return fmt.Errorf("delete missing search rows: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit missing tracks: %w", err)
	}
	return nil
}

func newTrackID() (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate track id: %w", err)
	}
	return "tr_" + hex.EncodeToString(buf[:]), nil
}

// fileContentHash identifies the audio bytes independently of the path. It is
// computed for new/modified files and lazily backfilled for existing rows.
func fileContentHash(path string) (string, error) {
	return fileContentHashContext(context.Background(), path)
}

type hashReader struct {
	ctx context.Context
	in  io.Reader
}

func (r hashReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.in.Read(data)
}

func fileContentHashContext(ctx context.Context, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, hashReader{ctx, file}); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// takeMovedTrack reuses a catalogued track when its old file is gone and the
// same bytes appear at a new path. If the old path still exists, the file is a
// duplicate and gets its own row instead.
func takeMovedTrack(existing map[string]existingTrack, contentHash, newPath string) (existingTrack, bool) {
	for oldPath, track := range existing {
		if track.hash != contentHash || oldPath == newPath {
			continue
		}
		if _, err := os.Stat(oldPath); errors.Is(err, os.ErrNotExist) {
			delete(existing, oldPath)
			return track, true
		}
	}
	return existingTrack{}, false
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:8])
}

func isAudioFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".flac", ".m4a", ".aac", ".ogg", ".oga", ".opus", ".wav":
		return true
	default:
		return false
	}
}
