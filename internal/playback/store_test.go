package playback

import "testing"

func TestStoreSnapshot(t *testing.T) {
	t.Parallel()
	store := New()
	store.SetNowPlaying("track-1")
	store.SetQueue([]string{"track-1", "track-2"}, "track-1")
	now, queue, current := store.Snapshot()
	if now != "track-1" || current != "track-1" || len(queue) != 2 || queue[1] != "track-2" {
		t.Fatalf("snapshot = %q %v %q", now, queue, current)
	}
	store.SetNowPlaying("track-2")
	if now, _, _ := store.Snapshot(); now != "track-2" {
		t.Fatalf("now playing = %q", now)
	}
}
