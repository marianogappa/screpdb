package moments

import (
	"slices"
	"sort"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

// A Carrier switch is a TvP Protoss who builds a Fleet Beacon and at least two Carriers. It makes two events:
// the switch itself, at the Fleet Beacon, and the moment the Terran first has the Fleet Beacon or a Carrier in
// vision. A Stargate alone does not count as seeing it: Stargates also make Corsairs, Scouts and Arbiters.
const (
	carrierSwitchCarriers = 2
	// The army moved in when at least 6 Terran combat units, half of them or more, stand inside a base the
	// Protoss holds or within 6 tiles of its edge. A base with no outline counts 25 tiles around its town hall.
	chargeEdgeReach = 6 * tile
	chargeReach     = 25 * tile
	chargeMinUnits  = 6
	// A Terran who already had that many more supply when they first saw the switch was winning anyway: their
	// reaction did not decide the game.
	decidedSupplyLead = 40
	// Ten Goliaths are an answer to a few Carriers; a Terran near 200 supply has no room to make them.
	carrierGoliaths   = 10
	carrierNearMaxed  = 180
	carrierShownAfter = 90
)

var terranCombat = map[uint16]bool{
	ut(bwgame.UnitTypesTerranMarine): true, ut(bwgame.UnitTypesTerranGhost): true, ut(bwgame.UnitTypesTerranVulture): true,
	ut(bwgame.UnitTypesTerranGoliath): true, ut(bwgame.UnitTypesTerranSiegeTankTankMode): true, ut(bwgame.UnitTypesTerranSiegeTankSiegeMode): true,
	ut(bwgame.UnitTypesTerranWraith): true, ut(bwgame.UnitTypesTerranScienceVessel): true, ut(bwgame.UnitTypesTerranBattlecruiser): true,
	ut(bwgame.UnitTypesTerranValkyrie): true, ut(bwgame.UnitTypesTerranFirebat): true, ut(bwgame.UnitTypesTerranMedic): true,
}

// CarrierReaction is the Terran's side of a Carrier switch, in game seconds; NotYet when it never happened
// while the engine data could be trusted.
type CarrierReaction struct {
	Beacon, BeaconDone int
	// Carriers are when each Carrier was started and when it came out, in the order they came out.
	Carriers []Build
	Seen     int
	// SeenCarrier says the first thing seen was a Carrier rather than the Fleet Beacon.
	SeenCarrier bool
	// GoliathsAtBeacon and GoliathsAtSeen are how many Goliaths the Terran had when the switch started and when
	// they saw it; Goliaths are when the ones made after the sighting came out, up to the tenth in all, and
	// GoliathsMade every one that came out from the switch on.
	GoliathsAtBeacon, GoliathsAtSeen int
	Goliaths                         []int
	GoliathsMade                     []Build
	// Goliath is when the Terran had ten Goliaths counting from the sighting.
	Goliath int
	// NearMaxed says the Terran was too close to 200 supply at the sighting to make ten more Goliaths.
	NearMaxed bool
	Charge    int
	// End is the last second the reaction can be judged on.
	End     int
	Decided bool
	// AtBeacon, AtSeen and AtCharge are the armies facing off when the switch started, when the Terran saw it
	// and when the Terran moved in.
	AtBeacon, AtSeen, AtCharge Army
	chargeBase                 int
	chargeTypes                []uint16
	chargeRegion               Region
}

// EventCarrierCounter is the Terran army moving on the Protoss bases after spotting a Carrier switch.
const EventCarrierCounter = "carrier_counter"

type Army struct{ Goliaths, Carriers int }

const NotYet = -1

type Build struct{ Start, Done int }

// CarriersOutBy is how many Carriers had come out by sec.
func (r CarrierReaction) CarriersOutBy(sec int) int {
	n := 0
	for _, c := range r.Carriers {
		if c.Done <= sec {
			n++
		}
	}
	return n
}

func (g *game) carrierSwitch() []Event {
	hs := g.humans()
	if len(hs) != 2 || !g.d.SightingsKnown() {
		return nil
	}
	protoss, terran := hs[0], hs[1]
	if protoss.Race != openbw.RaceProtoss {
		protoss, terran = terran, protoss
	}
	if protoss.Race != openbw.RaceProtoss || terran.Race != openbw.RaceTerran {
		return nil
	}
	var beacon *engine.Production
	var carriers []Build
	for i, pr := range g.d.Productions {
		if pr.Owner != protoss.Slot || pr.Cancel != engine.NoFrame || second(pr.Start) >= g.trusted {
			continue
		}
		switch pr.Type {
		case ut(bwgame.UnitTypesProtossFleetBeacon):
			if beacon == nil {
				beacon = &g.d.Productions[i]
			}
		case ut(bwgame.UnitTypesProtossCarrier):
			if pr.Complete != engine.NoFrame && second(pr.Complete) < g.trusted {
				carriers = append(carriers, Build{second(pr.Start), second(pr.Complete)})
			}
		}
	}
	if beacon == nil || len(carriers) < carrierSwitchCarriers {
		return nil
	}
	sort.Slice(carriers, func(i, j int) bool { return carriers[i].Done < carriers[j].Done })
	r := g.carrierReaction(protoss.Slot, terran.Slot, second(beacon.Start))
	r.Carriers = carriers
	r.BeaconDone = NotYet
	if beacon.Complete != engine.NoFrame {
		r.BeaconDone = second(beacon.Complete)
	}
	units := []uint16{ut(bwgame.UnitTypesProtossFleetBeacon), ut(bwgame.UnitTypesProtossCarrier)}
	sw := g.event("carrier_switch", r.Beacon, protoss.Slot, terran.Slot, g.baseOf(beacon.X, beacon.Y), beacon.X, beacon.Y, units)
	sw.Carrier = &r
	out := []Event{sw.shownAt(min(r.Beacon+carrierShownAfter, r.End))}
	if r.Seen != NotYet {
		x, y := g.sightedAt(protoss.Slot, beacon, r.SeenCarrier)
		seen := g.event("carrier_spotted", r.Seen, terran.Slot, protoss.Slot, g.baseOf(x, y), x, y, units)
		seen.Carrier = &r
		out = append(out, seen)
	}
	if r.Charge != NotYet {
		counter := g.event(EventCarrierCounter, r.Charge, terran.Slot, protoss.Slot, r.chargeBase, g.bases[r.chargeBase].X, g.bases[r.chargeBase].Y, r.chargeTypes)
		counter.Region = r.chargeRegion
		counter.Carrier = &r
		out = append(out, counter)
	}
	return out
}

func (g *game) carrierReaction(protoss, terran int8, beacon int) CarrierReaction {
	r := CarrierReaction{Beacon: beacon, Seen: NotYet, Goliath: NotYet, Charge: NotYet, End: min(g.trusted, second(g.d.LastFrame))}
	r.GoliathsAtBeacon = g.goliathsAt(terran, beacon)
	r.AtBeacon = g.armyAt(terran, protoss, beacon)
	for _, pr := range g.d.Productions {
		if pr.Owner == terran && pr.Type == ut(bwgame.UnitTypesTerranGoliath) && pr.Complete != engine.NoFrame {
			if sec := second(pr.Complete); sec > beacon && sec < r.End {
				r.GoliathsMade = append(r.GoliathsMade, Build{second(pr.Start), sec})
			}
		}
	}
	sort.Slice(r.GoliathsMade, func(i, j int) bool { return r.GoliathsMade[i].Done < r.GoliathsMade[j].Done })
	for _, s := range g.d.Sightings {
		if s.Viewer != terran || (s.Type != ut(bwgame.UnitTypesProtossFleetBeacon) && s.Type != ut(bwgame.UnitTypesProtossCarrier)) {
			continue
		}
		if sec := max(second(s.Frame), beacon); sec < g.trusted && (r.Seen == NotYet || sec < r.Seen) {
			r.Seen, r.SeenCarrier = sec, s.Type == ut(bwgame.UnitTypesProtossCarrier)
		}
	}
	if r.Seen == NotYet {
		return r
	}
	r.Decided = g.supplyLead(terran, protoss, r.Seen) >= decidedSupplyLead
	r.NearMaxed = g.supplyOf(terran, r.Seen) >= carrierNearMaxed
	r.GoliathsAtSeen = g.goliathsAt(terran, r.Seen)
	r.AtSeen = g.armyAt(terran, protoss, r.Seen)
	var after []int
	for _, pr := range g.d.Productions {
		if pr.Owner == terran && pr.Type == ut(bwgame.UnitTypesTerranGoliath) && pr.Complete != engine.NoFrame {
			if sec := second(pr.Complete); sec > r.Seen && sec < g.trusted {
				after = append(after, sec)
			}
		}
	}
	sort.Ints(after)
	need := carrierGoliaths - r.GoliathsAtSeen
	if need <= 0 {
		r.Goliath = r.Seen
	} else {
		r.Goliaths = after[:min(need, len(after))]
		if len(after) >= need {
			r.Goliath = after[need-1]
		}
	}
	for _, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec <= r.Seen || sec >= g.trusted {
			continue
		}
		if c, ok := g.charging(snap, terran, protoss, sec); ok {
			r.Charge, r.chargeBase, r.chargeTypes, r.chargeRegion = sec, c.base, c.types, c.region
			r.AtCharge = g.armyAt(terran, protoss, sec)
			break
		}
	}
	return r
}

func (g *game) goliathsAt(owner int8, sec int) int {
	return g.countAt(owner, ut(bwgame.UnitTypesTerranGoliath), sec)
}

func (g *game) armyAt(terran, protoss int8, sec int) Army {
	return Army{g.goliathsAt(terran, sec), g.countAt(protoss, ut(bwgame.UnitTypesProtossCarrier), sec)}
}

func (g *game) countAt(owner int8, typ uint16, sec int) int {
	n := 0
	for _, pr := range g.d.Productions {
		if pr.Owner == owner && pr.Type == typ && pr.Complete != engine.NoFrame && second(pr.Complete) <= sec {
			n++
		}
	}
	for _, d := range g.d.Deaths {
		if d.Owner == owner && d.Type == typ && second(d.Frame) <= sec {
			n--
		}
	}
	return max(n, 0)
}

// sightedAt is where the switch was first seen: the Fleet Beacon, or the Stargate the first Carrier came from.
func (g *game) sightedAt(protoss int8, beacon *engine.Production, carrier bool) (int32, int32) {
	if !carrier {
		return beacon.X, beacon.Y
	}
	for _, pr := range g.d.Productions {
		if pr.Owner == protoss && pr.Type == ut(bwgame.UnitTypesProtossCarrier) && pr.Cancel == engine.NoFrame {
			return pr.X, pr.Y
		}
	}
	return beacon.X, beacon.Y
}

func (g *game) supplyOf(owner int8, sec int) int {
	var s int32
	for _, e := range g.d.Economy {
		if second(e.Frame) > sec {
			break
		}
		if e.Owner == owner {
			s = e.SupplyUsed
		}
	}
	return int(s) / 2
}

func (g *game) supplyLead(a, b int8, sec int) int {
	return g.supplyOf(a, sec) - g.supplyOf(b, sec)
}

type charge struct {
	base   int
	types  []uint16
	region Region
}

// charging finds the Terran army moving on the Protoss: the base most of it reached, every combat unit type
// that came, and the patch of map from those units to that base.
func (g *game) charging(snap engine.ArmySnapshot, terran, protoss int8, sec int) (charge, bool) {
	var held []int
	for i := range g.bases {
		if g.holder(i, sec) == protoss {
			held = append(held, i)
		}
	}
	type spot struct{ x, y int32 }
	total := 0
	reached := map[int][]spot{}
	types := map[int]map[uint16]bool{}
	for _, u := range snap.Units {
		if u.Owner != terran || !terranCombat[u.Type] {
			continue
		}
		total++
		x, y := u.X*engine.ArmyCellPixels, u.Y*engine.ArmyCellPixels
		for _, b := range held {
			if g.nearBase(b, x, y) {
				reached[b] = append(reached[b], spot{x, y})
				if types[b] == nil {
					types[b] = map[uint16]bool{}
				}
				types[b][u.Type] = true
				break
			}
		}
	}
	near, most := 0, -1
	for b, spots := range reached {
		near += len(spots)
		if most < 0 || len(spots) > len(reached[most]) || len(spots) == len(reached[most]) && b < most {
			most = b
		}
	}
	if near < chargeMinUnits || 2*near < total {
		return charge{}, false
	}
	b := g.bases[most]
	minX, minY, maxX, maxY := b.X, b.Y, b.X, b.Y
	for _, p := range reached[most] {
		minX, minY, maxX, maxY = min(minX, p.x), min(minY, p.y), max(maxX, p.x), max(maxY, p.y)
	}
	var kinds []uint16
	for t := range types[most] {
		kinds = append(kinds, t)
	}
	slices.Sort(kinds)
	return charge{base: most, types: kinds, region: regionAround(minX, minY, maxX, maxY)}, true
}

// nearBase says a point is inside a base or within chargeEdgeReach of its outline.
func (g *game) nearBase(i int, x, y int32) bool {
	b := g.bases[i]
	if len(b.Polygon) < 3 {
		return dist2(x, y, b.X, b.Y) <= int64(chargeReach)*int64(chargeReach)
	}
	if inPolygon(b.Polygon, x, y) {
		return true
	}
	return edgeDist2(b.Polygon, x, y) <= int64(chargeEdgeReach)*int64(chargeEdgeReach)
}
