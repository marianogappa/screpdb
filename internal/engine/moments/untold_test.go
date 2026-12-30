package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func wave(from, n int, x, y int32) []engine.Death {
	var out []engine.Death
	for i := range n {
		d := engine.Death{Frame: f(from + i), Type: ut(bwgame.UnitTypesProtossZealot), Owner: 1, KillerOwner: 0, KillerType: ut(bwgame.UnitTypesZergHydralisk), X: x, Y: y, Reason: uint8(openbw.ReasonDamage)}
		if i%3 == 2 {
			d.Type, d.Owner, d.KillerOwner, d.KillerType = ut(bwgame.UnitTypesZergHydralisk), 0, 1, ut(bwgame.UnitTypesProtossZealot)
		}
		out = append(out, d)
	}
	return out
}

// fightsElsewhere are enough fights told that a game is not a quiet one.
func fightsElsewhere() []Told { return make([]Told, quietMost) }

func TestUntoldFightsAreTheWavesNoEventTells(t *testing.T) {
	d := digest()
	d.Deaths = append(append(wave(400, 15, 3700, 3600), wave(500, 3, 3700, 3600)...), wave(600, 15, 3700, 3600)...)
	told := append(fightsElsewhere(), Told{From: 400, To: 416, Region: Region{X: 3000, Y: 3000, W: 1000, H: 1000}})
	got := UntoldFights(d, testBases, zvp, told)
	if len(got) != 1 {
		t.Fatalf("only the second big wave is untold: %+v", got)
	}
	e := got[0]
	if e.Type != "attack" || e.Actor != 0 || e.Target != 1 || e.Base != 2 || e.Second < 590 || e.Second > 600 || e.Outcome.KilledUnits != 10 {
		t.Fatalf("the wave on the Protoss main: %+v", e)
	}
	if got := UntoldFights(d, testBases, zvp, fightsElsewhere()); len(got) != 2 {
		t.Fatalf("with nothing told both waves are: %+v", got)
	}
}

func TestAnUntoldFightInTheOpenIsTheWinnersAndAGameTellsItsBiggest(t *testing.T) {
	d := digest()
	for i := range 4 {
		d.Deaths = append(d.Deaths, wave(300+100*i, 12+3*i, 2000, 2200)...)
	}
	got := UntoldFights(d, testBases, zvp, fightsElsewhere())
	if len(got) != untoldMost || got[0].Second < 590 || got[1].Second < 490 {
		t.Fatalf("the two biggest: %+v", got)
	}
	if got[0].Actor != 0 || got[0].Target != 1 || got[0].Base != NoBase {
		t.Fatalf("Zerg killed more, in the open: %+v", got[0])
	}
}

func TestAQuietGameTellsItsSkirmishes(t *testing.T) {
	d := digest()
	d.Deaths = append(wave(300, 3, 2000, 2200), wave(500, 1, 2000, 2200)...)
	got := UntoldFights(d, testBases, zvp, nil)
	if len(got) != 1 || got[0].Second > 300 {
		t.Fatalf("the skirmish, not the lone death: %+v", got)
	}
	if got := UntoldFights(d, testBases, zvp, fightsElsewhere()); len(got) != 0 {
		t.Fatalf("a game with fights enough needs no skirmish: %+v", got)
	}
}

func TestUnitsThatOnlyDiedInABaseWereAttackingIt(t *testing.T) {
	d := digest()
	for i := range 4 {
		d.Deaths = append(d.Deaths, engine.Death{Frame: f(300 + i), Type: ut(bwgame.UnitTypesZergHydralisk), Owner: 0, KillerOwner: 1, KillerType: ut(bwgame.UnitTypesProtossPhotonCannon), X: 3700, Y: 3600, Reason: uint8(openbw.ReasonDamage)})
	}
	got := UntoldFights(d, testBases, zvp, nil)
	if len(got) != 1 || got[0].Actor != 0 || got[0].Target != 1 || got[0].Base != 2 || len(got[0].Units) != 1 || got[0].Units[0] != ut(bwgame.UnitTypesZergHydralisk) {
		t.Fatalf("the Hydralisks attacked the Protoss main: %+v", got)
	}
}

func TestATownHallFallingUntoldIsToldHoweverLittleElseDies(t *testing.T) {
	d := digest()
	d.Deaths = []engine.Death{{Frame: f(700), Unit: 2, Type: ut(bwgame.UnitTypesProtossNexus), Owner: 1, X: 3700, Y: 3700, Reason: uint8(openbw.ReasonDamage), KillerOwner: 0, KillerType: ut(bwgame.UnitTypesZergHydralisk)}}
	got := UntoldFights(d, testBases, zvp, nil)
	if len(got) != 1 || !got[0].Outcome.TownHall || got[0].Outcome.TownHallSecond != 700 || got[0].Actor != 0 {
		t.Fatalf("the Nexus falling: %+v", got)
	}
}
