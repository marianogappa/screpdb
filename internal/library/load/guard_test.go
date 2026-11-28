package load

import (
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/iofacade"
)

// TestGuardedTurnsAPanicIntoAnError pins that one unparseable replay is skipped
// rather than taking the scan down, and that the message points the tester at
// the issue tracker.
func TestGuardedTurnsAPanicIntoAnError(t *testing.T) {
	t.Setenv("SCREPDB_APPDATA_DIR", t.TempDir())
	// Writing the crash report registers that temp root with iofacade, which
	// flips the facade from permissive to enforcing for every later test.
	t.Cleanup(iofacade.Reset)
	err := guarded(func() error {
		var replay *struct{ n int }
		_ = replay.n
		return nil
	})
	if err == nil {
		t.Fatal("guarded should turn a panic into an error")
	}
	if !strings.Contains(err.Error(), "github.com/marianogappa/screpdb/issues") {
		t.Errorf("the error should point at the issue tracker, got: %v", err)
	}
}

// TestGuardQuietlyContainsALoaderPanic pins the guard the loader's own
// goroutines use: a panic in a worker, in the progress ticker or in a watcher
// callback must not unwind past it, because Go kills the process for an
// unrecovered goroutine panic no matter what main() defers.
func TestGuardQuietlyContainsALoaderPanic(t *testing.T) {
	t.Setenv("SCREPDB_APPDATA_DIR", t.TempDir())
	// Writing the crash report registers that temp root with iofacade, which
	// flips the facade from permissive to enforcing for every later test.
	t.Cleanup(iofacade.Reset)
	survived := false
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("GuardQuietly let a panic escape: %v", rec)
			}
			survived = true
		}()
		defer crashreport.GuardQuietly()
		panic("worker blew up")
	}()
	if !survived {
		t.Fatal("expected to reach the end of the guarded call")
	}
}
