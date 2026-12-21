package library

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCoverCacheSurvivesSourceDeletion(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	fixture, err := os.ReadFile(filepath.Join("testdata", "cover.mp3"))
	if err != nil {
		t.Fatalf("read cover fixture: %v", err)
	}
	root := t.TempDir()
	path := filepath.Join(root, "cover.mp3")
	writeTestFile(t, path, string(fixture))
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		path: {Title: "Cover Track", Artist: "Cover Artist", Album: "Cover Album",
			DurationMs: 200, Codec: "mp3", HasCover: true},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	found, err := store.Search(ctx, "cover", 10)
	if err != nil || len(found.Tracks) != 1 || len(found.Albums) != 1 {
		t.Fatalf("find cover track = %+v err=%v", found, err)
	}
	trackID, albumID := found.Tracks[0].ID, found.Albums[0].ID
	store.EnableCoverCache(t.TempDir())
	trackData, trackType, err := store.TrackCover(ctx, trackID)
	if err != nil || len(trackData) == 0 || trackType == "" {
		t.Fatalf("TrackCover before delete: %d bytes, type=%q, err=%v", len(trackData), trackType, err)
	}
	albumData, albumType, err := store.AlbumCover(ctx, albumID)
	if err != nil || len(albumData) == 0 || albumType == "" {
		t.Fatalf("AlbumCover before delete: %d bytes, type=%q, err=%v", len(albumData), albumType, err)
	}
	if !bytes.Equal(trackData, albumData) {
		t.Fatal("track and album cover differ for the only track in the album")
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove source audio: %v", err)
	}
	cachedTrack, cachedTrackType, err := store.TrackCover(ctx, trackID)
	if err != nil || !bytes.Equal(cachedTrack, trackData) || cachedTrackType != trackType {
		t.Fatalf("cached TrackCover = %d bytes type=%q err=%v", len(cachedTrack), cachedTrackType, err)
	}
	cachedAlbum, cachedAlbumType, err := store.AlbumCover(ctx, albumID)
	if err != nil || !bytes.Equal(cachedAlbum, albumData) || cachedAlbumType != albumType {
		t.Fatalf("cached AlbumCover = %d bytes type=%q err=%v", len(cachedAlbum), cachedAlbumType, err)
	}
}
