package moments

import "github.com/marianogappa/screpdb/internal/engine"

// CancelledResearch is an upgrade or a tech that was under way and never finished: its player cancelled it, or, with
// Destroyed, the building doing it fell.
type CancelledResearch struct {
	Owner     int8
	Upgrade   bool
	ID        uint8
	Level     int32
	X, Y      int32
	Start     int32
	Frame     int32
	Destroyed bool
}

// misclick is how soon after starting a cancel is a slip of the hand rather than a change of mind, in seconds.
const misclick = 2

// CancelledResearches lists the research players lost or cancelled while still in the game, in order, and where the
// building doing it stood.
func CancelledResearches(d *engine.Digest) []CancelledResearch {
	g := newGame(d, nil, nil)
	fell := map[uint32][]int32{}
	for _, x := range d.Deaths {
		fell[x.Unit] = append(fell[x.Unit], x.Frame)
	}
	left := map[int8]int32{}
	for _, o := range d.Outcomes {
		if f, seen := left[o.Owner]; o.Kind != engine.OutcomeWon && (!seen || o.Frame < f) {
			left[o.Owner] = o.Frame
		}
	}
	stood := map[uint32]engine.Production{}
	for _, pr := range d.Productions {
		stood[pr.Unit] = pr
	}
	var out []CancelledResearch
	for _, r := range d.Research {
		if r.Complete != engine.NoFrame {
			continue
		}
		at, destroyed := r.Cancel, false
		for _, f := range fell[r.Producer] {
			if f >= r.Start && (at == engine.NoFrame || f <= at+1) {
				at, destroyed = f, true
				break
			}
		}
		if at == engine.NoFrame || second(at) >= g.trusted || (!destroyed && second(at)-second(r.Start) < misclick) {
			continue
		}
		if f, gone := left[r.Owner]; gone && at >= f {
			continue
		}
		b, known := stood[r.Producer]
		if !known {
			continue
		}
		out = append(out, CancelledResearch{X: b.X, Y: b.Y, Owner: r.Owner, Upgrade: r.Upgrade, ID: r.ID, Level: r.Level, Start: r.Start, Frame: at, Destroyed: destroyed})
	}
	return out
}
