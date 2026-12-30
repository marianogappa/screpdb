package enginepass

import (
	"fmt"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestOnlyTheNewestFilesLeaveCheckpointsUnopened(t *testing.T) {
	r := checkpointRunner(t, DefaultCheckpointCap)
	r.lib = library.New(library.Options{})
	t.Cleanup(r.lib.Close)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var records []*library.Replay
	for i := range recentGames + 5 {
		records = append(records, librarytest.Replay(librarytest.WithPath(fmt.Sprintf("/r/%d.rep", i), now.Add(-time.Duration(i)*time.Hour)), librarytest.WithRawChecksum([32]byte{byte(i + 1)})))
	}
	r.lib.Add(0, records...)
	r.lib.Flush()
	for i, rec := range records {
		got := r.checkpointPolicy(&job{checksum: rec.Checksum, arrived: rec.ModTime()}) != nil
		if want := i < recentGames; got != want {
			t.Errorf("file %d: checkpoints %v, want %v", i, got, want)
		}
	}
}

func TestAnOpenedGamesPassFeedsItsViewer(t *testing.T) {
	r := New(Options{})
	game := [32]byte{1}
	g := r.densePassLocked(game)
	if g == nil || r.densePassLocked(game) != nil {
		t.Fatal("a game must be filled by exactly one run")
	}
	live := r.liveCheckpoints(game, g)
	live.Emit(engine.Checkpoint{Frame: 100})
	if got := r.denseCheckpoints(game); len(got) != 1 || got[0].Frame != 100 {
		t.Fatalf("the viewer got %+v", got)
	}
	r.fillDense(game, nil, nil, nil, 0)
	if r.dense[game] != g {
		t.Fatal("viewing the game started a second run beside its pass")
	}
	for i := range denseGames {
		r.densePassLocked([32]byte{byte(i + 2)})
	}
	if live.Wanted() {
		t.Fatal("the pass went on taking checkpoints for a game no longer viewed")
	}
	live.Emit(engine.Checkpoint{Frame: 200})
	if r.denseCheckpoints(game) != nil {
		t.Fatal("a game no longer viewed kept checkpoints")
	}
	if r.liveCheckpoints(game, nil) != nil {
		t.Fatal("a pass nobody watches takes checkpoints")
	}
}

func TestAFailedPassLetsTheViewerFillTheGame(t *testing.T) {
	r := New(Options{})
	game := [32]byte{1}
	old := r.densePassLocked(game)
	r.dropDense(game, old)
	if r.dense[game] != nil {
		t.Fatal("a failed pass kept its game's place")
	}
	g := r.densePassLocked(game)
	r.dropDense(game, old)
	r.dropDense(game, nil)
	if r.dense[game] != g {
		t.Fatal("an older pass dropped a newer one's checkpoints")
	}
}

func TestOpeningAGameHurriesItsRunningPass(t *testing.T) {
	r := New(Options{Library: library.New(library.Options{})})
	t.Cleanup(r.lib.Close)
	rec := librarytest.Replay(librarytest.WithRawChecksum([32]byte{1}))
	r.lib.Add(0, rec)
	r.lib.Flush()
	j := &job{checksum: rec.Checksum, background: true}
	r.mu.Lock()
	r.markRunningLocked(j)
	r.mu.Unlock()
	j.hurryUp()
	if !j.background {
		t.Fatal("a pass nobody waits for left the background")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Focus(r.lib.Snapshot().Replays[0].ID)
		j.hurryUp()
	}()
	<-done
	if j.background {
		t.Fatal("the pass of an opened game stayed in the background")
	}
}
