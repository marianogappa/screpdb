package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

var terranMain = []Base{{Kind: BaseStart, X: 300, Y: 300, Polygon: [][2]int32{{0, 0}, {1000, 0}, {1000, 1000}, {0, 1000}}}}

func mutaDigest(mutaAt [2]int32, mutaSec int, kills bool) *engine.Digest {
	d := &engine.Digest{
		EngineVersion: engine.EngineVersion,
		LastFrame:     f(900),
		Players:       []engine.Player{{Slot: 0}, {Slot: 1}},
		Initial: []engine.InitialUnit{
			{Unit: 1, Type: ut(bwgame.UnitTypesTerranCommandCenter), Owner: 0, X: 300, Y: 300},
			{Unit: 2, Type: ut(bwgame.UnitTypesZergHatchery), Owner: 1, X: 3700, Y: 3700},
		},
		Drift: engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
		Productions: []engine.Production{
			{Owner: 1, Type: mutaType, Unit: 50, X: 3600, Y: 3600, Start: f(270), Complete: f(300), Cancel: engine.NoFrame},
		},
	}
	cell := func(p int32) int32 { return p / engine.ArmyCellPixels }
	d.Army = []engine.ArmySnapshot{
		{Frame: f(310), Units: []engine.ArmyUnit{{Owner: 1, Type: mutaType, ID: 50, X: cell(3600), Y: cell(3600)}}},
		{Frame: f(mutaSec), Units: []engine.ArmyUnit{{Owner: 1, Type: mutaType, ID: 50, X: cell(mutaAt[0]), Y: cell(mutaAt[1])}}},
	}
	if kills {
		d.Deaths = []engine.Death{{Frame: f(mutaSec - 5), Unit: 70, Type: ut(bwgame.UnitTypesTerranMarine), Owner: 0, X: mutaAt[0], Y: mutaAt[1], KillerType: mutaType, KillerOwner: 1}}
	}
	return d
}

func TestMutasArriveAnywhereInsideTheTerransBase(t *testing.T) {
	farFromTheCommandCenter := [2]int32{850, 850}
	w := DetectMutaWave(mutaDigest(farFromTheCommandCenter, 400, false), terranMain, 1, 0)
	if w.Arrival == engine.NoFrame || w.Arrival > f(400) || w.Arrival <= f(310) {
		t.Fatalf("arrival = %d, want the entry into the main before %d", w.Arrival, f(400))
	}
}

func TestAMutaliskKillInsideTheBaseIsAnArrival(t *testing.T) {
	w := DetectMutaWave(mutaDigest([2]int32{850, 850}, 400, true), terranMain, 1, 0)
	if w.Arrival != f(395) {
		t.Fatalf("arrival = %d, want the kill at %d", w.Arrival, f(395))
	}
}

func TestMutasOutsideTheBaseHaveNotArrived(t *testing.T) {
	justOutside := [2]int32{1300, 1300}
	if w := DetectMutaWave(mutaDigest(justOutside, 400, true), terranMain, 1, 0); w.Arrival != engine.NoFrame {
		t.Fatalf("arrival = %d, want none", w.Arrival)
	}
}
