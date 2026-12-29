package dashboard

import (
	"image"
	"slices"

	"github.com/marianogappa/openbw-go/bwgame"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
)

const (
	// actionLullSeconds without a kill ends an event's action: a drop that has finished its killing.
	actionLullSeconds = 15
	actionMostSeconds = 150
)

// actionFighters are the events whose action is one kind of unit's alone.
var actionFighters = map[string][]uint16{
	"muta_arrival": {uint16(bwgame.UnitTypesZergMutalisk)},
	"muta_flock":   {uint16(bwgame.UnitTypesZergMutalisk)},
}

// actionEndSecond is when the killing an event started stops: the last death in its region, at the actor's
// hands or the actor's own, before a lull. A drop's or a fight's event marks its start; its town hall may
// fall a minute later.
// With fighters, only what those unit types kill and how they die is the action: a Mutalisk harass is over
// when the Mutalisks are, whatever else dies nearby.
func actionEndSecond(dg *engine.Digest, actor int8, region moments.Region, start int, fighters []uint16) int {
	area := image.Rect(int(region.X), int(region.Y), int(region.X+region.W), int(region.Y+region.H))
	from := engine.FrameAt(start)
	lull := engine.FrameAt(actionLullSeconds) - engine.FrameAt(0)
	until := engine.FrameAt(start + actionMostSeconds)
	last := from
	for _, x := range dg.Deaths {
		if x.Frame < from {
			continue
		}
		if x.Frame > until || x.Frame-last > lull {
			break
		}
		if len(fighters) > 0 && !(x.Owner == actor && slices.Contains(fighters, x.Type)) && !(x.KillerOwner == actor && slices.Contains(fighters, x.KillerType)) {
			continue
		}
		if (x.Owner == actor || x.KillerOwner == actor) && x.Owner != x.KillerOwner && image.Pt(int(x.X), int(x.Y)).In(area) {
			last = x.Frame
		}
	}
	return engine.Second(last)
}
