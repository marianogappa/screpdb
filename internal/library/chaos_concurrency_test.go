package library_test

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

// chaosDuration keeps the churn long enough to interleave without dominating a
// plain `go test ./...`.
func chaosDuration() time.Duration {
	if testing.Short() {
		return 300 * time.Millisecond
	}
	return 2 * time.Second
}

// chaosReplay builds a record whose checksum is drawn from a small space so
// duplicate checksums, id collisions and path stealing all happen for real.
func chaosReplay(rng *rand.Rand, space int) *library.Replay {
	n := rng.Intn(space)
	sum := sha256.Sum256([]byte(fmt.Sprintf("chaos-%d", n)))
	opts := []librarytest.Option{
		librarytest.WithRawChecksum(sum),
		librarytest.WithPath(fmt.Sprintf("/chaos/%d.rep", rng.Intn(space)), time.Unix(int64(rng.Intn(1000)), 0)),
		librarytest.WithDuration(rng.Intn(300)),
		librarytest.WithPlayer(fmt.Sprintf("p%d", rng.Intn(8))),
		librarytest.WithPlayer(fmt.Sprintf("p%d", rng.Intn(8))),
	}
	if rng.Intn(4) == 0 {
		opts = append(opts, librarytest.WithMapKind(library.MapKindMoney))
	}
	if rng.Intn(8) == 0 {
		// Force an id collision against another checksum.
		opts = append(opts, librarytest.WithID(7))
	}
	return librarytest.Replay(opts...)
}

func randomFilter(rng *rand.Rand) library.FilterConfig {
	all := []string{library.GameTypeMelee, library.GameTypeOneOnOne, library.GameTypeFreeForAll, library.GameTypeTopVsBottom}
	f := library.FilterConfig{ExcludeShortGames: rng.Intn(2) == 0, ExcludeComputers: rng.Intn(2) == 0}
	for _, g := range all {
		if rng.Intn(2) == 0 {
			f.GameTypes = append(f.GameTypes, g)
		}
	}
	if rng.Intn(2) == 0 {
		f.MapKinds = append(f.MapKinds, library.MapKindFilterRegular)
	}
	if rng.Intn(2) == 0 {
		f.MapKinds = append(f.MapKinds, library.MapKindFilterMoney)
	}
	return f
}

// TestChaosConcurrentMutationAndReads hammers every public entry point of the
// library from many goroutines at once: adds that collide on checksum and on
// id, removes that steal paths, staged generations promoted mid-read, resets,
// filter changes, progress updates and subscribers coming and going, all while
// readers walk snapshots and views. It earns its keep under -race (CI runs the
// library packages that way); without it, it still catches panics.
func TestChaosConcurrentMutationAndReads(t *testing.T) {
	lib := library.New(library.Options{CoalesceRecords: 5, CoalesceDelay: time.Millisecond, EventBuffer: 2, MutationBuffer: 8})
	defer lib.Close()
	lib.Reset(1)

	const space = 64
	var gen atomic.Uint64
	gen.Store(1)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	run := func(name string, n int, fn func(rng *rand.Rand)) {
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(seed int64) {
				defer wg.Done()
				rng := rand.New(rand.NewSource(seed))
				for {
					select {
					case <-stop:
						return
					default:
					}
					fn(rng)
				}
			}(int64(len(name)*1000 + i))
		}
	}

	run("add", 4, func(rng *rand.Rand) {
		lib.Add(gen.Load(), chaosReplay(rng, space))
	})
	run("addbatch", 2, func(rng *rand.Rand) {
		batch := make([]*library.Replay, 0, 8)
		for i := 0; i < 8; i++ {
			batch = append(batch, chaosReplay(rng, space))
		}
		lib.Add(gen.Load(), batch...)
	})
	run("remove", 2, func(rng *rand.Rand) {
		lib.Remove(gen.Load(), fmt.Sprintf("/chaos/%d.rep", rng.Intn(space)))
	})
	run("alias", 2, func(rng *rand.Rand) {
		sum := sha256.Sum256([]byte(fmt.Sprintf("chaos-%d", rng.Intn(space))))
		lib.Alias(gen.Load(), library.FileRef{
			Path:    fmt.Sprintf("/chaos/alias-%d.rep", rng.Intn(space)),
			ModTime: time.Unix(int64(rng.Intn(1000)), 0),
		}, sum)
	})
	run("stagepromote", 1, func(rng *rand.Rand) {
		next := gen.Add(1)
		lib.Stage(next)
		for i := 0; i < 5; i++ {
			lib.Add(next, chaosReplay(rng, space))
		}
		lib.Promote(next)
		time.Sleep(time.Millisecond)
	})
	run("reset", 1, func(rng *rand.Rand) {
		time.Sleep(3 * time.Millisecond)
		lib.Reset(gen.Load())
	})
	run("flush", 1, func(rng *rand.Rand) {
		lib.Flush()
	})
	run("filter", 3, func(rng *rand.Rand) {
		_ = lib.SetFilter(randomFilter(rng))
		_ = lib.Filter()
	})
	run("progress", 2, func(rng *rand.Rand) {
		lib.SetProgress(library.ProgressState{
			Generation: gen.Load(), Phase: library.PhaseBackfill,
			Total: rng.Intn(100), Loaded: rng.Intn(100),
		})
	})
	run("read", 8, func(rng *rand.Rand) {
		v := lib.View()
		_ = v.Len()
		_ = v.Corpus()
		for _, r := range v.Replays() {
			_ = r.Path()
			_ = r.OneOnOne()
			for i := range r.Players {
				_ = r.PlayerID(uint8(i))
			}
		}
		for _, k := range v.PlayerKeys() {
			for _, ref := range v.PlayerGames(k) {
				_ = ref.Player().Name
				_ = ref.ID()
			}
		}
		_, _ = v.ByID(int64(rng.Intn(space)))
		_ = v.Memo("chaos:count", func() any { return v.Len() })
	})
	run("snapshot", 4, func(rng *rand.Rand) {
		s := lib.Snapshot()
		_ = s.Len()
		_ = s.PlayerKeys()
		_, _ = s.ByID(7)
		_, _ = s.ByPath(fmt.Sprintf("/chaos/%d.rep", rng.Intn(space)))
		_, _ = s.ByChecksum(sha256.Sum256([]byte(fmt.Sprintf("chaos-%d", rng.Intn(space)))))
		for _, ref := range s.PlayerGames("p1") {
			_ = ref.Player().Key
		}
	})
	run("subscribe", 3, func(rng *rand.Rand) {
		_, ch, cancel := lib.Subscribe()
		deadline := time.After(5 * time.Millisecond)
		for {
			select {
			case _, ok := <-ch:
				if !ok {
					cancel()
					return
				}
			case <-deadline:
				cancel()
				return
			}
		}
	})

	time.Sleep(chaosDuration())
	close(stop)
	wg.Wait()
}
