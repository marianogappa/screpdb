package dashboard

import (
	"slices"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

const (
	// orderLeadSeconds forgives the rounding that can date an order just after what it made.
	orderLeadSeconds = 2
	// orderWalkSeconds is the longest a worker plausibly walks from the order to the building going down.
	// Nothing made by then means the order came to nothing and a later one made it.
	orderWalkSeconds = 30
	// mistakeSeconds matches the openers: cancelled sooner than that, it was never meant.
	mistakeSeconds = 20
)

type madeThing struct {
	subject     string
	start, done int64
	used        bool
}

// realTimes are the things one player really made, by the engine, for dating what the commands only ordered.
// The engine can stray from the real game late on, so nothing ordered after until is redated.
type realTimes struct {
	made  []madeThing
	until int64
}

func (d *Dashboard) realTimesByPlayer(replayID int64) map[int64]*realTimes {
	dg, rec := d.engineDigest(replayID)
	if dg == nil {
		return nil
	}
	playerBySlot := map[int8]int64{}
	out := map[int64]*realTimes{}
	for ordinal, p := range rec.Players {
		id := library.PlayerID(rec.ID, uint8(ordinal))
		playerBySlot[int8(p.Slot)] = id
		out[id] = &realTimes{until: frameSecond(dg.TrustedUntil())}
	}
	add := func(owner int8, name string, start, complete, cancel int32) {
		id, ok := playerBySlot[owner]
		if !ok || name == "" || cancel != engine.NoFrame && cancel-start < engine.FrameAt(mistakeSeconds) {
			return
		}
		made := madeThing{subject: canonicalBuilding(name), start: frameSecond(start)}
		if complete != engine.NoFrame {
			made.done = frameSecond(complete)
		}
		out[id].made = append(out[id].made, made)
	}
	for _, p := range dg.Productions {
		if u := repcmd.UnitByID(p.Type); u != nil {
			add(p.Owner, u.Name, p.Start, p.Complete, p.Cancel)
		}
	}
	for _, r := range dg.Research {
		if r.Upgrade {
			if u := repcmd.UpgradeByID(r.ID); u != nil {
				add(r.Owner, u.Name, r.Start, r.Complete, r.Cancel)
			}
		} else if t := repcmd.TechByID(r.ID); t != nil {
			add(r.Owner, t.Name, r.Start, r.Complete, r.Cancel)
		}
	}
	return out
}

func canonicalBuilding(name string) string {
	if canonical, ok := screpBuildingNames[name]; ok {
		return canonical
	}
	return name
}

// take finds what an order for subject at ordered really made, and uses it up so that two orders never
// share one building. phantom says that order came to nothing and a later one made it.
func (r *realTimes) take(subject string, ordered int64) (made madeThing, phantom, ok bool) {
	best := -1
	for i := range r.made {
		if r.made[i].used || r.made[i].subject != canonicalBuilding(subject) || r.made[i].start < ordered-orderLeadSeconds {
			continue
		}
		if best < 0 || r.made[i].start < r.made[best].start {
			best = i
		}
	}
	if best < 0 {
		return madeThing{}, false, false
	}
	r.made[best].used = true
	return r.made[best], r.made[best].start > ordered+orderWalkSeconds, true
}

func (r *realTimes) date(reached bool, subject string, ordered int64) (bool, int64, int64, int64) {
	if !reached || r == nil || ordered > r.until-orderWalkSeconds {
		return reached, ordered, 0, 0
	}
	made, phantom, ok := r.take(subject, ordered)
	if !ok {
		return false, 0, 0, 0
	}
	if phantom {
		ordered = made.start
	}
	return true, ordered, made.start, made.done
}

func (r *realTimes) dateEvents(events []workflowMarkerEvent) {
	if r == nil {
		return
	}
	fresh := &realTimes{made: slices.Clone(r.made), until: r.until}
	for i := range events {
		e := &events[i]
		e.Found, e.ActualSecond, e.PlacedSecond, e.DoneSecond = fresh.date(e.Found, e.Subject, e.ActualSecond)
	}
}
