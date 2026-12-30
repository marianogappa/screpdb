package moments

import (
	"slices"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	// untoldGapSeconds without a death ends a fight: the next one is another wave.
	untoldGapSeconds = 13
	untoldMinTrade   = 1000
	untoldMinDeaths  = 5
	// untoldShare is how big a fight must be against the game's biggest to count: what decides a short game is a
	// skirmish in a long one.
	untoldShare = 0.2
	// untoldHall is what a town hall falling adds to a fight: it matters however little else died.
	untoldHall = 2000
	untoldLead = 3
	// A game's biggest untold fights are told, untoldMost of them and one more for every untoldPerMinutes past that many.
	untoldMost       = 2
	untoldPerMinutes = 8
	// A game with fewer than a fight for every quietPerSeconds, up to quietMost, has too little to sum up: its
	// biggest skirmishes are told too, until it has that many.
	quietPerSeconds = 150
	quietMost       = 4
	quietMinTrade   = 300
	quietMinDeaths  = 2
	// A telling covers the kills just before it starts and just after its killing stops.
	toldLeadIn  = 10
	toldLeadOut = 5
)

// Told is the stretch of game and the part of the map an event already tells.
type Told struct {
	From, To int
	Region   Region
	// Again is set for another stretch of an event already in the list.
	Again bool
}

func (t Told) covers(d engine.Death) bool {
	sec := second(d.Frame)
	return sec >= t.From-toldLeadIn && sec <= t.To+toldLeadOut &&
		d.X >= t.Region.X && d.X <= t.Region.X+t.Region.W && d.Y >= t.Region.Y && d.Y <= t.Region.Y+t.Region.H
}

type untoldFight struct {
	deaths     []engine.Death
	sumX, sumY int64
	last       int
	traded     int32
	hall       bool
}

func (f *untoldFight) weight() int32 {
	if f.hall {
		return f.traded + untoldHall
	}
	return f.traded
}

func (f *untoldFight) center() (int32, int32) {
	n := int64(len(f.deaths))
	return int32(f.sumX / n), int32(f.sumY / n)
}

// UntoldFights are the fights worth knowing of that no event tells: a second and third wave folded into the
// push that began them, or a battle in the open too small for a long game but not for this one. A quiet game
// tells its skirmishes too.
func UntoldFights(d *engine.Digest, bases []Base, players []Player, told []Told) []Event {
	g := newGame(d, bases, players)
	var biggest int32
	for _, f := range g.fightsOf(nil) {
		biggest = max(biggest, f.traded)
	}
	least := max(untoldMinTrade, int32(untoldShare*float64(biggest)))
	fights := g.fightsOf(told)
	slices.SortStableFunc(fights, func(a, b *untoldFight) int { return int(b.weight() - a.weight()) })
	most := max(untoldMost, second(d.LastFrame)/60/untoldPerMinutes)
	enough := min(quietMost, second(d.LastFrame)/quietPerSeconds)
	events := 0
	for _, t := range told {
		if !t.Again {
			events++
		}
	}
	var out []Event
	for _, f := range fights {
		quiet := events+len(out) < enough
		if len(out) >= most && !quiet {
			break
		}
		worth := f.hall || f.traded >= least && len(f.deaths) >= untoldMinDeaths
		if !worth && !(quiet && f.traded >= quietMinTrade && len(f.deaths) >= quietMinDeaths) {
			continue
		}
		if e, ok := g.untoldEvent(f); ok && e.Second < g.trusted {
			out = append(out, e)
		}
	}
	return out
}

// fightsOf groups the deaths no telling covers by place and time.
func (g *game) fightsOf(told []Told) []*untoldFight {
	var fights []*untoldFight
	for _, x := range g.deaths {
		if !g.enemies(x.Owner, x.KillerOwner) || slices.ContainsFunc(told, func(t Told) bool { return t.covers(x) }) {
			continue
		}
		sec := second(x.Frame)
		var joined *untoldFight
		for _, f := range fights {
			if cx, cy := f.center(); sec-f.last <= untoldGapSeconds && dist2(cx, cy, x.X, x.Y) <= fieldBattleRadius*fieldBattleRadius {
				joined = f
			}
		}
		if joined == nil {
			joined = &untoldFight{}
			fights = append(fights, joined)
		}
		joined.deaths = append(joined.deaths, x)
		joined.sumX += int64(x.X)
		joined.sumY += int64(x.Y)
		joined.last = sec
		joined.traded += CostOf(x.Type).Value()
		joined.hall = joined.hall || IsTownHall(x.Type)
	}
	return fights
}

// untoldEvent tells a fight as an attack: on the player who holds the base it is in, even by one who only lost
// units there, else by whoever killed more.
func (g *game) untoldEvent(f *untoldFight) (Event, bool) {
	start := second(f.deaths[0].Frame)
	x, y := f.center()
	base := g.baseOf(x, y)
	holder := g.holder(base, max(0, start-1))
	killed, fallen := map[int8]int32{}, map[int8]int32{}
	for _, d := range f.deaths {
		killed[d.KillerOwner] += CostOf(d.Type).Value()
		if combatUnit(d.Type) {
			fallen[d.Owner] += CostOf(d.Type).Value()
		}
	}
	most := func(values map[int8]int32, allowed func(p int8) bool) int8 {
		best := NoPlayer
		for p, v := range values {
			if allowed(p) && (best == NoPlayer || v > values[best] || v == values[best] && p < best) {
				best = p
			}
		}
		return best
	}
	actor, target := NoPlayer, holder
	if holder != NoPlayer {
		foe := func(p int8) bool { return g.enemies(p, holder) }
		if actor = most(killed, foe); actor == NoPlayer {
			actor = most(fallen, foe)
		}
	}
	if actor == NoPlayer {
		base = NoBase
		actor = most(killed, func(int8) bool { return true })
		lost := map[int8]int32{}
		target = NoPlayer
		for _, d := range f.deaths {
			if g.enemies(actor, d.Owner) {
				lost[d.Owner] += CostOf(d.Type).Value()
			}
		}
		for p, v := range lost {
			if target == NoPlayer || v > lost[target] || v == lost[target] && p < target {
				target = p
			}
		}
	}
	if actor == NoPlayer || target == NoPlayer {
		return Event{}, false
	}
	var units []uint16
	for _, d := range f.deaths {
		if d.KillerOwner == actor && d.KillerType != uint16(openbw.UnitTypeNone) {
			units = append(units, fighter(d.KillerType))
		}
	}
	if len(units) == 0 {
		for _, d := range f.deaths {
			if d.Owner == actor && combatUnit(d.Type) {
				units = append(units, d.Type)
			}
		}
	}
	e := g.event("attack", max(0, start-untoldLead), actor, target, base, x, y, byCount(units))
	e.Outcome = g.outcome(actor, f.deaths)
	e.SnapshotSecond = peakSecond(f.deaths, start)
	e.Region = fightRegion(f.deaths, around(x, y, fieldBattleRadius/2), x, y)
	return e, true
}
