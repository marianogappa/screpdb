//go:build !js

package dashboard

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/icza/screp/rep/repcmd"
	dashboarddb "github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/parser"
	"github.com/marianogappa/screpdb/internal/screp"
)

var screpBuildingNames = map[string]string{
	"ComSat":      "Comsat Station",
	"Queens Nest": "Queen's Nest",
}

func (d *Dashboard) handlerBuildOrderMapData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	replayID, err := strconv.ParseInt(strings.TrimSpace(q.Get("replay_id")), 10, 64)
	if err != nil || replayID <= 0 {
		http.Error(w, "replay_id is required", http.StatusBadRequest)
		return
	}
	playerID, err := strconv.ParseInt(strings.TrimSpace(q.Get("player_id")), 10, 64)
	if err != nil || playerID <= 0 {
		http.Error(w, "player_id is required", http.StatusBadRequest)
		return
	}
	until, ok := buildOrderMapUntil(r)
	if !ok {
		http.Error(w, "until out of range", http.StatusBadRequest)
		return
	}
	summary, err := d.dbStore.GetReplaySummary(r.Context(), replayID)
	if err != nil {
		if errors.Is(err, dashboarddb.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "failed to load replay", http.StatusInternalServerError)
		return
	}
	player, err := d.dbStore.GetReplayPlayerPlacement(r.Context(), replayID, playerID)
	if err != nil {
		if errors.Is(err, dashboarddb.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "failed to load player", http.StatusInternalServerError)
		return
	}
	path := strings.TrimSpace(summary.FilePath)
	if path == "" {
		http.Error(w, "replay file path unknown", http.StatusNotFound)
		return
	}
	placements, source, err := d.buildOrderMapPlacements(replayID, playerID, player.ReplayPlayerID, path, until)
	if err != nil {
		log.Printf("build order map replay=%d: %v", replayID, err)
		http.Error(w, "failed to read replay", http.StatusInternalServerError)
		return
	}
	var start *[2]int
	if player.HasStart {
		start = &[2]int{player.StartX, player.StartY}
	}
	w.Header().Set("Content-Type", "application/json")
	out := buildOrderMapData(placements, start)
	out.Source = source
	_ = json.NewEncoder(w).Encode(out)
}

// buildOrderMapPlacements reads placements from the engine when this game has been through it, and
// from the replay's Build commands otherwise, which can name spots a building never stood on.
func (d *Dashboard) buildOrderMapPlacements(replayID, playerID int64, replayPlayerID byte, path string, until int) ([]buildOrderMapPlacement, string, error) {
	if dg, rec := d.engineDigest(replayID); dg != nil {
		for ordinal, p := range rec.Players {
			if library.PlayerID(rec.ID, uint8(ordinal)) != playerID {
				continue
			}
			rawReplay, err := screp.ParseFile(path)
			if err != nil || rawReplay.Commands == nil {
				break
			}
			return engineBuildPlacements(dg, int8(p.Slot), rawReplay.Commands.Cmds, until), buildOrderMapSourceEngine, nil
		}
	}
	data, err := parser.ParseReplay(path, &models.Replay{FilePath: path})
	if err != nil {
		return nil, "", err
	}
	var placements []buildOrderMapPlacement
	for _, c := range data.Commands {
		if c.PlayerID != int64(replayPlayerID) || c.ActionType != "Build" || c.UnitType == nil || c.X == nil || c.Y == nil {
			continue
		}
		if c.SecondsFromGameStart > until {
			break
		}
		name := *c.UnitType
		if canonical, ok := screpBuildingNames[name]; ok {
			name = canonical
		}
		placements = append(placements, buildOrderMapPlacement{building: name, second: c.SecondsFromGameStart, tileX: *c.X, tileY: *c.Y})
	}
	if rawReplay, err := screp.ParseFile(path); err == nil && rawReplay.Commands != nil {
		placements = relocateReplaced(placements, rawBuildPlacements(rawReplay.Commands.Cmds, replayPlayerID, until+buildOrderMapReplaceSeconds))
	}
	return placements, buildOrderMapSourceCommands, nil
}

func rawBuildPlacements(cmds []repcmd.Cmd, replayPlayerID byte, until int) []buildOrderMapPlacement {
	var out []buildOrderMapPlacement
	for _, c := range cmds {
		base := c.BaseCmd()
		if base.PlayerID != replayPlayerID {
			continue
		}
		second := int(base.Frame.Seconds())
		if second > until {
			break
		}
		bc, ok := c.(*repcmd.BuildCmd)
		if !ok || bc.Unit == nil {
			continue
		}
		name := bc.Unit.Name
		if canonical, ok := screpBuildingNames[name]; ok {
			name = canonical
		}
		out = append(out, buildOrderMapPlacement{building: name, second: second, tileX: int(bc.Pos.X), tileY: int(bc.Pos.Y)})
	}
	return out
}
