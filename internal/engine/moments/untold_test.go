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

func TestUntoldFightsAreTheWavesNoEventTells(t *testing.T) {
	d := digest()
	d.Deaths = append(append(wave(400, 15, 3700, 3600), wave(500, 3, 3700, 3600)...), wave(600, 15, 3700, 3600)...)
	told := []Told{{From: 400, To: 416, Region: Region{X: 3000, Y: 3000, W: 1000, H: 1000}}}
	got := UntoldFights(d, testBases, zvp, told)
	if len(got) != 1 {
		t.Fatalf("only the second big wave is untold: %+v", got)
	}
	e := got[0]
	if e.Type != "attack" || e.Actor != 0 || e.Target != 1 || e.Base != 2 || e.Second < 590 || e.Second > 600 || e.Outcome.KilledUnits != 10 {
		t.Fatalf("the wave on the Protoss main: %+v", e)
	}
	if got := UntoldFights(d, testBases, zvp, nil); len(got) != 2 {
		t.Fatalf("with nothing told both waves are: %+v", got)
	}
}

func TestAnUntoldFightInTheOpenIsTheWinnersAndAGameTellsItsBiggest(t *testing.T) {
	d := digest()
	for i := range 4 {
		d.Deaths = append(d.Deaths, wave(300+100*i, 12+3*i, 2000, 2200)...)
	}
	got := UntoldFights(d, testBases, zvp, nil)
	if len(got) != untoldMost || got[0].Second < 590 || got[1].Second < 490 {
		t.Fatalf("the two biggest: %+v", got)
	}
	if got[0].Actor != 0 || got[0].Target != 1 || got[0].Base != NoBase {
		t.Fatalf("Zerg killed more, in the open: %+v", got[0])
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
