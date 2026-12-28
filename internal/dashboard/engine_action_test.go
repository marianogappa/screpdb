package dashboard

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
)

func TestActionEndSecondRunsUntilTheKillingInTheRegionStops(t *testing.T) {
	death := func(second int, owner, killer int8, x int32) engine.Death {
		return engine.Death{Frame: engine.FrameAt(second), Owner: owner, KillerOwner: killer, X: x, Y: 100}
	}
	dg := &engine.Digest{Deaths: []engine.Death{
		death(90, 1, 0, 100),
		death(101, 1, 0, 100),
		death(110, 1, 1, 100),
		death(112, 2, 3, 100),
		death(114, 1, 0, 5000),
		death(115, 0, 1, 120),
		death(160, 1, 0, 100),
	}}
	region := moments.Region{X: 0, Y: 0, W: 1000, H: 1000}
	if got := actionEndSecond(dg, 0, region, 100, nil); got != 115 {
		t.Fatalf("action end %d, want 115", got)
	}
	if got := actionEndSecond(dg, 0, region, 130, nil); got != 130 {
		t.Fatalf("no kills: action end %d, want 130", got)
	}
}

func TestAMutaliskHarassEndsWithItsMutalisks(t *testing.T) {
	muta, overlord, marine := uint16(bwgame.UnitTypesZergMutalisk), uint16(bwgame.UnitTypesZergOverlord), uint16(bwgame.UnitTypesTerranMarine)
	death := func(second int, owner, killer int8, unit, by uint16) engine.Death {
		return engine.Death{Frame: engine.FrameAt(second), Owner: owner, KillerOwner: killer, Type: unit, KillerType: by, X: 100, Y: 100}
	}
	dg := &engine.Digest{Deaths: []engine.Death{
		death(101, 1, 0, marine, muta),
		death(104, 0, 1, muta, marine),
		death(112, 0, 1, overlord, marine),
		death(120, 0, 1, overlord, marine),
	}}
	region := moments.Region{X: 0, Y: 0, W: 1000, H: 1000}
	if got := actionEndSecond(dg, 0, region, 100, actionFighters["muta_arrival"]); got != 104 {
		t.Fatalf("action end %d, want 104, when the last Mutalisk died", got)
	}
}
