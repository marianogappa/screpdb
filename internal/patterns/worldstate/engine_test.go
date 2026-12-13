package worldstate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/models"
)

func TestProcessCommand_EmitsRaceEventForProtossNonProtossBuilding(t *testing.T) {
	replay := &models.Replay{}
	protoss := &models.Player{PlayerID: 1, Name: "P", Race: "Protoss", Team: 1}
	engine := NewEngine(replay, []*models.Player{protoss}, nil)

	engine.ProcessCommand(&models.Command{
		Player:               protoss,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitHatchery),
		SecondsFromGameStart: 200,
	})

	entries := engine.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 event, got %d", len(entries))
	}
	if entries[0].Type != "became_zerg" {
		t.Fatalf("expected became_zerg event type, got %q", entries[0].Type)
	}
	if entries[0].Description != "P became Zerg" {
		t.Fatalf("unexpected race event description: %q", entries[0].Description)
	}
}

func TestProcessCommand_EmitsBothBecameTerranAndBecameZergOnceEach(t *testing.T) {
	replay := &models.Replay{}
	protoss := &models.Player{PlayerID: 1, Name: "P", Race: "Protoss", Team: 1}
	engine := NewEngine(replay, []*models.Player{protoss}, nil)

	engine.ProcessCommand(&models.Command{
		Player:               protoss,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitBarracks),
		SecondsFromGameStart: 180,
	})
	engine.ProcessCommand(&models.Command{
		Player:               protoss,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSupplyDepot),
		SecondsFromGameStart: 181,
	})
	engine.ProcessCommand(&models.Command{
		Player:               protoss,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitHatchery),
		SecondsFromGameStart: 300,
	})
	engine.ProcessCommand(&models.Command{
		Player:               protoss,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitExtractor),
		SecondsFromGameStart: 301,
	})

	entries := engine.Entries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 events (one per race), got %d", len(entries))
	}
	if entries[0].Type != "became_terran" || entries[0].Description != "P became Terran" {
		t.Fatalf("unexpected terran race switch event: %+v", entries[0])
	}
	if entries[1].Type != "became_zerg" || entries[1].Description != "P became Zerg" {
		t.Fatalf("unexpected zerg race switch event: %+v", entries[1])
	}
}

func TestProcessCommand_DoesNotEmitZerglingRushWithoutAttackInference(t *testing.T) {
	replay := &models.Replay{}
	zerg := &models.Player{PlayerID: 2, Name: "Z", Race: "Zerg", Team: 2}
	engine := NewEngine(replay, []*models.Player{zerg}, nil)

	engine.ProcessCommand(&models.Command{
		Player:               zerg,
		ActionType:           models.ActionTypeUnitMorph,
		UnitType:             stringPtr(models.GeneralUnitZergling),
		SecondsFromGameStart: 139,
	})

	events := engine.ReplayEvents()
	for _, event := range events {
		if event.EventType == "zergling_rush" {
			t.Fatalf("expected no zergling_rush without inferred target location")
		}
	}
}

func TestProcessCommand_ZerglingRushDelayedTargetInference(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "Z", Race: "Zerg", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T", Race: "Terran", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	// Two Zergling-morph commands → 4 Zerglings ordered, clearing the
	// minZerglingsForRush=3 gate.
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeUnitMorph,
		UnitType:             stringPtr(models.GeneralUnitZergling),
		SecondsFromGameStart: 100,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeUnitMorph,
		UnitType:             stringPtr(models.GeneralUnitZergling),
		SecondsFromGameStart: 105,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSupplyDepot),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 110,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           "Targeted Order",
		OrderName:            stringPtr("Attack Move"),
		X:                    intPtr(tilePixel(40)),
		Y:                    intPtr(tilePixel(40)),
		SecondsFromGameStart: 130,
	})

	events := engine.ReplayEvents()
	var zRush *ReplayEvent
	for i := range events {
		if events[i].EventType == "zergling_rush" {
			zRush = &events[i]
			break
		}
	}
	if zRush == nil {
		t.Fatalf("expected zergling_rush event")
	}
	if zRush.Second != 100 {
		t.Fatalf("expected zergling rush second 100, got %d", zRush.Second)
	}
	if zRush.LocationBaseOclock == nil || *zRush.LocationBaseOclock != 5 {
		t.Fatalf("expected inferred target at 5 o'clock base, got %+v", zRush.LocationBaseOclock)
	}
}

func TestProcessCommand_ZerglingRushRequiresAtLeastThreeZerglings(t *testing.T) {
	// One Zergling-morph command spawns 2 Zerglings — below the 3-Zergling
	// threshold. Even when the player attack-moves into a confirmed enemy
	// base in the early window, the rush should NOT fire.
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "Z", Race: "Zerg", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T", Race: "Terran", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeUnitMorph,
		UnitType:             stringPtr(models.GeneralUnitZergling),
		SecondsFromGameStart: 100,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSupplyDepot),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 110,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           "Targeted Order",
		OrderName:            stringPtr("Attack Move"),
		X:                    intPtr(tilePixel(40)),
		Y:                    intPtr(tilePixel(40)),
		SecondsFromGameStart: 130,
	})

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "zergling_rush" {
			t.Fatalf("expected no zergling_rush with only 2 Zerglings ordered (one morph command)")
		}
	}
}

func TestProcessCommand_ZerglingRushDoesNotCountAttacksOnTeammateBase(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	z1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "Z1", Race: "Zerg", Team: 1, Type: models.PlayerTypeHuman}
	t2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T2", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{z1, t2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               z1,
		ActionType:           models.ActionTypeUnitMorph,
		UnitType:             stringPtr(models.GeneralUnitZergling),
		SecondsFromGameStart: 100,
	})
	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               z1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 120 + i,
		})
	}

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "zergling_rush" {
			t.Fatalf("expected no zergling_rush when early zergling pressure targets only a teammate's base (same team)")
		}
	}
}

func TestProcessCommand_BunkerRushRequiresMarineAndEnemyPolygon(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "Terran", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "Protoss", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeTrain,
		UnitType:             stringPtr(models.GeneralUnitMarine),
		SecondsFromGameStart: 120,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitPylon),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 150,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitBunker),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 180,
	})

	events := engine.ReplayEvents()
	found := false
	for _, event := range events {
		if event.EventType == "bunker_rush" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected bunker_rush event with marine prerequisite")
	}
}

// TestProcessCommand_BunkerInOpenGroundOnMoneyMapIsNotRush guards the BGH
// false positive: a proxy/simcity bunker placed in open ground (inside no base
// polygon) must not be snapped onto a distant enemy base just because that
// base's NaturalRadius is large, as it is on money maps. The bunker here sits
// ~14 tiles from the enemy start center — beyond the bounded 10-tile snap cap
// but within the old unbounded NaturalRadius*1.25 fallback that used to fire.
func TestProcessCommand_BunkerInOpenGroundOnMoneyMapIsNotRush(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "Terran", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "Protoss", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	mapCtx := &models.ReplayMapContext{
		StartLocations: []models.MapStartLocation{
			{X: tilePixel(8), Y: tilePixel(8), SlotID: 1},
			{X: tilePixel(40), Y: tilePixel(40), SlotID: 2},
		},
		Layout: &models.MapContextLayout{
			Bases: []models.MapContextBase{
				{
					Name:   "start-a",
					Kind:   "start",
					Clock:  11,
					Center: models.MapResourcePosition{X: tilePixel(8), Y: tilePixel(8)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(6), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(10)},
						{X: tilePixel(6), Y: tilePixel(10)},
					},
				},
				{
					// Money-map-style large base: NaturalRadius ≈ 17 tiles, so
					// the unbounded fallback used to reach ~21 tiles.
					Name:   "start-b",
					Kind:   "start",
					Clock:  5,
					Center: models.MapResourcePosition{X: tilePixel(40), Y: tilePixel(40)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(28), Y: tilePixel(28)},
						{X: tilePixel(52), Y: tilePixel(28)},
						{X: tilePixel(52), Y: tilePixel(52)},
						{X: tilePixel(28), Y: tilePixel(52)},
					},
				},
			},
		},
	}
	engine := NewEngine(replay, []*models.Player{p1, p2}, mapCtx)

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeTrain,
		UnitType:             stringPtr(models.GeneralUnitMarine),
		SecondsFromGameStart: 120,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitBunker),
		X:                    intPtr(26),
		Y:                    intPtr(40),
		SecondsFromGameStart: 180,
	})

	for _, event := range engine.ReplayEvents() {
		if event.EventType == "bunker_rush" {
			t.Fatalf("did not expect bunker_rush for an open-ground bunker far from any base")
		}
	}
}

func TestProcessCommand_CannonRushOneVsOneAmbiguousTeams(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 0, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 0, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitPhotonCannon),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 60,
	})

	for _, event := range engine.ReplayEvents() {
		if event.EventType == "cannon_rush" {
			return
		}
	}
	t.Fatalf("expected cannon_rush when replay teams are 0 in a 1v1")
}

func TestProcessCommand_CannonRushOutsideEnemyPolygonSnapsToBaseCenter(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitPhotonCannon),
		X:                    intPtr(43),
		Y:                    intPtr(43),
		SecondsFromGameStart: 60,
	})

	for _, event := range engine.ReplayEvents() {
		if event.EventType == "cannon_rush" {
			return
		}
	}
	t.Fatalf("expected cannon_rush when cannon is just outside the enemy base polygon but near its center")
}

func TestProcessCommand_SinglePylonOnEnemyMainDoesNotTakeOver(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitPylon),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 100,
	})

	for _, ent := range engine.Entries() {
		if ent.Type == "takeover" {
			t.Fatalf("did not expect takeover from a single build on enemy main, got %q", ent.Description)
		}
	}
}

func TestProcessCommand_ThreeBuildsOnEnemyMainTakeOverWhenDefenderIdle(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	for _, sec := range []int{100, 101, 102} {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           models.ActionTypeBuild,
			UnitType:             stringPtr(models.GeneralUnitPylon),
			X:                    intPtr(40),
			Y:                    intPtr(40),
			SecondsFromGameStart: sec,
		})
	}

	found := false
	for _, ent := range engine.Entries() {
		if ent.Type == "takeover" && strings.Contains(ent.Description, "P1 takes over") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected takeover after multiple builds on enemy starting base when defender is idle")
	}
	for _, ev := range engine.ReplayEvents() {
		if ev.EventType != "takeover" {
			continue
		}
		if ev.Second != 100 {
			t.Fatalf("expected takeover replay event at first build in window (100), got %d", ev.Second)
		}
		break
	}
}

func TestProcessCommand_BuildsOnAllyMainAreNotATakeover(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	for _, sec := range []int{100, 101, 102} {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           models.ActionTypeBuild,
			UnitType:             stringPtr(models.GeneralUnitPylon),
			X:                    intPtr(40),
			Y:                    intPtr(40),
			SecondsFromGameStart: sec,
		})
	}

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "takeover" {
			t.Fatalf("did not expect a takeover between allies, got one at %d", ev.Second)
		}
	}
}

func TestProcessCommand_ProxyGateRequiresTwoHumanAndMidPlacement(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 300, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitGateway),
		X:                    intPtr(24),
		Y:                    intPtr(24),
		SecondsFromGameStart: 200,
	})

	events := engine.ReplayEvents()
	found := false
	for _, event := range events {
		if event.EventType == "proxy_gate" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected proxy_gate event for valid midpoint placement")
	}
}

func TestProcessCommand_RightClickRefreshesOwnBaseOwnershipActivity(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 600, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	for _, sec := range []int{10, 100, 200} {
		engine.ProcessCommand(&models.Command{
			Player:               p2,
			ActionType:           "Right Click",
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: sec,
		})
	}
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSupplyDepot),
		X:                    intPtr(8),
		Y:                    intPtr(8),
		SecondsFromGameStart: 350,
	})

	for _, ent := range engine.Entries() {
		if ent.Type == "location_inactive" && strings.Contains(ent.Description, "P2") {
			t.Fatalf("right-clicks on own main should refresh ownership activity, got %q", ent.Description)
		}
	}
}

func TestProcessCommand_AttackRangeEmitsSingleScoutPerWave(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 900, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "T1", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "Z2", Race: "Zerg", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSpawningPool),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 50,
	})
	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 120 + i,
		})
	}
	for i := 0; i < 10; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 136 + i,
		})
	}
	// Defender activity so the main is not dropped to neutral before the second wave.
	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           "Right Click",
		X:                    intPtr(tilePixel(40)),
		Y:                    intPtr(tilePixel(40)),
		SecondsFromGameStart: 200,
	})

	lastSustainSec := 136 + 9
	base := lastSustainSec + attackRangeEndIdleSec + 2
	if base <= lastSustainSec+attackRangeEndIdleSec {
		t.Fatalf("test setup: wave2 must start after idle window")
	}
	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: base + i,
		})
	}

	scouts := 0
	var log []string
	for _, event := range engine.ReplayEvents() {
		log = append(log, fmt.Sprintf("%s@%d", event.EventType, event.Second))
		if event.EventType == "scout" {
			scouts++
		}
	}
	// Per the per-player scout dedupe rule (at most one scout per attacker,
	// earliest wins), even multiple post-idle waves fold into a single
	// scout event for this player.
	if scouts != 1 {
		t.Fatalf("expected exactly 1 scout event per player, got %d; replay_events=%v", scouts, log)
	}
}

func TestBuildAttacks_DoesNotEmitAttackOnTeammatePolygon(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 900, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "T1", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T2", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 360 + i,
		})
	}

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "attack" || ev.EventType == "scout" {
			t.Fatalf("expected no %s event when attack-move pressure targets a teammate's polygon, got %+v", ev.EventType, ev)
		}
	}
}

// TestBuildAttacks_HonorsTeamsResolvedAfterNewEngine reproduces issue #146:
// FFA / Big Game Hunters replays where screp leaves every player at team 0
// have their teams resolved from in-game alliance commands by the parser's
// fallback pass — which mutates p.Team *after* NewEngine has already
// snapshotted the all-zero teams. Finalize must re-read the resolved teams
// from the player pointers, otherwise allies are reported attacking each other.
func TestBuildAttacks_HonorsTeamsResolvedAfterNewEngine(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 900, MapWidth: 128, MapHeight: 128}
	// Both players start unresolved (team 0), as screp leaves them on FFA maps.
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "T1", Race: "Terran", Team: 0, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T2", Race: "Terran", Team: 0, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 360 + i,
		})
	}

	// Alliance fallback resolves both onto the same team after NewEngine but
	// before Finalize, mutating the same player pointers the engine holds.
	p1.Team = 1
	p2.Team = 1

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "attack" || ev.EventType == "scout" {
			t.Fatalf("expected no %s event once alliance-resolved teams mark the players as allies, got %+v", ev.EventType, ev)
		}
	}
}

func TestBuildAttacks_DoesNotEmitDropOnTeammatePolygon(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 900, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "T1", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "T2", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           "Unload All",
		X:                    intPtr(tilePixel(40)),
		Y:                    intPtr(tilePixel(40)),
		SecondsFromGameStart: 400,
	})

	for _, ev := range engine.ReplayEvents() {
		if ev.EventType == "drop" || ev.EventType == "reaver_drop" || ev.EventType == "cliff_drop" {
			t.Fatalf("expected no drop event when unload lands in a teammate's polygon, got %+v", ev)
		}
	}
}

func TestProcessCommand_WorkerPressureBeforeFiveMinutesIsScout(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "T1", Race: "Terran", Team: 1, Type: models.PlayerTypeHuman}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "Z2", Race: "Zerg", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{p1, p2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitSpawningPool),
		X:                    intPtr(40),
		Y:                    intPtr(40),
		SecondsFromGameStart: 50,
	})
	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               p1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			X:                    intPtr(tilePixel(40)),
			Y:                    intPtr(tilePixel(40)),
			SecondsFromGameStart: 120 + i,
		})
	}

	events := engine.ReplayEvents()
	for _, event := range events {
		if event.EventType != "scout" {
			continue
		}
		if len(event.AttackUnitTypes) != 1 || event.AttackUnitTypes[0] != models.GeneralUnitSCV {
			t.Fatalf("expected scout worker payload to be [SCV], got %v", event.AttackUnitTypes)
		}
		return
	}
	t.Fatalf("expected scout event after early worker pressure")
}

func TestProcessCommand_OverlordEarlyScoutUsesOverlordPayload(t *testing.T) {
	replay := &models.Replay{DurationSeconds: 400, MapWidth: 128, MapHeight: 128}
	z1 := &models.Player{PlayerID: 1, SlotID: 2, Name: "Z1", Race: "Zerg", Team: 1, Type: models.PlayerTypeHuman}
	t2 := &models.Player{PlayerID: 2, SlotID: 1, Name: "T2", Race: "Terran", Team: 2, Type: models.PlayerTypeHuman}
	engine := NewEngine(replay, []*models.Player{z1, t2}, rushProxyTestMapContext())

	engine.ProcessCommand(&models.Command{
		Player:               t2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitBarracks),
		X:                    intPtr(8),
		Y:                    intPtr(8),
		SecondsFromGameStart: 50,
	})
	for i := 0; i < 15; i++ {
		engine.ProcessCommand(&models.Command{
			Player:               z1,
			ActionType:           "Targeted Order",
			OrderName:            stringPtr("Attack Move"),
			UnitType:             stringPtr(models.GeneralUnitOverlord),
			X:                    intPtr(tilePixel(8)),
			Y:                    intPtr(tilePixel(8)),
			SecondsFromGameStart: 120 + i,
		})
	}

	events := engine.ReplayEvents()
	for _, event := range events {
		if event.EventType != "scout" {
			continue
		}
		if len(event.AttackUnitTypes) != 1 || event.AttackUnitTypes[0] != models.GeneralUnitOverlord {
			t.Fatalf("expected scout payload [Overlord], got %v", event.AttackUnitTypes)
		}
		return
	}
	t.Fatalf("expected scout event after early overlord pressure")
}

func rushProxyTestMapContext() *models.ReplayMapContext {
	return &models.ReplayMapContext{
		StartLocations: []models.MapStartLocation{
			{X: tilePixel(8), Y: tilePixel(8), SlotID: 1},
			{X: tilePixel(40), Y: tilePixel(40), SlotID: 2},
		},
		Layout: &models.MapContextLayout{
			Bases: []models.MapContextBase{
				{
					Name:   "start-a",
					Kind:   "start",
					Clock:  11,
					Center: models.MapResourcePosition{X: tilePixel(8), Y: tilePixel(8)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(6), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(10)},
						{X: tilePixel(6), Y: tilePixel(10)},
					},
					NaturalExpansion: "nat-a",
				},
				{
					Name:   "nat-a",
					Kind:   "expa",
					Clock:  9,
					Center: models.MapResourcePosition{X: tilePixel(14), Y: tilePixel(10)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(12), Y: tilePixel(8)},
						{X: tilePixel(16), Y: tilePixel(8)},
						{X: tilePixel(16), Y: tilePixel(12)},
						{X: tilePixel(12), Y: tilePixel(12)},
					},
				},
				{
					Name:   "center",
					Kind:   "expa",
					Clock:  12,
					Center: models.MapResourcePosition{X: tilePixel(24), Y: tilePixel(24)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(22), Y: tilePixel(22)},
						{X: tilePixel(26), Y: tilePixel(22)},
						{X: tilePixel(26), Y: tilePixel(26)},
						{X: tilePixel(22), Y: tilePixel(26)},
					},
				},
				{
					Name:   "nat-b",
					Kind:   "expa",
					Clock:  7,
					Center: models.MapResourcePosition{X: tilePixel(34), Y: tilePixel(38)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(32), Y: tilePixel(36)},
						{X: tilePixel(36), Y: tilePixel(36)},
						{X: tilePixel(36), Y: tilePixel(40)},
						{X: tilePixel(32), Y: tilePixel(40)},
					},
				},
				{
					Name:   "start-b",
					Kind:   "start",
					Clock:  5,
					Center: models.MapResourcePosition{X: tilePixel(40), Y: tilePixel(40)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(38), Y: tilePixel(38)},
						{X: tilePixel(42), Y: tilePixel(38)},
						{X: tilePixel(42), Y: tilePixel(42)},
						{X: tilePixel(38), Y: tilePixel(42)},
					},
					NaturalExpansion: "nat-b",
				},
			},
		},
	}
}

func stringPtr(value string) *string {
	return &value
}

func TestProcessCommand_ExpansionAndTakeoverAnnotateNaturalExpansions(t *testing.T) {
	replay := &models.Replay{MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1}
	p2 := &models.Player{PlayerID: 2, SlotID: 2, Name: "P2", Race: "Protoss", Team: 2}
	ctx := &models.ReplayMapContext{
		StartLocations: []models.MapStartLocation{
			{X: tilePixel(8), Y: tilePixel(8), SlotID: 1},
			{X: tilePixel(40), Y: tilePixel(40), SlotID: 2},
		},
		Layout: &models.MapContextLayout{
			Bases: []models.MapContextBase{
				{
					Name:   "start-a",
					Kind:   "start",
					Clock:  11,
					Center: models.MapResourcePosition{X: tilePixel(8), Y: tilePixel(8)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(6), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(10)},
						{X: tilePixel(6), Y: tilePixel(10)},
					},
					NaturalExpansion: "nat-a",
				},
				{
					Name:   "nat-a",
					Kind:   "expa",
					Clock:  9,
					Center: models.MapResourcePosition{X: tilePixel(14), Y: tilePixel(10)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(12), Y: tilePixel(8)},
						{X: tilePixel(16), Y: tilePixel(8)},
						{X: tilePixel(16), Y: tilePixel(12)},
						{X: tilePixel(12), Y: tilePixel(12)},
					},
				},
				{
					Name:   "start-b",
					Kind:   "start",
					Clock:  5,
					Center: models.MapResourcePosition{X: tilePixel(40), Y: tilePixel(40)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(38), Y: tilePixel(38)},
						{X: tilePixel(42), Y: tilePixel(38)},
						{X: tilePixel(42), Y: tilePixel(42)},
						{X: tilePixel(38), Y: tilePixel(42)},
					},
					NaturalExpansion: "nat-b",
				},
				{
					Name:   "nat-b",
					Kind:   "expa",
					Clock:  7,
					Center: models.MapResourcePosition{X: tilePixel(34), Y: tilePixel(38)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(32), Y: tilePixel(36)},
						{X: tilePixel(36), Y: tilePixel(36)},
						{X: tilePixel(36), Y: tilePixel(40)},
						{X: tilePixel(32), Y: tilePixel(40)},
					},
				},
			},
		},
	}
	engine := NewEngine(replay, []*models.Player{p1, p2}, ctx)

	engine.ProcessCommand(&models.Command{
		Player:               p2,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitNexus),
		X:                    intPtr(34),
		Y:                    intPtr(38),
		SecondsFromGameStart: 50,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitNexus),
		X:                    intPtr(14),
		Y:                    intPtr(10),
		SecondsFromGameStart: 60,
	})
	engine.ProcessCommand(&models.Command{
		Player:               p1,
		ActionType:           models.ActionTypeBuild,
		UnitType:             stringPtr(models.GeneralUnitNexus),
		X:                    intPtr(34),
		Y:                    intPtr(38),
		SecondsFromGameStart: 120,
	})

	entries := engine.Entries()
	joined := ""
	for _, entry := range entries {
		joined += entry.Description + "\n"
	}
	if !strings.Contains(joined, "P1 expands to an expansion near 9 (their natural expansion)") {
		t.Fatalf("expected own natural expansion annotation, got entries: %s", joined)
	}
	if !strings.Contains(joined, "P1 takes over an expansion near 7 (natural expansion of at 5)") {
		t.Fatalf("expected other-player natural takeover annotation, got entries: %s", joined)
	}
	if strings.Contains(joined, "(not a natural expansion)") {
		t.Fatalf("did not expect non-natural annotation: %s", joined)
	}
}

func tilePixel(tile int) int {
	return tile*32 + 16
}

// TestAssignDisplayNames_CenterBase covers scmapanalyzer's Clock=0 ("center
// base") convention. Pre-fix the engine labeled it "at 0" / "an expa near 0"
// because the templated text assumed a 1..12 dial position. The UI needs a
// readable literal so event sentences like "P1 expands to center base" read
// correctly.
func TestAssignDisplayNames_CenterBase(t *testing.T) {
	replay := &models.Replay{MapWidth: 128, MapHeight: 128}
	p1 := &models.Player{PlayerID: 1, SlotID: 1, Name: "P1", Race: "Protoss", Team: 1}
	ctx := &models.ReplayMapContext{
		StartLocations: []models.MapStartLocation{{X: tilePixel(8), Y: tilePixel(8), SlotID: 1}},
		Layout: &models.MapContextLayout{
			Bases: []models.MapContextBase{
				{
					Name:   "start-a",
					Kind:   "start",
					Clock:  11,
					Center: models.MapResourcePosition{X: tilePixel(8), Y: tilePixel(8)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(6), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(6)},
						{X: tilePixel(10), Y: tilePixel(10)},
						{X: tilePixel(6), Y: tilePixel(10)},
					},
				},
				{
					Name:   "center expa",
					Kind:   "expa",
					Clock:  0, // center base
					Center: models.MapResourcePosition{X: tilePixel(64), Y: tilePixel(64)},
					Polygon: []models.MapPolygonPoint{
						{X: tilePixel(62), Y: tilePixel(62)},
						{X: tilePixel(66), Y: tilePixel(62)},
						{X: tilePixel(66), Y: tilePixel(66)},
						{X: tilePixel(62), Y: tilePixel(66)},
					},
				},
			},
		},
	}
	engine := NewEngine(replay, []*models.Player{p1}, ctx)

	if len(engine.bases) < 2 {
		t.Fatalf("expected at least 2 bases, got %d", len(engine.bases))
	}
	var centerIdx = -1
	for i, b := range engine.bases {
		if b.Clock == 0 {
			centerIdx = i
			break
		}
	}
	if centerIdx < 0 {
		t.Fatalf("no base with Clock=0 found")
	}
	if got := engine.bases[centerIdx].DisplayName; got != "center base" {
		t.Fatalf("expected center base DisplayName \"center base\", got %q", got)
	}

	baseType, baseOclock, _, _ := engine.locationForBase(centerIdx)
	if baseType == nil {
		t.Fatalf("expected non-nil baseType for center base")
	}
	if baseOclock == nil {
		t.Fatalf("expected non-nil baseOclock for center base (Clock=0 must round-trip)")
	}
	if *baseOclock != 0 {
		t.Fatalf("expected baseOclock=0 for center base, got %d", *baseOclock)
	}
}

func intPtr(value int) *int {
	return &value
}
