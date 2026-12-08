package dashboard

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/marianogappa/screpdb/internal/models"
)

// The build order map shows where a player's opening buildings went. The library keeps no coordinates,
// so the server re-reads the Build commands from the replay file; the browser matches them to the build
// order's steps by building and time, and frames the map around the ones it shows.

const (
	buildOrderMapDefaultUntil = 7 * 60
	buildOrderMapMaxUntil     = 20 * 60
	// A worker re-sent to another spot this soon after a kept placement means the first spot failed.
	buildOrderMapReplaceSeconds = 8
)

type buildOrderMapPlacement struct {
	building string
	second   int
	tileX    int
	tileY    int
}

type buildOrderMapWireBuilding struct {
	Building     string        `json:"building"`
	Second       int           `json:"second"`
	BuildSeconds int           `json:"build_seconds,omitempty"`
	Footprint    hotkeyMapRect `json:"footprint"`
}

const (
	buildOrderMapSourceEngine   = "engine"
	buildOrderMapSourceCommands = "commands"
)

type buildOrderMapWire struct {
	Source    string                      `json:"source"`
	Start     *hotkeyMapRect              `json:"start,omitempty"`
	Buildings []buildOrderMapWireBuilding `json:"buildings"`
}

func buildOrderMapUntil(r *http.Request) (int, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("until"))
	if raw == "" {
		return buildOrderMapDefaultUntil, true
	}
	until, err := strconv.Atoi(raw)
	if err != nil || until <= 0 || until > buildOrderMapMaxUntil {
		return 0, false
	}
	return until, true
}

func buildOrderMapData(placements []buildOrderMapPlacement, start *[2]int) buildOrderMapWire {
	out := buildOrderMapWire{Buildings: []buildOrderMapWireBuilding{}}
	if start != nil {
		out.Start = &hotkeyMapRect{X: (start[0]/tilePixels - 2) * tilePixels, Y: (start[1]/tilePixels - 1) * tilePixels, W: 4 * tilePixels, H: 3 * tilePixels}
	}
	seen := map[buildOrderMapPlacement]bool{}
	for _, p := range placements {
		// A repeated Build click on the same tile is one building.
		spot := buildOrderMapPlacement{building: p.building, tileX: p.tileX, tileY: p.tileY}
		if seen[spot] {
			continue
		}
		seen[spot] = true
		fp := footprintOf(p.building)
		out.Buildings = append(out.Buildings, buildOrderMapWireBuilding{
			Building:     p.building,
			Second:       p.second,
			BuildSeconds: buildSecondsOf(p.building),
			Footprint:    hotkeyMapRect{X: p.tileX * tilePixels, Y: p.tileY * tilePixels, W: fp[0] * tilePixels, H: fp[1] * tilePixels},
		})
	}
	return out
}

// relocateReplaced moves each kept placement to where its worker was re-sent moments later. The spam
// filter keeps the first of two quick placements, which dates the building right but puts it where the
// order failed (a Spawning Pool clicked onto a blocked spot, then three tiles over).
func relocateReplaced(kept, raw []buildOrderMapPlacement) []buildOrderMapPlacement {
	keptTiles := map[buildOrderMapPlacement]bool{}
	for _, k := range kept {
		keptTiles[buildOrderMapPlacement{building: k.building, tileX: k.tileX, tileY: k.tileY}] = true
	}
	out := make([]buildOrderMapPlacement, len(kept))
	for i, k := range kept {
		out[i] = k
		for _, r := range raw {
			if r.building != k.building || r.second <= k.second || r.second > k.second+buildOrderMapReplaceSeconds {
				continue
			}
			if keptTiles[buildOrderMapPlacement{building: r.building, tileX: r.tileX, tileY: r.tileY}] {
				continue
			}
			out[i].tileX, out[i].tileY = r.tileX, r.tileY
		}
	}
	return out
}

var screpBuildingNames = map[string]string{
	"ComSat":      "Comsat Station",
	"Queens Nest": "Queen's Nest",
}

// buildOrderLateBuildSeconds covers the buildings the canonical table leaves out. They stay here rather
// than in models.BuildTimeOf because ingest's build dedup reads that table and would change with it.
var buildOrderLateBuildSeconds = map[string]float64{
	"Comsat Station": 25.2, "Nuclear Silo": 25.2, "Control Tower": 25.2, "Covert Ops": 25.2, "Physics Lab": 25.2,
	"Science Facility": 37.8, "Armory": 50.4,
	"Robotics Facility": 50.4, "Stargate": 44.1, "Citadel of Adun": 37.8, "Templar Archives": 37.8,
	"Robotics Support Bay": 18.9, "Observatory": 18.9, "Fleet Beacon": 37.8, "Arbiter Tribunal": 37.8, "Shield Battery": 18.9,
	"Hydralisk Den": 25.2, "Queen's Nest": 37.8, "Spore Colony": 12.6, "Ultralisk Cavern": 50.4, "Defiler Mound": 37.8, "Nydus Canal": 25.2,
}

func buildSecondsOf(name string) int {
	if canonical, ok := screpBuildingNames[name]; ok {
		name = canonical
	}
	if t, ok := models.BuildTimeOf(name); ok {
		return int(math.Round(t))
	}
	return int(math.Round(buildOrderLateBuildSeconds[name]))
}
