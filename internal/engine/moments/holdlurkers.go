package moments

import (
	"slices"

	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	InsightHoldLurkers = "hold_lurkers"
	// HoldLurkers* say how the surprise went: it killed more than it lost, or it did not.
	HoldLurkersSucceeded = "succeeded"
	HoldLurkersFailed    = "failed"

	// Lurkers that open fire within 3 s of each other and 10 tiles apart are one surprise attack.
	holdLurkersGroupGapSeconds = 3
	holdLurkersGroupReach      = 10 * tile
	// A surprise attack's kills are its Lurkers' kills in the 20 s after the first of them opened fire.
	holdLurkersFollowUpSeconds = 20
	holdLurkersView            = 8 * tile
	// A surprise that kills 1000 resources of army for less wipes out the army of its time: it can end a game.
	holdLurkersDecisive = 1000
)

// holdLurkersMinValue is how much a surprise attack must kill to be an event: Lurkers that hold fire and open
// up over and over for a Marine or two are routine.
var holdLurkersMinValue int32 = 300

// holdLurkers is hold Lurkers: burrowed Lurkers that hold their fire while the enemy walks into their reach,
// then open up all at once, a surprise attack for a timing and a supply lead. It is the second they opened
// fire; its outcome is what they killed in the next 20 s. It happens in the open: Lurkers holding fire inside
// a base somebody holds are defending or besieging it, not springing a surprise.
func (g *game) holdLurkers() []Event {
	var released []engine.LurkerHold
	for _, h := range g.d.LurkerHolds {
		if h.Released && second(h.End) < g.trusted {
			released = append(released, h)
		}
	}
	slices.SortFunc(released, func(a, b engine.LurkerHold) int { return int(a.End - b.End) })
	var out []Event
	used := make([]bool, len(released))
	for i, first := range released {
		if used[i] {
			continue
		}
		group := []engine.LurkerHold{first}
		used[i] = true
		for j := i + 1; j < len(released) && released[j].End <= first.End+engine.FrameAt(holdLurkersGroupGapSeconds); j++ {
			h := released[j]
			if !used[j] && h.Owner == first.Owner && near(h.X, h.Y, first.X, first.Y, holdLurkersGroupReach) {
				group = append(group, h)
				used[j] = true
			}
		}
		if e, ok := g.surpriseAttack(group); ok {
			out = append(out, e)
		}
	}
	return out
}

func (g *game) surpriseAttack(group []engine.LurkerHold) (Event, bool) {
	first := group[0]
	members := map[uint32]bool{}
	var x, y int64
	for _, h := range group {
		members[h.Lurker] = true
		x, y = x+int64(h.X), y+int64(h.Y)
	}
	var ds []engine.Death
	victims := map[int8]int32{}
	for _, d := range g.deaths {
		if d.Frame < first.End || d.Frame > first.End+engine.FrameAt(holdLurkersFollowUpSeconds) {
			continue
		}
		if members[d.Killer] && g.enemies(first.Owner, d.Owner) && !notAVictim[d.Type] {
			ds = append(ds, d)
			victims[d.Owner] += max(CostOf(d.Type).Value(), 1)
		} else if members[d.Unit] {
			ds = append(ds, d)
		}
	}
	o := g.outcome(first.Owner, ds)
	if o.KilledUnits == 0 || o.Killed < holdLurkersMinValue {
		return Event{}, false
	}
	target := NoPlayer
	for p, v := range victims {
		if target == NoPlayer || v > victims[target] {
			target = p
		}
	}
	cx, cy := int32(x/int64(len(group))), int32(y/int64(len(group)))
	base := g.baseOf(cx, cy)
	if base != NoBase && g.heldBy(base, second(first.End)) != NoPlayer {
		return Event{}, false
	}
	e := g.event(InsightHoldLurkers, second(first.End), first.Owner, target, base, cx, cy, []uint16{lurker})
	e.Count = len(group)
	e.Outcome = o
	e.Region = around(cx, cy, holdLurkersView)
	e.Result = HoldLurkersFailed
	if o.Killed > o.Lost {
		e.Result = HoldLurkersSucceeded
	}
	for _, h := range group {
		e.Members = append(e.Members, h.Lurker)
	}
	for _, d := range ds {
		if !members[d.Unit] {
			e.Path = append(e.Path, [2]int32{d.X, d.Y})
		}
	}
	return e, true
}

func near(ax, ay, bx, by, r int32) bool {
	dx, dy := int64(ax-bx), int64(ay-by)
	return dx*dx+dy*dy <= int64(r)*int64(r)
}
