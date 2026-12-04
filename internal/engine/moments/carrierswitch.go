package moments

import (
	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

// A Carrier switch is a TvP Protoss who builds a Fleet Beacon and at least two Carriers. Against it the Terran
// must notice, make Goliaths and attack before the fleet grows; waiting loses. The event tells when the
// Terran first had any of the switch in vision (a Stargate, the Fleet Beacon or a Carrier, whichever came
// first), when the first Goliath after that started, and when the Terran army moved into Protoss bases.
const (
	carrierSwitchCarriers = 2
	// The army moved in when at least 6 Terran combat units, half of them or more, stand within 25 tiles of a
	// base the Protoss holds.
	chargeReach    = 25 * tile
	chargeMinUnits = 6
	// A Terran who already had that many more supply when they first saw the switch was winning anyway: their
	// reaction did not decide the game, and the event says so instead of timing it.
	decidedSupplyLead = 40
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
	Beacon, Seen, Goliath, Charge int
	// Decided says the Terran was already far ahead in supply when they saw the switch.
	Decided bool
}

const NotYet = -1

// CarrierSwitch is the Terran's reaction to the game's Carrier switch, or nil when there was none.
func CarrierSwitch(d *engine.Digest, bases []Base, players []Player) *CarrierReaction {
	evs := newGame(d, bases, players).carrierSwitch()
	if len(evs) == 0 {
		return nil
	}
	return evs[0].Carrier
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
	carriers := 0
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
			carriers++
		}
	}
	if beacon == nil || carriers < carrierSwitchCarriers {
		return nil
	}
	r := g.carrierReaction(protoss.Slot, terran.Slot)
	r.Beacon = second(beacon.Start)
	units := []uint16{ut(bwgame.UnitTypesProtossFleetBeacon), ut(bwgame.UnitTypesProtossCarrier)}
	e := g.event("carrier_switch", second(beacon.Start), protoss.Slot, terran.Slot, g.baseOf(beacon.X, beacon.Y), beacon.X, beacon.Y, units)
	e.Carrier = &r
	return []Event{e}
}

func (g *game) carrierReaction(protoss, terran int8) CarrierReaction {
	r := CarrierReaction{Seen: NotYet, Goliath: NotYet, Charge: NotYet}
	for _, s := range g.d.Sightings {
		if s.Viewer == terran && g.ownerOf(s.Unit) == protoss && second(s.Frame) < g.trusted {
			if r.Seen == NotYet || second(s.Frame) < r.Seen {
				r.Seen = second(s.Frame)
			}
		}
	}
	if r.Seen == NotYet {
		return r
	}
	for _, pr := range g.d.Productions {
		sec := second(pr.Start)
		if pr.Owner == terran && pr.Type == ut(bwgame.UnitTypesTerranGoliath) && pr.Cancel == engine.NoFrame && sec >= r.Seen && sec < g.trusted {
			if r.Goliath == NotYet || sec < r.Goliath {
				r.Goliath = sec
			}
		}
	}
	r.Decided = g.supplyLead(terran, protoss, r.Seen) >= decidedSupplyLead
	for _, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec <= r.Seen || sec >= g.trusted {
			continue
		}
		if g.charging(snap, terran, protoss, sec) {
			r.Charge = sec
			break
		}
	}
	return r
}

func (g *game) ownerOf(unit uint32) int8 {
	for _, pr := range g.d.Productions {
		if pr.Unit == unit {
			return pr.Owner
		}
	}
	return NoPlayer
}

func (g *game) supplyLead(a, b int8, sec int) int {
	var sa, sb int32
	for _, e := range g.d.Economy {
		if second(e.Frame) > sec {
			break
		}
		switch e.Owner {
		case a:
			sa = e.SupplyUsed
		case b:
			sb = e.SupplyUsed
		}
	}
	return int(sa-sb) / 2
}

func (g *game) charging(snap engine.ArmySnapshot, terran, protoss int8, sec int) bool {
	var held []Base
	for i, b := range g.bases {
		if g.holder(i, sec) == protoss {
			held = append(held, b)
		}
	}
	total, near := 0, 0
	for _, u := range snap.Units {
		if u.Owner != terran || !terranCombat[u.Type] {
			continue
		}
		total++
		x, y := u.X*engine.ArmyCellPixels, u.Y*engine.ArmyCellPixels
		for _, b := range held {
			if dist2(x, y, b.X, b.Y) <= int64(chargeReach)*int64(chargeReach) {
				near++
				break
			}
		}
	}
	return near >= chargeMinUnits && 2*near >= total
}
