package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

var zvz = []Player{{Slot: 0, Race: openbw.RaceZerg, Human: true}, {Slot: 1, Race: openbw.RaceZerg, Human: true}}

// zvzAt is both players' Zerglings and Drones at a second.
func zvzAt(d *engine.Digest, sec, lings0, drones0, lings1, drones1 int) {
	snap := army(sec, 0, bwgame.UnitTypesZergZergling, lings0, 2000, 2000)
	snap.Units = append(snap.Units, army(sec, 1, bwgame.UnitTypesZergZergling, lings1, 2100, 2000).Units...)
	d.Army = append(d.Army, snap)
	d.Economy = append(d.Economy, engine.EconomySample{Frame: f(sec), Owner: 0, Workers: int32(drones0)}, engine.EconomySample{Frame: f(sec), Owner: 1, Workers: int32(drones1)})
}

func die(d *engine.Digest, sec, n int, victim bwgame.UnitTypes, owner int8, x, y int32) {
	for i := range n {
		d.Deaths = append(d.Deaths, killed(sec+i/4, uint32(len(d.Deaths)+100), victim, owner, x+int32(i)*8, y, bwgame.UnitTypesZergZergling, 1-owner))
	}
}

func zvzDigest(leaves int) *engine.Digest {
	d := tvzDigest()
	d.Initial[1].Type = ut(bwgame.UnitTypesZergHatchery)
	d.LastFrame = f(leaves)
	d.Outcomes = []engine.Outcome{{Frame: f(leaves), Owner: 1, Kind: engine.OutcomeLeft}, {Frame: f(leaves), Owner: 0, Kind: engine.OutcomeWon}}
	return d
}

func marked(events []Event) *Event {
	for i := range events {
		if events[i].Breaks != "" {
			return &events[i]
		}
	}
	return nil
}

func TestTheFightTheLoserNeverRecoveredFromBreaksAZvZ(t *testing.T) {
	d := zvzDigest(400)
	zvzAt(d, 200, 12, 9, 12, 9)
	die(d, 205, 6, bwgame.UnitTypesZergZergling, 1, 3000, 3600)
	zvzAt(d, 250, 12, 9, 14, 9)
	die(d, 300, 12, bwgame.UnitTypesZergZergling, 1, 3000, 3600)
	die(d, 303, 4, bwgame.UnitTypesZergDrone, 1, 3700, 3700)
	zvzAt(d, 330, 14, 9, 3, 5)
	die(d, 380, 2, bwgame.UnitTypesZergZergling, 1, 3700, 3700)

	events := MarkBreakingFight(d, testBases, zvz, nil)
	e := marked(events)
	if e == nil || e.Type != "attack" || e.Actor != 0 || e.Target != 1 || e.Second != 300 || e.Breaks != BreaksTarget {
		t.Fatalf("the fight at 5:00 breaks it, not the one before they were level again or the last two Zerglings: %+v", events)
	}
	if e.BreakFrom != 300 || e.BreakTo != 303 {
		t.Fatalf("first death to last: %d to %d", e.BreakFrom, e.BreakTo)
	}
	if e.Outcome.Workers != 4 || e.Outcome.KilledUnits != 16 {
		t.Fatalf("the natural and the main are one fight: %+v", e.Outcome)
	}
	p := TurningPoints(d, testBases, zvz, events, 0)
	if p.Final == nil || p.Final.Loser != 1 || events[p.Final.Event].Second != 300 || p.You == nil {
		t.Fatalf("a fight too small for other matchups is the turning point: %+v", p)
	}
}

func TestKillingTooManyDronesBreaksAZvZOfEqualArmies(t *testing.T) {
	d := zvzDigest(330)
	zvzAt(d, 300, 10, 10, 10, 10)
	die(d, 305, 7, bwgame.UnitTypesZergDrone, 1, 3700, 3700)
	if e := marked(MarkBreakingFight(d, testBases, zvz, nil)); e == nil || e.Outcome.Workers != 7 {
		t.Fatalf("seven Drones of ten: %+v", e)
	}
}

func TestAnEventThatIsTheBreakingFightTellsAllOfIt(t *testing.T) {
	d := zvzDigest(330)
	zvzAt(d, 300, 16, 9, 12, 9)
	die(d, 305, 12, bwgame.UnitTypesZergZergling, 1, 3100, 3600)
	attack := Event{Type: "attack", Second: 300, Actor: 0, Target: 1, Base: 3, Outcome: Outcome{First: true, KilledUnits: 3}}
	other := Event{Type: "attack", Second: 200, Actor: 0, Target: 1, Base: 3}
	events := MarkBreakingFight(d, testBases, zvz, []Event{other, attack})
	if len(events) != 2 || events[0].Breaks != "" || events[1].Breaks != BreaksTarget || events[1].Outcome.KilledUnits != 12 || !events[1].Outcome.First {
		t.Fatalf("%+v", events)
	}
}

func TestALosersAttackThrownAwayIsTheirOwnTurningPoint(t *testing.T) {
	d := zvzDigest(330)
	zvzAt(d, 300, 12, 9, 12, 9)
	die(d, 305, 12, bwgame.UnitTypesZergZergling, 1, 900, 400)
	own := Event{Type: "attack", Second: 300, Actor: 1, Target: 0, Base: 1}
	events := MarkBreakingFight(d, testBases, zvz, []Event{own})
	if len(events) != 1 || events[0].Breaks != BreaksActor || events[0].Outcome.Lost != 300 {
		t.Fatalf("%+v", events)
	}
	if w := TurningPoints(d, testBases, zvz, events, NoPlayer).Final; w == nil || w.Loser != 1 {
		t.Fatalf("%+v", w)
	}
}

func TestNoFightBreaksALevelZvZOrAnotherMatchup(t *testing.T) {
	d := zvzDigest(330)
	zvzAt(d, 300, 12, 9, 12, 9)
	die(d, 305, 4, bwgame.UnitTypesZergZergling, 1, 3100, 3600)
	die(d, 305, 4, bwgame.UnitTypesZergZergling, 0, 3100, 3600)
	if e := marked(MarkBreakingFight(d, testBases, zvz, nil)); e != nil {
		t.Fatalf("an even trade breaks nobody: %+v", e)
	}
	die(d, 306, 8, bwgame.UnitTypesZergZergling, 1, 3100, 3600)
	if e := marked(MarkBreakingFight(d, testBases, zvp, nil)); e != nil {
		t.Fatalf("only a ZvZ is told this way: %+v", e)
	}
}

func TestZvZSides(t *testing.T) {
	left := func(owner int8, sec int) engine.Outcome {
		return engine.Outcome{Frame: f(sec), Owner: owner, Kind: engine.OutcomeLeft}
	}
	won := []Player{zvz[0], zvz[1]}
	won[0].Result, won[1].Result = ResultLost, ResultWon
	for _, tc := range []struct {
		name     string
		outcomes []engine.Outcome
		players  []Player
		loser    int8
	}{
		{"the one who left", []engine.Outcome{left(0, 320)}, zvz, 0},
		{"the first to leave", []engine.Outcome{left(0, 320), left(1, 310)}, zvz, 1},
		{"the library's result", nil, won, 0},
		{"the side with less left when nobody left", nil, zvz, 1},
	} {
		d := zvzDigest(330)
		zvzAt(d, 300, 12, 9, 12, 9)
		die(d, 305, 12, bwgame.UnitTypesZergZergling, 1, 3100, 3600)
		d.Outcomes = tc.outcomes
		if loser, winner, _, ok := newGame(d, testBases, tc.players).zvzSides(); !ok || loser != tc.loser || winner != 1-tc.loser {
			t.Errorf("%s: lost %d won %d %v", tc.name, loser, winner, ok)
		}
	}
}
