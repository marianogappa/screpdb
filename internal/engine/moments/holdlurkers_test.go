package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

var marineType = ut(bwgame.UnitTypesTerranMarine)

func holdLurkersDigest(holds []engine.LurkerHold, deaths []engine.Death) *engine.Digest {
	return &engine.Digest{
		EngineVersion: engine.EngineVersion,
		LastFrame:     f(900),
		Players:       []engine.Player{{Slot: 0}, {Slot: 1}},
		Initial: []engine.InitialUnit{
			{Unit: 1, Type: ut(bwgame.UnitTypesTerranCommandCenter), Owner: 0, X: 300, Y: 300},
			{Unit: 2, Type: ut(bwgame.UnitTypesZergHatchery), Owner: 1, X: 3700, Y: 3700},
		},
		Drift:       engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
		LurkerHolds: holds,
		Deaths:      deaths,
	}
}

func marinesKilledBy(lurkerID uint32, sec int, n int) []engine.Death {
	var out []engine.Death
	for i := range n {
		out = append(out, engine.Death{Frame: f(sec + i), Unit: uint32(500 + i), Type: marineType, Owner: 0, X: 2000, Y: 2000, KillerType: lurker, KillerOwner: 1, Killer: lurkerID})
	}
	return out
}

func holdLurkersOf(d *engine.Digest) []Event {
	players := []Player{{Slot: 0, Human: true}, {Slot: 1, Human: true}}
	var out []Event
	for _, e := range DetectInsights(d, terranMain, players).Events {
		if e.Type == InsightHoldLurkers {
			out = append(out, e)
		}
	}
	return out
}

func TestHoldLurkersOpeningFireTogetherAreOneSurprise(t *testing.T) {
	holds := []engine.LurkerHold{
		{Lurker: 70, Owner: 1, X: 2000, Y: 2000, Start: f(500), End: f(520), Exposed: 5, Released: true},
		{Lurker: 71, Owner: 1, X: 2050, Y: 2000, Start: f(501), End: f(521), Method: engine.HoldByHoldPosition, Exposed: 5, Released: true},
	}
	deaths := append(marinesKilledBy(70, 521, 4), marinesKilledBy(71, 525, 4)...)
	deaths = append(deaths, engine.Death{Frame: f(530), Unit: 71, Type: lurker, Owner: 1, KillerOwner: 0})
	got := holdLurkersOf(holdLurkersDigest(holds, deaths))
	if len(got) != 1 {
		t.Fatalf("events = %+v, want one surprise", got)
	}
	e := got[0]
	if e.Second != 520 || e.Count != 2 || e.Actor != 1 || e.Target != 0 || e.Result != HoldLurkersSucceeded || e.Outcome.KilledUnits != 8 || len(e.Path) != 8 {
		t.Fatalf("event = %+v", e)
	}
}

func TestHoldLurkersThatLoseMoreThanTheyKillFailed(t *testing.T) {
	holds := []engine.LurkerHold{
		{Lurker: 70, Owner: 1, X: 2000, Y: 2000, Start: f(500), End: f(520), Exposed: 5, Released: true},
		{Lurker: 71, Owner: 1, X: 2030, Y: 2000, Start: f(500), End: f(520), Exposed: 5, Released: true},
	}
	deaths := append(marinesKilledBy(70, 521, 7),
		engine.Death{Frame: f(525), Unit: 70, Type: lurker, Owner: 1, KillerOwner: 0},
		engine.Death{Frame: f(526), Unit: 71, Type: lurker, Owner: 1, KillerOwner: 0})
	got := holdLurkersOf(holdLurkersDigest(holds, deaths))
	if len(got) != 1 || got[0].Result != HoldLurkersFailed {
		t.Fatalf("events = %+v, want one failed surprise", got)
	}
}

func TestHoldLurkersNeedAReleaseKillsAndTheOpenField(t *testing.T) {
	for name, tc := range map[string]struct {
		hold   engine.LurkerHold
		killed int
	}{
		"never released": {engine.LurkerHold{Lurker: 70, Owner: 1, X: 2000, Y: 2000, Start: f(500), End: f(520), Exposed: 5}, 8},
		"too few kills":  {engine.LurkerHold{Lurker: 70, Owner: 1, X: 2000, Y: 2000, Start: f(500), End: f(520), Exposed: 5, Released: true}, 3},
		"inside a base":  {engine.LurkerHold{Lurker: 70, Owner: 1, X: 500, Y: 500, Start: f(500), End: f(520), Exposed: 5, Released: true}, 8},
		"kills too late": {engine.LurkerHold{Lurker: 70, Owner: 1, X: 2000, Y: 2000, Start: f(400), End: f(420), Exposed: 5, Released: true}, 8},
	} {
		t.Run(name, func(t *testing.T) {
			if got := holdLurkersOf(holdLurkersDigest([]engine.LurkerHold{tc.hold}, marinesKilledBy(70, 521, tc.killed))); len(got) != 0 {
				t.Fatalf("events = %+v, want none", got)
			}
		})
	}
}

func TestBigHoldLurkersSurpriseIsDecisive(t *testing.T) {
	e := Event{Type: InsightHoldLurkers, Result: HoldLurkersSucceeded, Outcome: Outcome{Killed: holdLurkersDecisive}}
	if !decisive(e) {
		t.Fatal("a 1000 resource surprise should be decisive")
	}
	e.Result = HoldLurkersFailed
	if decisive(e) {
		t.Fatal("a failed surprise is not decisive")
	}
}
