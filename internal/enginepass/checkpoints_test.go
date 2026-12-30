package enginepass

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/library"
)

func checkpointRunner(t *testing.T, capBytes int64) *Runner {
	t.Helper()
	r := New(Options{CheckpointPath: filepath.Join(t.TempDir(), "ckpt.bin"), CheckpointCap: capBytes, Logf: t.Logf})
	r.simHash = engine.SimHash([32]byte{1})
	cache, err := digestcache.Open(r.opts.CheckpointPath, func(k digestcache.Key) bool {
		return k.EngineVersion == engine.CheckpointFormat && k.DataHash == r.simHash
	})
	if err != nil {
		t.Fatal(err)
	}
	r.ckptCache = cache
	t.Cleanup(r.Close)
	return r
}

func setOf(seed byte) *engine.CheckpointSet {
	return &engine.CheckpointSet{SimTime: time.Minute, Checkpoints: []engine.Checkpoint{
		{Frame: 1000, Elapsed: 20 * time.Second, Data: bytes.Repeat([]byte{seed}, 10_000)},
		{Frame: 2000, Elapsed: 40 * time.Second, Data: bytes.Repeat([]byte{seed}, 10_000)},
	}}
}

func TestStoredCheckpointsStayUnderTheCap(t *testing.T) {
	r := checkpointRunner(t, 50_000)
	for seed := byte(1); seed <= 3; seed++ {
		r.storeCheckpoints([32]byte{seed}, setOf(seed))
	}
	if r.Checkpoints([32]byte{1}) != nil {
		t.Fatal("the oldest game's checkpoints were kept past the cap")
	}
	for _, seed := range []byte{2, 3} {
		got := r.Checkpoints([32]byte{seed})
		if got == nil || len(got.Checkpoints) != 2 || got.Checkpoints[1].Data[0] != seed {
			t.Fatalf("game %d: checkpoints %+v", seed, got)
		}
	}
	if live := r.ckptCache.LiveBytes(); live > 50_000 {
		t.Fatalf("%d live bytes over a 50000 cap", live)
	}
	r.storeCheckpoints([32]byte{9}, nil)
	if r.Checkpoints([32]byte{9}) != nil {
		t.Fatal("a pass without checkpoints stored some")
	}
}

func TestOnlyOpenedGamesWithoutCheckpointsAskForThem(t *testing.T) {
	r := checkpointRunner(t, DefaultCheckpointCap)
	if r.checkpointPolicy(&job{checksum: [32]byte{1}}) != nil {
		t.Fatal("a background pass asked for checkpoints")
	}
	p := r.checkpointPolicy(&job{checksum: [32]byte{1}, opened: true})
	if p == nil || p.Target != DefaultCheckpointTarget {
		t.Fatalf("an opened game's policy is %+v", p)
	}
	r.storeCheckpoints([32]byte{1}, setOf(1))
	if r.checkpointPolicy(&job{checksum: [32]byte{1}, opened: true}) == nil {
		t.Fatal("a game whose jumps replay 20 s asked for no more checkpoints")
	}
	r.storeCheckpoints([32]byte{1}, &engine.CheckpointSet{SimTime: 6 * time.Second, Checkpoints: []engine.Checkpoint{{Frame: 1, Elapsed: 3 * time.Second}}})
	if r.checkpointPolicy(&job{checksum: [32]byte{1}, opened: true}) != nil {
		t.Fatal("a game that has checkpoints asked for more")
	}
	if New(Options{}).checkpointPolicy(&job{opened: true}) != nil {
		t.Fatal("checkpoints asked for with no checkpoint file")
	}
}

func TestCorruptCheckpointsReadAsNone(t *testing.T) {
	r := checkpointRunner(t, DefaultCheckpointCap)
	if err := r.ckptCache.Put(r.checkpointKey([32]byte{1}), digestcache.Entry{Digest: []byte("junk")}); err != nil {
		t.Fatal(err)
	}
	if r.Checkpoints([32]byte{1}) != nil {
		t.Fatal("corrupt checkpoints decoded")
	}
	if New(Options{}).Checkpoints([32]byte{1}) != nil {
		t.Fatal("checkpoints read with no checkpoint file")
	}
}

// bgh.rep is an 8-player game: opened with a tiny target, its pass stores checkpoints that resume.
func TestOpenedPassStoresCheckpoints(t *testing.T) {
	dir := os.Getenv("OPENBW_DATA")
	if dir == "" {
		t.Skip("OPENBW_DATA is not set; the engine needs the StarCraft game data files")
	}
	data, err := engine.LoadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec := testReplay(t, "bgh.rep")
	lib := library.New(library.Options{})
	t.Cleanup(lib.Close)
	lib.Add(0, rec)
	lib.Flush()
	tmp := t.TempDir()
	r := New(Options{Library: lib, CachePath: filepath.Join(tmp, "d.bin"), CheckpointPath: filepath.Join(tmp, "c.bin"), CheckpointTarget: 2 * time.Second, Logf: t.Logf})
	t.Cleanup(r.Close)
	var dataHash [32]byte
	copy(dataHash[:], data.FilesHash())
	r.data, r.dataHash, r.simHash = data, dataHash, engine.SimHash(dataHash)
	if r.cache, err = digestcache.Open(r.opts.CachePath, func(digestcache.Key) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if r.ckptCache, err = digestcache.Open(r.opts.CheckpointPath, func(digestcache.Key) bool { return true }); err != nil {
		t.Fatal(err)
	}
	r.snapCache, r.snapLocks = nil, map[[32]byte]*sync.Mutex{}
	r.snapMem, r.snapNone = map[[32]byte]map[int]engine.Snapshot{}, map[[32]byte]map[int]bool{}
	if r.snapCache, err = digestcache.Open(filepath.Join(tmp, "s.bin"), func(digestcache.Key) bool { return true }); err != nil {
		t.Fatal(err)
	}
	r.passJob(&job{checksum: rec.Checksum, id: rec.ID, path: rec.Path(), opened: true, dense: r.densePassLocked(rec.Checksum)})
	set := r.Checkpoints(rec.Checksum)
	if set == nil || len(set.Checkpoints) == 0 {
		t.Fatalf("no checkpoints stored: %+v", set)
	}
	if r.covered(set) == (r.dense[rec.Checksum] != nil) {
		t.Fatal("checkpoints belong in memory only until the stored ones cover the game")
	}
	late := []int{int(set.Checkpoints[len(set.Checkpoints)-1].Frame)/24 + 1}
	snaps, err := r.Snapshots(context.Background(), rec.Checksum, rec.Path(), late)
	if err != nil || len(snaps) != 1 {
		t.Fatalf("snapshot from a checkpoint: %v, %d", err, len(snaps))
	}
	if r.Checkpoints(rec.Checksum) == nil {
		t.Fatal("checkpoints dropped after they resumed")
	}
	if err := r.ckptCache.Put(r.checkpointKey(rec.Checksum), digestcache.Entry{Digest: (&engine.CheckpointSet{SimTime: time.Minute, Checkpoints: []engine.Checkpoint{{Frame: 1, Data: []byte("x")}}}).Encode()}); err != nil {
		t.Fatal(err)
	}
	r.snapMem = map[[32]byte]map[int]engine.Snapshot{}
	r.snapCache.Delete(r.key(rec.Checksum))
	if _, err := r.Snapshots(context.Background(), rec.Checksum, rec.Path(), []int{30}); err != nil {
		t.Fatal(err)
	}
	if got := r.Checkpoints(rec.Checksum); got != nil && got.Checkpoints[0].Frame == 1 {
		t.Fatalf("checkpoints that did not resume were kept: %+v", got)
	}
	if _, ok := r.Digest(rec.Checksum); !ok {
		t.Fatal("the pass stored no digest")
	}
}

func TestDenseCheckpointsAreKeptForTheLastViewedGames(t *testing.T) {
	r := New(Options{})
	r.dense = map[[32]byte]*denseGame{}
	cancelled := map[byte]bool{}
	for seed := byte(1); seed <= 3; seed++ {
		r.dense[[32]byte{seed}] = &denseGame{checkpoints: []engine.Checkpoint{{Frame: int32(seed)}}, cancel: func() { cancelled[seed] = true }}
		r.denseOrder = append(r.denseOrder, [32]byte{seed})
	}
	got := r.denseCheckpoints([32]byte{2})
	got[0].Frame = 99
	if r.denseCheckpoints([32]byte{2})[0].Frame != 2 {
		t.Fatal("dense checkpoints handed out by reference")
	}
	r.forgetDense([32]byte{1})
	if !cancelled[1] || r.denseCheckpoints([32]byte{1}) != nil || len(r.denseOrder) != 2 {
		t.Fatal("a forgotten game kept its dense checkpoints or its fill")
	}
	if r.denseCheckpoints([32]byte{9}) != nil {
		t.Fatal("dense checkpoints for a game never viewed")
	}
}
