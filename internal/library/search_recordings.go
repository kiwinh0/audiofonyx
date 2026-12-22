package library

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// searchRecordingIDs returns recording provenance only for active tracks in
// this result page. It does not infer a match from tags or identify an edition.
func (s *Store) searchRecordingIDs(ctx context.Context, tracks []Track) ([]string, error) {
	if len(tracks) == 0 {
		return nil, nil
	}
	recordings := make(map[string]struct{})
	// The HTTP search limit fits in one batch; bound placeholders for internal callers too.
	for batch := range slices.Chunk(tracks, 128) {
		args := make([]any, len(batch))
		for i, track := range batch {
			args[i] = track.ID
		}
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(batch)), ",")
		if err := s.collectSearchRecordingIDs(ctx, recordings, placeholders, args); err != nil {
			return nil, err
		}
	}
	ids := make([]string, 0, len(recordings))
	for id := range recordings {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

func (s *Store) collectSearchRecordingIDs(ctx context.Context, recordings map[string]struct{}, placeholders string, args []any) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ts.provider_id
		FROM track_sources ts
		JOIN music_tracks t ON t.id = ts.track_id AND t.missing_at IS NULL
		WHERE ts.provider = 'musicbrainz' AND ts.provider_id <> ''
		  AND ts.track_id IN (`+placeholders+`)`, args...)
	if err != nil {
		return fmt.Errorf("list search musicbrainz recording ids: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan search musicbrainz recording id: %w", err)
		}
		recordings[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate search musicbrainz recording ids: %w", err)
	}
	return nil
}
