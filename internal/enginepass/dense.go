package enginepass

import (
	"context"
	"runtime/debug"
	"slices"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	// denseGames is how many viewed games keep checkpoints in memory: only until they are stored, or for games so
	// short that a few small ones cover them.
	denseGames = 2
	// denseEvery is the engine time between dense checkpoints, so the longest jump replays about that long.
	denseEvery = 1500 * time.Millisecond
	// fillIdle stops filling a game nobody asked anything of for this long: its reader has left.
	fillIdle = 30 * time.Second
	// viewIdle frees what viewing keeps in memory once nobody has watched anything for this long.
	viewIdle = time.Minute
	// rendersAtOnce is how many clips someone waits for are rendered at once: each holds a whole game in memory,
	// and more of them only slow each other down.
	rendersAtOnce = 2
)

// denseGame's checkpoints come from a fill of its own, or from the game's engine pass when that runs while the
// game is open.
type denseGame struct {
	checkpoints []engine.Checkpoint
	cancel      context.CancelFunc
	filling     bool
	asked       time.Time
}

// viewing is what the viewer's requests share: how many wait for the engine, so background work gives way to
// them, and when the last one came.
type viewing struct {
	waiting int
	// clear is closed once nobody waits; nil while nobody does.
	clear chan struct{}
	last  time.Time
	slots chan struct{}
	ahead chan struct{}
}

func newViewing() viewing {
	return viewing{slots: make(chan struct{}, rendersAtOnce), ahead: make(chan struct{}, 1)}
}

// beginView has background engine work wait until the returned func is called.
func (r *Runner) beginView(checksum [32]byte) func() {
	r.mu.Lock()
	r.touchLocked(checksum)
	if r.view.waiting++; r.view.clear == nil {
		r.view.clear = make(chan struct{})
	}
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.touchLocked(checksum)
		if r.view.waiting--; r.view.waiting == 0 {
			close(r.view.clear)
			r.view.clear = nil
		}
	}
}

func (r *Runner) touchLocked(checksum [32]byte) {
	r.view.last = time.Now()
	if g := r.dense[checksum]; g != nil {
		g.asked = r.view.last
	}
}

// waitForViewers blocks while someone waits for the engine, or until ctx ends.
func (r *Runner) waitForViewers(ctx context.Context) {
	for ctx.Err() == nil {
		r.mu.Lock()
		nobody := r.view.clear
		r.mu.Unlock()
		if nobody == nil {
			return
		}
		select {
		case <-nobody:
		case <-ctx.Done():
		}
	}
}

// takeSlot waits for a turn to render, one kept apart for clips loaded ahead of need, which also let the ones someone
// waits for go first.
func (r *Runner) takeSlot(ctx context.Context, checksum [32]byte, ahead bool) (release func(), err error) {
	slots, done := r.view.slots, func() {}
	if ahead {
		slots = r.view.ahead
	} else {
		done = r.beginView(checksum)
	}
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		done()
		return nil, ctx.Err()
	}
	if ahead {
		r.waitForViewers(ctx)
	}
	if ctx.Err() != nil {
		<-slots
		done()
		return nil, ctx.Err()
	}
	return func() {
		<-slots
		done()
	}, nil
}

func (r *Runner) denseCheckpoints(checksum [32]byte) []engine.Checkpoint {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g := r.dense[checksum]; g != nil {
		return slices.Clone(g.checkpoints)
	}
	return nil
}

// covered reports whether a jump anywhere in a game starts near enough to a stored checkpoint.
func (r *Runner) covered(set *engine.CheckpointSet) bool {
	return set != nil && (set.LongestJump() <= r.opts.CheckpointTarget || len(set.Checkpoints) >= engine.MaxStored/2)
}

// fillDense starts filling a game's checkpoints in the background, from frame near on, unless the stored ones
// already cover it. Those of a long game are stored once complete and leave memory. Games viewed before the last
// denseGames stop filling and free theirs.
func (r *Runner) fillDense(checksum [32]byte, replay []byte, data *engine.Data, stored *engine.CheckpointSet, near int32) {
	if r.covered(stored) {
		return
	}
	r.mu.Lock()
	if _, ok := r.dense[checksum]; ok {
		r.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(r.ctx)
	g := r.addDenseLocked(checksum, cancel)
	g.filling = true
	r.mu.Unlock()
	var starts []engine.Checkpoint
	if stored != nil {
		starts = stored.Checkpoints
	}
	r.wg.Go(func() {
		defer crashreport.GuardNonFatal(cancel)
		err := engine.DenseCheckpoints(ctx, replay, data, starts, engine.DenseFill{
			Every: denseEvery,
			Near:  near,
			Wait:  r.waitForViewers,
			Emit: func(c engine.Checkpoint) {
				r.mu.Lock()
				defer r.mu.Unlock()
				if r.dense[checksum] == g {
					g.checkpoints = append(g.checkpoints, c)
				}
			},
		})
		if err != nil {
			if ctx.Err() == nil {
				r.opts.Logf("Engine checkpoints: %v", err)
			}
			return
		}
		r.keepDense(checksum, g, starts)
	})
}

// keepDense stores a completed fill, when the game is long enough to need it, and frees its memory.
func (r *Runner) keepDense(checksum [32]byte, g *denseGame, starts []engine.Checkpoint) {
	r.mu.Lock()
	g.filling = false
	set := engine.FilledSet(g.checkpoints, starts, denseEvery)
	current := r.dense[checksum] == g
	r.mu.Unlock()
	if !current || r.ckptCache == nil || set.SimTime <= r.opts.CheckpointTarget {
		return
	}
	r.storeCheckpoints(checksum, set)
	if r.Checkpoints(checksum) != nil {
		r.dropDense(checksum, g)
	}
}

func (r *Runner) addDenseLocked(checksum [32]byte, cancel context.CancelFunc) *denseGame {
	if r.dense == nil {
		r.dense = map[[32]byte]*denseGame{}
	}
	g := &denseGame{cancel: cancel, asked: time.Now()}
	r.dense[checksum] = g
	r.denseOrder = append(r.denseOrder, checksum)
	for len(r.denseOrder) > denseGames {
		r.forgetDenseLocked(r.denseOrder[0])
	}
	return g
}

// densePassLocked has the pass about to run for an opened game fill its dense checkpoints, instead of a second
// run of the same game beside it. It gives nil when the game is already being filled.
func (r *Runner) densePassLocked(checksum [32]byte) *denseGame {
	if r.dense[checksum] != nil {
		return nil
	}
	return r.addDenseLocked(checksum, func() {})
}

// liveCheckpoints feeds g from a pass for as long as g is one of the games being viewed.
func (r *Runner) liveCheckpoints(checksum [32]byte, g *denseGame) *engine.LiveCheckpoints {
	if g == nil {
		return nil
	}
	return &engine.LiveCheckpoints{
		Every: denseEvery,
		Wanted: func() bool {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.dense[checksum] == g
		},
		Emit: func(c engine.Checkpoint) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.dense[checksum] == g {
				g.checkpoints = append(g.checkpoints, c)
			}
		},
	}
}

// dropDense frees g: its pass did not finish, so the next view of the game fills it on its own, or its checkpoints
// are stored.
func (r *Runner) dropDense(checksum [32]byte, g *denseGame) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g != nil && r.dense[checksum] == g {
		r.forgetDenseLocked(checksum)
	}
}

func (r *Runner) forgetDense(checksum [32]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forgetDenseLocked(checksum)
}

func (r *Runner) forgetDenseLocked(checksum [32]byte) {
	if g := r.dense[checksum]; g != nil {
		g.cancel()
		delete(r.dense, checksum)
	}
	r.denseOrder = slices.DeleteFunc(r.denseOrder, func(c [32]byte) bool { return c == checksum })
}

// freeIdle stops fills whose reader has left and, once nobody has watched anything for viewIdle, frees all that
// viewing keeps in memory and gives it back to the system.
func (r *Runner) freeIdle(now time.Time) {
	r.mu.Lock()
	for checksum, g := range r.dense {
		if g.filling && r.view.waiting == 0 && now.Sub(g.asked) > fillIdle {
			r.forgetDenseLocked(checksum)
		}
	}
	idle := r.view.waiting == 0 && !r.view.last.IsZero() && now.Sub(r.view.last) > viewIdle
	if idle {
		r.view.last = time.Time{}
		for checksum := range r.dense {
			r.forgetDenseLocked(checksum)
		}
		r.snapOrder = nil
		clear(r.snapMem)
	}
	r.mu.Unlock()
	if !idle {
		return
	}
	if r.opts.Idle != nil {
		r.opts.Idle()
	}
	debug.FreeOSMemory()
}
