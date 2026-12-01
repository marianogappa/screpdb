package moments

import (
	"math"
	"sort"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	maxedSupply = 400
	// A Carrier switch is a PvT Protoss with a Dragoon army who starts six Carriers within five minutes from a
	// burst of new Stargates that outnumbers the ones already standing, in a game that goes on for three minutes
	// more. 90 of 12,417 ladder games qualify.
	carrierWindow          = 300
	carrierMin             = 6
	carrierGoonsBefore     = 20
	carrierGoonsRecent     = 8
	carrierStargatesBefore = 240
	carrierStargatesAfter  = 120
	carrierNewStargates    = 2
	carrierGameGoesOn      = 180
	carrierShownAfter      = 90
)

// maxedOut is each player's first moment at 200 supply.
func (g *game) maxedOut() []Event {
	var out []Event
	seen := map[int8]bool{}
	for _, e := range g.d.Economy {
		if seen[e.Owner] || e.SupplyUsed < maxedSupply {
			continue
		}
		seen[e.Owner] = true
		main, ok := g.mains[e.Owner]
		if !ok {
			continue
		}
		b := g.bases[main]
		ev := g.event("maxed_out", second(e.Frame), e.Owner, NoPlayer, main, b.X, b.Y, nil)
		ev.Count = int(e.Workers)
		out = append(out, ev)
	}
	return out
}

func (g *game) startedBetween(owner int8, t bwgame.UnitTypes, from, to int) []engine.Production {
	var out []engine.Production
	for _, x := range g.d.Productions {
		if x.Owner == owner && x.Type == ut(t) && x.Cancel == engine.NoFrame {
			if s := second(x.Start); s >= from && s < to {
				out = append(out, x)
			}
		}
	}
	return out
}

// carrierSwitch is a PvT Protoss leaving a Dragoon army for Carriers. The event is the first Carrier; the map
// shows it once the first Carriers are out, around the new Stargates.
func (g *game) carrierSwitch() []Event {
	hs := g.humans()
	if len(hs) != 2 || hs[0].Race == hs[1].Race {
		return nil
	}
	prot, terran := hs[0], hs[1]
	if prot.Race != openbw.RaceProtoss {
		prot, terran = terran, prot
	}
	if prot.Race != openbw.RaceProtoss || terran.Race != openbw.RaceTerran {
		return nil
	}
	var carriers []int
	for _, x := range g.startedBetween(prot.Slot, bwgame.UnitTypesProtossCarrier, 0, math.MaxInt32) {
		carriers = append(carriers, second(x.Start))
	}
	sort.Ints(carriers)
	end := second(g.d.LastFrame)
	for _, c0 := range carriers {
		if len(g.startedBetween(prot.Slot, bwgame.UnitTypesProtossCarrier, c0, c0+carrierWindow)) < carrierMin {
			continue
		}
		if len(g.startedBetween(prot.Slot, bwgame.UnitTypesProtossDragoon, 0, c0)) < carrierGoonsBefore ||
			len(g.startedBetween(prot.Slot, bwgame.UnitTypesProtossDragoon, c0-carrierWindow, c0)) < carrierGoonsRecent {
			return nil
		}
		old := g.startedBetween(prot.Slot, bwgame.UnitTypesProtossStargate, 0, c0-carrierStargatesBefore)
		burst := g.startedBetween(prot.Slot, bwgame.UnitTypesProtossStargate, c0-carrierStargatesBefore, c0+carrierStargatesAfter)
		if len(burst) < carrierNewStargates || len(burst) <= len(old) || end < c0+carrierGameGoesOn {
			return nil
		}
		cluster := factoryCluster(burst)
		minX, minY, maxX, maxY := int32(math.MaxInt32), int32(math.MaxInt32), int32(math.MinInt32), int32(math.MinInt32)
		for _, s := range cluster {
			minX, minY, maxX, maxY = min(minX, s.X), min(minY, s.Y), max(maxX, s.X), max(maxY, s.Y)
		}
		at := cluster[0]
		units := []uint16{ut(bwgame.UnitTypesProtossStargate), ut(bwgame.UnitTypesProtossCarrier)}
		e := g.event("carrier_switch", c0, prot.Slot, terran.Slot, g.baseOf(at.X, at.Y), at.X, at.Y, units).shownAt(min(c0+carrierShownAfter, end))
		e.Region = regionAround(minX, minY, maxX, maxY)
		e.Count = len(burst)
		return []Event{e}
	}
	return nil
}
