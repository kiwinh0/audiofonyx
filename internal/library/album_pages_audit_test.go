package library

import (
	"slices"
	"testing"
	"time"
)

func TestAlbumPageUsesFiltersAndOwnerListeningHistory(t *testing.T) {
	store, _ := openTestDB(t)
	ctx := t.Context()
	const fixture = `
		INSERT INTO artists (id,name,name_key,created_at) VALUES ('a','Artist','artist','2025-01-01T00:00:00Z');
		INSERT INTO albums (id,title,title_key,artist_id,year,created_at) VALUES
		('al_old','Alpha','alpha','a','2002','2025-01-01T00:00:00Z'),
		('al_new','Zulu','zulu','a','2004','2025-02-01T00:00:00Z'),
		('al_bad','Beta','beta','a','9999-12','2024-01-01T00:00:00Z'),
		('al_pod','Episode','episode','a','2003','2026-01-01T00:00:00Z');
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,duration_ms,genre,added_at,updated_at,media_kind)
		VALUES ('t_old','old.mp3',1,0,'Old','a','al_old',4207,'Jazz','2025-01-01T00:00:00Z','','music'),
		('t_new','new.mp3',1,0,'New','a','al_new',3000,'Rock','2025-02-01T00:00:00Z','','music'),
		('t_bad','bad.mp3',1,0,'Bad','a','al_bad',1189,'JAZZ','2024-01-01T00:00:00Z','','music'),
		('t_pod','pod.mp3',1,0,'Speech','a','al_pod',99000,'Jazz','2026-01-01T00:00:00Z','','podcast');`
	if _, err := store.db.ExecContext(ctx, fixture); err != nil {
		t.Fatal(err)
	}
	first, second := NativeFavoriteOwner("first"), NativeFavoriteOwner("second")
	for i, listen := range []struct {
		owner FavoriteOwner
		track string
	}{{first, "t_old"}, {first, "t_old"}, {first, "t_new"}, {first, "t_pod"}, {second, "t_bad"}} {
		if err := store.RecordListen(ctx, listen.owner, listen.track, time.Unix(int64(i+1), 0)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		filter AlbumPageFilter
		want   []string
	}{
		{AlbumPageFilter{Order: "newest"}, []string{"al_new", "al_old", "al_bad"}},
		{AlbumPageFilter{Order: "byYear", FromYear: 2001, ToYear: 2005}, []string{"al_old", "al_new"}},
		{AlbumPageFilter{Order: "byYear", FromYear: 2005, ToYear: 2001}, []string{"al_new", "al_old"}},
		{AlbumPageFilter{Order: "byGenre", Genre: "jazz"}, []string{"al_old", "al_bad"}},
		{AlbumPageFilter{Order: "recent", Owner: first}, []string{"al_new", "al_old"}},
		{AlbumPageFilter{Order: "frequent", Owner: first}, []string{"al_old", "al_new"}},
		{AlbumPageFilter{Order: "recent", Owner: second}, []string{"al_bad"}},
		{AlbumPageFilter{Order: "frequent", Owner: NativeFavoriteOwner("unknown")}, nil},
	} {
		got, err := store.AlbumPageFiltered(ctx, tc.filter, 30, 0)
		if err != nil {
			t.Fatalf("%+v: %v", tc.filter, err)
		}
		var ids []string
		for _, row := range got {
			ids = append(ids, row.ID)
			if row.ID == "al_old" && (row.DurationMs != 4207 || row.Genre != "Jazz" || row.CreatedAt != "2025-01-01T00:00:00Z") {
				t.Fatalf("album metadata: %+v", row)
			}
		}
		if !slices.Equal(ids, tc.want) {
			t.Fatalf("%+v: got %v, want %v", tc.filter, ids, tc.want)
		}
	}
}
