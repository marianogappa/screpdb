package enginepass

import (
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

type RerunStatus struct {
	// Outdated is how many games hold engine data from an older engine version.
	Outdated int
	// Queued is how many of them are waiting for a rerun the user asked for.
	Queued int
	// Checking means the cached digests are still being read, so Outdated is not final yet.
	Checking bool
}

func (r *Runner) RerunStatus() RerunStatus {
	var s RerunStatus
	for _, rec := range r.lib.Snapshot().Replays {
		if outdated(rec) {
			s.Outdated++
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s.Checking = !r.settled
	for _, j := range r.queue.byChecksum {
		if j.rerun {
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
		if !outdated(rec) || r.running[rec.Checksum] {
			continue
		}
		if _, ok := r.queue.byChecksum[rec.Checksum]; ok {
			continue
		}
		r.queue.push(&job{checksum: rec.Checksum, id: rec.ID, date: rec.Date, path: rec.Path(), upgrade: true, rerun: true})
		queued++
	}
	if queued > 0 {
		defer r.signal()
	}
	return queued
}

// StopRerun drops the queued reruns; passes already running finish.
func (r *Runner) StopRerun() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for checksum, j := range r.queue.byChecksum {
		if j.rerun {
			r.queue.remove(checksum)
		}
	}
}

func outdated(rec *library.Replay) bool {
	return rec.EngineData != nil && rec.EngineData.EngineVersion < engine.EngineVersion && !rec.Flags.Has(library.FlagSuperseded)
}
