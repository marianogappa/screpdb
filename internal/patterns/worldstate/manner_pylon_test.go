package worldstate

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/models"
)

// Fighting Spirit in replay 247280688482099: rhcn19 starts at 1 o'clock, (PHG) at 11.
func fightingSpiritMapContext() *models.ReplayMapContext {
	rect := func(x0, y0, x1, y1 int) []models.MapPolygonPoint {
		return []models.MapPolygonPoint{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
	}
	mineral := func(xys ...int) []models.MapResourcePosition {
		var out []models.MapResourcePosition
		for i := 0; i < len(xys); i += 2 {
			out = append(out, models.MapResourcePosition{X: xys[i], Y: xys[i+1]})
		}
		return out
	}
	return &models.ReplayMapContext{
		StartLocations: []models.MapStartLocation{{X: 3808, Y: 272, SlotID: 0}, {X: 288, Y: 240, SlotID: 1}},
		MineralFields: append(
			mineral(4000, 368, 4000, 400, 3968, 432, 4032, 336, 4032, 272, 4000, 240, 4000, 176, 4000, 304, 4032, 208),
			mineral(192, 400, 128, 400, 96, 368, 96, 336, 64, 304, 96, 272, 96, 240, 64, 208, 96, 176)...,
		),
		Geysers: mineral(3808, 96, 288, 64),
		Layout: &models.MapContextLayout{
			WidthTiles: 128, HeightTiles: 128,
			Bases: []models.MapContextBase{
				{Name: "main-1", Kind: "start", Clock: 1, Center: models.MapResourcePosition{X: 3988, Y: 284}, Polygon: rect(3044, 4, 4100, 1100)},
				{Name: "main-11", Kind: "start", Clock: 11, Center: models.MapResourcePosition{X: 124, Y: 284}, Polygon: rect(4, 4, 1050, 1100)},
			},
		},
	}
}

func TestMannerPylonMustBlockMining(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 1157, MapWidth: 128, MapHeight: 128}
	rhcn := &models.Player{PlayerID: 1, SlotID: 0, Name: "rhcn19", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	phg := &models.Player{PlayerID: 2, SlotID: 1, Name: "(PHG)", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{rhcn, phg}, fightingSpiritMapContext())

	pylon := func(p *models.Player, tileX, tileY, sec int) {
		engine.ProcessCommand(&models.Command{
			Player: p, ActionType: models.ActionTypeBuild, UnitType: stringPtr(models.GeneralUnitPylon),
			X: intPtr(tileX), Y: intPtr(tileY), SecondsFromGameStart: sec,
		})
	}
	pylon(phg, 122, 8, 180)
	pylon(rhcn, 2, 3, 395)

	var manners []ReplayEvent
	for _, e := range engine.ReplayEvents() {
		if e.EventType == "manner_pylon" {
			manners = append(manners, e)
		}
	}
	if len(manners) != 1 || manners[0].Second != 180 {
		t.Fatalf("only (PHG)'s Pylon between rhcn19's Nexus and minerals is a manner pylon, got %+v", manners)
	}
}
