package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func TestHydraTimingsFaceoffsCountOnlyWhatStandsAtTheFront(t *testing.T) {
	d := digest()
	front := func(x, y int32) bool { return x > 3000 }
	at := func(x int32) (int32, int32) { return x / engine.ArmyCellPixels, 0 }
	d.Productions = []engine.Production{
		{Owner: 0, Type: hydraDen, Unit: 1, Start: f(200), Complete: f(225), Cancel: engine.NoFrame},
		{Owner: 0, Type: hydralisk, Unit: 2, Start: f(240), Complete: f(258), Cancel: engine.NoFrame},
		{Owner: 0, Type: hydralisk, Unit: 3, Start: f(400), Complete: f(418), Cancel: engine.NoFrame},
		{Owner: 1, Type: photonCannon, Unit: 4, X: 3500, Start: f(150), Complete: f(175), Cancel: engine.NoFrame},
		{Owner: 1, Type: photonCannon, Unit: 5, X: 100, Start: f(150), Complete: f(175), Cancel: engine.NoFrame},
		{Owner: 1, Type: photonCannon, Unit: 6, X: 3500, Start: f(160), Complete: engine.NoFrame, Cancel: f(170)},
		{Owner: 1, Type: zealot, Unit: 7, Start: f(100), Complete: f(125), Cancel: engine.NoFrame},
		{Owner: 1, Type: zealot, Unit: 9, Start: f(100), Complete: f(125), Cancel: engine.NoFrame},
		{Owner: 1, Type: dragoon, Unit: 8, Start: f(500), Complete: f(530), Cancel: engine.NoFrame},
	}
	x1, y1 := at(3500)
	x2, y2 := at(200)
	d.Army = []engine.ArmySnapshot{{Frame: f(360), Units: []engine.ArmyUnit{
		{ID: 2, Owner: 0, Type: hydralisk, X: x1, Y: y1},
		{ID: 3, Owner: 0, Type: hydralisk, X: x2, Y: y2},
		{ID: 7, Owner: 1, Type: zealot, X: x1, Y: y1},
		{ID: 9, Owner: 1, Type: zealot, X: x2, Y: y2},
	}}, {Frame: f(380), Units: []engine.ArmyUnit{
		{ID: 2, Owner: 0, Type: hydralisk, X: x1, Y: y1},
		{ID: 3, Owner: 0, Type: hydralisk, X: x1, Y: y1},
	}}}
	d.Research = []engine.Research{
		{Owner: 0, Upgrade: true, ID: uint8(bwgame.UpgradeTypesGroovedSpines), Start: f(260), Complete: f(400), Cancel: engine.NoFrame},
		{Owner: 1, Upgrade: true, ID: uint8(bwgame.UpgradeTypesGroovedSpines), Start: f(260), Complete: f(400), Cancel: engine.NoFrame},
	}
	deaths := []engine.Death{
		{Frame: f(370), Unit: 4, Type: photonCannon, Owner: 1, KillerOwner: 0},
		{Frame: f(371), Unit: 2, Type: hydralisk, Owner: 0, KillerOwner: 1},
		{Frame: f(372), Unit: 7, Type: zealot, Owner: 1, KillerOwner: 0},
	}
	h := newGame(d, testBases, zvp).hydraTimings(0, 1, front, 360, 360, 420, deaths)

	if got := len(h.Builds[hydralisk]); got != 2 {
		t.Fatalf("hydralisks: %d, want both started before the fight ended", got)
	}
	if got := len(h.Builds[photonCannon]); got != 2 {
		t.Fatalf("cannons: %d, want every uncancelled one wherever it was built", got)
	}
	if _, ok := h.Builds[dragoon]; ok {
		t.Fatal("a Dragoon started after the fight is not part of it")
	}
	if got := h.Upgrades[uint8(bwgame.UpgradeTypesGroovedSpines)]; len(got) != 1 {
		t.Fatalf("Grooved Spines: %+v, want only the Zerg's", got)
	}
	if c := h.Committed; c.Zerg[hydralisk] != 2 || c.Protoss[zealot] != 1 {
		t.Fatalf("committed %+v, want each unit at the front once over the fight", c)
	}
	if a := h.AtPeak; len(a.Zerg) != 1 || a.Zerg[hydralisk] != 1 || len(a.Protoss) != 2 || a.Protoss[photonCannon] != 1 || a.Protoss[zealot] != 1 {
		t.Fatalf("at peak %+v, want only what stood at the front", a)
	}
	if h.Killed[photonCannon] != 1 || h.Killed[zealot] != 1 || h.Lost[hydralisk] != 1 {
		t.Fatalf("killed %v lost %v", h.Killed, h.Lost)
	}
}
