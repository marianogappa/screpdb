package dashboard

import (
	"slices"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
)

func TestClipSubjectFollowsTheActorsTypesAndTheNamedUnits(t *testing.T) {
	darkArchon, scv := uint16(bwgame.UnitTypesProtossDarkArchon), uint16(bwgame.UnitTypesTerranSCV)
	s := clipSubject(nil, moments.Event{Type: "worker_stolen", Actor: 1, Units: []uint16{darkArchon, scv}, Members: []uint32{77}})
	if s.Slot != 1 || !slices.Equal(s.Types, []uint16{darkArchon, scv, subjectShuttleType}) || !slices.Equal(s.Units, []uint32{77}) {
		t.Fatalf("subject %+v", s)
	}
	if s := clipSubject(nil, moments.Event{Type: "mine_blast", Units: []uint16{uint16(bwgame.UnitTypesTerranVultureSpiderMine)}}); s != nil {
		t.Fatalf("Spider Mines lie all over: %+v", s)
	}
}

func TestClipSubjectOfAnExpansionIsNotThePlayersOtherTownHalls(t *testing.T) {
	if s := clipSubject(nil, moments.Event{Type: "expansion", Units: []uint16{uint16(bwgame.UnitTypesZergHatchery)}}); s != nil {
		t.Fatalf("an expansion's camera stays on its site: %+v", s)
	}
}

func TestClipSubjectFollowsTheRecallsArbiterAndTheErasersIrradiatedVessels(t *testing.T) {
	arbiter, dragoon := uint16(bwgame.UnitTypesProtossArbiter), uint16(bwgame.UnitTypesProtossDragoon)
	if s := clipSubject(nil, moments.Event{Type: "recall", Units: []uint16{arbiter, dragoon}}); !slices.Equal(s.Types, []uint16{arbiter}) {
		t.Fatalf("a recall's camera follows its Arbiter, not Dragoons walking nearby: %+v", s)
	}
	vessel := uint16(bwgame.UnitTypesTerranScienceVessel)
	if s := clipSubject(nil, moments.Event{Type: "eraser", Units: []uint16{vessel}, Members: []uint32{7}}); len(s.Types) != 0 || !slices.Equal(s.Units, []uint32{7}) {
		t.Fatalf("an Eraser's camera follows only the irradiated Vessels: %+v", s)
	}
	queen := uint16(bwgame.UnitTypesZergQueen)
	if s := clipSubject(nil, moments.Event{Type: "broodlings", Units: []uint16{queen}}); !slices.Contains(s.Types, uint16(bwgame.UnitTypesZergBroodling)) {
		t.Fatalf("a Spawn Broodlings camera follows the Broodlings: %+v", s)
	}
}

func TestClipStartOpensOnTheMutalisksFlyingIn(t *testing.T) {
	cell := int32(engine.ArmyCellPixels)
	at := func(sec int, x, y int32) engine.ArmySnapshot {
		return engine.ArmySnapshot{Frame: engine.FrameAt(sec), Units: []engine.ArmyUnit{{ID: 5, X: x / cell, Y: y / cell}, {ID: 6, X: x / cell, Y: y / cell}, {ID: 9, X: 0, Y: 0}}}
	}
	dg := &engine.Digest{Army: []engine.ArmySnapshot{at(900, 2000, 2000), at(910, 1000, 1700), at(920, 1000, 1200), at(930, 1000, 1000)}}
	flock := moments.Event{Type: "muta_flock", Second: 930, X: 1000, Y: 1000, Members: []uint32{5, 6}}
	if got := clipStart(dg, flock); got != 910 {
		t.Fatalf("start %d", got)
	}
	flock.Second = 960
	if got := clipStart(dg, flock); got != 0 {
		t.Fatalf("Mutalisks in the base all the half minute before: %d", got)
	}
}

func TestClipSecondsEndsACannonRushOnWhatItKilled(t *testing.T) {
	cannon, hatchery := uint16(bwgame.UnitTypesProtossPhotonCannon), uint16(bwgame.UnitTypesZergHatchery)
	kill := func(sec int, x int32) engine.Death {
		return engine.Death{Frame: engine.FrameAt(sec), Type: hatchery, Owner: 1, X: x, Y: 4000, KillerType: cannon, KillerOwner: 0}
	}
	rush := moments.Event{Type: "cannon_rush", Actor: 0, Second: 180, X: 2720, Y: 4000, Units: []uint16{cannon}}
	dg := &engine.Digest{Deaths: []engine.Death{kill(217, 2800), kill(280, 2944), kill(290, 3900)}}
	if got := clipSeconds(dg, rush); !slices.Equal(got, []int64{224, 283}) {
		t.Fatalf("a rush whose payoff is over a minute after it is placed ends on its last kill: %v", got)
	}
	dg.Deaths = dg.Deaths[:1]
	if got := clipSeconds(dg, rush); !slices.Equal(got, []int64{178, 220}) {
		t.Fatalf("span %v", got)
	}
	if got := clipSeconds(&engine.Digest{}, rush); got != nil {
		t.Fatalf("a rush that killed nothing keeps the default clip: %v", got)
	}
}

func TestClipStartOpensOnTheNydusJustBeforeItFinishes(t *testing.T) {
	nydus := uint16(bwgame.UnitTypesZergNydusCanal)
	dg := &engine.Digest{Productions: []engine.Production{
		{Type: nydus, Owner: 0, X: 1000, Y: 1000, Complete: engine.FrameAt(590)},
		{Type: nydus, Owner: 0, X: 3000, Y: 3000, Complete: engine.FrameAt(595)},
	}}
	if got := clipStart(dg, moments.Event{Type: "nydus_attack", Actor: 0, Second: 600, X: 1010, Y: 1000}); got != 588 {
		t.Fatalf("start %d", got)
	}
	if got := clipStart(dg, moments.Event{Type: "nydus_attack", Actor: 0, Second: 700, X: 1010, Y: 1000}); got != 0 {
		t.Fatalf("a Nydus finished long before: %d", got)
	}
	if got := clipStart(nil, moments.Event{Type: "recall", Second: 300}); got != 290 {
		t.Fatalf("recall %d", got)
	}
}

func TestParseClipSubject(t *testing.T) {
	s, err := parseClipSubject("2:61.72:9001")
	if err != nil || s.Owner != 2 || !s.Types[61] || !s.Types[72] || !s.Units[9001] {
		t.Fatalf("%+v %v", s, err)
	}
	if s, err := parseClipSubject(""); s != nil || err != nil {
		t.Fatal("no subject")
	}
	if _, err := parseClipSubject("x"); err == nil {
		t.Fatal("bad subject")
	}
}

func TestCloakClipsFollowTheKillersAndOpenOnThemWalkingIn(t *testing.T) {
	lurker := uint16(bwgame.UnitTypesZergLurker)
	kill := func(sec int, killer uint32, x, y int32) engine.Death {
		return engine.Death{Frame: engine.FrameAt(sec), Owner: 0, X: x, Y: y, Killer: killer, KillerOwner: 1, KillerType: lurker}
	}
	cell := int32(engine.ArmyCellPixels)
	dg := &engine.Digest{
		Deaths: []engine.Death{kill(660, 21, 1000, 1000), kill(661, 22, 1040, 1000), kill(662, 21, 1000, 1040), kill(664, 22, 1020, 1020), kill(665, 30, 2200, 1000)},
		Army: []engine.ArmySnapshot{
			{Frame: engine.FrameAt(630), Units: []engine.ArmyUnit{{ID: 21, X: 1700 / cell, Y: 1000 / cell}, {ID: 22, X: 1700 / cell, Y: 1000 / cell}}},
			{Frame: engine.FrameAt(650), Units: []engine.ArmyUnit{{ID: 21, X: 1050 / cell, Y: 1000 / cell}, {ID: 22, X: 1050 / cell, Y: 1000 / cell}}},
		},
	}
	cloak := moments.Event{Type: "undetected_cloak", Actor: 1, Target: 0, Second: 660, Seconds: 5, X: 1000, Y: 1000, Units: []uint16{lurker}, Members: []uint32{901}}
	s := clipSubject(dg, cloak)
	if s == nil || len(s.Types) != 0 || !slices.Equal(s.Units, []uint32{21, 22, 901}) {
		t.Fatalf("the Lurker killing apart across the base is not followed: %+v", s)
	}
	if got := clipStart(dg, cloak); got != 630 {
		t.Fatalf("start %d", got)
	}
}

func TestElevatorClipsOpenOnTheFirstLoad(t *testing.T) {
	dg := &engine.Digest{Unloads: []engine.Unload{
		{Frame: engine.FrameAt(837), Owner: 0, Units: []uint32{5}, LoadFrame: engine.FrameAt(832)},
		{Frame: engine.FrameAt(849), Owner: 0, Units: []uint32{6}, LoadFrame: engine.FrameAt(845)},
		{Frame: engine.FrameAt(840), Owner: 0, Units: []uint32{99}, LoadFrame: engine.FrameAt(800)},
	}}
	if got := clipStart(dg, moments.Event{Type: "elevator", Actor: 0, Second: 837, Members: []uint32{5, 6}}); got != 830 {
		t.Fatalf("start %d", got)
	}
	if s := clipSubject(nil, moments.Event{Type: "elevator", Units: []uint16{subjectShuttleType, uint16(bwgame.UnitTypesProtossDragoon)}}); slices.Contains(s.Types, uint16(bwgame.UnitTypesProtossDragoon)) {
		t.Fatalf("a Dragoon far off is not the elevator: %+v", s)
	}
}

func TestArmyListLeavesOutScannerSweeps(t *testing.T) {
	got := armyOf(map[uint16]int{uint16(bwgame.UnitTypesSpellScannerSweep): 2, uint16(bwgame.UnitTypesTerranMarine): 12})
	if len(got) != 1 || got[0].Count != 12 {
		t.Fatalf("army %+v", got)
	}
}

func TestIrradiatesClipsFollowTheVessels(t *testing.T) {
	s := clipSubject(nil, moments.Event{Type: "irradiates", Units: []uint16{uint16(bwgame.UnitTypesTerranScienceVessel)}, Members: []uint32{900, 901}})
	if len(s.Units) != 0 || !slices.Equal(s.Types, []uint16{uint16(bwgame.UnitTypesTerranScienceVessel)}) {
		t.Fatalf("subject %+v", s)
	}
}

func TestClipSecondsCoverTheFightThatBrokeAZvZ(t *testing.T) {
	dg := &engine.Digest{}
	fight := moments.Event{Type: "attack", Second: 300, Breaks: moments.BreaksTarget, BreakFrom: 304, BreakTo: 330}
	if got := clipSeconds(dg, fight); !slices.Equal(got, []int64{299, 333}) {
		t.Fatalf("from before its first death to after its last: %v", got)
	}
	fight.BreakTo = 400
	if got := clipSeconds(dg, fight); got[1] != 403 || got[1]-got[0] != longestClipSecond {
		t.Fatalf("a long one keeps its end: %v", got)
	}
}
