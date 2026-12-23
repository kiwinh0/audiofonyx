package database

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMusicTrackLookupsUseTheirOwnIndex(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "plan.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for column, index := range map[string]string{
		"album_id":  "tracks_album_idx",
		"artist_id": "tracks_artist_idx",
	} {
		var id, parent, unused int
		var detail string
		if err := db.QueryRowContext(ctx,
			`EXPLAIN QUERY PLAN SELECT title FROM music_tracks WHERE `+column+` = 'x'`,
		).Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(detail, index) {
			t.Errorf("lookup by %s reads %q; want %s", column, detail, index)
		}
	}
}
