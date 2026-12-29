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
	rushKillReach     = 10 * 32
	rushPayoffWithin  = 150
	rushLeadSeconds   = 2
	rushAfterSeconds  = 3
	longestClipSecond = 59
	breakLeadSeconds  = 5
	breakAfterSeconds = 3
	// A cloak attack's clip follows the Lurkers or Dark Templar that did the killing, not one standing still
	// elsewhere, and opens on them walking in: their last army snapshot 10 tiles out, at most 40 s before.
	cloakKillerReach   = 12 * 32
	cloakArrivalReach  = 10 * 32
	cloakArrivalWithin = 40
	// An elevator's clip opens on its first Shuttle loading on the far side of the wall.
	elevatorLoadLead   = 2
	elevatorLoadWithin = 60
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
// not the casters that fly off. An expansion's building is not there yet when its clip opens, and the player's
// other town halls are not it: its camera stays on the site.
var subjectTypes = map[string][]uint16{
	"recall":     {uint16(bwgame.UnitTypesProtossArbiter)},
	"eraser":     {},
	"expansion":  {},
	"elevator":   {subjectShuttleType, uint16(bwgame.UnitTypesTerranDropship)},
	"irradiates": {uint16(bwgame.UnitTypesTerranScienceVessel)},
}

// casterFollowed are events whose camera follows the casters alone, not the units they cast on.
var casterFollowed = map[string]bool{"irradiates": true}

// notSubject are units a camera must not follow even when the event names them: Spider Mines lie all over.
var notSubject = map[uint16]bool{uint16(bwgame.UnitTypesTerranVultureSpiderMine): true}

// clipSubject is what an event's clip camera follows: the actor's units of the event's types, and the units it
// names whoever owns them.
func clipSubject(dg *engine.Digest, m moments.Event) *workflowEngineSubject {
	s := &workflowEngineSubject{Slot: m.Actor, Units: slices.Clone(m.Members)}
	if casterFollowed[m.Type] {
		s.Units = nil
	}
	if killers := cloakKillers(dg, m); len(killers) > 0 {
		s.Units = append(killers, s.Units...)
		return s
	}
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
			return arrival(dg, m, m.Members, mutaArrivalReach, mutaArrivalWithin)
		}
	case "undetected_cloak":
		if killers := cloakKillers(dg, m); len(killers) > 0 {
			return arrival(dg, m, killers, cloakArrivalReach, cloakArrivalWithin)
		}
	case "elevator":
		return elevatorLoaded(dg, m)
	}
	return 0
}

// cloakKillers are the units that killed in a cloak attack, leaving out any whose kills lie away from the
// rest: a Lurker held still across the base kills what walks by it, apart from the attack.
func cloakKillers(dg *engine.Digest, m moments.Event) []uint32 {
	if dg == nil || m.Type != "undetected_cloak" || len(m.Units) == 0 {
		return nil
	}
	type spot struct{ x, y, n int64 }
	by := map[uint32]*spot{}
	var order []uint32
	var cx, cy, n int64
	for _, d := range dg.Deaths {
		sec := engine.Second(d.Frame)
		if sec < m.Second || sec > m.Second+m.Seconds || d.Killer == 0 || d.KillerOwner != m.Actor || d.Owner != m.Target || d.KillerType != m.Units[0] {
			continue
		}
		if by[d.Killer] == nil {
			by[d.Killer] = &spot{}
			order = append(order, d.Killer)
		}
		k := by[d.Killer]
		k.x, k.y, k.n = k.x+int64(d.X), k.y+int64(d.Y), k.n+1
		cx, cy, n = cx+int64(d.X), cy+int64(d.Y), n+1
	}
	if n == 0 {
		return nil
	}
	cx, cy = cx/n, cy/n
	return slices.DeleteFunc(order, func(id uint32) bool {
		k := by[id]
		dx, dy := k.x/k.n-cx, k.y/k.n-cy
		return dx*dx+dy*dy > cloakKillerReach*cloakKillerReach
	})
}

// elevatorLoaded is a second before the first Shuttle of an elevator picked up what it carried over, or 0.
func elevatorLoaded(dg *engine.Digest, m moments.Event) int64 {
	if dg == nil {
		return 0
	}
	first := int64(-1)
	for _, u := range dg.Unloads {
		sec := engine.Second(u.Frame)
		if u.Owner != m.Actor || sec < m.Second || sec > m.Second+elevatorLoadWithin || u.LoadFrame == engine.NoFrame {
			continue
		}
		if !slices.ContainsFunc(u.Units, func(id uint32) bool { return slices.Contains(m.Members, id) }) {
			continue
		}
		if at := int64(engine.Second(u.LoadFrame)); first < 0 || at < first {
			first = at
		}
	}
	if first < 0 || first >= int64(m.Second) {
		return 0
	}
	return max(0, first-elevatorLoadLead)
}

// arrival is the second of the last army snapshot before an event where the units it follows were still more
// than reach from its point, or 0 when they were never that far in the seconds within before.
func arrival(dg *engine.Digest, m moments.Event, ids []uint32, reach int64, within int) int64 {
	for _, snap := range slices.Backward(dg.Army) {
		sec := engine.Second(snap.Frame)
		if sec >= m.Second {
			continue
		}
		if sec < m.Second-within {
			break
		}
		var sx, sy, n int64
		for _, u := range snap.Units {
			if slices.Contains(ids, u.ID) {
				sx, sy, n = sx+int64(u.X)*engine.ArmyCellPixels, sy+int64(u.Y)*engine.ArmyCellPixels, n+1
			}
		}
		if n == 0 {
			continue
		}
		dx, dy := sx/n-int64(m.X), sy/n-int64(m.Y)
		if dx*dx+dy*dy > reach*reach {
			return int64(sec)
		}
	}
	return 0
}

// clipSeconds is an event's clip span when it is set outright, else nil: a building rush from its placing to
// the last kill of its buildings, opening later when that is over a minute after, so the clip ends on what
// the rush did rather than on a Cannon warping in; the fight that broke a ZvZ from its armies meeting to its end,
// so one side is seen overpowering the other.
func clipSeconds(dg *engine.Digest, m moments.Event) []int64 {
	if m.Breaks != "" {
		to := m.BreakTo + breakAfterSeconds
		return []int64{int64(max(0, m.BreakFrom-breakLeadSeconds, to-longestClipSecond)), int64(to)}
	}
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
