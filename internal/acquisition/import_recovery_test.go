package acquisition

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

type importFixture struct {
	db      *database.DB
	manager *Manager
	store   *Store
	dbPath  string
	dataDir string
	root    string
}

func (f *importFixture) open(t *testing.T, ctx context.Context) {
	t.Helper()
	var err error
	f.db, err = database.Open(ctx, f.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	directories := library.NewDirectoryStore(settings.New(f.db.DB))
	f.store = NewStore(f.db.DB)
	f.manager = NewManager(ManagerConfig{
		Store: f.store, DataDir: f.dataDir, Directories: directories,
		Tracks: library.NewStore(f.db.DB), Scanner: library.NewScanner(f.db.DB, pathInspector{}),
		// No network provider, resolver, download or media tools: only recovered import can succeed.
	})
}

func newImportFixture(t *testing.T) *importFixture {
	f := &importFixture{dbPath: filepath.Join(t.TempDir(), "test.db"), dataDir: t.TempDir(), root: t.TempDir()}
	f.open(t, t.Context())
	t.Cleanup(func() { _ = f.db.Close() })
	if _, err := f.manager.directories.Set(t.Context(), []library.Directory{{Path: f.root, Kind: library.DirectoryMusic}}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *importFixture) prepare(t *testing.T) (Wanted, Candidate, string, importCheckpoint) {
	t.Helper()
	ctx := t.Context()
	job, err := f.store.Create(ctx, Input{Title: "Test", Artist: "Fixture", Album: "Sample", MusicBrainzRecordingID: "test-recording"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.SetState(ctx, job.ID, StateTagging); err != nil {
		t.Fatal(err)
	}
	staging := filepath.Join(f.dataDir, "staging", job.ID)
	if err := os.MkdirAll(staging, 0o750); err != nil {
		t.Fatal(err)
	}
	tagged := filepath.Join(staging, "tagged.m4a")
	if err := os.WriteFile(tagged, []byte("complete test audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	candidate := Candidate{Provider: "fixture", ProviderID: "test-track", URL: "https://fixture.invalid/test"}
	cp, err := f.manager.planImport(ctx, job, candidate, tagged)
	if err != nil {
		t.Fatal(err)
	}
	return job, candidate, tagged, cp
}

func TestImportResumesAfterEachDurableCheckpoint(t *testing.T) {
	for stage, name := range []string{"before copy", "during copy", "after publish", "after indexing", "after provenance"} {
		t.Run(name, func(t *testing.T) {
			f := newImportFixture(t)
			ctx := t.Context()
			job, chosen, tagged, cp := f.prepare(t)
			if err := f.store.claimImport(ctx, job.ID, StateTagging, &cp); err != nil {
				t.Fatal(err)
			}
			if stage == 1 {
				if err := os.WriteFile(importPart(cp.destination, job.ID), []byte("incomplete"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if stage >= 2 {
				if err := publishImport(ctx, tagged, cp.destination, job.ID); err != nil {
					t.Fatal(err)
				}
				// Recovery must use the final file and should not rely on the staging copy after publish.
				if err := os.Remove(tagged); err != nil {
					t.Fatal(err)
				}
			}
			var alreadyIndexed string
			if stage >= 3 {
				var err error
				alreadyIndexed, err = f.manager.scanner.IndexFile(ctx, cp.destination)
				if err != nil {
					t.Fatal(err)
				}
			}
			if stage >= 4 {
				if err := f.manager.tracks.AddTrackSource(ctx, alreadyIndexed, chosen.Provider, chosen.ProviderID, chosen.URL); err != nil {
					t.Fatal(err)
				}
			}

			if err := f.db.Close(); err != nil {
				t.Fatal(err)
			}
			f.open(t, ctx)
			if count, err := f.store.RecoverInterrupted(ctx); err != nil || count != 1 {
				t.Fatalf("recovered = %d, err = %v", count, err)
			}
			queued, err := f.store.NextQueued(ctx, 0)
			if err != nil || !queued.ImportPending {
				t.Fatalf("queued = %+v, err = %v", queued, err)
			}
			f.manager.runJob(ctx, queued)
			got, err := f.store.Get(ctx, job.ID)
			if err != nil || got.State != StateReady || got.ImportPending || got.TrackID == "" {
				t.Fatalf("state = %+v, err = %v", got, err)
			}
			if alreadyIndexed != "" && got.TrackID != alreadyIndexed {
				t.Fatalf("recovery changed track identity: %q != %q", got.TrackID, alreadyIndexed)
			}
			contents, err := os.ReadFile(cp.destination)
			if err != nil || string(contents) != "complete test audio" {
				t.Fatalf("file = %q, err = %v", contents, err)
			}
			files := 0
			err = filepath.WalkDir(f.root, func(_ string, entry fs.DirEntry, err error) error {
				if err == nil && !entry.IsDir() {
					files++
				}
				return err
			})
			if err != nil || files != 1 {
				t.Fatalf("files = %d, err = %v", files, err)
			}
			for sql, expected := range map[string]int{
				"SELECT count(*) FROM tracks":              1,
				"SELECT count(*) FROM track_sources":       2,
				"SELECT count(*) FROM acquisition_imports": 0,
			} {
				var count int
				if err := f.db.QueryRowContext(ctx, sql).Scan(&count); err != nil || count != expected {
					t.Fatalf("%s = %d, want %d, err = %v", sql, count, expected, err)
				}
			}
			if _, err := os.Stat(filepath.Dir(tagged)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("staging directory after ready: %v", err)
			}
		})
	}
}

func TestImportNeverOverwritesAnExistingDestinationAndCancellationHasABoundary(t *testing.T) {
	f := newImportFixture(t)
	ctx := t.Context()
	cancelled, _, _, cancelledCP := f.prepare(t)
	if err := f.manager.Cancel(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.store.claimImport(ctx, cancelled.ID, StateTagging, &cancelledCP); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("cancel won but import claim returned %v", err)
	}
	job, _, _, cp := f.prepare(t)
	if err := f.store.claimImport(ctx, job.ID, StateTagging, &cp); err != nil {
		t.Fatal(err)
	}
	if err := f.manager.Cancel(ctx, job.ID); !errors.Is(err, ErrImportPending) {
		t.Fatalf("cancel after durable claim: %v", err)
	}
	if err := os.WriteFile(cp.destination, []byte("user file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.manager.resumeImport(ctx, job, cp); err == nil || isRetryable(err) {
		t.Fatalf("unexpected result on conflicting file: %v", err)
	}
	data, err := os.ReadFile(cp.destination)
	if err != nil || string(data) != "user file" {
		t.Fatalf("destination overwritten: %q, err = %v", data, err)
	}
	var tracks int
	if err := f.db.QueryRowContext(ctx, "SELECT count(*) FROM tracks").Scan(&tracks); err != nil || tracks != 0 {
		t.Fatalf("imported conflicting file: %d, err = %v", tracks, err)
	}
}

func TestRetryAfterAnUnusableImportStartsClean(t *testing.T) {
	f := newImportFixture(t)
	ctx := t.Context()
	job, _, tagged, cp := f.prepare(t)
	if err := f.store.claimImport(ctx, job.ID, StateTagging, &cp); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cp.destination, []byte("user file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	queued, err := f.store.NextQueued(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.manager.runJob(ctx, queued)
	if got, err := f.store.Get(ctx, job.ID); err != nil || got.State != StateFailed {
		t.Fatalf("state = %+v, %v", got, err)
	}
	if err := f.manager.Retry(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := f.store.Get(ctx, job.ID); err != nil || got.State != StateQueued || got.ImportPending {
		t.Fatalf("retry reuses the unusable import: %+v, %v", got, err)
	}
	if _, err := os.Stat(tagged); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unusable staged copy: %v", err)
	}
	if data, err := os.ReadFile(cp.destination); err != nil || string(data) != "user file" {
		t.Fatalf("destination = %q, %v", data, err)
	}
}

func TestLongNamesFitTheFileSystem(t *testing.T) {
	title := strings.Repeat("長", 200)
	dir := filepath.Join(t.TempDir(), sanitizeSegment(title, maxFolderName))
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	name := sanitizeSegment(title, maxFileName)
	if !utf8.ValidString(name) {
		t.Fatalf("name cut inside a character: %q", name)
	}
	if err := os.WriteFile(filepath.Join(dir, name+" (999).flac.part"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := sanitizeSegment(strings.Repeat("ж", 110), maxFileName); len(got) != 220 {
		t.Fatalf("a name that already fitted was cut to %d bytes", len(got))
	}
}
