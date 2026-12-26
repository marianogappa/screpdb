package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func TestBuildingCountsLeaveOutExpansionsAndWhatNoLongerStands(t *testing.T) {
	d := digest()
	hatch, lair, drone := ut(bwgame.UnitTypesZergHatchery), ut(bwgame.UnitTypesZergLair), ut(bwgame.UnitTypesZergDrone)
	gate, none := ut(bwgame.UnitTypesProtossGateway), int32(engine.NoFrame)
	d.Productions = []engine.Production{
		{Owner: 0, Type: hatch, From: drone, Unit: 10, X: 900, Y: 400, Start: f(100), Complete: f(175), Cancel: none},
		{Owner: 0, Type: hatch, From: drone, Unit: 11, X: 2000, Y: 400, Start: f(120), Complete: f(195), Cancel: none},
		{Owner: 0, Type: lair, From: hatch, Unit: 1, X: 300, Y: 300, Start: f(200), Complete: f(280), Cancel: none},
		{Owner: 0, Type: hatch, From: drone, Unit: 12, X: 950, Y: 500, Start: f(300), Complete: f(375), Cancel: none},
		{Owner: 1, Type: gate, Unit: 20, X: 3600, Y: 3600, Start: f(60), Complete: f(100), Cancel: none},
		{Owner: 1, Type: gate, Unit: 21, X: 3500, Y: 3600, Start: f(400), Complete: none, Cancel: f(410)},
		{Owner: 1, Type: gate, Unit: 22, X: 3500, Y: 3600, Start: f(420), Complete: f(460), Cancel: none},
	}
	d.Deaths = []engine.Death{{Frame: f(350), Unit: 20, Type: gate, Owner: 1}}
	got := BuildingCounts(d, testBases, zvp)
	if len(got) != 1 || got[0].Type != hatch || got[0].Count != 4 || got[0].Frame != f(300) || got[0].Until != f(375) {
		t.Fatalf("want only the macro Hatchery, as the 4th: %+v", got)
	}
	d.Deaths = nil
	got = BuildingCounts(d, testBases, zvp)
	if len(got) != 3 || got[1].Count != 2 || got[1].Until != f(410) || got[2].Count != 2 {
		t.Fatalf("want the cancelled Gateway not to count towards the next: %+v", got)
	}
}
