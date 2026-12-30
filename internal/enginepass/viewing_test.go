package enginepass

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func within(t *testing.T, what string, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal(what)
	}
}

func TestBackgroundWorkWaitsForWhoeverIsWatching(t *testing.T) {
	r := New(Options{})
	r.waitForViewers(context.Background())
	release, err := r.takeSlot(context.Background(), [32]byte{1}, false)
	if err != nil {
		t.Fatal(err)
	}
	filled, ahead := make(chan struct{}), make(chan struct{})
	go func() { r.waitForViewers(context.Background()); close(filled) }()
	go func() {
		defer close(ahead)
		if done, err := r.takeSlot(context.Background(), [32]byte{1}, true); err == nil {
			done()
		}
	}()
	select {
	case <-filled:
		t.Fatal("a fill ran while someone waited")
	case <-ahead:
		t.Fatal("a clip loaded ahead ran while someone waited")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	within(t, "the fill never went on", filled)
	within(t, "the clip ahead never loaded", ahead)
}

func TestAnAbandonedClipLeavesTheQueue(t *testing.T) {
	r := New(Options{})
	var releases []func()
	for range rendersAtOnce {
		release, err := r.takeSlot(context.Background(), [32]byte{1}, false)
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}
	ctx, cancel := context.WithCancel(context.Background())
	left := make(chan struct{})
	go func() {
		defer close(left)
		if _, err := r.takeSlot(ctx, [32]byte{1}, false); err == nil {
			t.Error("more clips rendered at once than may be")
		}
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	within(t, "an abandoned clip kept waiting", left)
	for _, release := range releases {
		release()
	}
	if r.view.waiting != 0 || r.view.clear != nil {
		t.Fatalf("%d still counted as waiting", r.view.waiting)
	}
}

func TestLeavingAGameStopsItsFillAndThenFreesTheRest(t *testing.T) {
	freed := 0
	r := New(Options{Idle: func() { freed++ }})
	stopped := false
	filling, kept := [32]byte{1}, [32]byte{2}
	r.addDenseLocked(filling, func() { stopped = true }).filling = true
	r.addDenseLocked(kept, func() {})
	r.beginView(kept)()
	now := time.Now()
	r.freeIdle(now)
	if stopped {
		t.Fatal("a fill stopped while its game was being watched")
	}
	r.freeIdle(now.Add(fillIdle + time.Second))
	if !stopped || r.dense[filling] != nil || r.dense[kept] == nil || freed != 0 {
		t.Fatalf("after %v: stopped %v, %d games, freed %d", fillIdle, stopped, len(r.dense), freed)
	}
	r.freeIdle(now.Add(viewIdle + time.Second))
	r.freeIdle(now.Add(2 * viewIdle))
	if len(r.dense) != 0 || freed != 1 {
		t.Fatalf("%d games kept, freed %d times", len(r.dense), freed)
	}
}

func TestACompletedFillIsStoredAndLeavesMemory(t *testing.T) {
	r := checkpointRunner(t, DefaultCheckpointCap)
	long, short := [32]byte{1}, [32]byte{2}
	fill := func(game [32]byte, seconds int) {
		g := r.addDenseLocked(game, func() {})
		for i := 1; i <= seconds; i++ {
			g.checkpoints = append(g.checkpoints, engine.Checkpoint{Frame: int32(i), Elapsed: time.Duration(i) * time.Second, Data: []byte{byte(i)}})
		}
		r.keepDense(game, g, nil)
	}
	fill(long, 40)
	if set := r.Checkpoints(long); !r.covered(set) || r.dense[long] != nil {
		t.Fatalf("stored %+v, still in memory: %v", set, r.dense[long] != nil)
	}
	fill(short, 4)
	if r.Checkpoints(short) != nil || r.dense[short] == nil {
		t.Fatal("a short game's few checkpoints belong in memory")
	}
	r.fillDense(long, nil, nil, r.Checkpoints(long), 0)
	if r.dense[long] != nil {
		t.Fatal("a game its stored checkpoints cover was filled again")
	}
}

func openedGames(t *testing.T, n int) (*Runner, []*library.Replay) {
	t.Helper()
	lib := library.New(library.Options{})
	t.Cleanup(lib.Close)
	for i := range n {
		lib.Add(0, librarytest.Replay(librarytest.WithPath(filepath.Join(t.TempDir(), "missing.rep"), time.Now()), librarytest.WithRawChecksum([32]byte{byte(i + 1)})))
	}
	lib.Flush()
	r := New(Options{Library: lib, Logf: t.Logf})
	cache, err := digestcache.Open(filepath.Join(t.TempDir(), "d.bin"), func(digestcache.Key) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	r.cache = cache
	r.status.State = StateRunning
	t.Cleanup(r.Close)
	return r, lib.Snapshot().Replays
}

func TestOpeningManyGamesRunsAFewPassesAndThenTheLastOne(t *testing.T) {
	r, games := openedGames(t, 4)
	for i, rec := range games {
		r.queue.push(&job{checksum: rec.Checksum, id: rec.ID, path: rec.Path(), date: time.Unix(int64(i), 0)})
	}
	r.focused = focusedPasses
	r.Focus(games[0].ID)
	r.Focus(games[2].ID)
	if r.queue.len() != 4 || len(r.running) != 0 {
		t.Fatalf("%d queued, %d running beyond the limit", r.queue.len(), len(r.running))
	}
	if r.queue.byChecksum[games[0].Checksum].opened {
		t.Fatal("a game left before its pass started still counts as open")
	}
	r.passFocused(&job{checksum: [32]byte{99}})
	if _, waiting := r.queue.byChecksum[games[2].Checksum]; waiting || r.queue.len() != 3 || r.focused != focusedPasses-1 {
		t.Fatalf("the last game opened did not go next: %d queued, %d focused", r.queue.len(), r.focused)
	}
}

func TestARedoOnlyOpeningAskedForLeavesWithItsReader(t *testing.T) {
	q := newQueue()
	q.push(&job{checksum: [32]byte{1}, upgrade: true, opened: true, onOpen: true})
	q.setFocus([32]byte{1})
	q.push(&job{checksum: [32]byte{2}, upgrade: true})
	q.setFocus([32]byte{2})
	q.setFocus([32]byte{3})
	if q.byChecksum[[32]byte{1}] != nil || q.byChecksum[[32]byte{2}] == nil {
		t.Fatalf("queue %v", q.byChecksum)
	}
}

func TestAReplayThatPanicsADetectorHurtsOnlyItself(t *testing.T) {
	t.Chdir(t.TempDir())
	r, games := openedGames(t, 2)
	poisoned, healthy := games[0], games[1]
	r.opts.Features = func(checksum [32]byte, _ *engine.Digest) []string {
		if checksum == poisoned.Checksum {
			panic("poisoned replay")
		}
		return nil
	}
	encoded, err := engine.Encode(&engine.Digest{EngineVersion: engine.EngineVersion, EndFrame: 24, Drift: engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame}})
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range games {
		if err := r.cache.Put(r.key(rec.Checksum), digestcache.Entry{Digest: encoded}); err != nil {
			t.Fatal(err)
		}
	}
	r.enqueue(games)
	r.lib.Flush()
	if !r.Unavailable(poisoned.ID) || r.Unavailable(healthy.ID) {
		t.Fatalf("poisoned unavailable %v, healthy unavailable %v", r.Unavailable(poisoned.ID), r.Unavailable(healthy.ID))
	}
	if rec, _ := r.lib.Snapshot().ByID(healthy.ID); rec.EngineData == nil {
		t.Fatal("the game after the poisoned one got no engine data")
	}
	if _, ok := r.Digest(poisoned.Checksum); ok {
		t.Fatal("a digest that panics a detector was handed out")
	}
	r.workOn(&job{checksum: poisoned.Checksum})
	r.workOn(nil)
	if r.active != -2 {
		t.Fatalf("a worker did not report back: %d", r.active)
	}
}
