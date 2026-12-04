package engine

import (
	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

// SightedTypes are the unit types whose first sighting by each other player a digest records.
var SightedTypes = map[openbw.UnitType]bool{
	openbw.UnitType(bwgame.UnitTypesProtossStargate):    true,
	openbw.UnitType(bwgame.UnitTypesProtossFleetBeacon): true,
	openbw.UnitType(bwgame.UnitTypesProtossCarrier):     true,
}

// neverUpdated is a new sprite's visibility before the engine first computes it: every player, which
// would date every sighting to the unit's creation.
const neverUpdated = -1

type sightingKey struct {
	viewer int8
	unit   openbw.UnitID
}

type visionState struct {
	done      map[sightingKey]bool
	last, now map[sightingKey]int32
}

func (p *passState) watchSightings(u openbw.Unit, frame int32) {
	if !SightedTypes[u.Type] || u.Hallucination || u.Owner > maxPlayerSlot {
		return
	}
	raw := p.g.Engine().Engine()
	bu := raw.UnitByID(bwgame.NewUnitID(uint(u.ID.Index()), u.ID.Generation()))
	if bu == nil || bu.Sprite == nil || bu.Sprite.Flags&bwgame.SpriteFlagHidden != 0 || bu.Sprite.VisibilityFlags == neverUpdated {
		return
	}
	v := &p.vision
	if v.done == nil {
		v.done, v.last, v.now = map[sightingKey]bool{}, map[sightingKey]int32{}, map[sightingKey]int32{}
	}
	for _, viewer := range p.slots {
		if viewer == u.Owner || bu.Sprite.VisibilityFlags&(1<<viewer) == 0 {
			continue
		}
		k := sightingKey{viewer, u.ID}
		if v.done[k] {
			continue
		}
		if since, ok := v.last[k]; ok {
			v.done[k] = true
			p.d.Sightings = append(p.d.Sightings, Sighting{Frame: since, Viewer: viewer, Unit: uint32(u.ID), Type: uint16(u.Type)})
			continue
		}
		v.now[k] = frame
	}
}

// endSightingTick keeps a unit sighted only when it stays in vision for two ticks in a row, so a sprite
// whose visibility the engine has not settled yet does not count.
func (v *visionState) endSightingTick() {
	if v.done == nil {
		return
	}
	v.last, v.now = v.now, v.last
	clear(v.now)
}
