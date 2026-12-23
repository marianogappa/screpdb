package moments

import (
	"slices"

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
	bustCampReach         = 20 * tile
	bustArrivalLookBack   = 90
	bustMutaGame          = 5
	bustSnapshotGap       = 30
	bustSnapshotStep      = 10
	bustSustained         = 3
	bustStayGap           = 90
	bustFightBefore       = 20
	bustFightAfter        = 90
	bustMinTrade          = 300
	// bustWorkersBroken is how many workers the Hydralisks must kill to have broken in.
	bustWorkersBroken = 8
	// bustTradedWell is how much more the Zerg must kill than lose to trade well: an even trade into static
	// defence is not one.
	bustTradedWell        = 1.25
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

// bustFront is where a Hydra bust on a Protoss stands: in the main or the natural, or by a way out of them that
// does not lead from one to the other. The natural is usually that way out; on maps whose main sits in front
// of a hidden natural, the main's own choke is.
func (g *game) bustFront(main, nat int) func(x, y int32) bool {
	nb, mb := g.bases[nat], g.bases[main]
	var chokes []Choke
	for _, c := range nb.Chokes {
		if c.To != main {
			chokes = append(chokes, c)
		}
	}
	for _, c := range mb.Chokes {
		if c.To != nat {
			chokes = append(chokes, c)
		}
	}
	return func(x, y int32) bool {
		if inPolygon(nb.Polygon, x, y) || inPolygon(mb.Polygon, x, y) || within(x, y, nb.X, nb.Y, bustNaturalReach) {
			return true
		}
		for _, c := range chokes {
			if within(x, y, c.X, c.Y, bustChokeReach) {
				return true
			}
		}
		return false
	}
}

// tookBase says the owner started a town hall at the base before a second.
func (g *game) tookBase(owner int8, base, before int) bool {
	for _, pr := range g.d.Productions {
		if pr.Owner == owner && IsTownHall(pr.Type) && pr.Cancel == engine.NoFrame && second(pr.Start) < before && g.baseOf(pr.X, pr.Y) == base {
			return true
		}
	}
	return false
}

func (g *game) deathsWhere(a, b int8, at func(x, y int32) bool, from, to int) []engine.Death {
	var out []engine.Death
	for _, d := range g.deaths {
		s := second(d.Frame)
		if s < from || s > to || !at(d.X, d.Y) {
			continue
		}
		if d.Owner == a && d.KillerOwner == b || d.Owner == b && d.KillerOwner == a {
			out = append(out, d)
		}
	}
	return out
}

// made is how many units of a type an owner had finished by a second.
func (g *game) made(owner int8, t uint16, by int) int {
	n := 0
	for _, pr := range g.d.Productions {
		if pr.Owner == owner && pr.Type == t && pr.Complete != engine.NoFrame && second(pr.Complete) <= by {
			n++
		}
	}
	return n
}

// darkTemplarEnding is the first Dark Templar kill of the bust's Zerg, while its Hydralisks stayed at the
// Protoss front, where the Zerg had no detection; and every Dark Templar kill there from then on.
func (g *game) darkTemplarEnding(zerg, prot int8, at func(x, y int32) bool, from, to int) *DarkTemplarEnding {
	var end *DarkTemplarEnding
	for _, d := range g.deathsWhere(zerg, prot, at, from, to) {
		if d.Owner != zerg || d.KillerType != darkTemplar {
			continue
		}
		if end != nil {
			end.Kills++
			continue
		}
		if status := g.detection(zerg, second(d.Frame), d.X, d.Y); status != "" {
			end = &DarkTemplarEnding{Second: second(d.Frame), Kills: 1, Detection: status}
		}
	}
	return end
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
	nb, mb := g.bases[nat], g.bases[main]
	if !g.tookBase(prot.Slot, nat, bustUntil) {
		return nil
	}
	front := g.bustFront(main, nat)
	there := func(x, y int32) bool { return front(x, y) || within(x, y, nb.X, nb.Y, bustCampReach) }
	inFight := func(x, y int32) bool { return there(x, y) || inPolygon(mb.Polygon, x, y) }
	hydrasAt := func(snap engine.ArmySnapshot) (hydras, fighters int) {
		for _, u := range snap.Units {
			if u.Owner != zerg.Slot || !fighting(u.Type) || !there(armyCell(u)) {
				continue
			}
			fighters++
			if u.Type == hydralisk {
				hydras++
			}
		}
		return hydras, fighters
	}
	for i, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec < bustFrom || sec > bustUntil {
			continue
		}
		hydras, fighters := hydrasAt(snap)
		if hydras < bustMinHydras || float64(hydras) < bustHydraShare*float64(fighters) {
			continue
		}
		if g.made(zerg.Slot, mutalisk, sec) >= bustMutaGame {
			return nil
		}
		arrival := g.bustArrival(i, hydrasAt)
		contain, contained := g.containOf(zerg.Slot, prot.Slot, arrival)
		if contained && contain <= sec+bustFightAfter {
			return nil
		}
		drop, dropped := g.hydraDropOn(zerg.Slot, inFight, arrival-bustArrivalLookBack)
		if dropped && drop <= sec {
			return nil
		}
		if dropped && (!contained || drop < contain) {
			contain, contained = drop, true
		}
		stay := sec
		for _, later := range g.d.Army[i+1:] {
			s := second(later.Frame)
			if s-stay > bustStayGap || contained && s >= contain {
				break
			}
			if h, _ := hydrasAt(later); h > 0 {
				stay = s
			}
		}
		end := max(sec+bustFightAfter, stay+bustFightBefore)
		if contained {
			end = min(end, contain)
		}
		deaths := slices.DeleteFunc(g.deathsWhere(zerg.Slot, prot.Slot, inFight, arrival-bustFightBefore, end), func(d engine.Death) bool {
			return d.Owner == zerg.Slot && d.Type == lurker
		})
		if len(deaths) == 0 {
			continue
		}
		o := g.outcome(zerg.Slot, deaths)
		for _, k := range g.forgeKills(zerg.Slot, prot.Slot, arrival-bustFightBefore, second(deaths[len(deaths)-1].Frame)+bustFightBefore) {
			if k.CostLost {
				o.Killed += k.value()
			}
		}
		if o.Killed+o.Lost < bustMinTrade {
			continue
		}
		result := HydraBustTradedPoorly
		if float64(o.Killed) >= bustTradedWell*float64(o.Lost) {
			result = HydraBustTradedWell
		}
		switch {
		case countOf(deaths, prot.Slot, ut(bwgame.UnitTypesProtossNexus)) > 0 || o.Workers >= bustWorkersBroken:
			result = HydraBustBusted
		case o.Lost >= 2*o.Killed:
			result = HydraBustHeld
		}
		e := g.event(InsightHydraBust, arrival, zerg.Slot, prot.Slot, nat, nb.X, nb.Y, []uint16{hydralisk}).shownAt(peakOf(deaths))
		e.Outcome = o
		e.Result = result
		e.Count = g.hydrasCommitted(zerg.Slot, there, arrival, second(deaths[len(deaths)-1].Frame), hydras)
		e.Seconds = max(0, second(deaths[len(deaths)-1].Frame)-arrival)
		e.Region = fightRegion(deaths, g.regionOfBase(nat, nb.X, nb.Y), nb.X, nb.Y)
		e.Hydra = g.hydraTimings(zerg.Slot, prot.Slot, there, arrival, e.SnapshotSecond, arrival+e.Seconds, deaths)
		e.Hydra.DarkTemplar = g.darkTemplarEnding(zerg.Slot, prot.Slot, inFight, arrival, stay)
		return []Event{e}
	}
	return nil
}

// hydrasCommitted is how many Hydralisks the bust sent to the front by its last death: the waves that follow a
// first one that died are the same bust. Digests that do not know unit IDs only know the first wave.
func (g *game) hydrasCommitted(zerg int8, there func(x, y int32) bool, from, to, first int) int {
	if !g.d.UnitOrdersKnown() {
		return first
	}
	ids := map[uint32]bool{}
	for _, snap := range g.d.Army {
		if s := second(snap.Frame); s < from || s > to {
			continue
		}
		for _, u := range snap.Units {
			if u.Owner == zerg && u.Type == hydralisk && there(armyCell(u)) {
				ids[u.ID] = true
			}
		}
	}
	return max(first, len(ids))
}

// containOf is when the Zerg's Lurker contain on the Protoss that started after a bust's arrival began, if any:
// with Lurkers at the choke the bust has become a contain.
func (g *game) containOf(zerg, prot int8, arrival int) (int, bool) {
	for _, c := range g.lurkerContains() {
		if c.Actor == zerg && c.Target == prot && c.Second+c.Seconds >= arrival {
			return c.Second, true
		}
	}
	return 0, false
}

// hydraDropOn is the Zerg's first Overlord unloading Hydralisks at the Protoss front or main after a second.
// Hydralisks that came by Overlord are a drop of their own: before the bust's arrival the bust is that drop,
// after it the bust ends there, even though Hydralisks camping the natural would otherwise keep it going.
func (g *game) hydraDropOn(zerg int8, at func(x, y int32) bool, after int) (int, bool) {
	first, found := 0, false
	for _, u := range g.d.Unloads {
		if s := second(u.Frame); u.Owner == zerg && s >= after && (!found || s < first) && slices.Contains(u.Cargo, hydralisk) && at(u.X, u.Y) {
			first, found = s, true
		}
	}
	return first, found
}

// bustArrival dates a bust back to when its Hydralisks first gathered at the front: over earlier snapshots
// with half the bust's Hydralisks, across a short gap only to a group that stayed there (bustSustained
// snapshots), so Hydralisks passing by before the push do not start it.
func (g *game) bustArrival(at int, hydrasAt func(engine.ArmySnapshot) (int, int)) int {
	sec := second(g.d.Army[at].Frame)
	arrival, run, runStart, last := sec, 0, sec, sec
	for j := at - 1; j >= 0; j-- {
		s := second(g.d.Army[j].Frame)
		if s < sec-bustArrivalLookBack {
			break
		}
		if h, _ := hydrasAt(g.d.Army[j]); 2*h < bustMinHydras {
			continue
		}
		switch gap := last - s; {
		case gap > bustSnapshotGap:
			return arrival
		case gap > bustSnapshotStep:
			run, runStart = 0, s
		}
		run++
		runStart, last = s, s
		if runStart < arrival && (arrival-runStart <= bustSnapshotStep || run >= bustSustained) {
			arrival = runStart
		}
	}
	return arrival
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
