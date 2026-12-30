package enginepass

import (
	"container/heap"
	"sync/atomic"
	"time"
)

type job struct {
	checksum [32]byte
	id       int64
	// arrived is when the replay's file was written: a replay downloaded now goes first however old its game.
	arrived time.Time
	date    time.Time
	path    string
	// upgrade re-runs a replay whose digest is from an older, still readable engine version: it waits
	// until every replay without engine data is done.
	upgrade bool
	// opened marks the pass for the game someone has open: stopping a bulk update leaves it running.
	opened bool
	// onOpen marks a redo nothing but opening the game asked for.
	onOpen bool
	// dense takes the pass's checkpoints as it runs, for the game's viewer; nil when nobody needs them.
	dense *denseGame
	// hurry asks the running pass for normal priority: someone opened its game. background says the pass still
	// has a background thread's priority; only that thread touches it.
	hurry      atomic.Bool
	background bool
	index      int
}

// queue orders pending engine passes: the replay the user has open first, then the newest file first. New
// replays from the file watcher are the newest, so they come next without a tier of their own.
type queue struct {
	byChecksum map[[32]byte]*job
	byArrival  jobHeap
	focus      [32]byte
	hasFocus   bool
}

func newQueue() *queue { return &queue{byChecksum: map[[32]byte]*job{}} }

func (q *queue) push(j *job) {
	if old, ok := q.byChecksum[j.checksum]; ok {
		heap.Remove(&q.byArrival, old.index)
	}
	q.byChecksum[j.checksum] = j
	heap.Push(&q.byArrival, j)
}

func (q *queue) remove(checksum [32]byte) {
	if j, ok := q.byChecksum[checksum]; ok {
		heap.Remove(&q.byArrival, j.index)
		delete(q.byChecksum, checksum)
	}
}

// setFocus puts a replay first. The one that was, still waiting, goes back to its place, or leaves when only
// opening it asked for its pass.
func (q *queue) setFocus(checksum [32]byte) {
	if old, ok := q.byChecksum[q.focus]; ok && q.hasFocus && q.focus != checksum {
		if old.onOpen {
			q.remove(old.checksum)
		}
		old.opened = false
	}
	q.focus, q.hasFocus = checksum, true
}

// popFocus takes the replay the user has open, when it is still waiting.
func (q *queue) popFocus() *job {
	if !q.hasFocus {
		return nil
	}
	q.hasFocus = false
	j, ok := q.byChecksum[q.focus]
	if !ok {
		return nil
	}
	q.remove(j.checksum)
	j.opened = true
	j.hurry.Store(true)
	return j
}

func (q *queue) pop() *job {
	if j := q.popFocus(); j != nil {
		return j
	}
	if len(q.byArrival) == 0 {
		return nil
	}
	j := heap.Pop(&q.byArrival).(*job)
	delete(q.byChecksum, j.checksum)
	return j
}

func (q *queue) len() int { return len(q.byChecksum) }

type jobHeap []*job

func (h jobHeap) Len() int { return len(h) }

func (h jobHeap) Less(i, k int) bool {
	if h[i].upgrade != h[k].upgrade {
		return !h[i].upgrade
	}
	if !h[i].arrived.Equal(h[k].arrived) {
		return h[i].arrived.After(h[k].arrived)
	}
	if !h[i].date.Equal(h[k].date) {
		return h[i].date.After(h[k].date)
	}
	return h[i].id > h[k].id
}

func (h jobHeap) Swap(i, k int) {
	h[i], h[k] = h[k], h[i]
	h[i].index, h[k].index = i, k
}

func (h *jobHeap) Push(x any) {
	j := x.(*job)
	j.index = len(*h)
	*h = append(*h, j)
}

func (h *jobHeap) Pop() any {
	old := *h
	j := old[len(old)-1]
	old[len(old)-1] = nil
	*h = old[:len(old)-1]
	return j
}
