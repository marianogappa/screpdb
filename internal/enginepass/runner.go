// Package enginepass upgrades the in-memory library from command-inferred ("fast") data to engine data,
// one replay at a time, in the background. Digests are cached on disk, so a warm launch upgrades every
// replay in seconds and only new replays, or an EngineVersion bump, cost engine passes.
package enginepass

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"log"
	"maps"
	"math"
	"runtime"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/engine/macro"
	"github.com/marianogappa/screpdb/internal/engine/moments"
	"github.com/marianogappa/screpdb/internal/engine/openers"
	"github.com/marianogappa/screpdb/internal/gamedata"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/power"
)

const (
	limitRecheck = 3 * time.Second
	libraryPoll  = 500 * time.Millisecond
)

type Options struct {
	Library   *library.Library
	CachePath string
	// SnapshotPath holds exact snapshots of the games someone opened; empty disables them.
	SnapshotPath string
	// CheckpointPath holds engine checkpoints of the long games someone opened, so the next run of one can
	// start from them; empty disables them. CheckpointCap bounds the file's live records, oldest dropped
	// first.
	CheckpointPath string
	CheckpointCap  int64
	// CheckpointTarget is how long a run of a game someone opens should take; longer passes leave
	// checkpoints. Zero means DefaultCheckpointTarget.
	CheckpointTarget time.Duration
	// Workers is how many engine passes may run at once. It is asked every few seconds, so the limit can
	// change while the runner works; nil means DefaultWorkers.
	Workers func() int
	// OpenData loads the game data; nil means engine.OpenGameData, which finds the SC:R install.
	OpenData func() (*engine.Data, error)
	// LowPriority runs workers on low-priority OS threads; off in tests.
	LowPriority bool
	Logf        func(format string, args ...any)
	// Features names the game events of a trusted digest that the games list shows; nil leaves them out.
	Features func(checksum [32]byte, d *engine.Digest) []string
	// Ready, when set, is called once the runner has queued the library it found: from then on Pending and Focus
	// answer for its games.
	Ready func()
	// Idle, when set, is called once nobody has watched a game for a while, to free what watching keeps in memory.
	Idle func()
	// Keep, when set, says which games keep their digest after they leave the library.
	Keep func(checksum [32]byte) bool
}

type State uint8

const (
	StateStarting State = iota
	// StateOff means there is no StarCraft: Remastered install: only the fast pass runs.
	StateOff
	StateRunning
	StateFailed
)

type Status struct {
	State  State
	Reason string
	Queued int
}

type Runner struct {
	opts Options
	lib  *library.Library

	mu      sync.Mutex
	queue   *queue
	running map[[32]byte]*job
	// bulkCancels stops the running redos of older digests that nobody has open, for StopRerun.
	bulkCancels map[[32]byte]context.CancelFunc
	status      Status
	data        *engine.Data
	dataHash    [32]byte
	cache       *digestcache.Cache
	snapCache   *digestcache.Cache
	ckptCache   *digestcache.Cache
	simHash     [32]byte
	snapLocks   map[[32]byte]*sync.Mutex
	// snapMem keeps the snapshots of the last few games opened decoded, so stepping through a game's events
	// does not read and inflate its whole cache entry again for each one.
	snapMem   map[[32]byte]map[int]engine.Snapshot
	snapOrder [][32]byte
	// snapNone are the seconds a game has no snapshot for, past its last frame: asking for them again
	// would replay the whole game to learn it once more.
	snapNone map[[32]byte]map[int]bool
	// dense holds close-spaced checkpoints, in memory only, of the last games someone viewed the map of, so
	// a jump anywhere in them replays a second or two instead of a whole stretch.
	dense      map[[32]byte]*denseGame
	denseOrder [][32]byte
	view       viewing
	// broken are the games whose digest a detector panicked on. They show the fast pass's data for this run; the
	// next launch tries again, as a newer version may read them.
	broken map[[32]byte]bool
	// focused is how many passes Focus has running.
	focused int
	limit   int
	active  int
	// settled turns true once every replay loaded at startup has its cached digest applied or is queued.
	settled bool

	wake     chan struct{}
	stop     chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
	wg       sync.WaitGroup
}

const (
	DefaultCheckpointCap = 100 << 20
	// snapshotCap bounds the exact snapshots kept on disk; a game evicted from them is run again when opened.
	snapshotCap             = 50 << 20
	DefaultCheckpointTarget = 5 * time.Second
)

// DefaultWorkers leaves at least half the machine to everything else.
func DefaultWorkers() int { return max(1, runtime.NumCPU()/2-1) }

func AllWorkers() int { return runtime.NumCPU() }

func New(opts Options) *Runner {
	if opts.Workers == nil {
		opts.Workers = DefaultWorkers
	}
	if opts.OpenData == nil {
		opts.OpenData = engine.OpenGameData
	}
	if opts.Logf == nil {
		opts.Logf = log.Printf
	}
	if opts.CheckpointCap == 0 {
		opts.CheckpointCap = DefaultCheckpointCap
	}
	if opts.CheckpointTarget == 0 {
		opts.CheckpointTarget = DefaultCheckpointTarget
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{opts: opts, lib: opts.Library, queue: newQueue(), view: newViewing(), wake: make(chan struct{}, 1), stop: make(chan struct{}), ctx: ctx, cancel: cancel}
}

// Start prepares the game data and the cache, then upgrades the library until Close. Without a
// StarCraft: Remastered install it stops at once in StateOff.
func (r *Runner) Start() {
	r.wg.Go(func() {
		defer crashreport.GuardNonFatal(func() { r.setState(StateFailed, "the engine pass stopped after an internal error") })
		r.run()
	})
}

func (r *Runner) Close() {
	r.stopOnce.Do(func() {
		close(r.stop)
		r.cancel()
	})
	r.wg.Wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cache != nil {
		r.cache.Close()
	}
	if r.snapCache != nil {
		r.snapCache.Close()
	}
	if r.ckptCache != nil {
		r.ckptCache.Close()
	}
}

func (r *Runner) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.status
	s.Queued = r.queue.len()
	return s
}

// Digest reads a replay's full digest from the cache, for pages that need more than the summary.
func (r *Runner) Digest(checksum [32]byte) (*engine.Digest, bool) {
	r.mu.Lock()
	cache := r.cache
	r.mu.Unlock()
	if cache == nil || r.IsSetAside(checksum) {
		return nil, false
	}
	entry, _, ok, err := r.cached(cache, checksum)
	if err != nil || !ok || entry.Failed != "" {
		return nil, false
	}
	d, err := engine.Decode(entry.Digest)
	return d, err == nil
}

var ErrNotReady = errors.New("enginepass: the engine is not running")

// Snapshots gives the exact map at each requested second of a replay. Seconds already cached cost
// nothing; the rest cost one engine pass up to the last of them, run on the caller's goroutine because
// someone is waiting for it. Concurrent requests for one replay share that pass.
func (r *Runner) Snapshots(ctx context.Context, checksum [32]byte, path string, seconds []int) (map[int]engine.Snapshot, error) {
	r.mu.Lock()
	data, snapCache := r.data, r.snapCache
	if data == nil || snapCache == nil {
		r.mu.Unlock()
		return nil, ErrNotReady
	}
	lock, ok := r.snapLocks[checksum]
	if !ok {
		lock = &sync.Mutex{}
		r.snapLocks[checksum] = lock
	}
	r.mu.Unlock()
	lock.Lock()
	defer lock.Unlock()

	key := r.key(checksum)
	have := r.rememberedSnapshots(checksum)
	if have == nil {
		have = map[int]engine.Snapshot{}
		if entry, ok, err := snapCache.Get(key); err == nil && ok && entry.Failed == "" {
			if decoded, err := engine.DecodeSnapshots(entry.Digest); err == nil {
				have = decoded
			}
		}
	}
	none := r.secondsWithoutSnapshot(checksum)
	var missing []int
	for _, s := range seconds {
		if _, ok := have[s]; !ok && !none[s] {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		defer r.beginView(checksum)()
		b, err := iofacade.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if sha256.Sum256(b) != checksum {
			return nil, fmt.Errorf("enginepass: %s changed since it was loaded", path)
		}
		stored := r.Checkpoints(checksum)
		res, err := engine.SnapshotsFrom(ctx, b, data, missing, startsOf(r.denseCheckpoints(checksum), stored), r.checkpointPolicyFor(checksum))
		if err != nil {
			return nil, err
		}
		fresh := res.Snapshots
		if res.Refused {
			r.dropCheckpoints(checksum)
			r.forgetDense(checksum)
			stored = nil
		}
		r.storeCheckpoints(checksum, res.Checkpoints)
		if res.Checkpoints != nil {
			stored = res.Checkpoints
		}
		r.fillDense(checksum, b, data, stored, engine.FrameAt(missing[0]))
		for s, snap := range fresh {
			have[s] = snap
		}
		r.markWithoutSnapshot(checksum, missing, fresh)
		if encoded, err := engine.EncodeSnapshots(have); err == nil {
			if err := snapCache.Put(key, digestcache.Entry{Digest: encoded}); err != nil {
				r.opts.Logf("Engine snapshots: %v", err)
			} else if _, err := snapCache.Evict(snapshotCap); err != nil {
				r.opts.Logf("Engine snapshots: %v", err)
			}
		}
	}
	r.rememberSnapshots(checksum, have)
	out := make(map[int]engine.Snapshot, len(seconds))
	for _, s := range seconds {
		if snap, ok := have[s]; ok {
			out[s] = snap
		}
	}
	return out, nil
}

func startsOf(dense []engine.Checkpoint, stored *engine.CheckpointSet) []engine.Checkpoint {
	if stored == nil {
		return dense
	}
	return append(dense, stored.Checkpoints...)
}

// ClipRequest is a part of a game to record: what it draws in View from frame From to frame To (see
// engine.RenderClip).
type ClipRequest struct {
	Checksum [32]byte
	Path     string
	From, To int32
	View     image.Rectangle
	Subject  *engine.Subject
	// Ahead is a clip nobody waits for yet.
	Ahead bool
}

// Clip records req, resuming from the game's nearest checkpoint, and starts filling the ones it lacks for the next
// clip.
func (r *Runner) Clip(ctx context.Context, req ClipRequest) (*engine.Clip, error) {
	r.mu.Lock()
	data := r.data
	r.mu.Unlock()
	if data == nil {
		return nil, ErrNotReady
	}
	release, err := r.takeSlot(ctx, req.Checksum, req.Ahead)
	if err != nil {
		return nil, err
	}
	defer release()
	b, err := iofacade.ReadFile(req.Path)
	if err != nil {
		return nil, err
	}
	if sha256.Sum256(b) != req.Checksum {
		return nil, fmt.Errorf("enginepass: %s changed since it was loaded", req.Path)
	}
	stored := r.Checkpoints(req.Checksum)
	clip, err := engine.RenderSubjectClip(ctx, b, data, startsOf(r.denseCheckpoints(req.Checksum), stored), req.From, req.To, req.View, req.Subject)
	if err != nil {
		return nil, err
	}
	r.fillDense(req.Checksum, b, data, stored, req.From)
	return clip, nil
}

const snapMemGames = 4

// recentGames is how many of the newest files' passes leave checkpoints without anyone opening them: about a
// gaming session, or what was just downloaded. They cost no pass of their own, and being few they can neither
// fill the cache nor push out the games people do open.
const recentGames = 12

func (r *Runner) rememberedSnapshots(checksum [32]byte) map[int]engine.Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapMem[checksum]
}

func (r *Runner) secondsWithoutSnapshot(checksum [32]byte) map[int]bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.snapNone[checksum])
}

func (r *Runner) markWithoutSnapshot(checksum [32]byte, asked []int, got map[int]engine.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range asked {
		if _, ok := got[s]; ok {
			continue
		}
		if r.snapNone[checksum] == nil {
			r.snapNone[checksum] = map[int]bool{}
		}
		r.snapNone[checksum][s] = true
	}
}

func (r *Runner) rememberSnapshots(checksum [32]byte, snaps map[int]engine.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.snapMem[checksum]; !ok {
		r.snapOrder = append(r.snapOrder, checksum)
	}
	r.snapMem[checksum] = snaps
	for len(r.snapOrder) > snapMemGames {
		delete(r.snapMem, r.snapOrder[0])
		r.snapOrder = r.snapOrder[1:]
	}
}

// Focus runs the replay the user has open now, on a worker of its own, instead of after the passes already
// running: a long team game on every worker would otherwise keep the open game waiting for minutes. It
// ignores the worker limit, which is for the background queue, not for the game someone just opened. With
// focusedPasses of them running, the newest one opened goes next.
//
// A game whose digest is from an older engine version the background pass leaves alone is redone now, while
// its page keeps showing that digest until the new one lands.
func (r *Runner) Focus(replayID int64) {
	rec, ok := r.lib.Snapshot().ByID(replayID)
	if !ok {
		return
	}
	r.mu.Lock()
	j, queued := r.queue.byChecksum[rec.Checksum]
	if running := r.running[rec.Checksum]; running != nil {
		running.hurry.Store(true)
	} else if !queued {
		switch {
		case rec.EngineData != nil && rec.EngineData.EngineVersion < engine.EngineVersion:
			j, queued = &job{checksum: rec.Checksum, id: rec.ID, arrived: rec.ModTime(), date: rec.Date, path: rec.Path(), upgrade: true, opened: true, onOpen: true}, true
		case rec.EngineData == nil && rec.Flags.Has(library.FlagSuperseded):
			// A hidden own copy is opened only when its complete copy could not be run: run it now.
			j, queued = &job{checksum: rec.Checksum, id: rec.ID, arrived: rec.ModTime(), date: rec.Date, path: rec.Path()}, true
		}
	}
	if queued && r.status.State == StateRunning {
		j.opened = true
		r.queue.remove(rec.Checksum)
		if r.focused < focusedPasses {
			r.focused++
			r.startOpenedLocked(j)
			r.mu.Unlock()
			r.wg.Go(func() { r.passFocused(j) })
			return
		}
		r.queue.push(j)
	}
	r.queue.setFocus(rec.Checksum)
	r.mu.Unlock()
	r.signal()
}

// focusedPasses is how many opened games run their pass at once beside the background ones.
const focusedPasses = 2

func (r *Runner) startOpenedLocked(j *job) {
	r.markRunningLocked(j)
	j.dense = r.densePassLocked(j.checksum)
}

// passFocused runs an opened game's pass, then that of the last game opened meanwhile, if a worker has not taken it.
func (r *Runner) passFocused(j *job) {
	for j != nil {
		r.passJob(j)
		r.mu.Lock()
		if j = r.queue.popFocus(); j != nil && r.running[j.checksum] == nil && r.ctx.Err() == nil {
			r.startOpenedLocked(j)
		} else {
			j = nil
			r.focused--
		}
		r.mu.Unlock()
	}
}

// Pending reports whether the replay is waiting for, or in, its first engine pass. A game redone on a newer
// engine version is not pending: its page shows the older digest meanwhile.
func (r *Runner) Pending(replayID int64) bool {
	rec, ok := r.lib.Snapshot().ByID(replayID)
	if !ok || rec.EngineData != nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, queued := r.queue.byChecksum[rec.Checksum]
	return queued || r.running[rec.Checksum] != nil
}

// Upgrading reports whether a replay that already has engine data is being redone on a newer engine version:
// its page shows the older data meanwhile.
func (r *Runner) Upgrading(replayID int64) bool {
	rec, ok := r.lib.Snapshot().ByID(replayID)
	if !ok || rec.EngineData == nil || rec.EngineData.EngineVersion >= engine.EngineVersion {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, queued := r.queue.byChecksum[rec.Checksum]
	return queued || r.running[rec.Checksum] != nil
}

// Unavailable reports whether the engine pass settled the replay without data the dashboard can use:
// the engine could not run it, or it drifted from the real game.
func (r *Runner) Unavailable(replayID int64) bool {
	rec, ok := r.lib.Snapshot().ByID(replayID)
	if !ok {
		return false
	}
	if r.IsSetAside(rec.Checksum) {
		return true
	}
	if rec.EngineData != nil {
		return rec.EngineData.LowConfidence
	}
	r.mu.Lock()
	cache, running := r.cache, r.status.State == StateRunning
	r.mu.Unlock()
	if !running || cache == nil {
		return false
	}
	entry, _, ok, err := r.cached(cache, rec.Checksum)
	return err == nil && ok && entry.Failed != ""
}

func (r *Runner) setState(s State, reason string) {
	r.mu.Lock()
	r.status.State, r.status.Reason = s, reason
	r.mu.Unlock()
}

// Engine work starts only once the library has read the whole folder: the fast pass must load as fast
// as it does without the engine, and extracting game data or decoding digests would compete with it.
func (r *Runner) waitForLibrary() bool {
	for !r.lib.Progress().Complete() {
		select {
		case <-r.stop:
			return false
		case <-time.After(libraryPoll):
		}
	}
	return true
}

func (r *Runner) run() {
	if !r.waitForLibrary() {
		return
	}
	data, err := r.opts.OpenData()
	if errors.Is(err, gamedata.ErrNoInstall) {
		r.setState(StateOff, "no StarCraft: Remastered install found")
		r.opts.Logf("Engine pass off: no StarCraft: Remastered install found; using command-inferred data only")
		return
	}
	if err != nil {
		r.setState(StateFailed, err.Error())
		r.opts.Logf("Engine pass off: %v", err)
		return
	}
	var dataHash [32]byte
	if _, err := hex.Decode(dataHash[:], []byte(data.FilesHash())); err != nil {
		r.setState(StateFailed, "game data hash: "+err.Error())
		return
	}
	readable := func(k digestcache.Key) bool {
		return engine.Readable(k.EngineVersion) && k.DataHash == dataHash
	}
	current := func(k digestcache.Key) bool {
		return k.EngineVersion == engine.EngineVersion && k.DataHash == dataHash
	}
	cache, err := digestcache.Open(r.opts.CachePath, readable)
	if err != nil {
		r.setState(StateFailed, err.Error())
		r.opts.Logf("Engine pass off: %v", err)
		return
	}
	var snapCache *digestcache.Cache
	if r.opts.SnapshotPath != "" {
		if snapCache, err = digestcache.Open(r.opts.SnapshotPath, current); err != nil {
			r.opts.Logf("Engine snapshots off: %v", err)
		}
	}
	simHash := engine.SimHash(dataHash)
	var ckptCache *digestcache.Cache
	if r.opts.CheckpointPath != "" {
		currentCheckpoint := func(k digestcache.Key) bool {
			return k.EngineVersion == engine.CheckpointFormat && k.DataHash == simHash
		}
		if ckptCache, err = digestcache.Open(r.opts.CheckpointPath, currentCheckpoint); err != nil {
			r.opts.Logf("Engine checkpoints off: %v", err)
		}
	}
	r.mu.Lock()
	r.data, r.dataHash, r.cache, r.snapCache = data, dataHash, cache, snapCache
	r.ckptCache, r.simHash = ckptCache, simHash
	r.snapLocks = map[[32]byte]*sync.Mutex{}
	r.snapMem = map[[32]byte]map[int]engine.Snapshot{}
	r.snapNone = map[[32]byte]map[int]bool{}
	r.status.State = StateRunning
	r.mu.Unlock()
	r.updateLimit()

	_, events, cancel := r.lib.Subscribe()
	defer cancel()
	r.enqueue(r.lib.Snapshot().Replays)
	r.mu.Lock()
	r.settled = true
	r.mu.Unlock()
	if r.opts.Ready != nil {
		r.opts.Ready()
	}
	r.pruneDigests(r.lib.Snapshot().Replays)
	for range AllWorkers() {
		r.wg.Go(r.work)
	}
	recheck := time.NewTicker(limitRecheck)
	defer recheck.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-recheck.C:
			r.updateLimit()
			r.freeIdle(time.Now())
		case ev, ok := <-events:
			if !ok {
				return
			}
			r.onEvent(ev)
		}
	}
}

// pruneDigests drops the digests of games no longer in the library, unless opts.Keep wants them. A library mostly
// without digests is another folder, perhaps opened for a moment: the digests stay until it has its own, as making
// them again takes hours.
func (r *Runner) pruneDigests(records []*library.Replay) {
	defer crashreport.GuardQuietly()
	inLibrary := make(map[[32]byte]bool, len(records))
	withDigest := 0
	for _, rec := range records {
		inLibrary[rec.Checksum] = true
		if r.hasDigest(rec.Checksum) {
			withDigest++
		}
	}
	if withDigest == 0 || withDigest*2 < len(records) {
		return
	}
	pruned, err := r.cache.Prune(func(checksum [32]byte) bool {
		return inLibrary[checksum] || r.opts.Keep != nil && r.opts.Keep(checksum)
	})
	if err != nil {
		r.opts.Logf("Engine pass: cleaning old digests: %v", err)
	} else if pruned > 0 {
		r.opts.Logf("Engine pass: dropped the digests of %d games no longer in the library", pruned)
	}
}

func (r *Runner) onEvent(ev library.Event) {
	defer crashreport.GuardQuietly()
	if ev.Kind != library.EventCorpus {
		return
	}
	snap := r.lib.Snapshot()
	var added []*library.Replay
	for _, id := range ev.Added {
		if rec, ok := snap.ByID(id); ok {
			added = append(added, rec)
		}
	}
	r.mu.Lock()
	for _, id := range ev.Removed {
		for checksum, j := range r.queue.byChecksum {
			if j.id == id {
				r.queue.remove(checksum)
				break
			}
		}
	}
	for _, rec := range added {
		if ownPath, ok := library.CompleteBasePath(rec.Path()); ok {
			if own, ok := snap.ByPath(ownPath); ok {
				r.queue.remove(own.Checksum)
			}
		}
	}
	r.mu.Unlock()
	r.enqueue(added)
}

// enqueue applies cached digests at once and queues the rest for an engine pass.
func (r *Runner) enqueue(records []*library.Replay) {
	queued := 0
	for _, rec := range records {
		if rec.EngineData != nil && !engine.UpgradeInBackground(rec.EngineData.EngineVersion) {
			continue
		}
		// The user's own copy of a game whose complete copy is in the library is hidden, so its pass is
		// only worth running when the complete copy's gave nothing usable: then it is the game's only
		// engine data, and Skill reads it.
		if rec.Flags.Has(library.FlagSuperseded) && !r.completeUnusable(rec) {
			continue
		}
		upgrade := rec.EngineData != nil
		if !upgrade {
			if settled, version := r.applyCached(rec.Checksum); settled {
				if version == engine.EngineVersion || !engine.UpgradeInBackground(version) {
					continue
				}
				upgrade = true
			}
		}
		r.mu.Lock()
		r.queue.push(&job{checksum: rec.Checksum, id: rec.ID, arrived: rec.ModTime(), date: rec.Date, path: rec.Path(), upgrade: upgrade})
		r.mu.Unlock()
		queued++
	}
	if queued > 0 {
		r.signal()
	}
}

// completeUnusable reports whether own is the user's copy of a game whose complete copy the engine settled
// without usable data: it could not run it, or it drifted.
func (r *Runner) completeUnusable(own *library.Replay) bool {
	complete, ok := r.lib.Snapshot().ByPath(library.CompletePathFor(own.Path()))
	if !ok || complete == own {
		return false
	}
	if complete.EngineData != nil {
		return complete.EngineData.LowConfidence
	}
	entry, _, ok, err := r.cached(r.cache, complete.Checksum)
	return r.IsSetAside(complete.Checksum) || err == nil && ok && entry.Failed != ""
}

// enqueueOwnCopy queues the user's own copy of a complete copy whose pass just settled unusable.
func (r *Runner) enqueueOwnCopy(completeChecksum [32]byte) {
	snap := r.lib.Snapshot()
	complete, ok := snap.ByChecksum(completeChecksum)
	if !ok {
		return
	}
	ownPath, isComplete := library.CompleteBasePath(complete.Path())
	if !isComplete {
		return
	}
	if own, ok := snap.ByPath(ownPath); ok && own.EngineData == nil {
		r.enqueue([]*library.Replay{own})
	}
}

func (r *Runner) key(checksum [32]byte) digestcache.Key {
	return digestcache.Key{Checksum: checksum, EngineVersion: engine.EngineVersion, DataHash: r.dataHash}
}

// cached is a replay's newest readable cache record and its engine version.
func (r *Runner) cached(cache *digestcache.Cache, checksum [32]byte) (digestcache.Entry, int32, bool, error) {
	for v := int32(engine.EngineVersion); v >= engine.OldestReadableEngineVersion; v-- {
		k := r.key(checksum)
		k.EngineVersion = v
		if entry, ok, err := cache.Get(k); err != nil || ok {
			return entry, v, ok, err
		}
	}
	return digestcache.Entry{}, 0, false, nil
}

func (r *Runner) hasDigest(checksum [32]byte) bool {
	k := r.key(checksum)
	for ; k.EngineVersion >= engine.OldestReadableEngineVersion; k.EngineVersion-- {
		if r.cache.Has(k) {
			return true
		}
	}
	return false
}

// applyCached reports whether the cache settled this replay, a digest to apply or a failed pass not to retry,
// and the engine version that settled it.
func (r *Runner) applyCached(checksum [32]byte) (bool, int32) {
	entry, version, ok, err := r.cached(r.cache, checksum)
	if err != nil || !ok {
		return false, 0
	}
	if entry.Failed != "" {
		return true, version
	}
	d, err := engine.Decode(entry.Digest)
	if err != nil {
		return false, 0
	}
	if data := r.trySummarize(checksum, d); data != nil {
		r.lib.SetEngineData(checksum, data)
	}
	return true, version
}

func (r *Runner) signal() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// updateLimit applies a new worker limit. A lower one lets the passes in flight finish and hands out no
// new jobs until fewer than the limit run.
func (r *Runner) updateLimit() {
	limit := min(max(1, r.opts.Workers()), AllWorkers())
	r.mu.Lock()
	grew := limit > r.limit
	r.limit = limit
	r.mu.Unlock()
	if grew {
		r.signal()
	}
}

func (r *Runner) work() {
	if r.opts.LowPriority {
		power.LowerThreadPriority()
	}
	for {
		j := r.next()
		if j == nil {
			return
		}
		r.workOn(j)
	}
}

func (r *Runner) workOn(j *job) {
	defer r.done()
	defer crashreport.GuardQuietly()
	j.background = r.opts.LowPriority
	r.process(j)
	if r.opts.LowPriority && !j.background {
		power.LowerThreadPriority()
	}
}

func (r *Runner) done() {
	r.mu.Lock()
	r.active--
	r.mu.Unlock()
	r.signal()
}

// next blocks until a job is due and fewer than the limit run, or returns nil once Close is called.
func (r *Runner) next() *job {
	for {
		r.mu.Lock()
		var j *job
		if r.active < r.limit {
			j = r.queue.pop()
		}
		if j != nil {
			r.active++
		}
		more := r.queue.len() > 0 && r.active < r.limit
		r.mu.Unlock()
		if j != nil {
			if more {
				r.signal()
			}
			return j
		}
		select {
		case <-r.stop:
			return nil
		case <-r.wake:
		}
	}
}

func (r *Runner) process(j *job) {
	r.mu.Lock()
	if r.running[j.checksum] != nil {
		r.mu.Unlock()
		return
	}
	if j.opened {
		r.startOpenedLocked(j)
	} else {
		r.markRunningLocked(j)
	}
	r.mu.Unlock()
	r.passJob(j)
}

// markRunningLocked claims a replay's pass before its goroutine starts, so a page asking about it right after
// sees it running rather than idle.
func (r *Runner) markRunningLocked(j *job) {
	if r.running == nil {
		r.running = map[[32]byte]*job{}
	}
	r.running[j.checksum] = j
}

// hurryUp gives the pass's thread normal priority once someone opens the game it runs: on macOS a background
// thread gets a fraction of a core, and the reader would wait minutes for a pass that takes seconds.
func (j *job) hurryUp() {
	if j.background && j.hurry.Load() {
		j.background = false
		power.NormalThreadPriority()
	}
}

// passJob runs a claimed pass. A replay that panics it loses its engine data for this run and nothing else.
func (r *Runner) passJob(j *job) {
	defer crashreport.GuardNonFatal(func() { r.SetAside(j.checksum) })
	passed := false
	defer func() {
		if !passed {
			r.dropDense(j.checksum, j.dense)
		}
		r.mu.Lock()
		delete(r.running, j.checksum)
		r.mu.Unlock()
	}()
	if j.upgrade {
		if r.cache.Has(r.key(j.checksum)) {
			return
		}
	} else if settled, _ := r.applyCached(j.checksum); settled {
		return
	}
	b, err := iofacade.ReadFile(j.path)
	if err != nil || sha256.Sum256(b) != j.checksum {
		return
	}
	ctx := r.ctx
	if j.upgrade && !j.opened {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(r.ctx)
		defer cancel()
		r.mu.Lock()
		if r.bulkCancels == nil {
			r.bulkCancels = map[[32]byte]context.CancelFunc{}
		}
		r.bulkCancels[j.checksum] = cancel
		r.mu.Unlock()
		defer func() {
			r.mu.Lock()
			delete(r.bulkCancels, j.checksum)
			r.mu.Unlock()
		}()
	}
	d, err := r.pass(ctx, b, r.checkpointPolicy(j), engine.PassHooks{Tick: j.hurryUp, Live: r.liveCheckpoints(j.checksum, j.dense)})
	if ctx.Err() != nil {
		return
	}
	passed = err == nil
	if err != nil {
		if putErr := r.cache.Put(r.key(j.checksum), digestcache.Entry{Failed: err.Error()}); putErr != nil {
			r.opts.Logf("Engine pass: %v", putErr)
		}
		r.enqueueOwnCopy(j.checksum)
		return
	}
	encoded, err := engine.Encode(d)
	if err != nil {
		return
	}
	if err := r.cache.Put(r.key(j.checksum), digestcache.Entry{Digest: encoded}); err != nil {
		r.opts.Logf("Engine pass: %v", err)
	}
	if r.covered(r.Checkpoints(j.checksum)) {
		r.dropDense(j.checksum, j.dense)
	}
	data := r.trySummarize(j.checksum, d)
	if data != nil {
		r.lib.SetEngineData(j.checksum, data)
	}
	if data == nil || data.LowConfidence {
		r.enqueueOwnCopy(j.checksum)
	}
}

// SetAside leaves a replay whose digest panicked a detector without engine data for the rest of this run.
func (r *Runner) SetAside(checksum [32]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.broken == nil {
		r.broken = map[[32]byte]bool{}
	}
	r.broken[checksum] = true
}

func (r *Runner) IsSetAside(checksum [32]byte) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.broken[checksum]
}

// trySummarize is summarize, or nil when a detector panics on the digest.
func (r *Runner) trySummarize(checksum [32]byte, d *engine.Digest) (data *library.EngineData) {
	defer func() {
		if p := recover(); p != nil {
			crashreport.ReportPanicQuietly(p, debug.Stack())
			r.SetAside(checksum)
			data = nil
		}
	}()
	return r.summarize(checksum, d)
}

func (r *Runner) summarize(checksum [32]byte, d *engine.Digest) *library.EngineData {
	money, bases, buildOrders := false, []moments.Base(nil), []library.Marker(nil)
	if rec, ok := r.lib.Snapshot().ByChecksum(checksum); ok {
		money, bases = rec.MapKind == library.MapKindMoney, moments.LayoutBases(rec.Layout)
		buildOrders = openers.Markers(d, rec)
	}
	data := Summarize(d, bases, money)
	data.Markers = buildOrders
	if r.opts.Features != nil && !data.LowConfidence {
		data.Features = r.opts.Features(checksum, d)
	}
	return data
}

// checkpointPolicy asks for checkpoints only in the pass of a game someone opened or is likely to open next
// (recentGames): the rest gain nothing from a faster next run, and their checkpoints would push out the ones
// of games people do open.
func (r *Runner) checkpointPolicy(j *job) *engine.CheckpointPolicy {
	if !j.opened && !r.recent(j) {
		return nil
	}
	return r.checkpointPolicyFor(j.checksum)
}

// recent reports whether fewer than recentGames games have a newer file than j's.
func (r *Runner) recent(j *job) bool {
	if r.lib == nil {
		return false
	}
	newer := 0
	for _, rec := range r.lib.Snapshot().Replays {
		if rec.Checksum != j.checksum && !rec.Flags.Has(library.FlagSuperseded) && rec.ModTime().After(j.arrived) {
			if newer++; newer >= recentGames {
				return false
			}
		}
	}
	return true
}

func (r *Runner) checkpointPolicyFor(checksum [32]byte) *engine.CheckpointPolicy {
	if r.ckptCache == nil || r.covered(r.Checkpoints(checksum)) {
		return nil
	}
	return &engine.CheckpointPolicy{Target: r.opts.CheckpointTarget}
}

func (r *Runner) dropCheckpoints(checksum [32]byte) {
	if r.ckptCache == nil {
		return
	}
	if err := r.ckptCache.Delete(r.checkpointKey(checksum)); err != nil {
		r.opts.Logf("Engine checkpoints: %v", err)
	}
}

func (r *Runner) checkpointKey(checksum [32]byte) digestcache.Key {
	return digestcache.Key{Checksum: checksum, EngineVersion: engine.CheckpointFormat, DataHash: r.simHash}
}

// Checkpoints gives the checkpoints stored for a replay, nil when it has none.
func (r *Runner) Checkpoints(checksum [32]byte) *engine.CheckpointSet {
	r.mu.Lock()
	cache := r.ckptCache
	r.mu.Unlock()
	if cache == nil {
		return nil
	}
	entry, ok, err := cache.Get(r.checkpointKey(checksum))
	if err != nil || !ok || entry.Failed != "" {
		return nil
	}
	set, err := engine.DecodeCheckpointSet(entry.Digest)
	if err != nil {
		return nil
	}
	return set
}

func (r *Runner) storeCheckpoints(checksum [32]byte, set *engine.CheckpointSet) {
	if set == nil || r.ckptCache == nil {
		return
	}
	if err := r.ckptCache.Put(r.checkpointKey(checksum), digestcache.Entry{Digest: set.Encode()}); err != nil {
		r.opts.Logf("Engine checkpoints: %v", err)
		return
	}
	if _, err := r.ckptCache.Evict(r.opts.CheckpointCap); err != nil {
		r.opts.Logf("Engine checkpoints: %v", err)
	}
}

// pass turns a panic into a failed pass so one bad replay neither stops the worker nor is retried.
func (r *Runner) pass(ctx context.Context, replay []byte, policy *engine.CheckpointPolicy, hooks engine.PassHooks) (d *engine.Digest, err error) {
	defer func() {
		if p := recover(); p != nil {
			crashreport.ReportPanic(p, debug.Stack())
			err = fmt.Errorf("panic in the engine pass: %v", p)
		}
	}()
	d, set, err := engine.PassWithCheckpoints(ctx, replay, r.data, policy, hooks)
	if err == nil {
		r.storeCheckpoints(sha256.Sum256(replay), set)
	}
	return d, err
}

// Summarize runs the digest detectors; it is what each launch does with a cached digest, so detector
// changes reach users without new engine passes. Money maps measure worker production to 8:00 and banked
// resources over the first 20 minutes: economies saturate early, and banking piles up late.
func Summarize(d *engine.Digest, bases []moments.Base, moneyMap bool) *library.EngineData {
	data := &library.EngineData{
		EngineVersion: d.EngineVersion,
		LowConfidence: d.Confidence() == engine.ConfidenceLow,
		TrustedUntil:  uint32(max(d.TrustedUntil(), 0)),
	}
	data.ResultsKnown = !data.LowConfidence
	data.Results = engineResults(d)
	workersUntil, banked := macro.WorkerWindowEnd, map[int8]float32{}
	if moneyMap {
		workersUntil = macro.MoneyMapWorkerWindowEnd
		for _, p := range macro.Compute(macro.FirstSeconds(d, macro.MoneyMapBankedWindowEnd)) {
			banked[p.Slot] = float32(p.FloatSeconds) / float32(max(1, p.Seconds))
		}
	}
	terran, wave := mutaWaveOf(d, bases)
	for _, p := range macro.Compute(d) {
		ep := enginePlayer(p)
		ep.BankedShare = float32(p.FloatSeconds) / float32(max(1, p.Seconds))
		if b, ok := banked[p.Slot]; ok {
			ep.BankedShare = b
		}
		ep.HallBusy, ep.LarvaPerHatch = float32(math.NaN()), float32(math.NaN())
		if w, ok := macro.WorkerProductionOf(d, p.Slot, workersUntil); ok {
			if w.Zerg {
				ep.LarvaPerHatch = float32(w.LarvaPerHatchery)
			} else {
				ep.HallBusy = float32(w.HallBusy)
			}
		}
		use := macro.ArmyUseOf(d, p.Slot)
		ep.IdleArmyShare, ep.ArmyValue = float32(use.IdleShare), float32(use.Value)
		ep.ArmyStartCadence = float32(macro.ArmyStartCadence(d, p.Slot, p.Seconds))
		if p.Slot == terran {
			setMutaArrival(&ep, wave)
		}
		data.Players = append(data.Players, ep)
	}
	return data
}

func engineResults(d *engine.Digest) []library.EngineResult {
	playerIDs := map[int8]int32{}
	for _, p := range d.Players {
		playerIDs[p.Slot] = p.PlayerID
	}
	var results []library.EngineResult
	for _, o := range d.Outcomes {
		id, ok := playerIDs[o.Owner]
		if !ok || id < 0 {
			continue
		}
		kind := library.EngineLeft
		switch o.Kind {
		case engine.OutcomeDropped:
			kind = library.EngineDropped
		case engine.OutcomeDefeated:
			kind = library.EngineDefeated
		case engine.OutcomeWon:
			kind = library.EngineWon
		}
		results = append(results, library.EngineResult{ReplayPlayerID: uint8(id), Kind: kind, Frame: uint32(max(o.Frame, 0))})
	}
	return results
}

func clampU16s(values []int) []uint16 {
	out := make([]uint16, len(values))
	for i, v := range values {
		out[i] = uint16(min(max(v, 0), math.MaxUint16))
	}
	return out
}

func enginePlayer(p macro.Player) library.EnginePlayer {
	return library.EnginePlayer{
		Slot:                 uint8(p.Slot),
		Seconds:              uint16(min(p.Seconds, math.MaxUint16)),
		SupplyBlockedSeconds: uint16(min(p.SupplyBlockedSeconds, math.MaxUint16)),
		SupplyBlocks:         uint16(min(p.SupplyBlocks, math.MaxUint16)),
		BlocksPer100Supply:   float32(p.BlocksPer100Supply),
		SpareSupply:          float32(p.SpareSupply),
		SpendingQuotient:     float32(p.SpendingQuotient),
		IncomePerMinute:      float32(p.IncomePerMinute),
		AverageUnspent:       float32(p.AverageUnspent),
		UnspentPerIncome:     float32(p.UnspentPerIncome),
		WorkerIdleShare:      float32(p.WorkerIdleShare),
		ProductionIdleShare:  float32(p.ProductionIdleShare),
		WorkersBy6Min:        uint16(min(p.WorkersBy6Min, math.MaxUint16)),
		SecondsTo40Workers:   float32(p.SecondsTo40Workers),
		FloatSeconds:         uint16(min(p.FloatSeconds, math.MaxUint16)),
		Income:               clampU16s(p.Income),
		Workers:              clampU16s(p.Workers),
	}
}

func mutaWaveOf(d *engine.Digest, bases []moments.Base) (int8, *moments.MutaWave) {
	zerg, terran, ok := moments.OneVsOneTvZ(d)
	if !ok {
		return -1, nil
	}
	return terran, moments.DetectMutaWave(d, bases, zerg, terran)
}

func setMutaArrival(ep *library.EnginePlayer, w *moments.MutaWave) {
	if w == nil || w.Arrival == engine.NoFrame {
		return
	}
	ep.MutaArrivalKnown = true
	ep.TurretsAtMutaArrival = uint8(min(w.TurretsUp, math.MaxUint8))
	ep.WorkersLostToMutas = uint16(min(w.Game.Workers, math.MaxUint16))
	ep.TurretLeadOnMutas = library.NoTurretLead
	if len(w.TurretsReady) > 0 {
		ep.TurretLeadOnMutas = int16(engine.Second(w.Arrival - slices.Min(w.TurretsReady)))
	}
}
