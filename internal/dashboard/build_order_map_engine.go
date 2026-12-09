//go:build !js

package dashboard

import (
	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/models"
)

var buildOrderMapBuildings = func() map[string]bool {
	out := make(map[string]bool, len(models.Buildings))
	for _, b := range models.Buildings {
		out[b] = true
	}
	return out
}()

// engineBuildPlacements lists the buildings the engine saw a player start, where they stood and when
// the order that made each one was given. Cancelled buildings and in-place morphs (Lair, Sunken) are
// left out, as they never read as a placement in the opening.
func engineBuildPlacements(dg *engine.Digest, slot int8, cmds []repcmd.Cmd, until int) []buildOrderMapPlacement {
	var out []buildOrderMapPlacement
	for _, pr := range dg.Productions {
		if pr.Owner != slot || pr.Cancel != engine.NoFrame {
			continue
		}
		unit := repcmd.UnitByID(pr.Type)
		if unit == nil {
			continue
		}
		if !buildOrderMapBuildings[unit.Name] {
			continue
		}
		name := unit.Name
		if canonical, ok := screpBuildingNames[name]; ok {
			name = canonical
		}
		if from := repcmd.UnitByID(pr.From); from != nil && buildOrderMapBuildings[from.Name] {
			continue
		}
		second := int(frameSecond(pr.Start))
		if pr.Cmd >= 0 && int(pr.Cmd) < len(cmds) {
			second = int(cmds[pr.Cmd].BaseCmd().Frame.Seconds())
		}
		if second > until {
			continue
		}
		fp := footprintOf(name)
		out = append(out, buildOrderMapPlacement{
			building: name,
			second:   second,
			tileX:    (int(pr.X) - fp[0]*tilePixels/2) / tilePixels,
			tileY:    (int(pr.Y) - fp[1]*tilePixels/2) / tilePixels,
		})
	}
	return out
}
