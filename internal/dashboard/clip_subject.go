package dashboard

import (
	"slices"

	"github.com/marianogappa/openbw-go/bwgame"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
)

const (
	// A recall's Arbiter flies in before it casts; the clip opens on it arriving.
	recallLeadSeconds = 10
	// A Nydus attack's clip opens just before the exit finishes, when it finished shortly before units came out.
	nydusLeadSeconds   = 2
	nydusOpenedWithin  = 30
	nydusExitReach     = 8 * 32
	subjectShuttleType = uint16(bwgame.UnitTypesProtossShuttle)
)

// subjectExtras are units an event is about that its unit types leave out: a stolen worker leaves in a Shuttle.
var subjectExtras = map[string][]uint16{"worker_stolen": {subjectShuttleType}}

// notSubject are units a camera must not follow even when the event names them: Spider Mines lie all over.
var notSubject = map[uint16]bool{uint16(bwgame.UnitTypesTerranVultureSpiderMine): true}

// clipSubject is what an event's clip camera follows: the actor's units of the event's types, and the units it
// names whoever owns them.
func clipSubject(m moments.Event) *workflowEngineSubject {
	s := &workflowEngineSubject{Slot: m.Actor, Units: slices.Clone(m.Members)}
	for _, t := range append(slices.Clone(m.Units), subjectExtras[m.Type]...) {
		if !notSubject[t] && !slices.Contains(s.Types, t) {
			s.Types = append(s.Types, t)
		}
	}
	if len(s.Types) == 0 && len(s.Units) == 0 {
		return nil
	}
	return s
}

// clipStart is when an event's clip opens, when its lead-up begins before its second, else 0.
func clipStart(dg *engine.Digest, m moments.Event) int64 {
	switch m.Type {
	case "recall":
		return int64(max(0, m.Second-recallLeadSeconds))
	case "nydus_attack":
		if dg == nil {
			return 0
		}
		latest := -1
		for _, p := range dg.Productions {
			if p.Type != uint16(bwgame.UnitTypesZergNydusCanal) || p.Owner != m.Actor || p.Complete == engine.NoFrame {
				continue
			}
			done := engine.Second(p.Complete)
			dx, dy := int64(p.X-m.X), int64(p.Y-m.Y)
			if done <= m.Second && done >= m.Second-nydusOpenedWithin && dx*dx+dy*dy <= nydusExitReach*nydusExitReach {
				latest = max(latest, done)
			}
		}
		if latest >= 0 {
			return int64(max(0, latest-nydusLeadSeconds))
		}
	}
	return 0
}
