package moments

import (
	"maps"
	"slices"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	InsightWorkerStolen     = "worker_stolen"
	InsightMutaFlock        = "muta_flock"
	InsightScourgedCorsairs = "scourged_corsairs"
	InsightScourgedVessels  = "scourged_vessels"
	InsightBroodlings       = "broodlings"
	InsightMineBlast        = "mine_blast"
	InsightIrradiates       = "irradiates"
	InsightMutaFaceoff      = "muta_faceoff"

	// WorkerStolenKilled is a stolen worker's Result when it died right after the Mind Control.
	WorkerStolenKilled  = "killed"
	workerStolenSurvive = 15

	// MaelstromStormed is a Maelstrom's Result when Psionic Storms fell on the Mutalisks it held.
	MaelstromStormed = "stormed"

	playView = 8 * tile

	maelstromStormReach   = 6 * tile
	maelstromStormBefore  = 2
	maelstromStormSeconds = 6

	// A flock is 25 or more Mutalisks of one player within 10 tiles of each other, inside a base the enemy holds,
	// that kill something there in the next 20 s.
	mutaFlockMin     = 25
	mutaFlockReach   = 10 * tile
	mutaFlockFollow  = 20
	mutaFlockRepeat  = 60
	mutaFlockMinKill = 300

	scourgedMin      = 3
	scourgedSeconds  = 5
	scourgeHitFrames = 4
	scourgeHitReach  = 3 * tile

	// Broodlings is Queens killing 3 or more Siege Tanks or Goliaths with Spawn Broodlings within 8 s, on one screen.
	broodlingsMin     = 3
	broodlingsSeconds = 8
	broodlingsReach   = 10 * tile
	broodlingsDeath   = 2

	// A mine blast is Spider Mines killing 6 or more enemy units within 2 s on one spot.
	mineBlastMin     = 6
	mineBlastSeconds = 2
	mineBlastReach   = 5 * tile

	// Irradiates are five or more enemy units irradiated within 15 s close together: reviewers found four, or
	// casts a screen apart, not worth watching.
	irradiatesMin     = 5
	irradiatesSeconds = 15
	irradiatesReach   = 8 * tile
	irradiatesKill    = 40

	// A Muta faceoff is a Mutalisk fight one side wins by three to one or better, the loser losing 8 or more.
	mutaFaceoffGap   = 8
	mutaFaceoffReach = 8 * tile
	mutaFaceoffLoser = 8
	mutaFaceoffRatio = 3
)

var (
	darkArchon = ut(bwgame.UnitTypesProtossDarkArchon)
	scourge    = ut(bwgame.UnitTypesZergScourge)
	corsair    = ut(bwgame.UnitTypesProtossCorsair)
	queen      = ut(bwgame.UnitTypesZergQueen)
	spiderMine = ut(bwgame.UnitTypesTerranVultureSpiderMine)
	broodable  = set(ut(bwgame.UnitTypesTerranSiegeTankTankMode), ut(bwgame.UnitTypesTerranSiegeTankSiegeMode), ut(bwgame.UnitTypesTerranGoliath))
)

func workerRace(t uint16) openbw.Race {
	switch bwgame.UnitTypes(t) {
	case bwgame.UnitTypesTerranSCV:
		return openbw.RaceTerran
	case bwgame.UnitTypesZergDrone:
		return openbw.RaceZerg
	}
	return openbw.RaceProtoss
}

// workerSteals is a Dark Archon taking a worker of another race with Mind Control: the way into a second
// race's tech.
func (g *game) workerSteals() []Event {
	var out []Event
	for _, c := range g.d.OwnerChanges {
		if c.Reason != uint8(openbw.OwnerMindControl) || !isWorker(c.Type) || second(c.Frame) >= g.trusted || !g.enemies(c.To, c.From) {
			continue
		}
		if p, ok := g.players[c.To]; ok && p.Race == workerRace(c.Type) {
			continue
		}
		x, y, ok := g.castAt(uint8(bwgame.OrdersCastMindControl), c.To, c.Unit, c.Frame)
		if !ok {
			continue
		}
		sec := second(c.Frame)
		b := g.baseOf(x, y)
		if b < 0 || g.holder(b, sec) != c.From {
			continue
		}
		e := g.event(InsightWorkerStolen, sec, c.To, c.From, b, x, y, []uint16{darkArchon, c.Type})
		e.Count = 1
		if g.diesWithin(c.Unit, c.Frame, workerStolenSurvive) {
			e.Result = WorkerStolenKilled
		}
		e.Outcome = Outcome{Killed: max(CostOf(c.Type).Value(), 1), KilledUnits: 1, Workers: 1}
		e.Region = around(x, y, playView)
		e.Members = []uint32{c.Unit}
		out = append(out, e)
	}
	return out
}

func (g *game) castAt(order uint8, owner int8, target uint32, by int32) (int32, int32, bool) {
	var x, y int32
	found := false
	for _, c := range g.d.Casts {
		if c.Frame > by {
			break
		}
		if c.Order == order && c.Owner == owner && c.Target == target {
			x, y, found = c.X, c.Y, true
		}
	}
	return x, y, found
}

// stormMaelstroms marks the Maelstroms that Psionic Storms followed onto the held Mutalisks.
func (g *game) stormMaelstroms(es []Event) {
	for i := range es {
		e := &es[i]
		if e.Type != InsightMaelstrom {
			continue
		}
		for _, c := range g.d.Casts {
			s := second(c.Frame)
			if c.Order == uint8(bwgame.OrdersCastPsionicStorm) && !g.enemies(c.Owner, e.Actor) &&
				s >= e.Second-maelstromStormBefore && s <= e.Second+maelstromStormSeconds && near(c.X, c.Y, e.X, e.Y, maelstromStormReach) {
				e.Result = MaelstromStormed
				break
			}
		}
	}
}

// mutaFlocks is 25 or more Mutalisks flying into an enemy base together and killing there.
func (g *game) mutaFlocks() []Event {
	var out []Event
	last := map[int8]int{}
	for _, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec >= g.trusted {
			break
		}
		byOwner := map[int8][]engine.ArmyUnit{}
		for _, u := range snap.Units {
			if u.Type == mutalisk {
				byOwner[u.Owner] = append(byOwner[u.Owner], u)
			}
		}
		for owner, mutas := range byOwner {
			if len(mutas) < mutaFlockMin {
				continue
			}
			if at, ok := last[owner]; ok && sec-at < mutaFlockRepeat {
				continue
			}
			flock, x, y := densest(mutas, mutaFlockReach)
			if len(flock) < mutaFlockMin {
				continue
			}
			base := g.baseOf(x, y)
			if base == NoBase {
				continue
			}
			holder := g.heldBy(base, sec)
			if holder == NoPlayer || !g.enemies(owner, holder) {
				continue
			}
			members := map[uint32]bool{}
			for _, u := range flock {
				members[u.ID] = true
			}
			var ds []engine.Death
			for _, d := range g.deaths {
				s := second(d.Frame)
				if s < sec || s > sec+mutaFlockFollow {
					continue
				}
				if d.KillerOwner == owner && d.KillerType == mutalisk && g.enemies(owner, d.Owner) && !notAVictim[d.Type] || members[d.Unit] {
					ds = append(ds, d)
				}
			}
			o := g.outcome(owner, ds)
			if o.Killed < mutaFlockMinKill {
				continue
			}
			last[owner] = sec
			e := g.event(InsightMutaFlock, sec, owner, holder, base, x, y, []uint16{mutalisk})
			e.Count = len(flock)
			e.Outcome = o
			e.Region = around(x, y, playView+mutaFlockReach/2)
			for _, u := range flock {
				e.Members = append(e.Members, u.ID)
			}
			out = append(out, e)
		}
	}
	return out
}

// densest is the most units within reach of one of them, and where that one stood in pixels.
func densest(us []engine.ArmyUnit, reach int32) ([]engine.ArmyUnit, int32, int32) {
	var best []engine.ArmyUnit
	var bx, by int32
	for _, c := range us {
		cx, cy := cellCentre(c)
		var group []engine.ArmyUnit
		for _, u := range us {
			ux, uy := cellCentre(u)
			if near(ux, uy, cx, cy, reach) {
				group = append(group, u)
			}
		}
		if len(group) > len(best) {
			best, bx, by = group, cx, cy
		}
	}
	return best, bx, by
}

func cellCentre(u engine.ArmyUnit) (int32, int32) {
	return u.X*engine.ArmyCellPixels + engine.ArmyCellPixels/2, u.Y*engine.ArmyCellPixels + engine.ArmyCellPixels/2
}

// scourged is Scourge taking down 3 or more of one kind of air unit within 5 s.
func (g *game) scourged(victim uint16, kind string) []Event {
	byOwner := map[int8][]engine.Death{}
	for _, d := range g.deaths {
		if d.Type != victim {
			continue
		}
		owner := NoPlayer
		switch {
		case d.KillerType == scourge:
			owner = d.KillerOwner
		case d.KillerOwner == NoPlayer:
			owner = g.suicideHit(d, scourge)
		}
		if owner != NoPlayer && g.enemies(owner, d.Owner) {
			byOwner[owner] = append(byOwner[owner], d)
		}
	}
	var out []Event
	for owner, kills := range byOwner {
		for _, group := range bursts(kills, scourgedSeconds, 0) {
			if len(group) < scourgedMin {
				continue
			}
			cx, cy := centreOf(group)
			e := g.event(kind, second(group[0].Frame), owner, group[0].Owner, g.baseOf(cx, cy), cx, cy, []uint16{scourge, victim})
			e.Count = len(group)
			e.Outcome = g.outcome(owner, group)
			e.Region = around(cx, cy, playView)
			for _, d := range group {
				e.Path = append(e.Path, [2]int32{d.X, d.Y})
				e.Members = append(e.Members, d.Unit)
			}
			out = append(out, e)
		}
	}
	return out
}

// bursts splits deaths, oldest first, into runs that start no more than seconds apart and, for a reach above 0,
// lie within reach of the run's first death.
func bursts(ds []engine.Death, seconds int, reach int32) [][]engine.Death {
	var out [][]engine.Death
	for i := 0; i < len(ds); {
		j := i + 1
		for j < len(ds) && second(ds[j].Frame)-second(ds[i].Frame) <= seconds && (reach == 0 || near(ds[j].X, ds[j].Y, ds[i].X, ds[i].Y, reach)) {
			j++
		}
		out = append(out, ds[i:j])
		i = j
	}
	return out
}

// spots splits deaths into places: the death with the most others within reach and every death within reach
// of it, then the same again over what is left. Two fights a screen apart in the same seconds are two scenes.
func spots(ds []engine.Death, reach int32) [][]engine.Death {
	var out [][]engine.Death
	for len(ds) > 0 {
		best, most := 0, -1
		for i, a := range ds {
			n := 0
			for _, b := range ds {
				if near(a.X, a.Y, b.X, b.Y, reach) {
					n++
				}
			}
			if n > most {
				best, most = i, n
			}
		}
		var spot, rest []engine.Death
		for _, d := range ds {
			if near(d.X, d.Y, ds[best].X, ds[best].Y, reach) {
				spot = append(spot, d)
			} else {
				rest = append(rest, d)
			}
		}
		out = append(out, spot)
		ds = rest
	}
	return out
}

func centreOf(ds []engine.Death) (int32, int32) {
	var x, y int64
	for _, d := range ds {
		x, y = x+int64(d.X), y+int64(d.Y)
	}
	return int32(x / int64(len(ds))), int32(y / int64(len(ds)))
}

// suicideHit is the owner of the Scourge or Spider Mine that hit a unit as it died, or NoPlayer. Both die with
// their hit and the engine leaves their victim's killer blank, so the one dying beside it then is the killer.
func (g *game) suicideHit(victim engine.Death, by uint16) int8 {
	for _, d := range g.deaths {
		if d.Frame > victim.Frame+scourgeHitFrames {
			break
		}
		if d.Type == by && d.Frame >= victim.Frame-scourgeHitFrames && near(d.X, d.Y, victim.X, victim.Y, scourgeHitReach) && g.enemies(d.Owner, victim.Owner) {
			return d.Owner
		}
	}
	return NoPlayer
}

// diesWithin says a unit died in the seconds after a frame. Unit IDs are recycled, so deaths before it do not count.
func (g *game) diesWithin(unit uint32, from int32, seconds int) bool {
	return slices.ContainsFunc(g.deaths, func(d engine.Death) bool {
		return d.Unit == unit && d.Frame >= from && second(d.Frame) <= second(from)+seconds
	})
}

// broodlings is Queens killing 3 or more Siege Tanks or Goliaths with Spawn Broodlings in a few seconds on one screen.
func (g *game) broodlings() []Event {
	byOwner := map[int8][]engine.Death{}
	for _, c := range g.d.Casts {
		if c.Order != uint8(bwgame.OrdersCastSpawnBroodlings) || !broodable[c.TargetType] || !g.enemies(c.Owner, c.TargetOwner) {
			continue
		}
		for _, d := range g.deaths {
			if d.Frame >= c.Frame && d.Unit == c.Target && second(d.Frame) <= second(c.Frame)+broodlingsDeath {
				byOwner[c.Owner] = append(byOwner[c.Owner], d)
				break
			}
		}
	}
	var out []Event
	for owner, kills := range byOwner {
		slices.SortFunc(kills, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
		for _, group := range bursts(kills, broodlingsSeconds, broodlingsReach) {
			if len(group) < broodlingsMin {
				continue
			}
			out = append(out, g.burstEvent(InsightBroodlings, owner, group, []uint16{queen, group[0].Type}))
		}
	}
	return out
}

// mineBlasts is Spider Mines killing 6 or more enemy units at once.
func (g *game) mineBlasts() []Event {
	type pair struct{ by, victim int8 }
	kills := map[pair][]engine.Death{}
	for _, d := range g.deaths {
		if notAVictim[d.Type] || d.Type == spiderMine {
			continue
		}
		owner := NoPlayer
		switch {
		case d.KillerType == spiderMine:
			owner = d.KillerOwner
		case d.Killer == 0:
			owner = g.suicideHit(d, spiderMine)
		}
		if owner != NoPlayer && g.enemies(owner, d.Owner) {
			kills[pair{owner, d.Owner}] = append(kills[pair{owner, d.Owner}], d)
		}
	}
	var out []Event
	for p, ds := range kills {
		for _, group := range bursts(ds, mineBlastSeconds, mineBlastReach) {
			if len(group) < mineBlastMin {
				continue
			}
			out = append(out, g.burstEvent(InsightMineBlast, p.by, group, []uint16{spiderMine}))
		}
	}
	return out
}

// irradiates is one player's Science Vessels irradiating four or more enemy units on one screen within 15 s.
func (g *game) irradiates() []Event {
	byOwner := map[int8][]engine.Cast{}
	for _, c := range g.d.Casts {
		if c.Order == orderIrradiate && c.Target != 0 && g.enemies(c.Owner, c.TargetOwner) && second(c.Frame) < g.trusted {
			byOwner[c.Owner] = append(byOwner[c.Owner], c)
		}
	}
	var out []Event
	for owner, cs := range byOwner {
		for i := 0; i < len(cs); {
			first := cs[i]
			targets := map[uint32]bool{}
			var run []engine.Cast
			j := i
			for ; j < len(cs) && second(cs[j].Frame)-second(first.Frame) <= irradiatesSeconds; j++ {
				if near(cs[j].X, cs[j].Y, first.X, first.Y, irradiatesReach) && !targets[cs[j].Target] {
					targets[cs[j].Target] = true
					run = append(run, cs[j])
				}
			}
			if len(run) < irradiatesMin {
				i++
				continue
			}
			i = j
			out = append(out, g.irradiateEvent(owner, run, targets))
		}
	}
	return out
}

func (g *game) irradiateEvent(owner int8, run []engine.Cast, targets map[uint32]bool) Event {
	var x, y int64
	for _, c := range run {
		x, y = x+int64(c.X), y+int64(c.Y)
	}
	cx, cy := int32(x/int64(len(run))), int32(y/int64(len(run)))
	from, to := second(run[0].Frame), second(run[len(run)-1].Frame)
	var killed []engine.Death
	for _, d := range g.deaths {
		if s := second(d.Frame); targets[d.Unit] && d.KillerType == vessel && s >= from && s <= to+irradiatesKill {
			killed = append(killed, d)
		}
	}
	e := g.event(InsightIrradiates, from, owner, run[0].TargetOwner, g.baseOf(cx, cy), cx, cy, []uint16{vessel}).shownAt(from + 1)
	e.Count = len(run)
	e.Seconds = to - from
	e.Outcome = g.outcome(owner, killed)
	e.Region = around(cx, cy, playView)
	for _, c := range run {
		e.Path = append(e.Path, [2]int32{c.X, c.Y})
		e.Members = append(e.Members, c.Target)
	}
	return e
}

// mutaFaceoffs is a Mutalisk fight one side wins by three to one or better.
func (g *game) mutaFaceoffs() []Event {
	var ds []engine.Death
	for _, d := range g.deaths {
		if d.Type == mutalisk && d.KillerType == mutalisk && g.enemies(d.Owner, d.KillerOwner) {
			ds = append(ds, d)
		}
	}
	var out []Event
	var fights [][]engine.Death
	for _, b := range bursts(ds, mutaFaceoffGap, 0) {
		fights = append(fights, spots(b, mutaFaceoffReach)...)
	}
	for _, fight := range fights {
		winner, loser, lost, ok := g.faceoffSides(fight)
		if !ok {
			continue
		}
		if lost[loser] < mutaFaceoffLoser || lost[winner]*mutaFaceoffRatio > lost[loser] {
			continue
		}
		e := g.burstEvent(InsightMutaFaceoff, winner, fight, []uint16{mutalisk})
		e.Target = loser
		e.Count = lost[loser]
		out = append(out, e)
	}
	return out
}

// faceoffSides are the two players of a Mutalisk fight, the one who lost fewer first, and what each lost. An ally's
// stray kill makes no side; a fight whose losses are split among allies, or among three players, has none.
func (g *game) faceoffSides(fight []engine.Death) (winner, loser int8, lost map[int8]int, ok bool) {
	lost = map[int8]int{}
	kills := map[int8]int{}
	for _, d := range fight {
		lost[d.Owner]++
		kills[d.KillerOwner]++
	}
	losers := slices.Sorted(maps.Keys(lost))
	switch len(losers) {
	case 1:
		loser = losers[0]
		killers := slices.Sorted(maps.Keys(kills))
		winner = killers[0]
		for _, k := range killers {
			if kills[k] > kills[winner] {
				winner = k
			}
		}
	case 2:
		winner, loser = losers[0], losers[1]
		if lost[winner] > lost[loser] {
			winner, loser = loser, winner
		}
		if !g.enemies(winner, loser) {
			return 0, 0, nil, false
		}
	default:
		return 0, 0, nil, false
	}
	return winner, loser, lost, true
}

func (g *game) burstEvent(kind string, actor int8, ds []engine.Death, units []uint16) Event {
	cx, cy := centreOf(ds)
	from := second(ds[0].Frame)
	target := ds[0].Owner
	if target == actor {
		target = ds[0].KillerOwner
	}
	e := g.event(kind, from, actor, target, g.baseOf(cx, cy), cx, cy, units)
	e.Seconds = second(ds[len(ds)-1].Frame) - from
	e.Count = len(ds)
	e.Outcome = g.outcome(actor, ds)
	e.Region = fightRegion(ds, around(cx, cy, playView), cx, cy)
	for _, d := range ds {
		e.Path = append(e.Path, [2]int32{d.X, d.Y})
		e.Members = append(e.Members, d.Unit)
	}
	return e
}
