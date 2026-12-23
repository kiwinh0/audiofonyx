//go:build darwin || linux

package acquisition

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func prepareFailedImport(t *testing.T, f *importFixture) (Wanted, string, string, importCheckpoint) {
	t.Helper()
	ctx := t.Context()
	job, _, tagged, cp := f.prepare(t)
	if err := f.store.claimImport(ctx, job.ID, StateTagging, &cp); err != nil {
		t.Fatal(err)
	}
	if err := f.store.RecordFailure(ctx, job.ID, "fixture failure", StateFailed, 1, nil); err != nil {
		t.Fatal(err)
	}
	raw := filepath.Join(filepath.Dir(tagged), "audio.m4a")
	if err := os.WriteFile(raw, []byte("raw staging copy"), 0o600); err != nil {
		t.Fatal(err)
	}
	return job, tagged, raw, cp
}

func assertFileContains(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s = %q, want %q; error = %v", filepath.Base(path), data, want, err)
	}
}

func assertFileAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s still exists: %v", filepath.Base(path), err)
	}
}

func TestExplicitHistoryDeletionRetiresOnlyFailedOwnedStaging(t *testing.T) {
	f := newImportFixture(t)
	ctx := t.Context()
	job, tagged, raw, cp := prepareFailedImport(t, f)
	unknown := filepath.Join(filepath.Dir(tagged), "notes.txt")
	for path, content := range map[string]string{unknown: "user note", cp.destination: "user library recording"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.manager.Retry(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.manager.Delete(ctx, job.ID); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("queued import can be deleted: %v", err)
	}
	if n, err := f.manager.ClearHistory(ctx, ""); err != nil || n != 0 {
		t.Fatalf("cleared %d live jobs: %v", n, err)
	}
	if got, err := f.store.Get(ctx, job.ID); err != nil || !got.ImportPending || got.State != StateQueued {
		t.Fatalf("retry lost its import journal: %+v, %v", got, err)
	}
	assertFileContains(t, raw, "raw staging copy")
	assertFileContains(t, tagged, "complete test audio")
	if err := f.store.RecordFailure(ctx, job.ID, "fixture retry failure", StateFailed, 1, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.manager.Delete(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	assertFileAbsent(t, raw)
	assertFileAbsent(t, tagged)
	assertFileContains(t, unknown, "user note")
	assertFileContains(t, cp.destination, "user library recording")
	if _, err := f.store.Get(ctx, job.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("history item still exists: %v", err)
	}
}

func TestClearHistoryLeavesSymlinksReplacedFilesAndUnrelatedJobsUntouched(t *testing.T) {
	for _, test := range []string{"normal", "job directory symlink", "staging ancestor symlink", "tagged leaf symlink", "raw leaf symlink", "different tagged file"} {
		t.Run(test, func(t *testing.T) {
			f := newImportFixture(t)
			ctx := t.Context()
			_, tagged, raw, cp := prepareFailedImport(t, f)
			if err := os.WriteFile(cp.destination, []byte("untouched final media"), 0o600); err != nil {
				t.Fatal(err)
			}
			foreignRoot := t.TempDir()
			foreign := filepath.Join(foreignRoot, "foreign.mp3")
			if err := os.WriteFile(foreign, []byte("untouched foreign media"), 0o600); err != nil {
				t.Fatal(err)
			}
			var link string
			switch test {
			case "job directory symlink", "staging ancestor symlink":
				link = filepath.Dir(tagged)
				if test == "staging ancestor symlink" {
					link = filepath.Dir(link)
				}
				moved := filepath.Join(foreignRoot, "other")
				if err := os.Rename(link, moved); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(moved, link); err != nil {
					t.Fatal(err)
				}
			case "tagged leaf symlink", "raw leaf symlink":
				link = tagged
				if test == "raw leaf symlink" {
					link = raw
				}
				if err := os.Remove(link); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(foreign, link); err != nil {
					t.Fatal(err)
				}
			case "different tagged file":
				if err := os.WriteFile(tagged, []byte("replacement by user"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if n, err := f.manager.ClearHistory(ctx, ""); err != nil || n != 1 {
				t.Fatalf("history deletion = %d, err = %v", n, err)
			}
			assertFileContains(t, cp.destination, "untouched final media")
			assertFileContains(t, foreign, "untouched foreign media")
			if link != "" {
				if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("symlink was modified: %v", err)
				}
			}
			switch test {
			case "normal":
				assertFileAbsent(t, filepath.Dir(tagged))
			case "raw leaf symlink":
				assertFileAbsent(t, tagged)
			case "tagged leaf symlink":
				assertFileContains(t, raw, "raw staging copy")
			case "different tagged file":
				assertFileContains(t, raw, "raw staging copy")
				assertFileContains(t, tagged, "replacement by user")
			default:
				assertFileContains(t, raw, "raw staging copy")
				assertFileContains(t, tagged, "complete test audio")
			}
		})
	}
}

func TestClearFailedHistoryKeepsAnotherJobsPendingCheckpoint(t *testing.T) {
	f := newImportFixture(t)
	ctx := t.Context()
	failed, failedTagged, failedRaw, _ := prepareFailedImport(t, f)
	retry, retryTagged, retryRaw, _ := prepareFailedImport(t, f)
	if err := f.manager.Retry(ctx, retry.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := f.manager.ClearHistory(ctx, ""); err != nil || n != 1 {
		t.Fatalf("cleared %d jobs, want only the failed import; err=%v", n, err)
	}
	if _, err := f.store.Get(ctx, failed.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("forgotten job still exists: %v", err)
	}
	assertFileAbsent(t, failedTagged)
	assertFileAbsent(t, failedRaw)
	if got, err := f.store.Get(ctx, retry.ID); err != nil || got.State != StateQueued || !got.ImportPending {
		t.Fatalf("remaining job lost retry state: %+v, %v", got, err)
	}
	assertFileContains(t, retryTagged, "complete test audio")
	assertFileContains(t, retryRaw, "raw staging copy")
}
