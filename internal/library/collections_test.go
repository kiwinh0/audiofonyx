package library

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func collectionFixture(t *testing.T) (*Store, string, string) {
	t.Helper()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	alphaPath := filepath.Join(root, "alpha.mp3")
	betaPath := filepath.Join(root, "beta.mp3")
	writeTestFile(t, alphaPath, "alpha")
	writeTestFile(t, betaPath, "beta")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		alphaPath: {Title: "Alpha", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
		betaPath:  {Title: "Beta", Artist: "Artist", Album: "Album", DurationMs: 2000, Codec: "mp3"},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	alpha, err := store.Search(ctx, "alpha", 10)
	if err != nil || len(alpha.Tracks) != 1 {
		t.Fatalf("find alpha: %+v err=%v", alpha.Tracks, err)
	}
	beta, err := store.Search(ctx, "beta", 10)
	if err != nil || len(beta.Tracks) != 1 {
		t.Fatalf("find beta: %+v err=%v", beta.Tracks, err)
	}
	return store, alpha.Tracks[0].ID, beta.Tracks[0].ID
}

func TestPlaylistLifecycleKeepsOrderAndDuplicates(t *testing.T) {
	store, alpha, beta := collectionFixture(t)
	ctx := context.Background()

	created, err := store.CreatePlaylist(ctx, "Road Trip", "Driving", []string{alpha, beta, alpha})
	if err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	if created.Name != "Road Trip" || len(created.Entries) != 3 || created.TrackCount != 3 || created.DurationMs != 4000 {
		t.Fatalf("created playlist = %+v", created)
	}
	if created.Entries[0].Track.ID != alpha || created.Entries[1].Track.ID != beta || created.Entries[2].Track.ID != alpha {
		t.Fatalf("entry order = %+v", created.Entries)
	}
	entryIDs := map[int64]bool{}
	for _, entry := range created.Entries {
		entryIDs[entry.EntryID] = true
	}
	if len(entryIDs) != 3 {
		t.Fatalf("entry IDs are not unique: %+v", created.Entries)
	}

	added, err := store.AddPlaylistTracks(ctx, created.ID, []string{beta})
	if err != nil || len(added.Entries) != 4 || added.Entries[3].Track.ID != beta {
		t.Fatalf("AddPlaylistTracks = %+v err=%v", added, err)
	}
	replaced, err := store.ReplacePlaylistTracks(ctx, created.ID, []string{beta, alpha})
	if err != nil || len(replaced.Entries) != 2 || replaced.Entries[0].Track.ID != beta {
		t.Fatalf("ReplacePlaylistTracks = %+v err=%v", replaced, err)
	}
	added, err = store.AddPlaylistTracks(ctx, created.ID, []string{beta})
	if err != nil || len(added.Entries) != 3 || added.Entries[2].Track.ID != beta {
		t.Fatalf("AddPlaylistTracks after replace = %+v err=%v", added, err)
	}
	if err := store.RemovePlaylistEntry(ctx, created.ID, added.Entries[1].EntryID); err != nil {
		t.Fatalf("RemovePlaylistEntry: %v", err)
	}
	afterRemove, err := store.Playlist(ctx, created.ID)
	if err != nil || len(afterRemove.Entries) != 2 || afterRemove.Entries[0].Track.ID != beta {
		t.Fatalf("after remove = %+v err=%v", afterRemove, err)
	}
	if err := store.UpdatePlaylist(ctx, created.ID, "Viaje", "Nueva descripción"); err != nil {
		t.Fatalf("UpdatePlaylist: %v", err)
	}
	renamed, _ := store.Playlist(ctx, created.ID)
	if renamed.Name != "Viaje" || renamed.Description != "Nueva descripción" {
		t.Fatalf("renamed = %+v", renamed.Playlist)
	}
	all, err := store.Playlists(ctx)
	if err != nil || len(all) != 1 || all[0].ID != created.ID {
		t.Fatalf("Playlists = %+v err=%v", all, err)
	}
	if err := store.DeletePlaylist(ctx, created.ID); err != nil {
		t.Fatalf("DeletePlaylist: %v", err)
	}
	if _, err := store.Playlist(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted playlist error = %v", err)
	}
	if stats, _ := store.Stats(ctx); stats.Tracks != 2 {
		t.Fatalf("deleting a playlist changed tracks: %+v", stats)
	}
}

func TestPlaylistRejectsUnknownTrackWithoutLeavingPlaylist(t *testing.T) {
	store, alpha, _ := collectionFixture(t)
	ctx := context.Background()
	if _, err := store.CreatePlaylist(ctx, "Broken", "", []string{alpha, "tr_missing"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("CreatePlaylist error = %v", err)
	}
	if items, err := store.Playlists(ctx); err != nil || len(items) != 0 {
		t.Fatalf("partially created playlist = %+v err=%v", items, err)
	}
}

func TestStarredItemsAndHistory(t *testing.T) {
	store, alpha, beta := collectionFixture(t)
	ctx := context.Background()
	artists, _ := store.Artists(ctx)
	albums, _ := store.Albums(ctx, "", 10, 0)
	if len(artists) != 1 || len(albums) != 1 {
		t.Fatalf("fixture artists/albums = %+v / %+v", artists, albums)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "track", alpha, true); err != nil {
		t.Fatalf("star track: %v", err)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "album", albums[0].ID, true); err != nil {
		t.Fatalf("star album: %v", err)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "artist", artists[0].ID, true); err != nil {
		t.Fatalf("star artist: %v", err)
	}
	starred, err := store.Starred(ctx, NativeFavoriteOwner("fixture-owner"))
	if err != nil || len(starred.Tracks) != 1 || starred.Tracks[0].ID != alpha ||
		len(starred.Albums) != 1 || len(starred.Artists) != 1 {
		t.Fatalf("Starred = %+v err=%v", starred, err)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "track", alpha, false); err != nil {
		t.Fatalf("unstar track: %v", err)
	}
	starred, _ = store.Starred(ctx, NativeFavoriteOwner("fixture-owner"))
	if len(starred.Tracks) != 0 || len(starred.Albums) != 1 {
		t.Fatalf("Starred after unstar = %+v", starred)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "track", "tr_missing", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("star missing track error = %v", err)
	}
	if err := store.SetStarred(ctx, NativeFavoriteOwner("fixture-owner"), "genre", alpha, true); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("star invalid kind error = %v", err)
	}

	first := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	if err := store.RecordListen(ctx, alpha, first); err != nil {
		t.Fatalf("record first listen: %v", err)
	}
	if err := store.RecordListen(ctx, beta, second); err != nil {
		t.Fatalf("record second listen: %v", err)
	}
	history, err := store.History(ctx, 10)
	if err != nil || len(history) != 2 || history[0].Track.ID != beta || history[1].Track.ID != alpha {
		t.Fatalf("History = %+v err=%v", history, err)
	}
	if !history[0].PlayedAt.Equal(second) || !history[1].PlayedAt.Equal(first) {
		t.Fatalf("History timestamps = %+v", history)
	}
	if err := store.RecordListen(ctx, "tr_missing", first); !errors.Is(err, ErrNotFound) {
		t.Fatalf("record missing listen error = %v", err)
	}
	cleared, err := store.ClearHistory(ctx)
	if err != nil || cleared != 2 {
		t.Fatalf("ClearHistory = %d err=%v, want 2", cleared, err)
	}
	if history, err := store.History(ctx, 10); err != nil || len(history) != 0 {
		t.Fatalf("History after clear = %+v err=%v", history, err)
	}
}

func TestFavoritesAreScopedByAccountAndProtocol(t *testing.T) {
	store, trackID, _ := collectionFixture(t)
	ctx := context.Background()
	owners := []FavoriteOwner{NativeFavoriteOwner("first"), NativeFavoriteOwner("configured-account"), SubsonicFavoriteOwner()}
	artists, _ := store.Artists(ctx)
	albums, _ := store.Albums(ctx, "", 10, 0)
	if len(artists) != 1 || len(albums) != 1 {
		t.Fatal("missing fixtures")
	}
	items := []struct{ kind, id string }{{"track", trackID}, {"album", albums[0].ID}, {"artist", artists[0].ID}}
	for _, owner := range []FavoriteOwner{owners[0], owners[2]} {
		for _, item := range items {
			if err := store.SetStarred(ctx, owner, item.kind, item.id, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	total := func(owner FavoriteOwner) int {
		t.Helper()
		value, err := store.Starred(ctx, owner)
		if err != nil {
			t.Fatal(err)
		}
		return len(value.Tracks) + len(value.Albums) + len(value.Artists)
	}
	if total(owners[0]) != 3 || total(owners[1]) != 0 || total(owners[2]) != 3 {
		t.Fatal("favorite namespaces are not independent")
	}
	for _, item := range items {
		if err := store.SetStarred(ctx, owners[1], item.kind, item.id, false); err != nil {
			t.Fatal(err)
		}
	}
	if total(owners[0]) != 3 || total(owners[2]) != 3 {
		t.Fatal("different account removed favorites")
	}
}
