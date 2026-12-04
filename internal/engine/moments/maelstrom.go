package moments

import (
	"slices"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	InsightMaelstrom  = "maelstrom"
	maelstromMinMutas = 4
	// Maelstrom holds a unit for 22 steps of 8 frames, about 7 seconds; a kill right after it wears off still
	// came from it.
	maelstromHeld = 9
	maelstromView = 8 * tile
)

// maelstroms is a Dark Archon's Maelstrom landing on four or more enemy Mutalisks. The event is the second it
// landed, with the Mutalisks it caught; its outcome is those of them that died while held.
func (g *game) maelstroms() []Event {
	var out []Event
	var owner map[uint32]int8
	for _, h := range g.d.SpellHits {
		if h.Order != uint8(bwgame.OrdersCastMaelstrom) {
			continue
		}
		if owner == nil {
			owner = map[uint32]int8{}
			for _, p := range g.d.Productions {
				owner[p.Unit] = p.Owner
			}
		}
		var caught []engine.SpellTarget
		target := NoPlayer
		for _, u := range h.Units {
			if o, ok := owner[u.ID]; ok && u.Type == ut(bwgame.UnitTypesZergMutalisk) && g.enemies(h.Owner, o) {
				caught = append(caught, u)
				target = o
			}
		}
		if len(caught) < maelstromMinMutas {
			continue
		}
		sec := second(h.Frame)
		var ds []engine.Death
		for _, d := range g.deaths {
			if s := second(d.Frame); s >= sec && s <= sec+maelstromHeld && slices.ContainsFunc(caught, func(u engine.SpellTarget) bool { return u.ID == d.Unit }) {
				ds = append(ds, d)
			}
		}
		units := []uint16{ut(bwgame.UnitTypesProtossDarkArchon), ut(bwgame.UnitTypesZergMutalisk)}
		e := g.event(InsightMaelstrom, sec, h.Owner, target, g.baseOf(h.X, h.Y), h.X, h.Y, units)
		e.Count = len(caught)
		e.Outcome = g.outcome(h.Owner, ds)
		e.Region = around(h.X, h.Y, maelstromView)
		for _, u := range caught {
			e.Path = append(e.Path, [2]int32{u.X, u.Y})
			e.Members = append(e.Members, u.ID)
		}
		out = append(out, e)
	}
	return out
}
