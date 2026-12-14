package engine

import (
	"testing"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

func burrowedLurker(order bwgame.Orders) openbw.Unit {
	return openbw.Unit{ID: 77, Type: lurkerType, Owner: 1, X: 1000, Y: 1000, Burrowed: true, Completed: true, Order: openbw.Order(order)}
}

func TestLurkerHoldIsKeptOnlyWhenAnEnemyWalksIntoReach(t *testing.T) {
	marine := openbw.Unit{ID: 5, Owner: 0, X: 1100, Y: 1000, Completed: true}
	farMarine := openbw.Unit{ID: 6, Owner: 0, X: 1600, Y: 1000, Completed: true}
	p := &passState{d: &Digest{}}
	p.trackLurkerHolds(24, []openbw.Unit{burrowedLurker(bwgame.OrdersHoldPosition)}, []openbw.Unit{farMarine})
	p.trackLurkerHolds(48, []openbw.Unit{burrowedLurker(bwgame.OrdersHoldPosition)}, []openbw.Unit{marine})
	p.trackLurkerHolds(72, []openbw.Unit{burrowedLurker(bwgame.OrdersHoldPosition)}, []openbw.Unit{marine})
	p.trackLurkerHolds(96, []openbw.Unit{burrowedLurker(bwgame.OrdersAttackFixedRange)}, []openbw.Unit{marine})
	unwatched := burrowedLurker(bwgame.OrdersMoveToAttack)
	unwatched.ID = 78
	p.trackLurkerHolds(120, []openbw.Unit{unwatched}, []openbw.Unit{farMarine})
	p.d.LastFrame = 200
	p.finishLurkerHolds()
	want := LurkerHold{Lurker: 77, Owner: 1, X: 1000, Y: 1000, Start: 24, End: 96, Method: HoldByHoldPosition, Exposed: 3, Released: true}
	if len(p.d.LurkerHolds) != 1 || p.d.LurkerHolds[0] != want {
		t.Fatalf("holds = %+v, want only %+v", p.d.LurkerHolds, want)
	}
}

func TestLurkerHoldEndingInDeathOrUnburrowIsNotARelease(t *testing.T) {
	marine := openbw.Unit{ID: 5, Owner: 0, X: 1100, Y: 1000, Completed: true}
	p := &passState{d: &Digest{}}
	p.trackLurkerHolds(24, []openbw.Unit{burrowedLurker(bwgame.OrdersMoveToAttack)}, []openbw.Unit{marine})
	p.trackLurkerHolds(48, nil, []openbw.Unit{marine})
	other := burrowedLurker(bwgame.OrdersHoldPosition)
	other.ID = 78
	p.trackLurkerHolds(72, []openbw.Unit{other}, []openbw.Unit{marine})
	other.Order = openbw.Order(bwgame.OrdersUnburrowing)
	p.trackLurkerHolds(96, []openbw.Unit{other}, []openbw.Unit{marine})
	p.finishLurkerHolds()
	if len(p.d.LurkerHolds) != 2 {
		t.Fatalf("holds = %+v", p.d.LurkerHolds)
	}
	for _, h := range p.d.LurkerHolds {
		if h.Released {
			t.Fatalf("%+v counted as released", h)
		}
	}
	if p.d.LurkerHolds[0].Method != HoldByAttackOrder || p.d.LurkerHolds[0].End != 48 {
		t.Fatalf("dead Lurker's hold = %+v", p.d.LurkerHolds[0])
	}
}
