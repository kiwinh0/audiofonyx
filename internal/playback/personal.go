package playback

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"
)

var (
	ErrConflict = errors.New("playback revision no longer current")
	ErrInvalid  = errors.New("invalid playback state")
	ErrNotFound = errors.New("podcast episode not found")
)

const (
	DefaultDevice = "default"
	maxDevices    = 32
	maxPosition   = int64(365 * 24 * time.Hour / time.Millisecond)
)

type State struct {
	DeviceID     string   `json:"device_id"`
	TrackIDs     []string `json:"track_ids"`
	CurrentID    string   `json:"current_id"`
	CurrentIndex *int     `json:"current_index"`
	NowPlayingID string   `json:"now_playing_id"`
	PositionMS   int64    `json:"position_ms"`
	Revision     int64    `json:"revision"`
	UpdatedAt    string   `json:"updated_at"`
}

type QueueUpdate struct {
	DeviceID     string   `json:"device_id"`
	TrackIDs     []string `json:"track_ids"`
	CurrentID    string   `json:"current_id"`
	CurrentIndex *int     `json:"current_index"`
	PositionMS   *int64   `json:"position_ms"`
	Revision     *int64   `json:"revision"`
}

type NowPlayingUpdate struct {
	DeviceID   string `json:"device_id"`
	TrackID    string `json:"track_id"`
	PositionMS *int64 `json:"position_ms"`
	Revision   *int64 `json:"revision"`
}

type EpisodeProgress struct {
	EpisodeID  string `json:"episode_id"`
	PositionMS int64  `json:"position_ms"`
	Completed  bool   `json:"completed"`
	Revision   int64  `json:"revision"`
	UpdatedAt  string `json:"updated_at"`
}

type EpisodeUpdate struct {
	PositionMS int64  `json:"position_ms"`
	Completed  bool   `json:"completed"`
	Revision   *int64 `json:"revision"`
}

func normalizeDevice(device string) (string, error) {
	if device == "" {
		return DefaultDevice, nil
	}
	if len(device) > 96 {
		return "", ErrInvalid
	}
	for _, c := range device {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return "", ErrInvalid
		}
	}
	return device, nil
}

func validPosition(position *int64) bool {
	return position == nil || *position >= 0 && *position <= maxPosition
}

func nextTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

type rowQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func ReadState(ctx context.Context, db rowQuery, user, device string) (State, error) {
	device, err := normalizeDevice(device)
	state := State{DeviceID: device, TrackIDs: []string{}}
	if err != nil {
		return state, err
	}
	var tracks string
	err = db.QueryRowContext(ctx, `
		SELECT track_ids, current_id, current_index, now_playing_id, position_ms, revision, updated_at
		FROM user_playback WHERE user_id = ? AND device_id = ?`, user, device).
		Scan(&tracks, &state.CurrentID, &state.CurrentIndex, &state.NowPlayingID, &state.PositionMS, &state.Revision, &state.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return state, nil
	}
	if err == nil {
		err = json.Unmarshal([]byte(tracks), &state.TrackIDs)
		if err == nil && state.CurrentIndex == nil {
			state.CurrentIndex = uniqueCurrentIndex(state.TrackIDs, state.CurrentID)
		}
	}
	return state, err
}

func uniqueCurrentIndex(ids []string, current string) *int {
	if current == "" {
		return nil
	}
	index := slices.Index(ids, current)
	if index < 0 || slices.Contains(ids[index+1:], current) {
		return nil
	}
	return &index
}

func validCurrentIndex(ids []string, current string, index *int) bool {
	return index != nil && *index >= 0 && *index < len(ids) && current != "" && ids[*index] == current
}

func sameCurrentIndex(a, b *int) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func UpdateQueue(ctx context.Context, db *sql.DB, user string, input QueueUpdate) (State, error) {
	return updateQueue(ctx, db, user, input, false)
}

func PublishQueue(ctx context.Context, db *sql.DB, user string, input QueueUpdate) (State, error) {
	if input.DeviceID == "" || input.Revision == nil || *input.Revision < 0 || input.PositionMS == nil ||
		(input.CurrentID != "" && input.CurrentIndex == nil) || (input.CurrentID == "" && *input.PositionMS != 0) {
		return State{}, ErrInvalid
	}
	return updateQueue(ctx, db, user, input, true)
}

func updateQueue(ctx context.Context, db *sql.DB, user string, input QueueUpdate, guarded bool) (State, error) {
	if len(input.TrackIDs) > 10000 || len(input.CurrentID) > 256 || !validPosition(input.PositionMS) {
		return State{}, ErrInvalid
	}
	for _, id := range input.TrackIDs {
		if id == "" || len(id) > 256 {
			return State{}, ErrInvalid
		}
	}
	if input.CurrentID != "" && !slices.Contains(input.TrackIDs, input.CurrentID) {
		return State{}, ErrInvalid
	}
	index := input.CurrentIndex
	if index != nil && !validCurrentIndex(input.TrackIDs, input.CurrentID, index) {
		return State{}, ErrInvalid
	}
	if index == nil {
		index = uniqueCurrentIndex(input.TrackIDs, input.CurrentID)
	}
	var verify []string
	if guarded {
		verify = append([]string{}, input.TrackIDs...)
	}
	return updateState(ctx, db, user, input.DeviceID, input.Revision, verify, func(state *State) {
		if guarded {
			state.NowPlayingID = ""
		}
		if state.CurrentID != input.CurrentID || !sameCurrentIndex(state.CurrentIndex, index) {
			state.PositionMS = 0
		}
		state.CurrentID = input.CurrentID
		state.CurrentIndex = index
		state.TrackIDs = append([]string{}, input.TrackIDs...)
		if input.PositionMS != nil {
			state.PositionMS = *input.PositionMS
		}
	})
}

func UpdateNowPlaying(ctx context.Context, db *sql.DB, user string, input NowPlayingUpdate) (State, error) {
	if len(input.TrackID) > 256 || !validPosition(input.PositionMS) {
		return State{}, ErrInvalid
	}
	return updateState(ctx, db, user, input.DeviceID, input.Revision, nil, func(state *State) {
		if state.NowPlayingID != input.TrackID && state.CurrentID != input.TrackID {
			state.PositionMS = 0
		}
		state.NowPlayingID = input.TrackID
		if input.PositionMS != nil {
			state.PositionMS = *input.PositionMS
		}
	})
}

func updateState(ctx context.Context, db *sql.DB, user, device string, expected *int64, verify []string, apply func(*State)) (State, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return State{}, err
	}
	defer func() { _ = tx.Rollback() }()
	state, err := ReadState(ctx, tx, user, device)
	if err != nil {
		return state, err
	}
	if expected != nil && *expected != state.Revision {
		return state, ErrConflict
	}
	if err := checkDeviceCapacity(ctx, tx, user, state); err != nil {
		return state, err
	}
	if verify != nil {
		if err := requireAvailableTracks(ctx, tx, verify); err != nil {
			return state, err
		}
	}
	apply(&state)
	return saveState(ctx, tx, user, state)
}

func checkDeviceCapacity(ctx context.Context, tx *sql.Tx, user string, state State) error {
	if state.Revision != 0 {
		return nil
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM user_playback WHERE user_id = ?`, user).Scan(&count); err != nil {
		return err
	}
	if count >= maxDevices {
		return ErrInvalid
	}
	return nil
}

func saveState(ctx context.Context, tx *sql.Tx, user string, state State) (State, error) {
	state.Revision++
	state.UpdatedAt = nextTimestamp()
	tracks, err := json.Marshal(state.TrackIDs)
	if err != nil {
		return state, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_playback (user_id, device_id, track_ids, current_id, current_index, now_playing_id, position_ms, revision, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, device_id) DO UPDATE SET track_ids = excluded.track_ids,
			current_id = excluded.current_id, current_index = excluded.current_index, now_playing_id = excluded.now_playing_id,
			position_ms = excluded.position_ms, revision = excluded.revision, updated_at = excluded.updated_at`,
		user, state.DeviceID, string(tracks), state.CurrentID, state.CurrentIndex, state.NowPlayingID, state.PositionMS, state.Revision, state.UpdatedAt)
	if err != nil {
		return state, err
	}
	return state, tx.Commit()
}

// ListEpisodes returns what this user has heard, the latest first.
func ListEpisodes(ctx context.Context, db *sql.DB, user string) ([]EpisodeProgress, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT episode_id, position_ms, completed, revision, updated_at
		FROM user_podcast_progress WHERE user_id = ?
		ORDER BY updated_at DESC, episode_id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []EpisodeProgress{}
	for rows.Next() {
		var row EpisodeProgress
		if err := rows.Scan(&row.EpisodeID, &row.PositionMS, &row.Completed, &row.Revision, &row.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func ReadEpisode(ctx context.Context, db rowQuery, user, episode string) (EpisodeProgress, error) {
	row := EpisodeProgress{EpisodeID: episode}
	err := db.QueryRowContext(ctx, `
		SELECT coalesce(p.position_ms, 0), coalesce(p.completed, 0), coalesce(p.revision, 0), coalesce(p.updated_at, '')
		FROM podcast_episodes e LEFT JOIN user_podcast_progress p ON e.id = p.episode_id AND p.user_id = ?
		WHERE e.id = ?`, user, episode).
		Scan(&row.PositionMS, &row.Completed, &row.Revision, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return row, ErrNotFound
	}
	return row, err
}

func UpdateEpisode(ctx context.Context, db *sql.DB, user, episode string, input EpisodeUpdate) (EpisodeProgress, error) {
	if !validPosition(&input.PositionMS) {
		return EpisodeProgress{}, ErrInvalid
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return EpisodeProgress{}, err
	}
	defer func() { _ = tx.Rollback() }()
	row, err := ReadEpisode(ctx, tx, user, episode)
	if err != nil {
		return row, err
	}
	if input.Revision != nil && *input.Revision != row.Revision {
		return row, ErrConflict
	}
	row.PositionMS, row.Completed = input.PositionMS, input.Completed
	row.Revision++
	row.UpdatedAt = nextTimestamp()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_podcast_progress (user_id, episode_id, position_ms, completed, revision, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, episode_id) DO UPDATE SET position_ms = excluded.position_ms,
			completed = excluded.completed, revision = excluded.revision, updated_at = excluded.updated_at`,
		user, row.EpisodeID, row.PositionMS, row.Completed, row.Revision, row.UpdatedAt)
	if err != nil {
		return row, err
	}
	return row, tx.Commit()
}
