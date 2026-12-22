package settings

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestInstanceIDSurvivesReopenAndBackup(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "live.db")
	backup := filepath.Join(t.TempDir(), "copy.db")
	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	const callers = 8
	type result struct {
		id  string
		err error
	}
	out := make(chan result, callers)
	var requests sync.WaitGroup
	for range callers {
		requests.Add(1)
		go func() {
			defer requests.Done()
			id, err := New(db.DB).InstanceID(ctx)
			out <- result{id, err}
		}()
	}
	requests.Wait()
	close(out)
	var first string
	for row := range out {
		if row.err != nil || !instanceIDPattern.MatchString(row.id) {
			t.Fatalf("instance ID = %q, %v", row.id, row.err)
		}
		if first != "" && row.id != first {
			t.Fatal("concurrent processes did not converge")
		}
		first = row.id
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", backup); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{path, backup} {
		db, err := database.Open(ctx, source)
		if err != nil {
			t.Fatal(err)
		}
		id, err := New(db.DB).InstanceID(ctx)
		_ = db.Close()
		if err != nil || id != first {
			t.Fatalf("instance ID changed after reopening %q: %v", source, err)
		}
	}
	fresh, err := database.Open(ctx, filepath.Join(t.TempDir(), "fresh.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	id, err := New(fresh.DB).InstanceID(ctx)
	if err != nil || id == first {
		t.Fatalf("independent installation reused identity: %v", err)
	}
}
