package dashboard

import (
	"image"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
)

const (
	// actionLullSeconds without a kill ends an event's action: a drop that has finished its killing.
	actionLullSeconds = 15
	actionMostSeconds = 150
)

// actionEndSecond is when the killing an event started stops: the last death in its region, at the actor's
// hands or the actor's own, before a lull. A drop's or a fight's event marks its start; its town hall may
// fall a minute later.
func actionEndSecond(dg *engine.Digest, actor int8, region moments.Region, start int) int {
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
		if (x.Owner == actor || x.KillerOwner == actor) && x.Owner != x.KillerOwner && image.Pt(int(x.X), int(x.Y)).In(area) {
			last = x.Frame
		}
	}
	return engine.Second(last)
}
