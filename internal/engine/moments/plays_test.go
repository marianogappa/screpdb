package moments

import (
	"slices"
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func zvpDigest() *engine.Digest {
	d := digest()
	d.EngineVersion = engine.EngineVersion
	return d
}

func insightsOf(t *testing.T, d *engine.Digest, kind string) []Event {
	t.Helper()
	var out []Event
	for _, e := range DetectInsights(d, testBases, zvp).Events {
		if e.Type == kind {
			out = append(out, e)
		}
	}
	return out
}

func TestWorkerStolenIsAMindControlledWorkerOfAnotherRace(t *testing.T) {
	d := zvpDigest()
	d.Casts = []engine.Cast{{Frame: f(499), Owner: 1, Order: uint8(bwgame.OrdersCastMindControl), X: 320, Y: 300, Target: 77, TargetOwner: 0}}
	d.OwnerChanges = []engine.OwnerChange{{Frame: f(500), Unit: 77, Type: ut(bwgame.UnitTypesZergDrone), From: 0, To: 1, Reason: uint8(openbw.OwnerMindControl)}}
	es := insightsOf(t, d, InsightWorkerStolen)
	if len(es) != 1 || es[0].Actor != 1 || es[0].Target != 0 || es[0].Second != 500 || es[0].Outcome.Workers != 1 {
		t.Fatalf("stolen %+v", es)
	}

	d.OwnerChanges[0].Type = ut(bwgame.UnitTypesProtossProbe)
	if es := insightsOf(t, d, InsightWorkerStolen); len(es) != 0 {
		t.Fatalf("a Probe gives Protoss nothing new: %+v", es)
	}
}

func TestWorkerStolenSaysWhenTheWorkerDiesRightAway(t *testing.T) {
	d := zvpDigest()
	d.Casts = []engine.Cast{{Frame: f(499), Owner: 1, Order: uint8(bwgame.OrdersCastMindControl), X: 320, Y: 300, Target: 77, TargetOwner: 0}}
	d.OwnerChanges = []engine.OwnerChange{{Frame: f(500), Unit: 77, Type: ut(bwgame.UnitTypesZergDrone), From: 0, To: 1, Reason: uint8(openbw.OwnerMindControl)}}
	d.Deaths = append(d.Deaths, killed(505, 77, bwgame.UnitTypesZergDrone, 1, 320, 300, bwgame.UnitTypesZergZergling, 0))
	if es := insightsOf(t, d, InsightWorkerStolen); len(es) != 1 || es[0].Result != WorkerStolenKilled {
		t.Fatalf("stolen %+v", es)
	}
	d.Deaths[len(d.Deaths)-1].Frame = f(530)
	if es := insightsOf(t, d, InsightWorkerStolen); len(es) != 1 || es[0].Result != "" {
		t.Fatalf("it lived 30 s: %+v", es)
	}
}

func TestScourgedCorsairsNeedThreeWithinFiveSeconds(t *testing.T) {
	d := zvpDigest()
	for i, s := range []int{600, 601, 603} {
		d.Deaths = append(d.Deaths, killed(s, uint32(500+i), bwgame.UnitTypesProtossCorsair, 1, 2000+int32(i)*20, 2000, bwgame.UnitTypesZergScourge, 0))
	}
	es := insightsOf(t, d, InsightScourgedCorsairs)
	if len(es) != 1 || es[0].Count != 3 || es[0].Actor != 0 || es[0].Second != 600 {
		t.Fatalf("scourged %+v", es)
	}

	d.Deaths[2].Frame = f(610)
	if es := insightsOf(t, d, InsightScourgedCorsairs); len(es) != 0 {
		t.Fatalf("two at once are not enough: %+v", es)
	}
}

func TestScourgedCorsairsCountsScourgeThatDiedWithTheirHit(t *testing.T) {
	d := zvpDigest()
	for i, s := range []int{600, 601, 602} {
		x := 2000 + int32(i)*20
		d.Deaths = append(d.Deaths,
			engine.Death{Frame: f(s), Unit: uint32(700 + i), Type: scourge, Owner: 0, X: x + 8, Y: 2000, Reason: 8, KillerType: ut(bwgame.UnitTypesNone), KillerOwner: NoPlayer},
			engine.Death{Frame: f(s), Unit: uint32(500 + i), Type: corsair, Owner: 1, X: x, Y: 2000, Reason: 1, KillerType: ut(bwgame.UnitTypesNone), KillerOwner: NoPlayer},
		)
	}
	if es := insightsOf(t, d, InsightScourgedCorsairs); len(es) != 1 || es[0].Actor != 0 || es[0].Count != 3 {
		t.Fatalf("scourged %+v", es)
	}
}

func TestLingMicroBeatsZealotsThatWereNotOutnumbered(t *testing.T) {
	d := zvpDigest()
	cell := func(v int32) int32 { return v / engine.ArmyCellPixels }
	sample := engine.ArmySnapshot{Frame: f(690)}
	for i := range 8 {
		sample.Units = append(sample.Units, engine.ArmyUnit{Owner: 0, Type: zergling, X: cell(2000 + int32(i)*8), Y: cell(2000), ID: uint32(100 + i)})
	}
	for i := range 4 {
		sample.Units = append(sample.Units, engine.ArmyUnit{Owner: 1, Type: zealot, X: cell(2050 + int32(i)*8), Y: cell(2000), ID: uint32(200 + i)})
	}
	d.Army = []engine.ArmySnapshot{sample}
	d.Deaths = append(d.Deaths,
		killed(700, 100, bwgame.UnitTypesZergZergling, 0, 2000, 2000, bwgame.UnitTypesProtossZealot, 1),
		killed(701, 101, bwgame.UnitTypesZergZergling, 0, 2000, 2000, bwgame.UnitTypesProtossZealot, 1),
		killed(702, 200, bwgame.UnitTypesProtossZealot, 1, 2010, 2000, bwgame.UnitTypesZergZergling, 0),
		killed(704, 201, bwgame.UnitTypesProtossZealot, 1, 2020, 2000, bwgame.UnitTypesZergZergling, 0),
		killed(706, 202, bwgame.UnitTypesProtossZealot, 1, 2030, 2000, bwgame.UnitTypesZergZergling, 0),
	)
	es := insightsOf(t, d, InsightLingMicro)
	if len(es) != 1 || es[0].Actor != 0 || es[0].Target != 1 || es[0].Count != 3 {
		t.Fatalf("ling micro %+v", es)
	}

	for i := range 20 {
		d.Army[0].Units = append(d.Army[0].Units, engine.ArmyUnit{Owner: 0, Type: zergling, X: cell(2000), Y: cell(2010), ID: uint32(300 + i)})
	}
	if es := insightsOf(t, d, InsightLingMicro); len(es) != 0 {
		t.Fatalf("28 Zerglings outnumber 4 Zealots: %+v", es)
	}

	d.Army[0].Units = d.Army[0].Units[:12]
	d.Deaths = append(d.Deaths, killed(703, 102, bwgame.UnitTypesZergZergling, 0, 2000, 2000, bwgame.UnitTypesProtossZealot, 1),
		killed(705, 103, bwgame.UnitTypesZergZergling, 0, 2000, 2000, bwgame.UnitTypesProtossZealot, 1))
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	if es := insightsOf(t, d, InsightLingMicro); len(es) != 0 {
		t.Fatalf("4 Zerglings for 3 Zealots is a fair trade: %+v", es)
	}
}

func TestScourgedVesselsAreScourgeTakingDownThreeVessels(t *testing.T) {
	d := tvzDigest()
	for i, s := range []int{600, 602, 604} {
		d.Deaths = append(d.Deaths, killed(s, uint32(500+i), bwgame.UnitTypesTerranScienceVessel, 1, 2000+int32(i)*20, 2000, bwgame.UnitTypesZergScourge, 0))
	}
	if es := insightsOf(t, d, InsightScourgedVessels); len(es) != 1 || es[0].Count != 3 || es[0].Actor != 0 || es[0].Target != 1 {
		t.Fatalf("scourged vessels %+v", es)
	}
}

func TestBroodlingsKillThreeTanksOnOneScreen(t *testing.T) {
	d := tvzDigest()
	for i, s := range []int{700, 702, 705} {
		unit := uint32(400 + i)
		x := 2000 + int32(i)*64
		d.Casts = append(d.Casts, engine.Cast{Frame: f(s), Owner: 0, Order: uint8(bwgame.OrdersCastSpawnBroodlings), X: x, Y: 2000, Target: unit, TargetOwner: 1, TargetType: ut(bwgame.UnitTypesTerranSiegeTankSiegeMode)})
		d.Deaths = append(d.Deaths, killed(s, unit, bwgame.UnitTypesTerranSiegeTankSiegeMode, 1, x, 2000, bwgame.UnitTypesZergQueen, 0))
	}
	es := insightsOf(t, d, InsightBroodlings)
	if len(es) != 1 || es[0].Count != 3 || es[0].Actor != 0 || es[0].Target != 1 || es[0].Seconds != 5 {
		t.Fatalf("broodlings %+v", es)
	}

	d.Casts[2].X, d.Deaths[2].X = 3500, 3500
	if es := insightsOf(t, d, InsightBroodlings); len(es) != 0 {
		t.Fatalf("the third was off screen: %+v", es)
	}
}

func TestMineBlastKillsSixAtOnce(t *testing.T) {
	d := tvzDigest()
	d.Deaths = append(d.Deaths, engine.Death{Frame: f(800), Unit: 950, Type: spiderMine, Owner: 1, X: 2000, Y: 2000, Reason: 8, KillerOwner: NoPlayer})
	for i := range 6 {
		d.Deaths = append(d.Deaths, engine.Death{Frame: f(800), Unit: uint32(600 + i), Type: hydralisk, Owner: 0, X: 2000 + int32(i)*8, Y: 2010, Reason: 1, KillerOwner: NoPlayer})
	}
	es := insightsOf(t, d, InsightMineBlast)
	if len(es) != 1 || es[0].Count != 6 || es[0].Actor != 1 || es[0].Target != 0 {
		t.Fatalf("mine blast %+v", es)
	}

	d.Deaths = d.Deaths[:len(d.Deaths)-1]
	if es := insightsOf(t, d, InsightMineBlast); len(es) != 0 {
		t.Fatalf("five are not enough: %+v", es)
	}
}

func TestMutaFaceoffIsWonThreeToOne(t *testing.T) {
	d := zvpDigest()
	d.Initial[1].Type = ut(bwgame.UnitTypesZergHatchery)
	for i := range 9 {
		d.Deaths = append(d.Deaths, killed(900+i, uint32(500+i), bwgame.UnitTypesZergMutalisk, 1, 2000, 2000, bwgame.UnitTypesZergMutalisk, 0))
	}
	for i := range 3 {
		d.Deaths = append(d.Deaths, killed(901+i, uint32(600+i), bwgame.UnitTypesZergMutalisk, 0, 2000, 2000, bwgame.UnitTypesZergMutalisk, 1))
	}
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	es := insightsOf(t, d, InsightMutaFaceoff)
	if len(es) != 1 || es[0].Actor != 0 || es[0].Target != 1 || es[0].Count != 9 {
		t.Fatalf("faceoff %+v", es)
	}

	d.Deaths = append(d.Deaths, killed(905, 700, bwgame.UnitTypesZergMutalisk, 0, 2000, 2000, bwgame.UnitTypesZergMutalisk, 1))
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	if es := insightsOf(t, d, InsightMutaFaceoff); len(es) != 0 {
		t.Fatalf("9 for 4 is not lopsided enough: %+v", es)
	}
}

func TestMaelstromIsStormedWhenStormsFollowOntoTheMutalisks(t *testing.T) {
	d := tvzDigest()
	var caught []engine.SpellTarget
	for i := range 5 {
		id := uint32(900 + i)
		d.Productions = append(d.Productions, engine.Production{Owner: 0, Type: mutalisk, Unit: id, Start: f(300), Complete: f(340), Cancel: engine.NoFrame})
		caught = append(caught, engine.SpellTarget{ID: id, Type: mutalisk, X: 2000 + int32(i)*10, Y: 2000})
	}
	d.SpellHits = []engine.SpellHit{{Frame: f(600), Owner: 1, Order: uint8(bwgame.OrdersCastMaelstrom), X: 2010, Y: 2000, Units: caught}}
	result := func() string {
		in := DetectInsights(d, testBases, tvz)
		i := slices.IndexFunc(in.Events, func(e Event) bool { return e.Type == InsightMaelstrom })
		if i < 0 {
			t.Fatal("no maelstrom")
		}
		return in.Events[i].Result
	}
	if r := result(); r != "" {
		t.Fatalf("no storm yet: %q", r)
	}
	d.Casts = []engine.Cast{{Frame: f(602), Owner: 1, Order: uint8(bwgame.OrdersCastPsionicStorm), X: 2030, Y: 2010}}
	if r := result(); r != MaelstromStormed {
		t.Fatalf("stormed: %q", r)
	}
}
