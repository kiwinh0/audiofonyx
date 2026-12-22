package playback

import (
	"context"
	"database/sql"
	"encoding/json"
)

type DeviceSnapshot struct {
	DeviceID      string `json:"device_id"`
	CurrentID     string `json:"current_id"`
	CurrentTitle  string `json:"current_title"`
	CurrentArtist string `json:"current_artist"`
	NowPlayingID  string `json:"now_playing_id"`
	PositionMS    int64  `json:"position_ms"`
	Revision      int64  `json:"revision"`
	UpdatedAt     string `json:"updated_at"`
	TrackCount    int    `json:"track_count"`
}

type DeviceCopy struct {
	SourceDeviceID      string `json:"source_device_id"`
	SourceRevision      int64  `json:"source_revision"`
	DestinationDeviceID string `json:"destination_device_id"`
	DestinationRevision *int64 `json:"destination_revision"`
}

// ListDevices exposes account-owned resumable snapshots without full queues.
func ListDevices(ctx context.Context, db *sql.DB, user string) ([]DeviceSnapshot, error) {
	out := []DeviceSnapshot{}
	rows, err := db.QueryContext(ctx, `
		SELECT up.device_id,up.current_id,t.title,a.name,up.now_playing_id,up.position_ms,up.revision,up.updated_at,json_array_length(up.track_ids)
		FROM user_playback up JOIN tracks t ON t.id = up.current_id AND t.missing_at IS NULL
		JOIN artists a ON a.id = t.artist_id
		WHERE up.user_id = ?
		ORDER BY rtrim(up.updated_at, 'Z') DESC, up.device_id ASC LIMIT ?`, user, maxDevices)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d DeviceSnapshot
		if err := rows.Scan(&d.DeviceID, &d.CurrentID, &d.CurrentTitle, &d.CurrentArtist, &d.NowPlayingID, &d.PositionMS, &d.Revision, &d.UpdatedAt, &d.TrackCount); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CopyDevice copies an explicitly selected queue between snapshots of the same
// account. Checking both revisions in the write transaction prevents stale
// overwrite; the source device is never stopped or mutated.
func CopyDevice(ctx context.Context, db *sql.DB, user string, input DeviceCopy) (State, error) {
	if input.SourceDeviceID == "" || input.DestinationDeviceID == "" ||
		input.SourceDeviceID == input.DestinationDeviceID || input.SourceRevision <= 0 ||
		input.DestinationRevision == nil || *input.DestinationRevision < 0 {
		return State{}, ErrInvalid
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return State{}, err
	}
	defer tx.Rollback()
	source, err := ReadState(ctx, tx, user, input.SourceDeviceID)
	if err != nil {
		return State{}, err
	}
	dest, err := ReadState(ctx, tx, user, input.DestinationDeviceID)
	if err != nil {
		return State{}, err
	}
	if source.Revision != input.SourceRevision || dest.Revision != *input.DestinationRevision ||
		!validCurrentIndex(source.TrackIDs, source.CurrentID, source.CurrentIndex) {
		return State{}, ErrConflict
	}
	if err := requireAvailableTracks(ctx, tx, source.TrackIDs); err != nil {
		return State{}, err
	}
	if err := checkDeviceCapacity(ctx, tx, user, dest); err != nil {
		return State{}, err
	}
	dest.TrackIDs = source.TrackIDs
	dest.CurrentID = source.CurrentID
	dest.CurrentIndex = source.CurrentIndex
	dest.NowPlayingID = ""
	dest.PositionMS = source.PositionMS
	if source.NowPlayingID != "" && source.NowPlayingID != source.CurrentID {
		// The position may belong to another track; never resume at that offset.
		dest.PositionMS = 0
	}
	return saveState(ctx, tx, user, dest)
}

func requireAvailableTracks(ctx context.Context, tx *sql.Tx, ids []string) error {
	// Check the complete queue in a single query without collapsing repeated
	// occurrences. A missing entry must not replace a playable destination.
	tracks, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	var unavailable bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM json_each(?) entry
			LEFT JOIN tracks t ON t.id = entry.value AND t.missing_at IS NULL
			WHERE t.id IS NULL
		)`, string(tracks)).Scan(&unavailable); err != nil {
		return err
	}
	if unavailable {
		return ErrConflict
	}
	return nil
}
