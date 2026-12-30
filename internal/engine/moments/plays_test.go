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

	d.OwnerChanges[0].Type = ut(bwgame.UnitTypesZergDrone)
	d.OwnerChanges[0].From = 11
	if es := insightsOf(t, d, InsightWorkerStolen); len(es) != 0 {
		t.Fatalf("a neutral worker belongs to no one: %+v", es)
	}

	d.OwnerChanges[0].From = 0
	d.Casts[0].X, d.Casts[0].Y = 2000, 2000
	if es := insightsOf(t, d, InsightWorkerStolen); len(es) != 0 {
		t.Fatalf("a worker taken in the open is not kidnapped from a base: %+v", es)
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

func TestScourgeDyingBesideAShotDownCorsairDidNotKillIt(t *testing.T) {
	d := zvpDigest()
	for i, s := range []int{600, 601, 602} {
		x := 2000 + int32(i)*20
		d.Deaths = append(d.Deaths,
			engine.Death{Frame: f(s), Unit: uint32(700 + i), Type: scourge, Owner: 0, X: x + 8, Y: 2000, Reason: 8, KillerType: ut(bwgame.UnitTypesNone), KillerOwner: NoPlayer},
			killed(s, uint32(500+i), bwgame.UnitTypesProtossCorsair, 1, x, 2000, bwgame.UnitTypesZergHydralisk, 0),
		)
	}
	if es := insightsOf(t, d, InsightScourgedCorsairs); len(es) != 0 {
		t.Fatalf("Hydralisks shot them down: %+v", es)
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

	d.Deaths[slices.IndexFunc(d.Deaths, func(x engine.Death) bool { return x.Unit == 700 })].X = 2400
	if es := insightsOf(t, d, InsightMutaFaceoff); len(es) != 1 || es[0].Count != 9 {
		t.Fatalf("a Mutalisk lost a screen away is another scene: %+v", es)
	}
}

func TestAMutaFaceoffWonWithoutALossCounts(t *testing.T) {
	d := zvpDigest()
	d.Initial[1].Type = ut(bwgame.UnitTypesZergHatchery)
	for i := range 9 {
		d.Deaths = append(d.Deaths, killed(900+i, uint32(500+i), bwgame.UnitTypesZergMutalisk, 1, 2000, 2000, bwgame.UnitTypesZergMutalisk, 0))
	}
	if es := insightsOf(t, d, InsightMutaFaceoff); len(es) != 1 || es[0].Actor != 0 || es[0].Target != 1 || es[0].Count != 9 {
		t.Fatalf("faceoff %+v", es)
	}
}

func TestAnAllysStrayKillLeavesAMutaFaceoffItsSides(t *testing.T) {
	fight := func(ds ...[3]int8) []engine.Death {
		var out []engine.Death
		for _, d := range ds {
			for range d[2] {
				out = append(out, killed(900+len(out), uint32(500+len(out)), bwgame.UnitTypesZergMutalisk, d[0], 2000, 2000, bwgame.UnitTypesZergMutalisk, d[1]))
			}
		}
		return out
	}
	team := func(slot int8, n int) Player { return Player{Slot: slot, Human: true, Team: n} }
	g := &game{players: map[int8]Player{0: team(0, 1), 1: team(1, 2), 2: team(2, 1), 3: team(3, 2)}}
	for _, c := range []struct {
		name          string
		fight         []engine.Death
		winner, loser int8
		ok            bool
	}{
		{"an ally took one of the kills", fight([3]int8{1, 0, 8}, [3]int8{1, 2, 1}), 0, 1, true},
		{"an ally took one and the winner lost two", fight([3]int8{1, 0, 8}, [3]int8{1, 2, 1}, [3]int8{0, 1, 2}), 0, 1, true},
		{"two allies lost to one enemy", fight([3]int8{1, 0, 5}, [3]int8{3, 0, 5}), 0, 0, false},
		{"three players lost some", fight([3]int8{1, 0, 5}, [3]int8{0, 1, 1}, [3]int8{2, 1, 1}), 0, 0, false},
	} {
		winner, loser, _, ok := g.faceoffSides(c.fight)
		if winner != c.winner || loser != c.loser || ok != c.ok {
			t.Errorf("%s: %d beat %d, %v", c.name, winner, loser, ok)
		}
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

func TestUndetectedCloakSplitsAttacksHalfAMinuteApart(t *testing.T) {
	d := zvpDigest()
	d.Deaths = append(d.Deaths, drones(500, 5, bwgame.UnitTypesProtossDarkTemplar)...)
	later := drones(530, 5, bwgame.UnitTypesProtossDarkTemplar)
	for i := range later {
		later[i].Unit += 50
	}
	d.Deaths = append(d.Deaths, later...)
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	es := insightsOf(t, d, InsightUndetectedCloak)
	if len(es) != 2 || es[0].Count != 5 || es[1].Second != 530 {
		t.Fatalf("two attacks: %+v", es)
	}
}

func TestDefilersIrradiatedIsTimedAtTheCasts(t *testing.T) {
	d := tvzDigest()
	for i := range 3 {
		id := uint32(800 + i)
		d.Casts = append(d.Casts, engine.Cast{Frame: f(600 + 2*i), Owner: 1, Order: orderIrradiate, Target: id, TargetType: defiler, TargetOwner: 0, X: 2000, Y: 2000})
		d.Deaths = append(d.Deaths, killed(625+2*i, id, bwgame.UnitTypesZergDefiler, 0, 2000, 2000, bwgame.UnitTypesTerranScienceVessel, 1))
	}
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	es := insightsOf(t, d, InsightDefilersIrradiate)
	if len(es) != 1 || es[0].Second != 600 || es[0].SnapshotSecond != 601 || es[0].Seconds != 29 {
		t.Fatalf("defilers %+v", es)
	}
}

func TestRecallChainIsARecalledArbiterRecallingAgain(t *testing.T) {
	d := digest()
	arbiter := ut(bwgame.UnitTypesProtossArbiter)
	cell := func(px int32) int32 { return px / engine.ArmyCellPixels }
	d.Army = []engine.ArmySnapshot{
		{Frame: f(695), Units: []engine.ArmyUnit{{Owner: 1, Type: arbiter, ID: 41, X: cell(3600), Y: cell(3600)}}},
		{Frame: f(705), Units: []engine.ArmyUnit{{Owner: 1, Type: arbiter, ID: 41, X: cell(400), Y: cell(400)}}},
		{Frame: f(760), Units: []engine.ArmyUnit{{Owner: 1, Type: arbiter, ID: 41, X: cell(2000), Y: cell(400)}}},
	}
	d.Casts = []engine.Cast{{Frame: f(698), Owner: 1, Order: orderRecall, X: 3600, Y: 3600}, {Frame: f(758), Owner: 1, Order: orderRecall, X: 3000, Y: 3000}}
	d.Teleports = []engine.Teleport{
		{Frame: f(700), Owner: 1, FromX: 3600, FromY: 3600, ToX: 400, ToY: 400, Units: []uint16{65, 65, 66, arbiter}},
		{Frame: f(760), Owner: 1, FromX: 3000, FromY: 3000, ToX: 2000, ToY: 400, Units: []uint16{65, 65, 66}},
	}
	got := Detect(d, testBases, zvp)
	if len(got) != 1 || got[0].Type != "recall" || !got[0].Chained || got[0].Second != 700 || got[0].Count != 7 {
		t.Fatalf("chain: %+v", got)
	}

	d.Army[2].Units[0].ID = 42
	got = Detect(d, testBases, zvp)
	if len(got) != 2 || got[0].Chained || got[1].Chained {
		t.Fatalf("another Arbiter's recall is its own: %+v", types(got))
	}

	d.Army[2].Units[0].ID = 41
	d.Army[1].Units[0].X, d.Army[1].Units[0].Y = cell(3600), cell(3600)
	got = Detect(d, testBases, zvp)
	if len(got) != 2 || got[0].Chained || got[1].Chained {
		t.Fatalf("an Arbiter hovering by the army was not recalled with it: %+v", types(got))
	}
}

func TestIrradiatesAreFiveCloseTogetherWithinFifteenSeconds(t *testing.T) {
	d := tvzDigest()
	for i, s := range []int{600, 602, 603, 607, 612} {
		id := uint32(900 + i)
		d.Casts = append(d.Casts, engine.Cast{Frame: f(s), Owner: 1, Order: orderIrradiate, Target: id, TargetType: ut(bwgame.UnitTypesZergMutalisk), TargetOwner: 0, X: 2000 + int32(i)*40, Y: 2000})
	}
	d.Deaths = append(d.Deaths, killed(630, 900, bwgame.UnitTypesZergMutalisk, 0, 2000, 2000, bwgame.UnitTypesTerranScienceVessel, 1))
	es := insightsOf(t, d, InsightIrradiates)
	if len(es) != 1 || es[0].Count != 5 || es[0].Second != 600 || es[0].Seconds != 12 || es[0].Outcome.KilledUnits != 1 || len(es[0].Members) != 5 {
		t.Fatalf("irradiates %+v", es)
	}

	d.Casts[4].Frame = f(616)
	if es := insightsOf(t, d, InsightIrradiates); len(es) != 0 {
		t.Fatalf("the fifth came 16 s after the first: %+v", es)
	}
	d.Casts[4].Frame, d.Casts[4].X = f(612), 2000+9*32
	if es := insightsOf(t, d, InsightIrradiates); len(es) != 0 {
		t.Fatalf("the fifth was nine tiles off: %+v", es)
	}
}

func TestOutcomeNamesTheFirstTownHallKilled(t *testing.T) {
	g := newGame(zvpDigest(), testBases, zvp)
	o := g.outcome(1, []engine.Death{
		killed(600, 1, bwgame.UnitTypesZergDrone, 0, 300, 300, bwgame.UnitTypesProtossDarkTemplar, 1),
		killed(610, 2, bwgame.UnitTypesZergLair, 0, 300, 300, bwgame.UnitTypesProtossDarkTemplar, 1),
		killed(620, 3, bwgame.UnitTypesZergHatchery, 0, 900, 400, bwgame.UnitTypesProtossDarkTemplar, 1),
	})
	if !o.TownHall || o.TownHallType != ut(bwgame.UnitTypesZergLair) {
		t.Fatalf("outcome %+v", o)
	}
}

func TestUndetectedCloakIsTheCloakedUnitsOwnKilling(t *testing.T) {
	d := zvpDigest()
	d.Deaths = append(d.Deaths, drones(500, 5, bwgame.UnitTypesProtossDarkTemplar)...)
	zealots := drones(501, 5, bwgame.UnitTypesProtossZealot)
	for i := range zealots {
		zealots[i].Unit += 50
	}
	d.Deaths = append(d.Deaths, zealots...)
	slices.SortFunc(d.Deaths, func(a, b engine.Death) int { return int(a.Frame - b.Frame) })
	if es := insightsOf(t, d, InsightUndetectedCloak); len(es) != 0 {
		t.Fatalf("Zealots killed as much alongside: %+v", es)
	}
}
