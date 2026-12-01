package moments

import (
	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	InsightHydraBust      = "hydra_bust"
	InsightVultureRunby   = "vulture_runby"
	InsightZerglingRunby  = "zergling_runby"
	HydraBustBusted       = "busted"
	HydraBustHeld         = "held"
	HydraBustTradedWell   = "traded_well"
	HydraBustTradedPoorly = "traded_poorly"
	DropDevastating       = "devastating"
	DropTradedWell        = "traded_well"
	DropBigTrade          = "big_trade"
	DropTradedPoorly      = "traded_poorly"
	bustFrom              = 240
	bustUntil             = 660
	bustMinHydras         = 8
	bustHydraShare        = 0.6
	bustNaturalReach      = 12 * tile
	bustChokeReach        = 7 * tile
	bustFightReach        = 18 * tile
	bustFightBefore       = 20
	bustFightAfter        = 90
	bustCannonsBroken     = 2
	bustMinTrade          = 300
	runbyEpisodeGap       = 30
	runbyLookBack         = 40
	runbyBreakLookBack    = 60
	runbyMainReach        = 16 * tile
	runbyNaturalReach     = 14 * tile
	runbyChokeReach       = 8 * tile
	runbyMinWorkers       = 4
	runbyMinDefenders     = 300
	runbyEarliestZergling = 270
	runbyFightBefore      = 15
	runbyFightAfter       = 10
)

var (
	hydralisk    = ut(bwgame.UnitTypesZergHydralisk)
	photonCannon = ut(bwgame.UnitTypesProtossPhotonCannon)
	runners      = map[uint16]string{ut(bwgame.UnitTypesTerranVulture): InsightVultureRunby, ut(bwgame.UnitTypesZergZergling): InsightZerglingRunby}
)

func armyCell(u engine.ArmyUnit) (int32, int32) {
	return u.X*engine.ArmyCellPixels + engine.ArmyCellPixels/2, u.Y*engine.ArmyCellPixels + engine.ArmyCellPixels/2
}

func within(ax, ay, bx, by, r int32) bool { return dist2(ax, ay, bx, by) <= int64(r)*int64(r) }

// fighting is a unit that fights on the ground or in the air: no workers, transports, detectors, eggs or mines.
func fighting(t uint16) bool {
	if !mobileArmy(t) {
		return false
	}
	switch bwgame.UnitTypes(t) {
	case bwgame.UnitTypesZergLurkerEgg, bwgame.UnitTypesProtossObserver, bwgame.UnitTypesProtossShuttle, bwgame.UnitTypesTerranDropship,
		bwgame.UnitTypesTerranScienceVessel:
		return false
	}
	return true
}

// naturalOfMain is the natural nearest a main.
func (g *game) naturalOfMain(main int) int {
	best, bestDist := NoBase, int64(1<<62)
	for i, b := range g.bases {
		if b.Kind != BaseNatural {
			continue
		}
		if d := dist2(b.X, b.Y, g.bases[main].X, g.bases[main].Y); d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

func (g *game) deathsAround(a, b int8, x, y, reach int32, from, to int) []engine.Death {
	var out []engine.Death
	for _, d := range g.deaths {
		s := second(d.Frame)
		if s < from || s > to || !within(d.X, d.Y, x, y, reach) {
			continue
		}
		if d.Owner == a && d.KillerOwner == b || d.Owner == b && d.KillerOwner == a {
			out = append(out, d)
		}
	}
	return out
}

func (g *game) builtNear(owner int8, t uint16, x, y, reach int32, before int) bool {
	for _, pr := range g.d.Productions {
		if pr.Owner == owner && pr.Type == t && pr.Cancel == engine.NoFrame && second(pr.Start) < before && within(pr.X, pr.Y, x, y, reach) {
			return true
		}
	}
	return false
}

func countOf(ds []engine.Death, owner int8, t uint16) int {
	n := 0
	for _, d := range ds {
		if d.Owner == owner && d.Type == t {
			n++
		}
	}
	return n
}

// hydraBusts is a ZvP Zerg's Hydralisk timing on the Protoss natural, between 4:00 and 11:00: 8+ Hydralisks,
// most of what Zerg has there, at the natural or by its way out. Result says whether it broke the natural
// (the Nexus, or two Cannons in a won trade), was held (Zerg lost twice what it killed) or traded well or poorly.
func (g *game) hydraBusts() []Event {
	hs := g.humans()
	if len(hs) != 2 {
		return nil
	}
	zerg, prot := hs[0], hs[1]
	if zerg.Race != openbw.RaceZerg {
		zerg, prot = prot, zerg
	}
	if zerg.Race != openbw.RaceZerg || prot.Race != openbw.RaceProtoss {
		return nil
	}
	main, ok := g.mains[prot.Slot]
	if !ok {
		return nil
	}
	nat := g.naturalOfMain(main)
	if nat == NoBase {
		return nil
	}
	nb := g.bases[nat]
	if !g.builtNear(prot.Slot, ut(bwgame.UnitTypesProtossNexus), nb.X, nb.Y, 6*tile, bustUntil) {
		return nil
	}
	var chokes []Choke
	for _, c := range nb.Chokes {
		if c.To != main {
			chokes = append(chokes, c)
		}
	}
	for _, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec < bustFrom || sec > bustUntil {
			continue
		}
		hydras, fighters := 0, 0
		for _, u := range snap.Units {
			if u.Owner != zerg.Slot || !fighting(u.Type) {
				continue
			}
			x, y := armyCell(u)
			there := inPolygon(nb.Polygon, x, y) || within(x, y, nb.X, nb.Y, bustNaturalReach)
			for _, c := range chokes {
				there = there || within(x, y, c.X, c.Y, bustChokeReach)
			}
			if !there {
				continue
			}
			fighters++
			if u.Type == hydralisk {
				hydras++
			}
		}
		if hydras < bustMinHydras || float64(hydras) < bustHydraShare*float64(fighters) {
			continue
		}
		deaths := g.deathsAround(zerg.Slot, prot.Slot, nb.X, nb.Y, bustFightReach, sec-bustFightBefore, sec+bustFightAfter)
		o := g.outcome(zerg.Slot, deaths)
		if o.Killed+o.Lost < bustMinTrade {
			return nil
		}
		result := HydraBustTradedPoorly
		if o.Killed >= o.Lost {
			result = HydraBustTradedWell
		}
		switch {
		case countOf(deaths, prot.Slot, ut(bwgame.UnitTypesProtossNexus)) > 0 || countOf(deaths, prot.Slot, photonCannon) >= bustCannonsBroken && o.Killed > o.Lost:
			result = HydraBustBusted
		case o.Lost >= 2*o.Killed:
			result = HydraBustHeld
		}
		e := g.event(InsightHydraBust, sec, zerg.Slot, prot.Slot, nat, nb.X, nb.Y, []uint16{hydralisk}).shownAt(peakOf(deaths))
		e.Outcome = o
		e.Result = result
		e.Count = hydras
		e.Seconds = second(deaths[len(deaths)-1].Frame) - sec
		e.Region = fightRegion(deaths, g.regionOfBase(nat, nb.X, nb.Y), nb.X, nb.Y)
		return []Event{e}
	}
	return nil
}

// runbys are Vultures or Zerglings, and nothing else, slipping past what guards a main (static defence or an
// army at the natural or the main's choke) without breaking it, then killing 4+ workers in the main. Zerglings
// before 4:30 are a rush, not a runby.
func (g *game) runbys() []Event {
	var out []Event
	for runner, kind := range runners {
		for victim := range g.players {
			main, ok := g.mains[victim]
			if !ok {
				continue
			}
			workers := g.killsOf(victim, runner, func(d engine.Death) bool { return isWorker(d.Type) && g.baseOf(d.X, d.Y) == main })
			for _, ep := range episodes(workers, runbyEpisodeGap) {
				if e, ok := g.runby(kind, runner, victim, main, ep); ok {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

func (g *game) runby(kind string, runner uint16, victim int8, main int, ep []engine.Death) (Event, bool) {
	if len(ep) < runbyMinWorkers {
		return Event{}, false
	}
	actor := ep[0].KillerOwner
	first, last := second(ep[0].Frame), second(ep[len(ep)-1].Frame)
	if kind == InsightZerglingRunby && first < runbyEarliestZergling {
		return Event{}, false
	}
	mb := g.bases[main]
	nat := g.naturalOfMain(main)
	guarding := func(x, y int32) bool {
		if nat != NoBase && (inPolygon(g.bases[nat].Polygon, x, y) || within(x, y, g.bases[nat].X, g.bases[nat].Y, runbyNaturalReach)) {
			return true
		}
		for _, c := range mb.Chokes {
			if within(x, y, c.X, c.Y, runbyChokeReach) {
				return true
			}
		}
		return false
	}
	near := func(x, y int32) bool {
		return inPolygon(mb.Polygon, x, y) || within(x, y, mb.X, mb.Y, runbyMainReach) || guarding(x, y)
	}
	count := 0
	var members []uint32
	var defenders int32
	for _, snap := range g.d.Army {
		s := second(snap.Frame)
		if s < first-runbyLookBack || s > last+5 {
			continue
		}
		n := 0
		var guard int32
		for _, u := range snap.Units {
			x, y := armyCell(u)
			if u.Owner == victim && s <= first && fighting(u.Type) && guarding(x, y) {
				guard += CostOf(u.Type).Value()
			}
			if u.Owner != actor || !fighting(u.Type) || !near(x, y) {
				continue
			}
			if u.Type != runner {
				return Event{}, false
			}
			n++
			if !containsID(members, u.ID) {
				members = append(members, u.ID)
			}
		}
		count, defenders = max(count, n), max(defenders, guard)
	}
	for _, u := range g.d.Unloads {
		if s := second(u.Frame); u.Owner == actor && s >= first-runbyLookBack && s <= last && near(u.X, u.Y) {
			return Event{}, false
		}
	}
	static := 0
	for _, pr := range g.d.Productions {
		if pr.Owner != victim || !staticDefence[pr.Type] || pr.Complete == engine.NoFrame || second(pr.Complete) > first || g.diedAt(pr.Unit) < first-runbyLookBack {
			continue
		}
		if guarding(pr.X, pr.Y) {
			static++
		}
	}
	if static == 0 && defenders < runbyMinDefenders {
		return Event{}, false
	}
	for _, d := range g.deaths {
		s := second(d.Frame)
		if d.Owner != victim || d.KillerOwner != actor || s < first-runbyBreakLookBack || s > first {
			continue
		}
		if _, building := FootprintOf(d.Type); building && (staticDefence[d.Type] || nat != NoBase && g.baseOf(d.X, d.Y) == nat) {
			return Event{}, false
		}
	}
	deaths := g.fight(actor, victim, main, first-runbyFightBefore, last+runbyFightAfter)
	e := g.insight(kind, actor, victim, ep, []uint16{runner})
	e.Outcome = g.outcome(actor, deaths)
	e.Count = count
	e.Defenders = static
	e.Members = members
	e.Region = fightRegion(deaths, e.Region, e.X, e.Y)
	return e, true
}

func containsID(ids []uint32, id uint32) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

const (
	dropEscortReach  = 16 * tile
	dropEscortBefore = 10
	dropEscortAfter  = 15
	dropEscortMin    = 400
)

// dropWithArmy is a drop set down where the dropper's own army already stands and outweighs the cargo: units
// ferried with an attack, like Zealots dropped on sieged Tanks, not a drop of its own. Digests before
// EngineVersion 13 do not say which units were dropped, so their drops always count.
func (g *game) dropWithArmy(e Event, cargo []uint16) bool {
	if len(e.Members) == 0 {
		return false
	}
	var carried int32
	for _, t := range cargo {
		carried += CostOf(t).Value()
	}
	dropped := map[uint32]bool{}
	for _, id := range e.Members {
		dropped[id] = true
	}
	for _, snap := range g.d.Army {
		if s := second(snap.Frame); s < e.Second-dropEscortBefore || s > e.Second+dropEscortAfter {
			continue
		}
		var escort int32
		for _, u := range snap.Units {
			if u.Owner != e.Actor || dropped[u.ID] || !fighting(u.Type) {
				continue
			}
			if x, y := armyCell(u); within(x, y, e.X, e.Y, dropEscortReach) {
				escort += CostOf(u.Type).Value()
			}
		}
		if escort >= dropEscortMin && escort > carried {
			return true
		}
	}
	return false
}

// dropResult rates what a drop did: devastating when it razed a town hall, 8+ workers or 1500 worth for at most
// two thirds of that, well or poorly traded at two to one, a big trade at 1500 worth either way.
func dropResult(o Outcome) string {
	switch {
	case (o.TownHall || o.Workers >= 8 || o.Killed >= 1500) && 2*o.Killed >= 3*o.Lost:
		return DropDevastating
	case o.Killed >= 2*o.Lost && o.Killed >= 400:
		return DropTradedWell
	case o.Killed >= 1500:
		return DropBigTrade
	case o.Lost >= 2*o.Killed && o.Lost >= 300:
		return DropTradedPoorly
	}
	return ""
}
