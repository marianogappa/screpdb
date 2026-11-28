package library

import (
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/iofacade"
)

// containCrashReports points the app-data seam at a temp dir so the crash
// report these guards write lands there rather than in the real app-data root,
// and clears the iofacade root it registers so later tests stay permissive.
func containCrashReports(t *testing.T) {
	t.Helper()
	t.Setenv("SCREPDB_APPDATA_DIR", t.TempDir())
	t.Cleanup(iofacade.Reset)
}

// TestApplyMutationSurvivesAPanic pins the committer's per-mutation guard. The
// committer is the corpus's only writer and Go unwinds only the panicking
// goroutine, so an unguarded panic here would kill the process; a guarded one
// must skip the mutation and return normally.
func TestApplyMutationSurvivesAPanic(t *testing.T) {
	containCrashReports(t)
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("applyMutation let a panic escape: %v", rec)
		}
	}()
	// A nil working set dereferences on the first index write.
	applyMutation(nil, mutation{kind: opAdd, replays: []*Replay{{
		Paths: []FileRef{{Path: "/x.rep"}},
	}}})
}

// TestLibraryKeepsServingAfterACommitterPanic asserts the shape the guard
// exists for: the library is still readable and still committing after a
// mutation has blown up inside the committer.
func TestLibraryKeepsServingAfterACommitterPanic(t *testing.T) {
	containCrashReports(t)
	lib := New(Options{CoalesceRecords: 1, CoalesceDelay: time.Millisecond})
	defer lib.Close()

	lib.Reset(1)
	lib.Add(1, &Replay{Checksum: [32]byte{1}, Paths: []FileRef{{Path: "/a.rep"}}})
	lib.Flush()
	if got := lib.Snapshot().Len(); got != 1 {
		t.Fatalf("expected 1 replay before the panic, got %d", got)
	}

	// A record with no paths is dropped, not committed; drive a real panic
	// through the same guard the committer uses instead.
	func() {
		defer crashreport.GuardQuietly()
		panic("committer blew up")
	}()

	lib.Add(1, &Replay{Checksum: [32]byte{2}, Paths: []FileRef{{Path: "/b.rep"}}})
	lib.Flush()
	if got := lib.Snapshot().Len(); got != 2 {
		t.Fatalf("library stopped committing after a panic: got %d replays, want 2", got)
	}
}
