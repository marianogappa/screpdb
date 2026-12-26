package enginepass

import (
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

type RerunStatus struct {
	// Outdated is how many games hold engine data from an older engine version.
	Outdated int
	// Queued is how many of them are waiting in the queue, which StopRerun empties.
	Queued int
	// Updating is how many of them are queued or running for any reason, the background pass included.
	Updating int
	// Checking means the cached digests are still being read, so Outdated is not final yet.
	Checking bool
}

func (r *Runner) RerunStatus() RerunStatus {
	var s RerunStatus
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rec := range r.lib.Snapshot().Replays {
		if !outdated(rec) {
			continue
		}
		s.Outdated++
		if _, queued := r.queue.byChecksum[rec.Checksum]; queued || r.running[rec.Checksum] != nil {
			s.Updating++
		}
	}
	s.Checking = !r.settled
	for _, j := range r.queue.byChecksum {
		if j.upgrade {
			s.Queued++
		}
	}
	return s
}

// Rerun queues every game with engine data from an older engine version, behind the games that have
// none yet. It reports how many it queued; zero when the engine is not running.
func (r *Runner) Rerun() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status.State != StateRunning {
		return 0
	}
	queued := 0
	for _, rec := range r.lib.Snapshot().Replays {
		if !outdated(rec) || r.running[rec.Checksum] != nil {
			continue
		}
		if _, ok := r.queue.byChecksum[rec.Checksum]; ok {
			continue
		}
		r.queue.push(&job{checksum: rec.Checksum, id: rec.ID, date: rec.Date, path: rec.Path(), upgrade: true})
		queued++
	}
	if queued > 0 {
		defer r.signal()
	}
	return queued
}

// StopRerun drops every queued redo of an older digest, whoever queued it, and cancels the ones running: a
// bulk redo costs hours of CPU and must always be stoppable. The game someone has open keeps its pass, and
// first passes of new games stay.
func (r *Runner) StopRerun() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for checksum, j := range r.queue.byChecksum {
		focused := r.queue.hasFocus && r.queue.focus == checksum
		if j.upgrade && !j.opened && !focused {
			r.queue.remove(checksum)
		}
	}
	for _, cancel := range r.bulkCancels {
		cancel()
	}
}

func outdated(rec *library.Replay) bool {
	return rec.EngineData != nil && rec.EngineData.EngineVersion < engine.EngineVersion && !rec.Flags.Has(library.FlagSuperseded)
}
