package podcast

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Store persists podcast subscriptions and episodes.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type rowScanner interface {
	Scan(dest ...any) error
}

// episodeAvailable holds for a downloaded episode whose track is still in the
// library. Without it the episode reads as new, so it can be downloaded again.
const episodeAvailable = `(e.state = 'ready' AND EXISTS (
	SELECT 1 FROM tracks t WHERE t.id = e.track_id AND t.missing_at IS NULL))`

const podcastSelect = `
	SELECT p.id, p.feed_url, p.title, p.author, p.description, p.site_url, p.image_url,
	       p.last_checked_at, p.last_error, p.auto_download, p.created_at, p.updated_at,
	       (SELECT COUNT(*) FROM podcast_episodes e WHERE e.podcast_id = p.id),
	       (SELECT COUNT(*) FROM podcast_episodes e WHERE e.podcast_id = p.id AND ` + episodeAvailable + `)
	FROM podcasts p`

const episodeSelect = `
	SELECT e.id, e.podcast_id, e.guid, e.title, e.description, e.enclosure_url, e.mime_type, e.duration_ms,
	       e.published_at,
	       CASE WHEN e.state <> 'ready' OR ` + episodeAvailable + ` THEN e.state ELSE 'new' END,
	       CASE WHEN e.state <> 'ready' OR ` + episodeAvailable + ` THEN e.progress ELSE 0 END,
	       e.error, e.attempts,
	       CASE WHEN ` + episodeAvailable + ` THEN e.track_id ELSE '' END, e.file_path,
	       e.created_at, e.updated_at
	FROM podcast_episodes e`

// ListPodcasts returns subscriptions ordered by title with episode totals.
func (s *Store) ListPodcasts(ctx context.Context) ([]Podcast, error) {
	rows, err := s.db.QueryContext(ctx, podcastSelect+` ORDER BY lower(p.title), p.created_at`)
	if err != nil {
		return nil, fmt.Errorf("list podcasts: %w", err)
	}
	defer rows.Close()
	podcasts := []Podcast{}
	for rows.Next() {
		podcast, err := scanPodcast(rows)
		if err != nil {
			return nil, fmt.Errorf("scan podcast: %w", err)
		}
		podcasts = append(podcasts, podcast)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate podcasts: %w", err)
	}
	return podcasts, nil
}

// HomePreview returns up to four subscriptions, and at most one available
// downloaded episode per subscription. The optional Home view stays bounded.
func (s *Store) HomePreview(ctx context.Context, user string) (HomePreview, error) {
	out := HomePreview{Podcasts: []Podcast{}, ReadyEpisodes: map[string]HomeEpisode{}, NewEpisodes: []HomeEpisode{}}
	rows, err := s.db.QueryContext(ctx, podcastSelect+` ORDER BY lower(p.title), p.created_at, p.id LIMIT 4`)
	if err != nil {
		return out, fmt.Errorf("list home podcasts: %w", err)
	}
	for rows.Next() {
		subscription, err := scanPodcast(rows)
		if err != nil {
			rows.Close()
			return out, fmt.Errorf("scan home podcast: %w", err)
		}
		out.Podcasts = append(out.Podcasts, subscription)
	}
	rowErr := rows.Err()
	rows.Close()
	if rowErr != nil {
		return out, fmt.Errorf("iterate home podcasts: %w", rowErr)
	}
	if len(out.Podcasts) == 0 {
		return out, nil
	}
	args := make([]any, 0, len(out.Podcasts))
	placeholders := make([]string, 0, len(out.Podcasts))
	for _, subscription := range out.Podcasts {
		args = append(args, subscription.ID)
		placeholders = append(placeholders, "?")
	}
	rows, err = s.db.QueryContext(ctx, `
		SELECT e.id, e.podcast_id, e.title, e.track_id, e.duration_ms, e.published_at
		FROM podcast_episodes e
		WHERE e.id IN (
			SELECT (
				SELECT pe.id FROM podcast_episodes pe
				JOIN tracks t ON t.id = pe.track_id AND t.missing_at IS NULL
				WHERE pe.podcast_id = p.id AND pe.state = 'ready'
				ORDER BY COALESCE(pe.published_at, '') DESC, pe.created_at DESC, pe.id
				LIMIT 1
			)
			FROM podcasts p WHERE p.id IN (`+strings.Join(placeholders, ",")+`)
		)`, args...)
	if err != nil {
		return out, fmt.Errorf("list home podcast episodes: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var episode HomeEpisode
		if err := rows.Scan(&episode.ID, &episode.PodcastID, &episode.Title, &episode.TrackID, &episode.DurationMs, &episode.PublishedAt); err != nil {
			return out, fmt.Errorf("scan home podcast episode: %w", err)
		}
		out.ReadyEpisodes[episode.PodcastID] = episode
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("iterate home podcast episodes: %w", err)
	}
	if out.NewEpisodes, err = s.homeEpisodes(ctx, user, `COALESCE(h.completed, 0) = 0 AND COALESCE(h.position_ms, 0) = 0
		ORDER BY COALESCE(e.published_at, '') DESC, e.created_at DESC, e.id LIMIT 3`); err != nil {
		return out, err
	}
	started, err := s.homeEpisodes(ctx, user, `h.completed = 0 AND h.position_ms > 0
		AND (e.duration_ms <= 0 OR h.position_ms < e.duration_ms)
		ORDER BY h.updated_at DESC, e.id LIMIT 1`)
	if err != nil {
		return out, err
	}
	if len(started) > 0 {
		out.Started = &started[0]
	}
	return out, nil
}

// homeEpisodes lists downloaded episodes of every show with what one listener has heard of them.
func (s *Store) homeEpisodes(ctx context.Context, user, condition string) ([]HomeEpisode, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT e.id, e.podcast_id, e.title, e.track_id, e.duration_ms, e.published_at,
			p.title, p.image_url, COALESCE(h.position_ms, 0)
		FROM podcast_episodes e
		JOIN podcasts p ON p.id = e.podcast_id
		JOIN tracks t ON t.id = e.track_id AND t.missing_at IS NULL
		LEFT JOIN user_podcast_progress h ON h.episode_id = e.id AND h.user_id = ?
		WHERE e.state = 'ready' AND `+condition, user)
	if err != nil {
		return nil, fmt.Errorf("list home episodes: %w", err)
	}
	defer rows.Close()
	episodes := []HomeEpisode{}
	for rows.Next() {
		var episode HomeEpisode
		if err := rows.Scan(&episode.ID, &episode.PodcastID, &episode.Title, &episode.TrackID, &episode.DurationMs,
			&episode.PublishedAt, &episode.PodcastTitle, &episode.ImageURL, &episode.PositionMs); err != nil {
			return nil, fmt.Errorf("scan home episode: %w", err)
		}
		episodes = append(episodes, episode)
	}
	return episodes, rows.Err()
}

// GetPodcast returns one subscription with its episodes.
func (s *Store) GetPodcast(ctx context.Context, id string) (Detail, error) {
	podcast, err := scanPodcast(s.db.QueryRowContext(ctx, podcastSelect+` WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, fmt.Errorf("get podcast: %w", err)
	}
	episodes, err := s.Episodes(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Podcast: podcast, Episodes: episodes}, nil
}

// DeletePodcast removes a subscription and its episode rows. Already imported
// library tracks stay untouched. It refuses while an episode is queued,
// downloading or importing so the background worker never loses its owner.
func (s *Store) DeletePodcast(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM podcasts
		WHERE id = ? AND NOT EXISTS (
			SELECT 1 FROM podcast_episodes
			WHERE podcast_id = ? AND state IN ('queued', 'downloading', 'importing')
		)`, id, id)
	if err != nil {
		return fmt.Errorf("delete podcast: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted podcasts: %w", err)
	}
	if changed > 0 {
		return nil
	}
	var exists int
	err = s.db.QueryRowContext(ctx, `SELECT 1 FROM podcasts WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("look up podcast for delete: %w", err)
	}
	return ErrInvalidState
}

// Episodes returns the episodes of a podcast, newest first.
func (s *Store) Episodes(ctx context.Context, podcastID string) ([]Episode, error) {
	rows, err := s.db.QueryContext(ctx,
		episodeSelect+` WHERE podcast_id = ? ORDER BY COALESCE(published_at, '') DESC, created_at DESC`,
		podcastID,
	)
	if err != nil {
		return nil, fmt.Errorf("list podcast episodes: %w", err)
	}
	defer rows.Close()
	episodes := []Episode{}
	for rows.Next() {
		episode, err := scanEpisode(rows)
		if err != nil {
			return nil, fmt.Errorf("scan podcast episode: %w", err)
		}
		episodes = append(episodes, episode)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate podcast episodes: %w", err)
	}
	return episodes, nil
}

// GetEpisode returns one episode.
func (s *Store) GetEpisode(ctx context.Context, id string) (Episode, error) {
	episode, err := scanEpisode(s.db.QueryRowContext(ctx, episodeSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Episode{}, ErrNotFound
	}
	if err != nil {
		return Episode{}, fmt.Errorf("get podcast episode: %w", err)
	}
	return episode, nil
}

// CreateSubscription stores a new feed and its episodes. It returns
// ErrAlreadyExists when the feed URL is already subscribed.
func (s *Store) CreateSubscription(ctx context.Context, feedURL string, feed Feed) (Detail, error) {
	existing := ""
	err := s.db.QueryRowContext(ctx, `SELECT id FROM podcasts WHERE feed_url = ?`, feedURL).Scan(&existing)
	if err == nil {
		return Detail{}, ErrAlreadyExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Detail{}, fmt.Errorf("look up podcast feed: %w", err)
	}
	id, err := newID("pd_")
	if err != nil {
		return Detail{}, err
	}
	now := nowText()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Detail{}, fmt.Errorf("begin podcast subscription: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO podcasts (id, feed_url, title, author, description, site_url, image_url,
		                      last_checked_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?)`,
		id, feedURL, feed.Title, feed.Author, feed.Description, feed.SiteURL, feed.ImageURL,
		now, now, now,
	); err != nil {
		return Detail{}, fmt.Errorf("create podcast: %w", err)
	}
	for _, episode := range feed.Episodes {
		episodeID, err := newID("pe_")
		if err != nil {
			return Detail{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO podcast_episodes (id, podcast_id, guid, title, description, enclosure_url,
			                              mime_type, duration_ms, published_at, state, progress,
			                              error, attempts, track_id, file_path, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', 0, NULL, '', ?, ?)`,
			episodeID, id, episode.GUID, episode.Title, episode.Description, episode.EnclosureURL,
			episode.MimeType, episode.DurationMs, optionalTime(episode.PublishedAt), StateNew,
			now, now,
		); err != nil {
			return Detail{}, fmt.Errorf("create podcast episode: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Detail{}, fmt.Errorf("commit podcast subscription: %w", err)
	}
	return s.GetPodcast(ctx, id)
}

// RefreshFeed updates podcast metadata and upserts episodes by GUID. Download
// state, progress, attempts and track links survive a refresh. Episodes seen
// for the first time are queued when the subscription downloads automatically.
func (s *Store) RefreshFeed(ctx context.Context, podcastID string, feed Feed) (Detail, error) {
	now := nowText()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Detail{}, fmt.Errorf("begin podcast refresh: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `
		UPDATE podcasts SET title = ?, author = ?, description = ?, site_url = ?, image_url = ?,
		                    last_checked_at = ?, last_error = '', updated_at = ?
		WHERE id = ?`,
		feed.Title, feed.Author, feed.Description, feed.SiteURL, feed.ImageURL, now, now, podcastID,
	)
	if err != nil {
		return Detail{}, fmt.Errorf("refresh podcast: %w", err)
	}
	if changed, err := result.RowsAffected(); err == nil && changed == 0 {
		return Detail{}, ErrNotFound
	}
	var autoDownload bool
	if err := tx.QueryRowContext(ctx,
		`SELECT auto_download FROM podcasts WHERE id = ?`, podcastID).Scan(&autoDownload); err != nil {
		return Detail{}, fmt.Errorf("read podcast auto download: %w", err)
	}
	state, attempts := StateNew, 0
	if autoDownload {
		state, attempts = StateQueued, 1
	}
	for _, episode := range feed.Episodes {
		var existingID string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM podcast_episodes WHERE podcast_id = ? AND guid = ?`,
			podcastID, episode.GUID,
		).Scan(&existingID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			episodeID, idErr := newID("pe_")
			if idErr != nil {
				return Detail{}, idErr
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO podcast_episodes (id, podcast_id, guid, title, description, enclosure_url,
				                              mime_type, duration_ms, published_at, state, progress,
				                              error, attempts, track_id, file_path, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', ?, NULL, '', ?, ?)`,
				episodeID, podcastID, episode.GUID, episode.Title, episode.Description,
				episode.EnclosureURL, episode.MimeType, episode.DurationMs,
				optionalTime(episode.PublishedAt), state, attempts, now, now,
			); err != nil {
				return Detail{}, fmt.Errorf("insert refreshed episode: %w", err)
			}
		case err != nil:
			return Detail{}, fmt.Errorf("look up refreshed episode: %w", err)
		default:
			if _, err := tx.ExecContext(ctx, `
				UPDATE podcast_episodes SET title = ?, description = ?, enclosure_url = ?,
				                            mime_type = ?, duration_ms = ?, published_at = ?, updated_at = ?
				WHERE id = ?`,
				episode.Title, episode.Description, episode.EnclosureURL, episode.MimeType,
				episode.DurationMs, optionalTime(episode.PublishedAt), now, existingID,
			); err != nil {
				return Detail{}, fmt.Errorf("update refreshed episode: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Detail{}, fmt.Errorf("commit podcast refresh: %w", err)
	}
	return s.GetPodcast(ctx, podcastID)
}

// SetPodcastError records a failed feed refresh while preserving the episodes
// that were already known.
func (s *Store) SetPodcastError(ctx context.Context, podcastID, message string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE podcasts SET last_checked_at = ?, last_error = ?, updated_at = ? WHERE id = ?`,
		nowText(), truncate(message, 2000), nowText(), podcastID,
	)
	if err != nil {
		return fmt.Errorf("set podcast refresh error: %w", err)
	}
	if changed, err := result.RowsAffected(); err == nil && changed == 0 {
		return ErrNotFound
	}
	return nil
}

// SetAutoDownload toggles automatic queueing for one subscription and returns
// the updated podcast. It applies to episodes that RefreshFeed finds later.
func (s *Store) SetAutoDownload(ctx context.Context, podcastID string, enabled bool) (Podcast, error) {
	if _, err := s.GetPodcast(ctx, podcastID); err != nil {
		return Podcast{}, err
	}
	value := 0
	if enabled {
		value = 1
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE podcasts SET auto_download = ?, updated_at = ? WHERE id = ?`,
		value, nowText(), podcastID,
	); err != nil {
		return Podcast{}, fmt.Errorf("set podcast auto download: %w", err)
	}
	detail, err := s.GetPodcast(ctx, podcastID)
	if err != nil {
		return Podcast{}, err
	}
	return detail.Podcast, nil
}

// NextQueuedEpisode returns the oldest queued episode.
func (s *Store) NextQueuedEpisode(ctx context.Context) (Episode, error) {
	episode, err := scanEpisode(s.db.QueryRowContext(ctx,
		episodeSelect+` WHERE state = ? ORDER BY updated_at ASC LIMIT 1`, StateQueued,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return Episode{}, ErrNoQueued
	}
	if err != nil {
		return Episode{}, fmt.Errorf("next queued podcast episode: %w", err)
	}
	return episode, nil
}

// QueueEpisode marks a new or failed episode as queued for download.
func (s *Store) QueueEpisode(ctx context.Context, id string) (Episode, error) {
	episode, err := s.GetEpisode(ctx, id)
	if err != nil {
		return Episode{}, err
	}
	if episode.State != StateNew && episode.State != StateFailed {
		return Episode{}, ErrInvalidState
	}
	if _, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 0, error = '',
		                            attempts = attempts + 1, updated_at = ?
		WHERE id = ?`,
		StateQueued, nowText(), id,
	); err != nil {
		return Episode{}, fmt.Errorf("queue podcast episode: %w", err)
	}
	return s.GetEpisode(ctx, id)
}

// StartEpisode moves a queued episode into the downloading state.
func (s *Store) StartEpisode(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 0, error = '', updated_at = ?
		WHERE id = ? AND state = ?`,
		StateDownloading, nowText(), id, StateQueued,
	)
	if err != nil {
		return fmt.Errorf("start podcast episode: %w", err)
	}
	return nil
}

// SetEpisodeImporting marks a downloaded file as being verified and indexed.
func (s *Store) SetEpisodeImporting(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 1, updated_at = ? WHERE id = ?`,
		StateImporting, nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("mark podcast episode importing: %w", err)
	}
	return nil
}

// SetEpisodeProgress persists download progress for polling clients.
func (s *Store) SetEpisodeProgress(ctx context.Context, id string, progress float64) error {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE podcast_episodes SET progress = ?, updated_at = ? WHERE id = ?`,
		progress, nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("set podcast episode progress: %w", err)
	}
	return nil
}

// MarkEpisodeReady links the imported library track to the episode.
func (s *Store) MarkEpisodeReady(ctx context.Context, id, trackID, filePath string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 1, error = '', track_id = ?,
		                            file_path = ?, updated_at = ?
		WHERE id = ?`,
		StateReady, trackID, filePath, nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("mark podcast episode ready: %w", err)
	}
	return nil
}

// FailEpisode records a failed download/import attempt.
func (s *Store) FailEpisode(ctx context.Context, id, message string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 0, error = ?, updated_at = ?
		WHERE id = ?`,
		StateFailed, truncate(message, 2000), nowText(), id,
	)
	if err != nil {
		return fmt.Errorf("fail podcast episode: %w", err)
	}
	return nil
}

// RecoverInterrupted requeues episodes whose download was interrupted by a
// restart.
func (s *Store) RecoverInterrupted(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE podcast_episodes SET state = ?, progress = 0, updated_at = ?
		WHERE state IN (?, ?)`,
		StateQueued, nowText(), StateDownloading, StateImporting,
	)
	if err != nil {
		return 0, fmt.Errorf("recover podcast episodes: %w", err)
	}
	changed, _ := result.RowsAffected()
	return changed, nil
}

func scanPodcast(row rowScanner) (Podcast, error) {
	var podcast Podcast
	var lastChecked sql.NullString
	var autoDownload int
	var created, updated string
	if err := row.Scan(
		&podcast.ID, &podcast.FeedURL, &podcast.Title, &podcast.Author,
		&podcast.Description, &podcast.SiteURL, &podcast.ImageURL,
		&lastChecked, &podcast.LastError, &autoDownload, &created, &updated,
		&podcast.EpisodeCount, &podcast.ReadyCount,
	); err != nil {
		return Podcast{}, err
	}
	if lastChecked.Valid {
		if parsed, err := time.Parse(time.RFC3339Nano, lastChecked.String); err == nil {
			utc := parsed.UTC()
			podcast.LastCheckedAt = &utc
		}
	}
	podcast.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	podcast.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	podcast.AutoDownload = autoDownload != 0
	return podcast, nil
}

func scanEpisode(row rowScanner) (Episode, error) {
	var episode Episode
	var published sql.NullString
	var created, updated string
	if err := row.Scan(
		&episode.ID, &episode.PodcastID, &episode.GUID, &episode.Title, &episode.Description,
		&episode.EnclosureURL, &episode.MimeType, &episode.DurationMs, &published,
		&episode.State, &episode.Progress, &episode.Error, &episode.Attempts,
		&episode.TrackID, &episode.FilePath, &created, &updated,
	); err != nil {
		return Episode{}, err
	}
	if published.Valid {
		if parsed, err := time.Parse(time.RFC3339Nano, published.String); err == nil {
			utc := parsed.UTC()
			episode.PublishedAt = &utc
		}
	}
	episode.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	episode.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return episode, nil
}

func optionalTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func newID(prefix string) (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate podcast id: %w", err)
	}
	return prefix + hex.EncodeToString(buf[:]), nil
}

func nowText() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func truncate(value string, maximum int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= maximum {
		return value
	}
	return string(runes[:maximum]) + "…"
}
