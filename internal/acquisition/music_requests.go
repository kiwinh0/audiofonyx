package acquisition

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrRequestReviewed   = errors.New("acquisition: request already reviewed")
	ErrRequestPermission = errors.New("acquisition: request permission denied")
)

type MusicRequest struct {
	ID                string  `json:"id"`
	RequesterID       string  `json:"requester_id"`
	RequesterUsername string  `json:"requester_username"`
	Title             string  `json:"title"`
	Artist            string  `json:"artist"`
	Album             string  `json:"album"`
	SourceURL         string  `json:"source_url"`
	Status            string  `json:"status"`
	WantedID          *string `json:"wanted_id,omitempty"`
	CreatedAt         string  `json:"created_at"`
	ReviewedAt        *string `json:"reviewed_at,omitempty"`
	DurationMs        int64   `json:"duration_ms"`
	CoverURL          string  `json:"cover_url"`
	Year              string  `json:"year"`
	// Where the download of an approved request stands. Empty once it has left the
	// queue history. The failure text stays with the administrator's queue.
	WantedState string  `json:"wanted_state,omitempty"`
	Progress    float64 `json:"progress"`
	TrackID     string  `json:"track_id,omitempty"`
}

const requestSelect = `SELECT r.id,r.requester_id,u.username,r.title,r.artist,r.album,r.source_url,r.status,r.wanted_id,r.created_at,r.reviewed_at,r.duration_ms,r.cover_url,r.year,COALESCE(w.state,''),COALESCE(w.progress,0),COALESCE(w.track_id,'')
 FROM music_requests r JOIN users u ON u.id=r.requester_id LEFT JOIN wanted_tracks w ON w.id=r.wanted_id`

type requestScanner interface{ Scan(...any) error }

func scanMusicRequest(row requestScanner) (MusicRequest, error) {
	var r MusicRequest
	err := row.Scan(&r.ID, &r.RequesterID, &r.RequesterUsername, &r.Title, &r.Artist, &r.Album, &r.SourceURL, &r.Status, &r.WantedID, &r.CreatedAt, &r.ReviewedAt,
		&r.DurationMs, &r.CoverURL, &r.Year, &r.WantedState, &r.Progress, &r.TrackID)
	if errors.Is(err, sql.ErrNoRows) {
		return MusicRequest{}, ErrNotFound
	}
	return r, err
}

func (m *Manager) CreateMusicRequest(ctx context.Context, actor string, input Input) (MusicRequest, error) {
	input, err := normalizeInput(input)
	if err != nil {
		return MusicRequest{}, err
	}
	// Bound catalogue fields before storing a request; it must not start network work.
	for _, value := range []string{input.SourceURL, input.Title, input.Artist, input.Album, input.AlbumArtist, input.MusicBrainzRecordingID, input.MusicBrainzReleaseID, input.MusicBrainzReleaseGroupID, input.MusicBrainzArtistID} {
		if len(value) > 2048 {
			return MusicRequest{}, ErrInvalidInput
		}
	}
	id, err := newWantedID()
	if err != nil {
		return MusicRequest{}, err
	}
	result, err := m.store.db.ExecContext(ctx, `
  INSERT INTO music_requests(id,requester_id,title,artist,album,source_url,duration_ms,musicbrainz_recording_id,musicbrainz_release_id,musicbrainz_release_group_id,musicbrainz_artist_id,cover_url,year,album_artist,status,created_at)
  SELECT ?,id,?,?,?,?,?,?,?,?,?,?,?,?,'pending',? FROM users WHERE id=?`, id, input.Title, input.Artist, input.Album, input.SourceURL, input.DurationMs,
		input.MusicBrainzRecordingID, input.MusicBrainzReleaseID, input.MusicBrainzReleaseGroupID, input.MusicBrainzArtistID, input.CoverURL, input.Year, input.AlbumArtist, nowText(), actor)
	if err != nil {
		return MusicRequest{}, fmt.Errorf("create music request: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return MusicRequest{}, err
	}
	if n != 1 {
		return MusicRequest{}, ErrRequestPermission
	}
	return scanMusicRequest(m.store.db.QueryRowContext(ctx, requestSelect+" WHERE r.id=?", id))
}

// MusicRequests lists the requests of actor, and everyone's for an administrator
// unless mine is set.
func (m *Manager) MusicRequests(ctx context.Context, actor string, mine bool, limit int) ([]MusicRequest, error) {
	rows, err := m.store.db.QueryContext(ctx, requestSelect+` WHERE (r.requester_id=? OR (NOT ? AND EXISTS(SELECT 1 FROM users WHERE id=? AND role='admin')))
 ORDER BY CASE r.status WHEN 'pending' THEN 0 ELSE 1 END,r.created_at DESC,r.id DESC LIMIT ?`, actor, mine, actor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	requests := []MusicRequest{}
	for rows.Next() {
		request, err := scanMusicRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (m *Manager) ReviewMusicRequest(ctx context.Context, actor, id, decision string) (MusicRequest, error) {
	if decision != "approve" && decision != "reject" {
		return MusicRequest{}, ErrInvalidInput
	}
	tx, err := m.store.db.BeginTx(ctx, nil)
	if err != nil {
		return MusicRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var role string
	err = tx.QueryRowContext(ctx, "SELECT role FROM users WHERE id=?", actor).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && role != "admin") {
		return MusicRequest{}, ErrRequestPermission
	}
	if err != nil {
		return MusicRequest{}, err
	}
	var status string
	var input Input
	err = tx.QueryRowContext(ctx, `SELECT status,source_url,title,artist,album,duration_ms,musicbrainz_recording_id,musicbrainz_release_id,musicbrainz_release_group_id,musicbrainz_artist_id,cover_url,year,album_artist FROM music_requests WHERE id=?`, id).
		Scan(&status, &input.SourceURL, &input.Title, &input.Artist, &input.Album, &input.DurationMs, &input.MusicBrainzRecordingID, &input.MusicBrainzReleaseID, &input.MusicBrainzReleaseGroupID, &input.MusicBrainzArtistID, &input.CoverURL, &input.Year, &input.AlbumArtist)
	if errors.Is(err, sql.ErrNoRows) {
		return MusicRequest{}, ErrNotFound
	}
	if err != nil {
		return MusicRequest{}, err
	}
	if status != "pending" {
		return MusicRequest{}, ErrRequestReviewed
	}
	now := nowText()
	var wantedID any
	status = "rejected"
	if decision == "approve" {
		wanted, err := newWantedID()
		if err != nil {
			return MusicRequest{}, err
		}
		if err = insertWanted(ctx, tx, wanted, input, now); err != nil {
			return MusicRequest{}, err
		}
		wantedID = wanted
		status = "approved"
		if _, err = tx.ExecContext(ctx, `INSERT INTO acquisition_events(wanted_id,state,message,created_at) VALUES (?,?,?,?)`, wanted, StateQueued, "Solicitud aprobada", now); err != nil {
			return MusicRequest{}, err
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE music_requests SET status=?,wanted_id=?,reviewed_at=? WHERE id=? AND status='pending'`, status, wantedID, now, id)
	if err != nil {
		return MusicRequest{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return MusicRequest{}, err
	}
	if changed != 1 {
		return MusicRequest{}, ErrRequestReviewed
	}
	request, err := scanMusicRequest(tx.QueryRowContext(ctx, requestSelect+" WHERE r.id=?", id))
	if err != nil {
		return MusicRequest{}, err
	}
	if err = tx.Commit(); err != nil {
		return MusicRequest{}, err
	}
	if request.WantedID != nil {
		if wanted, err := m.store.Get(ctx, *request.WantedID); err == nil {
			m.publish(wanted)
		}
		m.signal()
	}
	return request, nil
}
