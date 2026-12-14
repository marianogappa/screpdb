package engine

import (
	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

const (
	// HoldByHoldPosition is a burrowed Lurker on Hold Position: the engine never lets it acquire a target.
	HoldByHoldPosition uint8 = iota
	// HoldByAttackOrder is a burrowed Lurker ordered to attack a spot or a unit beyond its reach: it cannot walk
	// there, so it waits on that order and ignores what walks up to it.
	HoldByAttackOrder
)

// lurkerReach is a Lurker's 6-tile range, measured centre to centre against a unit of average size.
const lurkerReach = 6*32 + 16

var (
	lurkerType      = openbw.UnitType(bwgame.UnitTypesZergLurker)
	holdOrder       = openbw.Order(bwgame.OrdersHoldPosition)
	moveAttackOrder = openbw.Order(bwgame.OrdersMoveToAttack)
	unburrowOrder   = openbw.Order(bwgame.OrdersUnburrowing)
)

type lurkerHolds struct {
	open map[openbw.UnitID]int
	seen map[openbw.UnitID]bool
}

func holdMethod(u openbw.Unit) (uint8, bool) {
	if u.Type != lurkerType || !u.Burrowed {
		return 0, false
	}
	switch u.Order {
	case holdOrder:
		return HoldByHoldPosition, true
	case moveAttackOrder:
		return HoldByAttackOrder, true
	}
	return 0, false
}

// trackLurkerHolds follows every burrowed Lurker holding fire, counting the seconds an enemy ground unit it
// could shoot stood in its reach. A hold nobody walked into is not kept.
func (p *passState) trackLurkerHolds(frame int32, lurkers, targets []openbw.Unit) {
	h := &p.holds
	if h.open == nil {
		h.open, h.seen = map[openbw.UnitID]int{}, map[openbw.UnitID]bool{}
	}
	clear(h.seen)
	for _, l := range lurkers {
		h.seen[l.ID] = true
		method, held := holdMethod(l)
		i, open := h.open[l.ID]
		switch {
		case held && !open:
			p.d.LurkerHolds = append(p.d.LurkerHolds, LurkerHold{Lurker: uint32(l.ID), Owner: l.Owner, X: l.X, Y: l.Y, Start: frame, End: NoFrame, Method: method})
			i = len(p.d.LurkerHolds) - 1
			h.open[l.ID] = i
		case !held && !open:
			continue
		}
		if enemyInReach(l, targets) {
			p.d.LurkerHolds[i].Exposed++
		}
		if !held {
			p.closeHold(l.ID, frame, l.Burrowed && l.Order != unburrowOrder)
		}
	}
	for id := range h.open {
		if !h.seen[id] {
			p.closeHold(id, frame, false)
		}
	}
}

func (p *passState) closeHold(id openbw.UnitID, frame int32, released bool) {
	i := p.holds.open[id]
	delete(p.holds.open, id)
	p.d.LurkerHolds[i].End, p.d.LurkerHolds[i].Released = frame, released
}

// finishLurkerHolds closes the holds the game ended on and drops those no enemy walked into.
func (p *passState) finishLurkerHolds() {
	for id := range p.holds.open {
		p.closeHold(id, p.d.LastFrame, false)
	}
	kept := p.d.LurkerHolds[:0]
	for _, x := range p.d.LurkerHolds {
		if x.Exposed > 0 {
			kept = append(kept, x)
		}
	}
	p.d.LurkerHolds = kept
}

func enemyInReach(l openbw.Unit, targets []openbw.Unit) bool {
	for _, t := range targets {
		if t.Owner == l.Owner {
			continue
		}
		dx, dy := t.X-l.X, t.Y-l.Y
		if dx*dx+dy*dy <= lurkerReach*lurkerReach {
			return true
		}
	}
	return false
}

// lurkerTarget is a unit a Lurker could shoot: on the ground, in plain sight and not a building.
func lurkerTarget(u openbw.Unit, info openbw.UnitTypeInfo) bool {
	return !info.Flyer && !info.Building && !u.Burrowed && !u.Cloaked && u.Completed && !u.Loaded && !u.Hallucination
}
