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
	nydusLeadSeconds  = 2
	nydusOpenedWithin = 30
	nydusExitReach    = 8 * 32
	// A Mutalisk flock's clip opens on its last army snapshot still about 15 tiles out of the base it hits, so
	// it flies in on camera, at most 30 s before the flock is seen there.
	mutaArrivalReach  = 15 * 32
	mutaArrivalWithin = 30
	// A building rush pays off well after it is placed: a Cannon warps in for half a minute before it fires.
	// Its clip ends on the last kill of the rush buildings near it in the next two and a half minutes.
	rushKillReach      = 10 * 32
	rushPayoffWithin   = 150
	rushLeadSeconds    = 2
	rushAfterSeconds   = 3
	longestClipSecond  = 59
	subjectShuttleType = uint16(bwgame.UnitTypesProtossShuttle)
)

// subjectExtras are units an event is about that its unit types leave out: a stolen worker leaves in a Shuttle,
// a Queen's Broodlings run on after the Spawn.
var subjectExtras = map[string][]uint16{
	"worker_stolen": {subjectShuttleType},
	"broodlings":    {uint16(bwgame.UnitTypesZergBroodling)},
}

// subjectTypes overrides which of the actor's unit types the camera follows: a recall's Arbiter, not the army
// walking nearby that has the recalled units' types, and an Eraser's irradiated Vessels alone (its members),
// not the casters that fly off.
var subjectTypes = map[string][]uint16{
	"recall": {uint16(bwgame.UnitTypesProtossArbiter)},
	"eraser": {},
}

// notSubject are units a camera must not follow even when the event names them: Spider Mines lie all over.
var notSubject = map[uint16]bool{uint16(bwgame.UnitTypesTerranVultureSpiderMine): true}

// clipSubject is what an event's clip camera follows: the actor's units of the event's types, and the units it
// names whoever owns them.
func clipSubject(m moments.Event) *workflowEngineSubject {
	s := &workflowEngineSubject{Slot: m.Actor, Units: slices.Clone(m.Members)}
	types, ok := subjectTypes[m.Type]
	if !ok {
		types = append(slices.Clone(m.Units), subjectExtras[m.Type]...)
	}
	for _, t := range types {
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
	case "muta_flock":
		if dg != nil {
			return mutaArrival(dg, m)
		}
	}
	return 0
}

// mutaArrival is the second of the last army snapshot before a Mutalisk flock was seen in a base where its
// Mutalisks were still out of it, or 0 when they were never seen out of it in the half minute before.
func mutaArrival(dg *engine.Digest, m moments.Event) int64 {
	for _, snap := range slices.Backward(dg.Army) {
		sec := engine.Second(snap.Frame)
		if sec >= m.Second {
			continue
		}
		if sec < m.Second-mutaArrivalWithin {
			break
		}
		var sx, sy, n int64
		for _, u := range snap.Units {
			if slices.Contains(m.Members, u.ID) {
				sx, sy, n = sx+int64(u.X)*engine.ArmyCellPixels, sy+int64(u.Y)*engine.ArmyCellPixels, n+1
			}
		}
		if n == 0 {
			continue
		}
		dx, dy := sx/n-int64(m.X), sy/n-int64(m.Y)
		if dx*dx+dy*dy > mutaArrivalReach*mutaArrivalReach {
			return int64(sec)
		}
	}
	return 0
}

// clipSeconds is an event's clip span when it is set outright, else nil: a building rush from its placing to
// the last kill of its buildings, opening later when that is over a minute after, so the clip ends on what
// the rush did rather than on a Cannon warping in.
func clipSeconds(dg *engine.Digest, m moments.Event) []int64 {
	if dg == nil || (m.Type != "cannon_rush" && m.Type != "bunker_rush") || len(m.Units) == 0 {
		return nil
	}
	last := -1
	for _, x := range dg.Deaths {
		sec := engine.Second(x.Frame)
		if sec < m.Second || sec > m.Second+rushPayoffWithin || x.KillerOwner != m.Actor || x.KillerType != m.Units[0] {
			continue
		}
		dx, dy := int64(x.X-m.X), int64(x.Y-m.Y)
		if dx*dx+dy*dy <= rushKillReach*rushKillReach {
			last = max(last, sec)
		}
	}
	if last < 0 {
		return nil
	}
	to := last + rushAfterSeconds
	return []int64{int64(max(m.Second-rushLeadSeconds, to-longestClipSecond)), int64(to)}
}
