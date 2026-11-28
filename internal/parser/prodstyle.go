package parser

import (
	"github.com/icza/screp/rep"
	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/prodstyle"
)

// productionStyles reads each human player's late-game production style; games too short or with too little army
// production either side of 14:00 leave the player out.
func productionStyles(r *rep.Replay) map[byte]prodstyle.Style {
	if r.Commands == nil || r.Header == nil {
		return nil
	}
	byPlayer := map[byte][]repcmd.Cmd{}
	for _, c := range r.Commands.Cmds {
		if b := c.BaseCmd(); b != nil {
			byPlayer[b.PlayerID] = append(byPlayer[b.PlayerID], c)
		}
	}
	out := map[byte]prodstyle.Style{}
	for _, p := range r.Header.Players {
		if p == nil || p.Observer || p.Race == nil || p.Type == nil || p.Type.Name != "Human" {
			continue
		}
		g := prodstyle.Analyze(byPlayer[p.ID], string(p.Race.Letter), int32(r.Header.Frames))
		if s := g.Style(); s != prodstyle.Unknown {
			out[p.ID] = s
		}
	}
	return out
}
