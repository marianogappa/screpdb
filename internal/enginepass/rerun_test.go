package enginepass

import (
	"context"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestRerunQueuesOutdatedGamesAndStopDropsEveryQueuedRedo(t *testing.T) {
	lib := library.New(library.Options{})
	defer lib.Close()
	current := librarytest.Replay(librarytest.WithID(1), librarytest.WithChecksum("current"))
	old := librarytest.Replay(librarytest.WithID(2), librarytest.WithChecksum("old"))
	background := librarytest.Replay(librarytest.WithID(3), librarytest.WithChecksum("background"))
	fresh := librarytest.Replay(librarytest.WithID(4), librarytest.WithChecksum("fresh"))
	lib.Add(0, current, old, background, fresh)
	lib.SetEngineData(current.Checksum, &library.EngineData{EngineVersion: engine.EngineVersion})
	lib.SetEngineData(old.Checksum, &library.EngineData{EngineVersion: engine.EngineVersion - 1})
	lib.SetEngineData(background.Checksum, &library.EngineData{EngineVersion: engine.OldestReadableEngineVersion})
	lib.Flush()

	r := New(Options{Library: lib})
	r.queue.push(&job{checksum: background.Checksum, id: background.ID, upgrade: true})
	r.queue.push(&job{checksum: fresh.Checksum, id: fresh.ID})

	if got := r.Rerun(); got != 0 {
		t.Fatalf("queued %d before the engine runs", got)
	}
	r.setState(StateRunning, "")
	if !r.RerunStatus().Checking {
		t.Fatal("not checking before the startup digests are applied")
	}
	r.settled = true
	if got := r.Rerun(); got != 1 {
		t.Fatalf("queued %d, want only the outdated game nothing else had queued", got)
	}
	if s := r.RerunStatus(); s.Outdated != 2 || s.Queued != 2 || s.Updating != 2 || s.Checking {
		t.Fatalf("status %+v", s)
	}

	r.StopRerun()
	if s := r.RerunStatus(); s.Queued != 0 || s.Updating != 0 {
		t.Fatalf("status after stop %+v, want every queued redo dropped", s)
	}
	if _, ok := r.queue.byChecksum[fresh.Checksum]; !ok || r.queue.len() != 1 {
		t.Fatalf("stop must keep only the new game's first pass: %d jobs left", r.queue.len())
	}
}

func TestRerunStatusCountsBackgroundUpgradesAsUpdating(t *testing.T) {
	lib := library.New(library.Options{})
	defer lib.Close()
	queued := librarytest.Replay(librarytest.WithID(1), librarytest.WithChecksum("queued"))
	running := librarytest.Replay(librarytest.WithID(2), librarytest.WithChecksum("running"))
	idle := librarytest.Replay(librarytest.WithID(3), librarytest.WithChecksum("idle"))
	lib.Add(0, queued, running, idle)
	for _, rec := range []*library.Replay{queued, running, idle} {
		lib.SetEngineData(rec.Checksum, &library.EngineData{EngineVersion: engine.OldestReadableEngineVersion})
	}
	lib.Flush()

	r := New(Options{Library: lib})
	r.queue.push(&job{checksum: queued.Checksum, id: queued.ID, upgrade: true})
	r.markRunningLocked(&job{checksum: running.Checksum})

	if s := r.RerunStatus(); s.Outdated != 3 || s.Updating != 2 || s.Queued != 1 {
		t.Fatalf("status %+v, want the queued and running background upgrades counted as updating", s)
	}
}

func TestStopRerunCancelsRunningBulkRedosButKeepsTheOpenGame(t *testing.T) {
	lib := library.New(library.Options{})
	defer lib.Close()
	r := New(Options{Library: lib})
	opened := [32]byte{1}
	queued := [32]byte{2}
	r.queue.push(&job{checksum: opened, upgrade: true})
	r.queue.setFocus(opened)
	r.queue.push(&job{checksum: queued, upgrade: true})
	running, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.bulkCancels = map[[32]byte]context.CancelFunc{{3}: cancel}

	r.StopRerun()

	if running.Err() == nil {
		t.Fatal("a running bulk redo kept going after Stop")
	}
	if _, ok := r.queue.byChecksum[opened]; !ok {
		t.Fatal("Stop dropped the redo of the game someone has open")
	}
	if _, ok := r.queue.byChecksum[queued]; ok {
		t.Fatal("Stop left a queued bulk redo")
	}
}
