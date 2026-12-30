package engine

import (
	"bytes"
	"cmp"
	"compress/flate"
	"context"
	"fmt"
	"io"
	"maps"
	"math"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/crashreport"
)

const snapshotMagic = "SNP3"

// ProgressDone is the Progress of a unit that is not being built or morphed.
const ProgressDone = 255

// SnapshotUnit is one unit or building as the engine had it, in map pixels.
type SnapshotUnit struct {
	Type      uint16
	Owner     int8
	X, Y      int32
	Completed bool
	Burrowed  bool
	Cloaked   bool
	Lifted    bool
	// Progress is how far a construction, warp-in or morph is, 0..254 of 255; ProgressDone otherwise.
	Progress uint8
}

// Snapshot is the whole map at one second: every unit and building of every player, workers included,
// and the map's creep, one bit per tile, row by row (CreepW tiles wide).
type Snapshot struct {
	Second int
	Units  []SnapshotUnit
	CreepW int
	Creep  []byte
	// Tileset is the map's tileset index, 0 (Badlands) to 7 (Twilight).
	Tileset int
}

func (s Snapshot) HasCreep(tx, ty int) bool {
	i := ty*s.CreepW + tx
	return s.CreepW > 0 && tx >= 0 && tx < s.CreepW && i >= 0 && i/8 < len(s.Creep) && s.Creep[i/8]&(1<<(i%8)) != 0
}

// Snapshots replays the game up to the last requested second and reads the engine's state at each one.
// It costs one engine pass up to that second; callers cache the result.
func Snapshots(ctx context.Context, replay []byte, data *Data, seconds []int) (map[int]Snapshot, error) {
	res, err := SnapshotsFrom(ctx, replay, data, seconds, nil, nil)
	return res.Snapshots, err
}

// SnapshotsResult is what SnapshotsFrom read, and what it learned about checkpoints on the way.
type SnapshotsResult struct {
	Snapshots map[int]Snapshot
	// Refused is set when a checkpoint did not resume, from another engine build or game data: the caller
	// should drop the game's checkpoints. The seconds it covered were read by playing from the start.
	Refused bool
	// Checkpoints are new ones left by a run from the start, when a policy asked for them.
	Checkpoints *CheckpointSet
}

// snapshotStep is how far a run advances between context and checkpoint checks: ten game seconds.
const snapshotStep = 240

// SnapshotsFrom is Snapshots that starts each second's run from the latest checkpoint before it, and runs the
// stretches between checkpoints at once. With policy and no checkpoints, the run from the start leaves new
// ones behind as a pass does.
func SnapshotsFrom(ctx context.Context, replay []byte, data *Data, seconds []int, checkpoints []Checkpoint, policy *CheckpointPolicy) (SnapshotsResult, error) {
	wanted := slices.Clone(seconds)
	slices.Sort(wanted)
	wanted = slices.Compact(wanted)
	cps := slices.Clone(checkpoints)
	slices.SortFunc(cps, func(a, b Checkpoint) int { return cmp.Compare(a.Frame, b.Frame) })
	groups := map[int][]int{}
	for _, sec := range wanted {
		from := -1
		for i, c := range cps {
			if c.Frame <= FrameAt(sec) {
				from = i
			}
		}
		groups[from] = append(groups[from], sec)
	}
	if len(cps) > 0 {
		policy = nil
	}
	var (
		mu  sync.Mutex
		res = SnapshotsResult{Snapshots: map[int]Snapshot{}}
	)
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(stretchLimit())
	for from, secs := range groups {
		eg.Go(func() (err error) {
			defer func() {
				if p := recover(); p != nil {
					crashreport.ReportPanic(p, debug.Stack())
					err = fmt.Errorf("engine snapshots: panic: %v", p)
				}
			}()
			var start []byte
			if from >= 0 {
				start = cps[from].Data
			}
			var collector *checkpointCollector
			if from < 0 && policy != nil {
				collector = newCheckpointCollector(*policy)
			}
			snaps, refused, set, err := snapshotRun(ctx, replay, data, start, secs, collector)
			mu.Lock()
			defer mu.Unlock()
			maps.Copy(res.Snapshots, snaps)
			res.Refused = res.Refused || refused
			if set != nil {
				res.Checkpoints = set
			}
			return err
		})
	}
	if err := eg.Wait(); err != nil {
		return SnapshotsResult{}, err
	}
	return res, nil
}

func snapshotOptions(data *Data) openbw.Options {
	return openbw.Options{Data: data, Kinds: openbw.NoKinds, Engine: &openbw.EngineOptions{}}
}

// snapshotRun reads the seconds of one stretch, from checkpoint start or, with none or one that does not
// resume, from the start of the game.
func snapshotRun(ctx context.Context, replay []byte, data *Data, start []byte, secs []int, collector *checkpointCollector) (map[int]Snapshot, bool, *CheckpointSet, error) {
	var e *openbw.Game
	refused := false
	if start != nil {
		var err error
		if e, err = openbw.Resume(replay, snapshotOptions(data), start); err != nil {
			refused, e = true, nil
		}
	}
	if e == nil {
		var err error
		if e, err = openbw.Open(replay, snapshotOptions(data)); err != nil {
			return nil, refused, nil, fmt.Errorf("engine snapshots: %w", err)
		}
	}
	began := time.Now()
	out := map[int]Snapshot{}
	for _, sec := range secs {
		frame := FrameAt(sec)
		if frame > e.EndFrame() {
			break
		}
		for e.Frame() < frame && !e.Done() {
			if err := ctx.Err(); err != nil {
				return nil, refused, nil, err
			}
			if err := e.AdvanceTo(min(frame, e.Frame()+snapshotStep)); err != nil {
				return nil, refused, nil, fmt.Errorf("engine snapshots: %w", err)
			}
			if collector != nil {
				if elapsed := time.Since(began); collector.due(elapsed) {
					if blob, err := e.Checkpoint(); err == nil {
						collector.add(e.Frame(), elapsed, time.Since(began)-elapsed, blob)
					}
				}
			}
		}
		if err := e.Err(); err != nil {
			return nil, refused, nil, fmt.Errorf("engine snapshots: %w", err)
		}
		out[sec] = readSnapshot(e, sec)
	}
	var set *CheckpointSet
	if collector != nil {
		set = collector.set(time.Since(began))
	}
	return out, refused, set, nil
}

func readSnapshot(e *openbw.Game, sec int) Snapshot {
	st := e.Engine().State()
	snap := Snapshot{Second: sec}
	for u := range e.Units() {
		if u.Owner > maxPlayerSlot || u.Dying || u.Loaded || u.Hallucination || u.Type == larvaType {
			continue
		}
		raw := st.UnitsContainer.TryGet(uint(u.ID.Index() - 1))
		if raw == nil || hidden(raw) {
			continue
		}
		snap.Units = append(snap.Units, SnapshotUnit{
			Type: uint16(u.Type), Owner: u.Owner, X: u.X, Y: u.Y,
			Completed: u.Completed, Burrowed: u.Burrowed, Cloaked: u.Cloaked,
			Lifted:   raw.UnitType.Flags&bwgame.UnitTypeTFlagBuilding != 0 && raw.StatusFlags&bwgame.UnitStatusFlagFlying != 0,
			Progress: progress(raw),
		})
	}
	snap.CreepW, snap.Creep = creepBits(st)
	snap.Tileset = int(st.Game.TilesetIndex)
	return snap
}

// hidden is a unit the game does not draw: one still being trained inside its building, or a worker
// inside a Refinery.
func hidden(u *bwgame.Unit) bool {
	return u.Sprite == nil || u.Sprite.Flags&bwgame.SpriteFlagHidden != 0
}

// progress measures a construction against the type it becomes: the building itself, or for a morph
// (Egg, Cocoon, Hatchery to Lair, Creep Colony to Sunken) the head of its build queue.
func progress(u *bwgame.Unit) uint8 {
	morphing := u.OrderType != nil && (u.OrderType.ID == bwgame.OrdersIncompleteMorphing || u.OrderType.ID == bwgame.OrdersZergUnitMorph)
	if u.StatusFlags&bwgame.UnitStatusFlagCompleted != 0 && !morphing {
		return ProgressDone
	}
	total := u.UnitType.BuildTime
	if morphing && !u.BuildQueue.Empty() && u.BuildQueue.Front() != nil {
		total = u.BuildQueue.Front().BuildTime
	}
	if total <= 0 {
		return ProgressDone
	}
	done := float64(total-u.RemainingBuildTime) / float64(total)
	return uint8(max(0, min(254, int(done*254))))
}

func creepBits(st *bwgame.State) (int, []byte) {
	w, h := int(st.Game.MapTileWidth), int(st.Game.MapTileHeight)
	if w == 0 || h == 0 || len(st.Tiles) < w*h {
		return 0, nil
	}
	bits := make([]byte, (w*h+7)/8)
	found := false
	for i := range w * h {
		if st.Tiles[i].Flags&bwgame.TileFlagHasCreep != 0 {
			bits[i/8] |= 1 << (i % 8)
			found = true
		}
	}
	if !found {
		return w, nil
	}
	return w, bits
}

const (
	flagCompleted = 1 << iota
	flagBurrowed
	flagCloaked
	flagLifted
)

func EncodeSnapshots(snaps map[int]Snapshot) ([]byte, error) {
	var w writer
	secs := make([]int, 0, len(snaps))
	for s := range snaps {
		secs = append(secs, s)
	}
	slices.Sort(secs)
	w.uint(uint64(len(secs)))
	for _, s := range secs {
		w.uint(uint64(s))
		units := snaps[s].Units
		w.uint(uint64(len(units)))
		for _, u := range units {
			var flags uint64
			if u.Completed {
				flags |= flagCompleted
			}
			if u.Burrowed {
				flags |= flagBurrowed
			}
			if u.Cloaked {
				flags |= flagCloaked
			}
			if u.Lifted {
				flags |= flagLifted
			}
			w.uint(uint64(u.Type))
			w.int(int64(u.Owner))
			w.int(int64(u.X))
			w.int(int64(u.Y))
			w.uint(flags)
			w.uint(uint64(u.Progress))
		}
		w.uint(uint64(snaps[s].CreepW))
		w.str(string(snaps[s].Creep))
		w.uint(uint64(snaps[s].Tileset))
	}
	var out bytes.Buffer
	out.WriteString(snapshotMagic)
	fw, err := flate.NewWriter(&out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(w.buf); err != nil {
		return nil, err
	}
	if err := fw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func DecodeSnapshots(b []byte) (map[int]Snapshot, error) {
	if !bytes.HasPrefix(b, []byte(snapshotMagic)) {
		return nil, errCorrupt
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(b[len(snapshotMagic):])))
	if err != nil {
		return nil, fmt.Errorf("engine snapshots: %w", err)
	}
	r := reader{buf: raw}
	out := map[int]Snapshot{}
	for range r.count() {
		sec := int(r.uint())
		snap := Snapshot{Second: sec, Units: makeN[[]SnapshotUnit](r.count())}
		for i := range snap.Units {
			u := &snap.Units[i]
			u.Type = uint16(r.uint())
			u.Owner = int8(r.int())
			u.X = int32(r.int())
			u.Y = int32(r.int())
			flags := r.uint()
			u.Completed, u.Burrowed, u.Cloaked, u.Lifted = flags&flagCompleted != 0, flags&flagBurrowed != 0, flags&flagCloaked != 0, flags&flagLifted != 0
			u.Progress = uint8(r.uint())
		}
		snap.CreepW = int(r.uint())
		if creep := r.str(); creep != "" {
			snap.Creep = []byte(creep)
		}
		snap.Tileset = int(r.uint())
		out[sec] = snap
	}
	if r.err != nil || len(r.buf) != 0 {
		return nil, errCorrupt
	}
	return out, nil
}

// DenseFill is how DenseCheckpoints fills a game.
type DenseFill struct {
	// Every is about the engine time between checkpoints, so a jump anywhere later replays at most that long.
	Every time.Duration
	// Near is a frame of the stretch to fill first; those after it follow, then those before.
	Near int32
	// Wait, when set, blocks while someone waits for the engine, or until ctx ends.
	Wait func(ctx context.Context)
	// Emit may be called from several goroutines at once.
	Emit func(Checkpoint)
}

type stretch struct {
	start Checkpoint
	until int32
}

// stretchesFrom are the parts of a game between starts, the one holding frame near first.
func stretchesFrom(starts []Checkpoint, near int32) []stretch {
	cps := slices.Clone(starts)
	slices.SortFunc(cps, func(a, b Checkpoint) int { return cmp.Compare(a.Frame, b.Frame) })
	out := []stretch{{until: math.MaxInt32}}
	first := 0
	for _, c := range cps {
		out[len(out)-1].until = c.Frame
		if c.Frame <= near {
			first = len(out)
		}
		out = append(out, stretch{start: c, until: math.MaxInt32})
	}
	return append(slices.Clone(out[first:]), out[:first]...)
}

// DenseCheckpoints plays the whole game, from the start and from each of starts, a few stretches at once, and
// emits a checkpoint about every fill.Every of engine time.
func DenseCheckpoints(ctx context.Context, replay []byte, data *Data, starts []Checkpoint, fill DenseFill) error {
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(stretchLimit())
	for _, s := range stretchesFrom(starts, fill.Near) {
		eg.Go(func() (err error) {
			defer func() {
				if p := recover(); p != nil {
					crashreport.ReportPanic(p, debug.Stack())
					err = fmt.Errorf("engine checkpoints: panic: %v", p)
				}
			}()
			return denseStretch(ctx, replay, data, s, fill)
		})
	}
	return eg.Wait()
}

func denseStretch(ctx context.Context, replay []byte, data *Data, s stretch, fill DenseFill) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var e *openbw.Game
	var err error
	if s.start.Data != nil {
		e, err = openbw.Resume(replay, snapshotOptions(data), s.start.Data)
	} else {
		e, err = openbw.Open(replay, snapshotOptions(data))
	}
	if err != nil {
		return fmt.Errorf("engine checkpoints: %w", err)
	}
	var elapsed time.Duration
	next := fill.Every
	for !e.Done() && e.Frame() < s.until {
		if fill.Wait != nil {
			fill.Wait(ctx)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		began := time.Now()
		if err := e.AdvanceTo(min(s.until, e.Frame()+snapshotStep)); err != nil {
			return fmt.Errorf("engine checkpoints: %w", err)
		}
		elapsed += time.Since(began)
		if elapsed < next || e.Done() || e.Frame() >= s.until {
			continue
		}
		began = time.Now()
		blob, err := e.Checkpoint()
		if err != nil {
			return nil
		}
		fill.Emit(Checkpoint{Frame: e.Frame(), Elapsed: s.start.Elapsed + elapsed, Data: blob})
		next = elapsed + max(fill.Every, denseCostSpacing*time.Since(began))
	}
	return nil
}

// denseCostSpacing keeps dense checkpoints at least this many times their own cost apart: filling them runs
// beside someone viewing the game, so it may cost 10% more than a plain run, not more.
const denseCostSpacing = 10
