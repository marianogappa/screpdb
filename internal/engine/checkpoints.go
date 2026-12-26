package engine

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"slices"
	"time"
)

// CheckpointFormat versions the CheckpointSet encoding.
const CheckpointFormat = 1

// parallelSpeedup is the measured wall-time speedup of a long 8-player game split into this many chunks that
// run at once, on an 8-core laptop: past 3 chunks the cores slow each other down and the gain flattens.
var parallelSpeedup = []float64{0, 1, 1.65, 2.2}

// CheckpointPolicy decides how many checkpoints a pass leaves behind so a later run of the same game can be
// split into chunks that run at once.
type CheckpointPolicy struct {
	// Target is the wall time a later run should fit in. Passes shorter than it leave no checkpoints.
	Target time.Duration
	// Cores caps the chunks: more chunks than cores run no faster.
	Cores int
}

// Chunks is how many parts a pass that took total should run in next time: the fewest that fit in the
// target, or as many as help when none does.
func (p CheckpointPolicy) Chunks(total time.Duration) int {
	most := min(max(p.Cores, 1), len(parallelSpeedup)-1)
	for k := 1; k <= most; k++ {
		if float64(total)/parallelSpeedup[k] <= float64(p.Target) {
			return k
		}
	}
	return most
}

// costSpacing keeps checkpoints at least this many times their own cost apart, so taking them adds at most
// about 5% to a pass.
const costSpacing = 20

// maxProvisional bounds the checkpoints a pass holds in memory before choosing: when full, every other one is
// dropped and the spacing doubles, so a pass of any length keeps evenly spaced candidates.
const maxProvisional = 16

type provisional struct {
	frame   int32
	elapsed time.Duration
	blob    []byte
}

// checkpointCollector takes checkpoints along a pass at growing wall-time intervals, starting once the pass
// has run half the target, and keeps the ones the policy picks when the pass ends.
type checkpointCollector struct {
	policy CheckpointPolicy
	every  time.Duration
	next   time.Duration
	taken  []provisional
}

func newCheckpointCollector(p CheckpointPolicy) *checkpointCollector {
	every := max(p.Target/4, time.Millisecond)
	return &checkpointCollector{policy: p, every: every, next: p.Target / 2}
}

func (c *checkpointCollector) due(elapsed time.Duration) bool { return elapsed >= c.next }

func (c *checkpointCollector) add(frame int32, elapsed, cost time.Duration, blob []byte) {
	c.every = max(c.every, costSpacing*cost)
	c.taken = append(c.taken, provisional{frame: frame, elapsed: elapsed, blob: blob})
	if len(c.taken) > maxProvisional {
		kept := c.taken[:0]
		for i, p := range c.taken {
			if i%2 == 1 {
				kept = append(kept, p)
			}
		}
		clear(c.taken[len(kept):])
		c.taken = kept
		c.every *= 2
	}
	c.next = elapsed + c.every
}

// pick keeps, for each cut of the pass into equal-cost chunks, the checkpoint closest to it.
func (c *checkpointCollector) pick(total time.Duration) *CheckpointSet {
	k := c.policy.Chunks(total)
	if k <= 1 || len(c.taken) == 0 {
		return nil
	}
	set := &CheckpointSet{SimTime: total}
	used := map[int]bool{}
	for i := 1; i < k; i++ {
		cut := total * time.Duration(i) / time.Duration(k)
		best := -1
		for j, p := range c.taken {
			if used[j] {
				continue
			}
			if best < 0 || absDuration(p.elapsed-cut) < absDuration(c.taken[best].elapsed-cut) {
				best = j
			}
		}
		if best < 0 {
			break
		}
		used[best] = true
		set.Checkpoints = append(set.Checkpoints, Checkpoint{Frame: c.taken[best].frame, Elapsed: c.taken[best].elapsed, Data: c.taken[best].blob})
	}
	slices.SortFunc(set.Checkpoints, func(a, b Checkpoint) int { return cmp.Compare(a.Frame, b.Frame) })
	return set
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

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// Checkpoint is the engine saved at one frame of a pass; openbw.Resume continues the game from it.
type Checkpoint struct {
	Frame int32
	// Elapsed is the pass's wall time when it got here, to cut later runs into chunks of equal cost.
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
