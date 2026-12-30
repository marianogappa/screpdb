package engine

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"slices"
	"time"
)

// CheckpointFormat versions the CheckpointSet encoding.
const CheckpointFormat = 1

// stretchesAtOnce is how many parts of one game run at once: on an 8-core laptop a long 8-player game ran 2.2
// times faster in 3 parts, and past that the cores slow each other down and the gain flattens.
const stretchesAtOnce = 3

func stretchLimit() int { return min(stretchesAtOnce, max(1, runtime.NumCPU()/2)) }

// CheckpointPolicy decides whether a pass leaves checkpoints behind, for a later jump into the game to start near
// where it goes.
type CheckpointPolicy struct {
	// Target is the longest a jump should replay. Passes shorter than it leave no checkpoints.
	Target time.Duration
}

// costSpacing keeps checkpoints at least this many times their own cost apart, so taking them adds at most
// about 5% to a pass.
const costSpacing = 20

// MaxStored bounds a game's stored checkpoints, about 0.4 MB each: when a pass has more, every other one is dropped
// and the spacing doubles, so a pass of any length keeps evenly spaced ones.
const MaxStored = 32

// checkpointCollector takes checkpoints along a pass at growing wall-time intervals, starting once the pass
// has run half the target.
type checkpointCollector struct {
	policy CheckpointPolicy
	every  time.Duration
	next   time.Duration
	taken  []Checkpoint
}

func newCheckpointCollector(p CheckpointPolicy) *checkpointCollector {
	every := max(p.Target/4, time.Millisecond)
	return &checkpointCollector{policy: p, every: every, next: p.Target / 2}
}

func (c *checkpointCollector) due(elapsed time.Duration) bool { return elapsed >= c.next }

func (c *checkpointCollector) add(frame int32, elapsed, cost time.Duration, blob []byte) {
	c.every = max(c.every, costSpacing*cost)
	c.taken = append(c.taken, Checkpoint{Frame: frame, Elapsed: elapsed, Data: blob})
	if len(c.taken) > MaxStored {
		c.taken = everyOther(c.taken)
		c.every *= 2
	}
	c.next = elapsed + c.every
}

func everyOther(cps []Checkpoint) []Checkpoint {
	kept := make([]Checkpoint, 0, len(cps)/2)
	for i, c := range cps {
		if i%2 == 1 {
			kept = append(kept, c)
		}
	}
	return kept
}

// set is what a pass that took total leaves behind: nil when it was short enough to need nothing.
func (c *checkpointCollector) set(total time.Duration) *CheckpointSet {
	if total <= c.policy.Target || len(c.taken) == 0 {
		return nil
	}
	return &CheckpointSet{SimTime: total, Checkpoints: c.taken}
}

// FilledSet makes a set to store, thinned to MaxStored, of the checkpoints a fill took at most about every apart and
// the starts it filled from. The starts were timed by another run, perhaps on a busier machine, so the time up to one
// counts as what the fill leaves before it.
func FilledSet(filled, starts []Checkpoint, every time.Duration) *CheckpointSet {
	cps := append(slices.Clone(starts), filled...)
	slices.SortStableFunc(cps, func(a, b Checkpoint) int { return cmp.Compare(a.Frame, b.Frame) })
	cps = slices.CompactFunc(cps, func(a, b Checkpoint) bool { return a.Frame == b.Frame })
	isStart := map[int32]bool{}
	for _, c := range starts {
		isStart[c.Frame] = true
	}
	var at, last time.Duration
	for i, c := range cps {
		took := max(0, c.Elapsed-last)
		if isStart[c.Frame] {
			took = min(took, every)
		}
		last = c.Elapsed
		at += took
		cps[i].Elapsed = at
	}
	for len(cps) > MaxStored {
		cps = everyOther(cps)
	}
	return &CheckpointSet{SimTime: at, Checkpoints: cps}
}

// LongestJump is the most engine time a jump into the game replays when it starts from these checkpoints.
func (s *CheckpointSet) LongestJump() time.Duration {
	var longest, last time.Duration
	for _, c := range s.Checkpoints {
		longest = max(longest, c.Elapsed-last)
		last = c.Elapsed
	}
	return max(longest, s.SimTime-last)
}

// LiveCheckpoints hands out a pass's checkpoints while it runs, so someone already watching the game can jump
// anywhere the pass has been without a second run of the game.
type LiveCheckpoints struct {
	// Every is the engine time between checkpoints.
	Every time.Duration
	// Wanted reports whether anyone still uses them; while it is false the pass takes none.
	Wanted func() bool
	Emit   func(Checkpoint)
	next   time.Duration
}

func (l *LiveCheckpoints) due(elapsed time.Duration) bool {
	return elapsed >= max(l.next, l.Every) && l.Wanted()
}

func (l *LiveCheckpoints) add(c Checkpoint, cost time.Duration) {
	l.next = c.Elapsed + max(l.Every, denseCostSpacing*cost)
	l.Emit(c)
}

// Checkpoint is the engine saved at one frame of a pass; openbw.Resume continues the game from it.
type Checkpoint struct {
	Frame int32
	// Elapsed is the engine time it takes to get here from the start of the game.
	Elapsed time.Duration
	Data    []byte
}

// CheckpointSet is what a pass leaves behind for a long game: a few checkpoints and how long the pass took.
type CheckpointSet struct {
	SimTime     time.Duration
	Checkpoints []Checkpoint
}

const checkpointSetMagic = "CKS1"

func (s *CheckpointSet) Encode() []byte {
	var b bytes.Buffer
	b.WriteString(checkpointSetMagic)
	_ = binary.Write(&b, binary.LittleEndian, int64(s.SimTime))
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(s.Checkpoints)))
	for _, c := range s.Checkpoints {
		_ = binary.Write(&b, binary.LittleEndian, c.Frame)
		_ = binary.Write(&b, binary.LittleEndian, int64(c.Elapsed))
		_ = binary.Write(&b, binary.LittleEndian, uint32(len(c.Data)))
		b.Write(c.Data)
	}
	return b.Bytes()
}

var errCheckpointSet = errors.New("engine: corrupt checkpoint set")

func DecodeCheckpointSet(b []byte) (*CheckpointSet, error) {
	r := bytes.NewReader(b)
	magic := make([]byte, len(checkpointSetMagic))
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != checkpointSetMagic {
		return nil, errCheckpointSet
	}
	var simTime int64
	var n uint32
	if binary.Read(r, binary.LittleEndian, &simTime) != nil || binary.Read(r, binary.LittleEndian, &n) != nil || int(n) > r.Len() {
		return nil, errCheckpointSet
	}
	s := &CheckpointSet{SimTime: time.Duration(simTime)}
	for range n {
		var c Checkpoint
		var elapsed int64
		var size uint32
		if binary.Read(r, binary.LittleEndian, &c.Frame) != nil || binary.Read(r, binary.LittleEndian, &elapsed) != nil ||
			binary.Read(r, binary.LittleEndian, &size) != nil || int(size) > r.Len() {
			return nil, errCheckpointSet
		}
		c.Elapsed = time.Duration(elapsed)
		c.Data = make([]byte, size)
		if _, err := io.ReadFull(r, c.Data); err != nil {
			return nil, errCheckpointSet
		}
		s.Checkpoints = append(s.Checkpoints, c)
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("%w: %d trailing bytes", errCheckpointSet, r.Len())
	}
	return s, nil
}

// SimHash names the simulator build checkpoints belong to: they survive EngineVersion bumps that only change
// detectors, and openbw.Resume refuses any whose engine state layout differs anyway.
func SimHash(dataHash [32]byte) [32]byte {
	h := sha256.New()
	h.Write(dataHash[:])
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path != "github.com/marianogappa/openbw-go" {
				continue
			}
			if dep.Replace != nil {
				dep = dep.Replace
			}
			fmt.Fprintf(h, "%s %s %s", dep.Path, dep.Version, dep.Sum)
		}
	}
	return [32]byte(h.Sum(nil))
}
