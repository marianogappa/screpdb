package moments

import (
	"slices"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
)

// A ZvZ is Zergling and Mutalisk fights one after another, most of them too small for the rules of other
// matchups, until one leaves a side with too little army or too few Drones to go on. That fight is found from
// the end: the loser's share of both sides' army and Drones is followed through every fight, and of those since
// it was last about even, the one that cost it the largest share is what broke it.
const (
	zvzFightGap = 12
	zvzEven     = 0.45
	zvzMinDrop  = 0.05
	zvzTownHall = 300
	// zvzDrone is what a Drone counts for next to an army's cost: its own and as much again for what it would
	// mine. Of the values tried on 351 ladder ZvZs, it had the loser behind at the end the most often, in 95%.
	zvzDrone = 100
	// zvzEventLead is how long before a fight's first death an event may have begun and still be that fight.
	zvzEventLead = 30
)

// Breaks says which side of an event the event left unable to go on.
const (
	BreaksTarget = "target"
	BreaksActor  = "actor"
)

type zvzFight struct {
	deaths        []engine.Death
	before, after float64
}

func (f zvzFight) from() int     { return second(f.deaths[0].Frame) }
func (f zvzFight) to() int       { return second(f.deaths[len(f.deaths)-1].Frame) }
func (f zvzFight) drop() float64 { return f.before - f.after }

// MarkBreakingFight marks the event that is the fight that broke a 1v1 ZvZ, telling the whole of it, or adds
// that fight as an attack when no event is it. Other games' events come back as they are.
func MarkBreakingFight(d *engine.Digest, bases []Base, players []Player, events []Event) []Event {
	return newGame(d, bases, players).markBreakingFight(events)
}

func (g *game) markBreakingFight(events []Event) []Event {
	loser, winner, end, ok := g.zvzSides()
	if !ok {
		return events
	}
	f, ok := breakingFight(g.zvzFights(loser, winner, end))
	if !ok {
		return events
	}
	out := slices.Clone(events)
	if i := g.eventOfFight(out, f, loser, winner); i >= 0 {
		e := &out[i]
		to := max(f.to(), e.Second+e.Seconds)
		first := e.Outcome.First
		e.Outcome = g.outcome(e.Actor, g.fightBetween(loser, winner, min(f.from(), e.Second), to))
		e.Outcome.First = first
		e.BreakFrom, e.BreakTo = min(max(f.from(), e.Second), f.to()), f.to()
		e.Breaks = BreaksTarget
		if e.Actor == loser {
			e.Breaks = BreaksActor
		}
		return out
	}
	return append(out, g.breakingAttack(f, loser, winner))
}

// zvzSides is who lost a 1v1 ZvZ, who won it and when the loser left. When nobody is known to have left, the
// replay ends with its recorder quitting, so the side with less left at the end lost.
func (g *game) zvzSides() (loser, winner int8, end int, ok bool) {
	var slots []int8
	known := false
	for _, slot := range sortedSlots(g.players) {
		if p := g.players[slot]; p.Human {
			if p.Race != openbw.RaceZerg {
				return 0, 0, 0, false
			}
			slots = append(slots, slot)
			known = known || p.Result != 0
		}
	}
	if len(slots) != 2 || !g.enemies(slots[0], slots[1]) {
		return 0, 0, 0, false
	}
	a, b := slots[0], slots[1]
	endA, lostA, leftA := g.teamEnd([]int8{a}, known)
	endB, lostB, leftB := g.teamEnd([]int8{b}, known)
	switch {
	case lostA && !lostB:
		return a, b, min(endA, g.trusted), true
	case lostB && !lostA:
		return b, a, min(endB, g.trusted), true
	case lostA && lostB && endA != endB:
		if endA < endB {
			return a, b, min(endA, g.trusted), true
		}
		return b, a, min(endB, g.trusted), true
	case known || leftA || leftB:
		return 0, 0, 0, false
	}
	end = min(second(g.d.LastFrame), g.trusted)
	fights := g.zvzFights(a, b, end)
	if len(fights) == 0 {
		return 0, 0, 0, false
	}
	switch share := fights[len(fights)-1].after; {
	case share < zvzEven:
		return a, b, end, true
	case share > 1-zvzEven:
		return b, a, end, true
	}
	return 0, 0, 0, false
}

func (g *game) fightBetween(a, b int8, from, to int) []engine.Death {
	var out []engine.Death
	for _, d := range g.deaths {
		if sec := second(d.Frame); sec >= from && sec <= to && (d.Owner == a && d.KillerOwner == b || d.Owner == b && d.KillerOwner == a) {
			out = append(out, d)
		}
	}
	return out
}

// zvzFights are the fights between two players anywhere on the map, as one of them saw their share change: a
// Zergling fight in the natural and one in the main at once are one.
func (g *game) zvzFights(slot, enemy int8, end int) []zvzFight {
	var out []zvzFight
	for _, ds := range episodes(g.fightBetween(slot, enemy, 0, end), zvzFightGap) {
		mine, theirs := g.zvzStrength(slot, ds[0].Frame), g.zvzStrength(enemy, ds[0].Frame)
		f := zvzFight{deaths: ds, before: shareOf(mine, theirs)}
		for _, d := range ds {
			if d.Owner == slot {
				mine -= zvzLoss(d.Type)
			} else {
				theirs -= zvzLoss(d.Type)
			}
		}
		f.after = shareOf(max(0, mine), max(0, theirs))
		out = append(out, f)
	}
	return out
}

func shareOf(mine, theirs int32) float64 {
	if mine+theirs <= 0 {
		return 0.5
	}
	return float64(mine) / float64(mine+theirs)
}

func zvzLoss(t uint16) int32 {
	switch {
	case IsTownHall(t):
		return zvzTownHall
	case isWorker(t):
		return zvzDrone
	case mobileArmy(t):
		return CostOf(t).Value()
	}
	return 0
}

// zvzStrength is a player's army and Drones, in resources, as they last stood before a frame.
func (g *game) zvzStrength(slot int8, frame int32) int32 {
	var army, workers int32
	for _, snap := range slices.Backward(g.d.Army) {
		if snap.Frame > frame {
			continue
		}
		for _, u := range snap.Units {
			if u.Owner == slot && mobileArmy(u.Type) {
				army += CostOf(u.Type).Value()
			}
		}
		break
	}
	for _, s := range slices.Backward(g.d.Economy) {
		if s.Owner == slot && s.Frame <= frame {
			workers = s.Workers
			break
		}
	}
	return army + workers*zvzDrone
}

func breakingFight(fights []zvzFight) (zvzFight, bool) {
	since := 0
	for i, f := range fights {
		if f.before >= zvzEven {
			since = i
		}
	}
	best := zvzFight{}
	for _, f := range fights[since:] {
		if f.drop() > best.drop() {
			best = f
		}
	}
	return best, best.drop() >= zvzMinDrop && best.after < zvzEven
}

// fightTellers are the events that can tell a breaking fight, the ones with a story of their own first.
var fightTellers = []string{"zergling_rush", InsightZerglingRunby, InsightUndefendedAir, "attack", "drop", InsightOverrun}

// eventOfFight is the event that tells a fight: the winner's, or the loser's own attack on the base the fight
// was in, thrown away there.
func (g *game) eventOfFight(events []Event, f zvzFight, loser, winner int8) int {
	x, y := deathsCentre(f.deaths)
	base := g.baseOf(x, y)
	best, bestRank := -1, 2*len(fightTellers)
	for i, e := range events {
		rank := slices.Index(fightTellers, e.Type)
		if rank < 0 || e.Second < f.from()-zvzEventLead || e.Second > f.to() {
			continue
		}
		switch {
		case e.Actor == winner && e.Target == loser:
		case e.Type == "attack" && e.Actor == loser && e.Target == winner && e.Base == base && base != NoBase:
			rank += len(fightTellers)
		default:
			continue
		}
		if rank < bestRank {
			best, bestRank = i, rank
		}
	}
	return best
}

func (g *game) breakingAttack(f zvzFight, loser, winner int8) Event {
	x, y := deathsCentre(f.deaths)
	var killers []uint16
	for _, d := range f.deaths {
		if d.Owner == loser {
			killers = append(killers, fighter(d.KillerType))
		}
	}
	e := g.event("attack", f.from(), winner, loser, g.baseOf(x, y), x, y, byCount(killers))
	e.Outcome = g.outcome(winner, f.deaths)
	e.SnapshotSecond = peakSecond(f.deaths, f.from())
	e.Region = fightRegion(f.deaths, e.Region, x, y)
	if e.SnapshotSecond-e.Second > peakLate {
		e.Second = e.SnapshotSecond - peakLead
	}
	e.Breaks, e.BreakFrom, e.BreakTo = BreaksTarget, f.from(), f.to()
	return e
}

// deathsCentre is the place of the death with the most others near it: with a fight in two places, inside the
// larger one rather than between them.
func deathsCentre(deaths []engine.Death) (x, y int32) {
	most := -1
	for _, d := range deaths {
		n := 0
		for _, o := range deaths {
			if dist2(d.X, d.Y, o.X, o.Y) <= int64(overrunReach)*int64(overrunReach) {
				n++
			}
		}
		if n > most {
			most, x, y = n, d.X, d.Y
		}
	}
	return x, y
}
