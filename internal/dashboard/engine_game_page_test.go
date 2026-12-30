package dashboard

import (
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/enginepass"
	"github.com/marianogappa/screpdb/internal/library"
)

const (
	protossSlot, zergSlot       = int8(0), int8(3)
	protossMainUnit, robotics   = uint32(1), uint32(10)
	protossMainX, protossMainY  = int32(288), int32(272)
	zergMainX, zergMainY        = int32(3808), int32(3792)
	upgradeZealotSpeed, techDTs = uint8(34), uint8(19)
	upgradeGroundWeapons        = uint8(13)
)

func unitType(u bwgame.UnitTypes) uint16 { return uint16(u) }

func built(owner int8, u bwgame.UnitTypes, unit uint32, x, y int32, start, done int) engine.Production {
	return engine.Production{Owner: owner, Type: unitType(u), Unit: unit, X: x, Y: y, Start: engine.FrameAt(start), Complete: engine.FrameAt(done), Cancel: engine.NoFrame}
}

func fallen(sec int, unit uint32, u bwgame.UnitTypes, owner, killer int8, by bwgame.UnitTypes, x, y int32) engine.Death {
	return engine.Death{Frame: engine.FrameAt(sec), Unit: unit, Type: unitType(u), Owner: owner, X: x, Y: y, Reason: uint8(openbw.ReasonDamage), KillerOwner: killer, KillerType: unitType(by)}
}

// siegeOfTheProtossMain is an engine digest for the committed Zerg against Protoss game: Hydralisks kill 20
// Zealots in the Protoss main from 15:00 and the Nexus falls nexusFalls seconds in.
func siegeOfTheProtossMain(nexusFalls int) *engine.Digest {
	d := &engine.Digest{
		EngineVersion: engine.EngineVersion,
		EndFrame:      engine.FrameAt(1440),
		LastFrame:     engine.FrameAt(1440),
		Players:       []engine.Player{{Slot: protossSlot, Race: uint8(openbw.RaceProtoss)}, {Slot: zergSlot, Race: uint8(openbw.RaceZerg)}},
		Initial: []engine.InitialUnit{
			{Unit: protossMainUnit, Type: unitType(bwgame.UnitTypesProtossNexus), Owner: protossSlot, X: protossMainX, Y: protossMainY},
			{Unit: 2, Type: unitType(bwgame.UnitTypesZergHatchery), Owner: zergSlot, X: zergMainX, Y: zergMainY},
		},
		Productions: []engine.Production{
			built(protossSlot, bwgame.UnitTypesProtossPylon, 3, 400, 400, 50, 80),
			built(protossSlot, bwgame.UnitTypesProtossGateway, 4, 500, 400, 80, 140),
			built(protossSlot, bwgame.UnitTypesProtossAssimilator, 5, 300, 100, 100, 140),
			built(protossSlot, bwgame.UnitTypesProtossGateway, 6, 620, 400, 200, 260),
			built(protossSlot, bwgame.UnitTypesProtossCitadelOfAdun, robotics, 500, 560, 300, 360),
			built(zergSlot, bwgame.UnitTypesZergSpawningPool, 7, 3700, 3600, 90, 140),
			built(zergSlot, bwgame.UnitTypesZergExtractor, 8, 3900, 3600, 120, 160),
			built(zergSlot, bwgame.UnitTypesZergHydraliskDen, 9, 3600, 3600, 240, 280),
		},
		Research: []engine.Research{
			{Owner: protossSlot, Upgrade: true, ID: upgradeZealotSpeed, Level: 1, Producer: robotics, Start: engine.FrameAt(400), Complete: engine.NoFrame, Cancel: engine.FrameAt(460)},
			{Owner: protossSlot, Upgrade: true, ID: upgradeGroundWeapons, Level: 1, Producer: robotics, Start: engine.FrameAt(500), Complete: engine.FrameAt(600), Cancel: engine.NoFrame},
			{Owner: protossSlot, ID: techDTs, Producer: robotics, Start: engine.FrameAt(620), Complete: engine.FrameAt(700), Cancel: engine.NoFrame},
		},
		Drift: engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
	}
	for sec := 1; sec < 1440; sec++ {
		zergSupply := min(int32(8+sec/2), 400)
		for owner, used := range map[int8]int32{protossSlot: min(zergSupply, 300), zergSlot: zergSupply} {
			d.Economy = append(d.Economy, engine.EconomySample{Frame: engine.FrameAt(sec), Owner: owner, Minerals: 100, GatheredMinerals: int32(sec) * 10, SupplyUsed: used, SupplyMax: 400, Workers: 20})
		}
	}
	for i := range 20 {
		d.Deaths = append(d.Deaths, fallen(900+i, uint32(100+i), bwgame.UnitTypesProtossZealot, protossSlot, zergSlot, bwgame.UnitTypesZergHydralisk, 500, 420))
		d.Deaths = append(d.Deaths, fallen(900+i, uint32(200+i), bwgame.UnitTypesZergHydralisk, zergSlot, protossSlot, bwgame.UnitTypesProtossZealot, 500, 420))
	}
	d.Deaths = append(d.Deaths, fallen(900+nexusFalls, protossMainUnit, bwgame.UnitTypesProtossNexus, protossSlot, zergSlot, bwgame.UnitTypesZergHydralisk, protossMainX, protossMainY))
	return d
}

// engineGamePage is the page of the committed Zerg against Protoss game as the engine tells it through dg.
func engineGamePage(t *testing.T, d *Dashboard, dg *engine.Digest) workflowGameDetail {
	t.Helper()
	var rec *library.Replay
	for _, r := range d.library.lib.Snapshot().Replays {
		if len(r.Players) == 2 && r.Players[0].Race.String() != r.Players[1].Race.String() && r.Duration == 1440 {
			rec = r
		}
	}
	if rec == nil {
		t.Fatal("the committed Zerg against Protoss game is gone")
	}
	if d.enginePass.get() == nil {
		d.enginePass.runner = enginepass.New(enginepass.Options{Library: d.library.lib})
	}
	d.digests = digestMemo{byKey: map[[32]byte]*engine.Digest{rec.Checksum: dg}}
	d.library.lib.SetEngineData(rec.Checksum, enginepass.Summarize(dg, nil, false))
	d.library.lib.Flush()
	detail, err := d.buildWorkflowGameDetail(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	return detail
}

func townHallTold(detail workflowGameDetail) *workflowGameEvent {
	for i, e := range detail.GameEvents {
		if e.Outcome != nil && e.Outcome.TownHall {
			return &detail.GameEvents[i]
		}
	}
	return nil
}

func TestAGameWhoseEngineDataPanicsIsToldFromItsCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	crashreport.SetOpenBrowser(false)
	d := newTestDashboard(t)
	dg := siegeOfTheProtossMain(30)
	engineGamePage(t, d, dg)
	dg.Economy = append([]engine.EconomySample{{Frame: engine.FrameAt(-500), Owner: dg.Players[0].Slot, Workers: 5}}, dg.Economy...)
	detail := engineGamePage(t, d, dg)
	rec, _ := d.library.lib.Snapshot().ByID(detail.ReplayID)
	if !d.enginePass.get().IsSetAside(rec.Checksum) {
		t.Fatal("the digest panicked nothing: the test needs a worse one")
	}
	if len(detail.Players) != 2 || len(detail.GameEvents) == 0 || townHallTold(detail) != nil {
		t.Fatalf("the page is not the one told from commands: %d players, %d events", len(detail.Players), len(detail.GameEvents))
	}
}

func TestTheGamePageTellsWhatTheEngineSaw(t *testing.T) {
	d := newTestDashboard(t)
	detail := engineGamePage(t, d, siegeOfTheProtossMain(30))
	idOf := map[string]int64{}
	for _, p := range detail.Players {
		idOf[p.Race] = p.PlayerID
		if len(p.EconomyCurve) == 0 {
			t.Errorf("%s has no economy curve", p.Race)
		}
	}
	protoss, zerg := idOf["Protoss"], idOf["Zerg"]

	siege := townHallTold(detail)
	if siege == nil {
		t.Fatalf("no event tells the Nexus falling: %+v", detail.GameEvents)
	}
	if actorID(siege.Actor) != zerg || actorID(siege.Target) != protoss || siege.Outcome.TownHallUnit != "Nexus" {
		t.Errorf("the Zerg kills the Protoss Nexus: %+v, %+v", siege, siege.Outcome)
	}
	if siege.Second < 880 || siege.Second > 930 || siege.Engine.ActionEndSecond < 930 {
		t.Errorf("the siege runs from 15:00 until the Nexus falls at 15:30: %d to %d", siege.Second, siege.Engine.ActionEndSecond)
	}

	if len(detail.MaxedOut) != 1 || detail.MaxedOut[0].PlayerID != zerg || detail.MaxedOut[0].Frame != engine.FrameAt(784) {
		t.Errorf("only the Zerg maxes out, at 13:04: %+v", detail.MaxedOut)
	}
	if len(detail.CancelledResearch) != 1 || detail.CancelledResearch[0].Research != "Leg Enhancement (Zealot Speed)" || detail.CancelledResearch[0].Destroyed {
		t.Errorf("Zealot speed was cancelled: %+v", detail.CancelledResearch)
	}
	gateways := int64(0)
	for _, c := range detail.BuildingCounts {
		if c.PlayerID == protoss && c.Building == "Gateway" {
			gateways = max(gateways, int64(c.Count))
		}
	}
	if gateways != 2 {
		t.Errorf("the second Gateway counts as the 2nd: %+v", detail.BuildingCounts)
	}

	pointsOf := func(series []workflowPlayerTimingSeries) []workflowTimingPoint {
		for _, s := range series {
			if s.PlayerID == protoss {
				return s.Points
			}
		}
		return nil
	}
	if up := pointsOf(detail.Timings.Upgrades); len(up) != 1 || up[0].Second != 500 || up[0].DoneSecond != 600 {
		t.Errorf("only the finished upgrade is on the timings: %+v", up)
	}
	if tech := pointsOf(detail.Timings.Tech); len(tech) != 1 || tech[0].Second != 620 {
		t.Errorf("the tech is on the timings: %+v", tech)
	}
	if gas := pointsOf(detail.Timings.Gas); len(gas) != 1 || gas[0].Second != 100 {
		t.Errorf("one Assimilator: %+v", gas)
	}
}

func TestAnEventDoesNotClaimATownHallThatFallsAfterItsClip(t *testing.T) {
	d := newTestDashboard(t)
	detail := engineGamePage(t, d, siegeOfTheProtossMain(200))
	for _, e := range detail.GameEvents {
		if e.Outcome != nil && e.Outcome.TownHall && e.Second < 1050 {
			t.Errorf("an event at %d claims the Nexus that falls at 1100: %+v", e.Second, e.Outcome)
		}
	}
	if townHallTold(detail) == nil {
		t.Error("the Nexus falling at 1100 needs its own event")
	}
}
