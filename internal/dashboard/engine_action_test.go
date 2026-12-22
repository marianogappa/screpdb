package dashboard

import (
	"testing"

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
	if got := actionEndSecond(dg, 0, region, 100); got != 115 {
		t.Fatalf("action end %d, want 115", got)
	}
	if got := actionEndSecond(dg, 0, region, 130); got != 130 {
		t.Fatalf("no kills: action end %d, want 130", got)
	}
}
