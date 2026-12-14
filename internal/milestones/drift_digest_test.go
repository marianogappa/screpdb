package milestones

import (
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/models"
)

const (
	probe       = 0x40
	zealot      = 0x41
	pylon       = 0x9C
	assimilator = 0x9D
)

func frameAt(sec int) int32 { return int32(sec*1000/42 + 1) }

func TestDigestCurvesReadsArmyEconomyAndLosses(t *testing.T) {
	dg := &engine.Digest{
		Productions: []engine.Production{
			{Owner: 0, Type: assimilator, Start: frameAt(100), Cancel: engine.NoFrame},
			{Owner: 0, Type: assimilator, Start: frameAt(80), Cancel: frameAt(90)},
			{Owner: 0, Type: zealot, Start: frameAt(130), Cancel: engine.NoFrame},
			{Owner: 0, Type: zealot, Start: frameAt(60), Cancel: engine.NoFrame},
			{Owner: 1, Type: zealot, Start: frameAt(130), Cancel: engine.NoFrame},
		},
		Economy: []engine.EconomySample{
			{Owner: 0, Frame: frameAt(150), Minerals: 300, Gas: 50, Workers: 14, GatheredMinerals: 2000, GatheredGas: 100, SupplyUsed: 18, SupplyMax: 18},
			{Owner: 0, Frame: frameAt(151), Minerals: 310, Gas: 50, Workers: 14, GatheredMinerals: 2010, GatheredGas: 100, SupplyUsed: 18, SupplyMax: 18},
			{Owner: 1, Frame: frameAt(150), Minerals: 999},
		},
		Deaths: []engine.Death{
			{Owner: 0, Type: probe, Frame: frameAt(200), Reason: uint8(openbw.ReasonDamage)},
			{Owner: 0, Type: pylon, Frame: frameAt(210), Reason: uint8(openbw.ReasonDamage)},
			{Owner: 0, Type: zealot, Frame: frameAt(220), Reason: uint8(openbw.ReasonDamage)},
			{Owner: 0, Type: probe, Frame: frameAt(230)},
		},
	}
	c := DigestCurves(dg, 0)
	if c.FirstGas != 100 || c.FirstGasUnit != "Assimilator" {
		t.Errorf("first gas = %d %q, want the uncancelled Assimilator at 100", c.FirstGas, c.FirstGasUnit)
	}
	if got := c.Army[len(c.Army)-1]; got != 4 {
		t.Errorf("army = %v, want two Zealots", got)
	}
	if len(c.Made) != 1 || c.Made[0].Second != 130 {
		t.Errorf("made = %+v, want only the Zealot after reasons start", c.Made)
	}
	if c.Bank[10] != 360 || c.Workers[10] != 14 || c.Gas[10] != 100 {
		t.Errorf("economy at 150s = bank %v workers %v gas %v", c.Bank[10], c.Workers[10], c.Gas[10])
	}
	if len(c.Blocks) != 1 || c.Blocks[0] != [2]int{150, 151} || c.Blocked[len(c.Blocked)-1] != 2 {
		t.Errorf("blocks = %v blocked = %v", c.Blocks, c.Blocked[len(c.Blocked)-1])
	}
	if len(c.Losses) != 2 || c.Lost[len(c.Lost)-1] != 1+buildingLossSupply {
		t.Errorf("losses = %+v lost = %v, want the killed Probe and Pylon", c.Losses, c.Lost[len(c.Lost)-1])
	}
	if got := supplyLost(c.Losses, 300); len(got) != 1 || got[0].Unit != "Pylon" {
		t.Errorf("supplyLost = %+v", got)
	}
}

func TestSpansBeforeCutsAtTheSecond(t *testing.T) {
	got := spansBefore([][2]int{{100, 120}, {150, 200}, {300, 310}}, 180)
	if len(got) != 2 || got[1] != [2]int{150, 180} {
		t.Errorf("spansBefore = %v", got)
	}
	if got := span([][2]int{{100, 101}}, 110); len(got) != 2 {
		t.Errorf("a gap over two seconds starts a new span: %v", got)
	}
}

func TestRushAndGasStealReasons(t *testing.T) {
	if !IsRush("bunker_rush") || IsRush("gas_steal") {
		t.Error("IsRush")
	}
	if ArmySupply(models.GeneralUnitObserver) != 1 || ArmySupply("Probe") != 0 {
		t.Error("ArmySupply")
	}
	reasons := []Reason{{Kind: ReasonGasLate, Seconds: 40, Events: []Event{{Unit: "Assimilator", Second: 150}}}, {Kind: ReasonArmy, Seconds: 10}}
	got := GasSteal(reasons, "Assimilator", 120)
	if got[0].Kind != ReasonRush || got[0].Rush != EventGasSteal || got[0].Seconds != 40 || !got[0].Events[0].Opponent || got[1].Kind != ReasonArmy {
		t.Errorf("a steal before the gas tells the late gas: %+v", got)
	}
	late := []Reason{{Kind: ReasonGasLate, Seconds: 40, Events: []Event{{Unit: "Assimilator", Second: 100}}}}
	if got := GasSteal(late, "Assimilator", 120); got[0].Kind != ReasonGasLate {
		t.Errorf("a steal after the gas explains nothing: %+v", got)
	}
}

func TestDriftForFallsBackToTheMatchup(t *testing.T) {
	for matchup, byLine := range Pro().Drift {
		if b, ok := byLine[""]; ok && b.N >= MinRangeGames {
			got, ok := DriftFor(matchup, "no_such_opener@Spire")
			if !ok || got.N != b.N {
				t.Errorf("%s: DriftFor = %+v, %v", matchup, got, ok)
			}
			break
		}
	}
	if _, ok := DriftFor("XvX", ""); ok {
		t.Error("unknown matchup has no baseline")
	}
}

func TestLineFallsBackToTheMatchupWithoutAnOpener(t *testing.T) {
	r := librarytest.Replay(
		librarytest.WithPlayer("Flash", librarytest.Race(library.RaceTerran), librarytest.Type(library.PlayerTypeHuman)),
		librarytest.WithProd(0, 300, library.ProdBuild, models.GeneralUnitStarport),
		librarytest.WithProd(0, 280, library.ProdBuild, models.GeneralUnitArmory),
	)
	if got := Branch(r, 0, "TvP"); got != models.GeneralUnitArmory {
		t.Errorf("Branch = %q, want the earlier Armory", got)
	}
	if Opener(r, 0) != "" || Line(r, 0, "TvP") != "" {
		t.Error("no opener marker means no line")
	}
	defs, line := For(r, 0, "TvP")
	if line != "" || len(defs) != len(ByMatchup["TvP"]) {
		t.Errorf("For = %d defs, line %q", len(defs), line)
	}
	if ForOpener("TvP", "no_such_opener") != nil {
		t.Error("ForOpener of an unknown opener")
	}
	if _, ok := Pro().ForOpener("TvP", "no_such_opener", "natural"); ok {
		t.Error("Pro().ForOpener of an unknown opener")
	}
}
