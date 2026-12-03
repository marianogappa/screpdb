package enginepass

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestRerunQueuesOnlyOutdatedGamesAndStopDropsThem(t *testing.T) {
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
	if s := r.RerunStatus(); s.Outdated != 2 || s.Queued != 1 || s.Checking {
		t.Fatalf("status %+v", s)
	}

	r.StopRerun()
	if s := r.RerunStatus(); s.Queued != 0 {
		t.Fatalf("status after stop %+v", s)
	}
	if r.queue.len() != 2 {
		t.Fatalf("stop dropped background work: %d jobs left", r.queue.len())
	}
}
