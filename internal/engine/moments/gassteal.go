package moments

import (
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

// EventGasSteal is a player taking the enemy's main geyser with a gas building of their own, so the enemy
// cannot take gas there until they kill it.
const EventGasSteal = "gas_steal"

const gasStealBy = 300

var gasBuildingTypes = map[uint16]bool{
	ut(bwgame.UnitTypesProtossAssimilator): true,
	ut(bwgame.UnitTypesTerranRefinery):     true,
	ut(bwgame.UnitTypesZergExtractor):      true,
}

// gasSteals carry how long the stolen geyser stood in Seconds: until it died, was cancelled or the game ended.
func (g *game) gasSteals() []Event {
	hs := g.humans()
	if len(hs) != 2 {
		return nil
	}
	var out []Event
	done := map[int8]bool{}
	for _, pr := range g.d.Productions {
		sec := second(pr.Start)
		if !gasBuildingTypes[pr.Type] || sec > gasStealBy || done[pr.Owner] {
			continue
		}
		b := g.baseOf(pr.X, pr.Y)
		for _, enemy := range hs {
			if enemy.Slot == pr.Owner || g.mains[enemy.Slot] != b {
				continue
			}
			done[pr.Owner] = true
			e := g.event(EventGasSteal, sec, pr.Owner, enemy.Slot, b, pr.X, pr.Y, []uint16{pr.Type}).shownAt(sec + placedLead + 4)
			e.Region = around(pr.X, pr.Y, buildingFocus)
			e.Seconds = g.stoodUntil(pr) - sec
			out = append(out, e)
		}
	}
	return out
}

func (g *game) stoodUntil(pr engine.Production) int {
	end := second(g.d.LastFrame)
	if pr.Cancel != engine.NoFrame {
		end = min(end, second(pr.Cancel))
	}
	for _, x := range g.d.Deaths {
		if x.Unit == pr.Unit && second(x.Frame) >= second(pr.Start) {
			return min(end, second(x.Frame))
		}
	}
	return end
}
