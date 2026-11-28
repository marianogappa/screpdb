package watch

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/iofacade"
)

type stubCorpus struct{}

func (stubCorpus) Known(string, int64, time.Time) bool { return false }
func (stubCorpus) Paths() []string                     { return nil }

// TestReconcileIsSafeUnderConcurrentRescan pins the lock around the walk. The
// watcher's own tickers and the /api/custom/library/rescan handler both call
// Reconcile, and its bookkeeping is four plain maps: concurrent writes to one
// are a Go runtime fatal error that no recover can catch, so this has to be
// serialised rather than merely guarded. Run with -race.
func TestReconcileIsSafeUnderConcurrentRescan(t *testing.T) {
	dir := t.TempDir()
	if err := iofacade.AllowDir(dir); err != nil {
		t.Fatalf("AllowDir: %v", err)
	}
	t.Cleanup(iofacade.Reset)
	for i := range 30 {
		name := filepath.Join(dir, string(rune('a'+i%26))+"-file.rep")
		if err := os.WriteFile(name, []byte("not a real replay"), 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
	}

	var changes int
	var changesMu sync.Mutex
	w := New(Options{Folder: dir, Settle: time.Nanosecond}, stubCorpus{}, func(Change) {
		changesMu.Lock()
		changes++
		changesMu.Unlock()
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 25 {
				w.Reconcile()
			}
		}()
	}
	wg.Wait()

	changesMu.Lock()
	defer changesMu.Unlock()
	if changes == 0 {
		t.Fatal("expected the concurrent walks to report at least one change")
	}
}
