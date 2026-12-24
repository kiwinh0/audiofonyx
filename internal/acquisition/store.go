package acquisition

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Store persists wanted items, candidates and events in SQLite.
type Store struct {
	db *sql.DB
}

const wantedColumns = `
	id, source_url, title, artist, album, duration_ms, state, progress,
	error, COALESCE(track_id, ''), attempts, next_attempt_at, created_at, updated_at,
	tool_versions, musicbrainz_recording_id, musicbrainz_release_id,
	musicbrainz_release_group_id, musicbrainz_artist_id,
	EXISTS (SELECT 1 FROM acquisition_imports WHERE wanted_id = wanted_tracks.id),
	COALESCE((SELECT provider FROM acquisition_candidates
		WHERE wanted_id = wanted_tracks.id AND accepted = 1 ORDER BY score DESC, id LIMIT 1), ''),
	cover_url,
	COALESCE(NULLIF(year, ''), (SELECT year FROM tracks WHERE id = wanted_tracks.track_id), ''),
	COALESCE((SELECT codec FROM tracks WHERE id = wanted_tracks.track_id), ''),
	COALESCE((SELECT bitrate FROM tracks WHERE id = wanted_tracks.track_id), 0),
	COALESCE((SELECT file_size FROM tracks WHERE id = wanted_tracks.track_id), 0),
	album_artist`

// pausedKey is the setting that keeps the queue from starting another song.
const pausedKey = "acquisition.paused"

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Create validates an input and inserts a new queued wanted item.
func (s *Store) Create(ctx context.Context, input Input) (Wanted, error) {
	input, err := normalizeInput(input)
	if err != nil {
		return Wanted{}, err
	}
	id, err := newWantedID()
	if err != nil {
		return Wanted{}, err
	}
	if err = insertWanted(ctx, s.db, id, input, nowText()); err != nil {
		return Wanted{}, err
	}
	return s.Get(ctx, id)
}

func normalizeInput(input Input) (Input, error) {
	input.SourceURL = strings.TrimSpace(input.SourceURL)
	input.Title = strings.TrimSpace(input.Title)
	input.Artist = strings.TrimSpace(input.Artist)
	input.Album = strings.TrimSpace(input.Album)
	input.AlbumArtist = strings.TrimSpace(input.AlbumArtist)
	if input.DurationMs < 0 {
		input.DurationMs = 0
	}
	// These two only decorate the list, so a wrong one is dropped, not refused.
	if !isCatalogCover(input.CoverURL) {
		input.CoverURL = ""
	}
	if !isYear(input.Year) {
		input.Year = ""
	}
	if input.SourceURL != "" {
		if !isCredentialFreeMediaURL(input.SourceURL) {
			return Input{}, fmt.Errorf("%w: source_url must be an http(s) URL without embedded credentials", ErrInvalidInput)
		}
	}
	if input.SourceURL == "" && input.Title == "" {
		return Input{}, fmt.Errorf("%w: provide a URL or at least a title", ErrInvalidInput)
	}
	if input.Title == "" {
		input.Title = input.SourceURL
	}
	return input, nil
}

type wantedExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func insertWanted(ctx context.Context, exe wantedExecer, id string, input Input, created string) error {
	_, err := exe.ExecContext(ctx, `
		INSERT INTO wanted_tracks (
			id, source_url, title, artist, album, duration_ms, state, progress,
			error, attempts, created_at, updated_at,
			musicbrainz_recording_id, musicbrainz_release_id,
			musicbrainz_release_group_id, musicbrainz_artist_id, cover_url, year, album_artist
		) VALUES (?, ?, ?, ?, ?, ?, ?, 0, '', 0, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, input.SourceURL, input.Title, input.Artist, input.Album, input.DurationMs,
		StateQueued, created, created,
		input.MusicBrainzRecordingID, input.MusicBrainzReleaseID,
		input.MusicBrainzReleaseGroupID, input.MusicBrainzArtistID, input.CoverURL, input.Year, input.AlbumArtist,
	)
	if err != nil {
		return fmt.Errorf("create wanted track: %w", err)
	}
	return nil
}

// Get returns one wanted item.
func (s *Store) Get(ctx context.Context, id string) (Wanted, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+wantedColumns+`
		FROM wanted_tracks WHERE id = ?`, id)
	wanted, err := scanWanted(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Wanted{}, ErrNotFound
	}
	if err != nil {
		return Wanted{}, fmt.Errorf("get wanted track: %w", err)
	}
	return wanted, nil
}

// List returns wanted items, newest first.
func (s *Store) List(ctx context.Context, limit int) ([]Wanted, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.list(ctx, `
		SELECT `+wantedColumns+`
		FROM wanted_tracks
		ORDER BY created_at DESC
		LIMIT ?`, limit)
}

func (s *Store) list(ctx context.Context, query string, args ...any) ([]Wanted, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list wanted tracks: %w", err)
	}
	defer rows.Close()
	items := []Wanted{}
	for rows.Next() {
		wanted, err := scanWanted(rows)
		if err != nil {
			return nil, fmt.Errorf("scan wanted track: %w", err)
		}
		items = append(items, wanted)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wanted tracks: %w", err)
	}
	return items, nil
}

// ListByStatus returns the newest items of each status, up to limit of each: in
// progress, ready, failed and cancelled. A long list of one never hides another.
func (s *Store) ListByStatus(ctx context.Context, limit int) ([]Wanted, error) {
	return s.list(ctx, `
		SELECT `+wantedColumns+`
		FROM (
			SELECT *, ROW_NUMBER() OVER (
				PARTITION BY CASE WHEN state IN (?, ?, ?) THEN state ELSE '' END
				ORDER BY created_at DESC
			) AS place
			FROM wanted_tracks
		) AS wanted_tracks
		WHERE place <= ?
		ORDER BY created_at DESC`, StateReady, StateFailed, StateCancelled, limit)
}

// Detail returns a wanted item with its candidate decisions and state history.
func (s *Store) Detail(ctx context.Context, id string) (Detail, error) {
	wanted, err := s.Get(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	candidates, err := s.candidates(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	events, err := s.events(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Wanted: wanted, Candidates: candidates, Events: events}, nil
}

// Paused reports whether the queue is kept from starting another song.
func (s *Store) Paused(ctx context.Context) (bool, error) {
	var paused bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM settings WHERE key = ? AND value = 'true')`, pausedKey).Scan(&paused)
	if err != nil {
		return false, fmt.Errorf("read queue pause: %w", err)
	}
	return paused, nil
}

// SetPaused pauses or resumes the queue; it outlives a restart.
func (s *Store) SetPaused(ctx context.Context, paused bool) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		pausedKey, strconv.FormatBool(paused), nowText())
	if err != nil {
		return fmt.Errorf("set queue pause: %w", err)
	}
	return nil
}

// NextQueued returns the oldest queued item whose backoff has elapsed, and none
// while the queue is paused.
func (s *Store) NextQueued(ctx context.Context, nowUnix int64) (Wanted, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+wantedColumns+`
		FROM wanted_tracks
		WHERE state = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?)
			AND NOT EXISTS (SELECT 1 FROM settings WHERE key = ? AND value = 'true')
		ORDER BY created_at ASC
		LIMIT 1`, StateQueued, nowUnix, pausedKey)
	wanted, err := scanWanted(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Wanted{}, ErrNoQueued
	}
	if err != nil {
		return Wanted{}, fmt.Errorf("next queued job: %w", err)
	}
	return wanted, nil
}

// SetState transitions a wanted item to a non-terminal state. It returns
// ErrInvalidState if the item already finished, so a worker that has not
// noticed a cancellation yet cannot bring the item back.
func (s *Store) SetState(ctx context.Context, id, state string) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE wanted_tracks SET state = ?, updated_at = ? WHERE id = ? AND state NOT IN (?, ?, ?)`,
		state, nowText(), id, StateReady, StateFailed, StateCancelled,
	)
	if err != nil {
		return fmt.Errorf("set wanted state: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("set wanted state: %w", err)
	}
	if changed == 0 {
		return ErrInvalidState
	}
	return nil
}

// SetToolVersions records the active tool versions used by an acquisition
// attempt. It is written once per attempt before the pipeline starts.
func (s *Store) SetToolVersions(ctx context.Context, id, versions string) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE wanted_tracks SET tool_versions = ?, updated_at = ? WHERE id = ?`,
		versions, nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("set wanted tool versions: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("set wanted tool versions: %w", err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateMetadata stores resolved metadata (for example after looking up a URL).
func (s *Store) UpdateMetadata(ctx context.Context, id, title, artist, album string, durationMs int64) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET title = ?, artist = ?, album = ?, duration_ms = ?, updated_at = ?
		WHERE id = ?`,
		title, artist, album, max(durationMs, 0), nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("update wanted metadata: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetProgress stores a 0..1 progress value.
func (s *Store) SetProgress(ctx context.Context, id string, progress float64) error {
	progress = min(max(progress, 0), 1)
	_, err := s.db.ExecContext(ctx,
		`UPDATE wanted_tracks SET progress = ?, updated_at = ? WHERE id = ?`,
		progress, nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("set wanted progress: %w", err)
	}
	return nil
}

// AddEvent appends an audit-trail line.
func (s *Store) AddEvent(ctx context.Context, id, state, message string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO acquisition_events (wanted_id, state, message, created_at)
		VALUES (?, ?, ?, ?)`, id, state, message, nowText(),
	)
	if err != nil {
		return fmt.Errorf("add acquisition event: %w", err)
	}
	return nil
}

// ReplaceCandidates stores the candidate set of the latest search attempt.
func (s *Store) ReplaceCandidates(ctx context.Context, wantedID string, candidates []Candidate) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin candidates transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM acquisition_candidates WHERE wanted_id = ?`, wantedID); err != nil {
		return fmt.Errorf("clear candidates: %w", err)
	}
	now := nowText()
	for _, candidate := range candidates {
		reasons, err := json.Marshal(candidate.Reasons)
		if err != nil {
			return fmt.Errorf("encode candidate reasons: %w", err)
		}
		accepted := 0
		if candidate.Accepted {
			accepted = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO acquisition_candidates (
				wanted_id, provider, provider_id, url, title, artist, album, uploader,
				duration_ms, score, accepted, reasons, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			wantedID, candidate.Provider, candidate.ProviderID, candidate.URL, candidate.Title,
			candidate.Artist, candidate.Album, candidate.Uploader, candidate.DurationMs,
			candidate.Score, accepted, string(reasons), now,
		); err != nil {
			return fmt.Errorf("insert candidate: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit candidates: %w", err)
	}
	return nil
}

// MarkReady stores the imported track id and finishes the pipeline.
func (s *Store) MarkReady(ctx context.Context, id, trackID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET state = ?, progress = 1, error = '', track_id = ?, next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND state = ?`, StateReady, trackID, nowText(), id, StateImporting,
	)
	if err != nil {
		return fmt.Errorf("mark wanted ready: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		if err != nil {
			return err
		}
		return ErrInvalidState
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM acquisition_imports WHERE wanted_id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// RecordFailure either schedules a retry (nextAttemptAt != nil, state queued)
// or marks the item failed. attempts is the new total failure count.
func (s *Store) RecordFailure(ctx context.Context, id, message, state string, attempts int, nextAttemptAt *int64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET state = ?, error = ?, attempts = ?, progress = 0, next_attempt_at = ?, updated_at = ?
		WHERE id = ? AND attempts = ? AND state NOT IN (?, ?, ?)`,
		state, message, attempts, nextAttemptAt, nowText(), id, attempts-1, StateReady, StateFailed, StateCancelled,
	)
	if err != nil {
		return fmt.Errorf("record wanted failure: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrInvalidState
	}
	return nil
}

// Cancel marks a non-terminal item cancelled and returns whether it changed.
func (s *Store) Cancel(ctx context.Context, id string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET state = ?, progress = 0, error = '', next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND state NOT IN (?, ?, ?)
		AND NOT EXISTS (SELECT 1 FROM acquisition_imports WHERE wanted_id = wanted_tracks.id)`,
		StateCancelled, nowText(), id, StateReady, StateFailed, StateCancelled,
	)
	if err != nil {
		return false, fmt.Errorf("cancel wanted track: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// Retry resets a failed or cancelled item to queued.
func (s *Store) Retry(ctx context.Context, id string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET state = ?, progress = 0, error = '', attempts = 0, next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND state IN (?, ?)`,
		StateQueued, nowText(), id, StateFailed, StateCancelled,
	)
	if err != nil {
		return false, fmt.Errorf("retry wanted track: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RecoverInterrupted resets jobs that were in a pipeline stage when the
// process stopped back to queued. It is called once at startup.
func (s *Store) RecoverInterrupted(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE wanted_tracks
		SET state = ?, progress = 0, next_attempt_at = NULL, updated_at = ?
		WHERE state IN (?, ?, ?, ?, ?, ?)`,
		StateQueued, nowText(),
		StateResolving, StateSearching, StateDownloading, StateVerifying, StateTagging, StateImporting,
	)
	if err != nil {
		return 0, fmt.Errorf("recover interrupted jobs: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

type abandonedImport struct {
	id, taggedName, digest string
}

// Delete removes one terminal history item and returns only its abandoned import, if any.
func (s *Store) Delete(ctx context.Context, id string) (bool, []abandonedImport, error) {
	count, abandoned, err := s.deleteTerminal(ctx, id, "")
	return count > 0, abandoned, err
}

// ClearTerminal removes terminal history, or only what ended in state when it is not
// empty, and returns abandoned imports from that deletion.
func (s *Store) ClearTerminal(ctx context.Context, state string) (int64, []abandonedImport, error) {
	return s.deleteTerminal(ctx, "", state)
}

func (s *Store) deleteTerminal(ctx context.Context, id, state string) (int64, []abandonedImport, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()
	selectSQL := `SELECT w.id, i.staged_name, i.digest
		FROM wanted_tracks w JOIN acquisition_imports i ON i.wanted_id = w.id WHERE w.state = ?`
	deleteSQL := `DELETE FROM wanted_tracks WHERE state IN (?, ?, ?)`
	selectArgs := []any{StateFailed}
	deleteArgs := []any{StateReady, StateFailed, StateCancelled}
	if id != "" {
		selectSQL += " AND w.id = ?"
		deleteSQL += " AND id = ?"
		selectArgs = append(selectArgs, id)
		deleteArgs = append(deleteArgs, id)
	}
	if state != "" {
		selectSQL += " AND w.state = ?"
		deleteSQL += " AND state = ?"
		selectArgs = append(selectArgs, state)
		deleteArgs = append(deleteArgs, state)
	}
	rows, err := tx.QueryContext(ctx, selectSQL, selectArgs...)
	if err != nil {
		return 0, nil, fmt.Errorf("list abandoned imports: %w", err)
	}
	defer rows.Close()
	var abandoned []abandonedImport
	for rows.Next() {
		var item abandonedImport
		if err := rows.Scan(&item.id, &item.taggedName, &item.digest); err != nil {
			return 0, nil, err
		}
		abandoned = append(abandoned, item)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	if err := rows.Close(); err != nil {
		return 0, nil, err
	}
	result, err := tx.ExecContext(ctx, deleteSQL, deleteArgs...)
	if err != nil {
		return 0, nil, fmt.Errorf("delete wanted history: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, nil, err
	}
	if err := tx.Commit(); err != nil {
		return 0, nil, err
	}
	return count, abandoned, nil
}

func (s *Store) candidates(ctx context.Context, wantedID string) ([]Candidate, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, provider, provider_id, url, title, artist, album, uploader,
		       duration_ms, score, accepted, reasons, created_at
		FROM acquisition_candidates
		WHERE wanted_id = ?
		ORDER BY score DESC, id ASC`, wantedID)
	if err != nil {
		return nil, fmt.Errorf("list candidates: %w", err)
	}
	defer rows.Close()
	items := []Candidate{}
	for rows.Next() {
		var candidate Candidate
		var accepted int
		var reasons, created string
		if err := rows.Scan(
			&candidate.ID, &candidate.Provider, &candidate.ProviderID, &candidate.URL,
			&candidate.Title, &candidate.Artist, &candidate.Album, &candidate.Uploader,
			&candidate.DurationMs, &candidate.Score, &accepted, &reasons, &created,
		); err != nil {
			return nil, fmt.Errorf("scan candidate: %w", err)
		}
		candidate.Accepted = accepted != 0
		if err := json.Unmarshal([]byte(reasons), &candidate.Reasons); err != nil {
			return nil, fmt.Errorf("decode candidate reasons: %w", err)
		}
		if candidate.Reasons == nil {
			candidate.Reasons = []string{}
		}
		candidate.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		items = append(items, candidate)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidates: %w", err)
	}
	return items, nil
}

func (s *Store) events(ctx context.Context, wantedID string) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, state, message, created_at
		FROM acquisition_events
		WHERE wanted_id = ?
		ORDER BY id ASC`, wantedID)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()
	items := []Event{}
	for rows.Next() {
		var event Event
		var created string
		if err := rows.Scan(&event.ID, &event.State, &event.Message, &created); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		event.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		if event.Timing = decodeTiming(event.Message); event.Timing != nil {
			event.Message = timingMessage(event.Timing)
		}
		items = append(items, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}
	return items, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanWanted(row rowScanner) (Wanted, error) {
	var wanted Wanted
	var nextAttempt sql.NullInt64
	var created, updated string
	err := row.Scan(
		&wanted.ID, &wanted.SourceURL, &wanted.Title, &wanted.Artist, &wanted.Album,
		&wanted.DurationMs, &wanted.State, &wanted.Progress, &wanted.Error, &wanted.TrackID,
		&wanted.Attempts, &nextAttempt, &created, &updated, &wanted.ToolVersions,
		&wanted.MusicBrainzRecordingID, &wanted.MusicBrainzReleaseID,
		&wanted.MusicBrainzReleaseGroupID, &wanted.MusicBrainzArtistID, &wanted.ImportPending,
		&wanted.Source, &wanted.CoverURL, &wanted.Year, &wanted.Codec, &wanted.Bitrate, &wanted.SizeBytes, &wanted.AlbumArtist,
	)
	if err != nil {
		return Wanted{}, err
	}
	if nextAttempt.Valid {
		value := nextAttempt.Int64
		wanted.NextAttemptAt = &value
	}
	wanted.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	wanted.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return wanted, nil
}

func newWantedID() (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate wanted id: %w", err)
	}
	return "wt_" + hex.EncodeToString(buf[:]), nil
}

func nowText() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

// isCatalogCover accepts only the image hosts of the catalogues, because every
// administrator's browser loads the address.
func isCatalogCover(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "coverartarchive.org" || strings.HasSuffix(host, ".dzcdn.net")
}

func isYear(value string) bool {
	if len(value) != 4 {
		return false
	}
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

// The public acquisition flows do not accept secrets in the URL. This shape
// check does not change support for intentionally supplied local media origins.
func isCredentialFreeMediaURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Hostname() != "" && parsed.User == nil
}
