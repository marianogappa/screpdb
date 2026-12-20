package dashboard

import (
	"slices"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/buildstory"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

// buildingsUntilSecond is as far as the timeline goes, with room for what starts on it to finish.
const buildingsUntilSecond = 480

type workflowMadeBuilding struct {
	Subject string `json:"subject"`
	Second  int64  `json:"second"`
	Done    int64  `json:"done"`
}

// tellBuildStories gives each build order its ranges for this very game, the reasons its items came late, and
// the other buildings made along the way. All of it needs the engine.
func (d *Dashboard) tellBuildStories(detail *workflowGameDetail) {
	dg, rec := d.engineDigest(detail.ReplayID)
	if dg == nil {
		return
	}
	money := rec.MapKind == library.MapKindMoney
	byPlayer := map[int64]*workflowPlayerMilestones{}
	for i := range detail.Milestones {
		byPlayer[detail.Milestones[i].PlayerID] = &detail.Milestones[i]
	}
	for ordinal := range rec.Players {
		p := &rec.Players[ordinal]
		id := library.PlayerID(rec.ID, uint8(ordinal))
		var groups []*workflowMarkerPlayer
		for i := range detail.Markers {
			if detail.Markers[i].PlayerID == id {
				groups = append(groups, &detail.Markers[i])
			}
		}
		if len(groups) == 0 {
			continue
		}
		matchup := ""
		var later []buildstory.Item
		if m := byPlayer[id]; m != nil {
			later = milestoneItems(m.Rows)
			if !money {
				matchup = m.Matchup
			}
		}
		enemies, rival := enemiesOf(rec, p)
		side := buildstory.NewSide(dg, int8(p.Slot), enemies, p.Race.String()[0], rival, money)
		builds := make([]buildstory.Build, len(groups))
		for i, g := range groups {
			bo := markers.ByFeatureKey(g.FeatureKey)
			builds[i] = buildstory.Build{Feature: g.FeatureKey, Family: bo.Family(), OwnSteps: bo.OwnTimings, Steps: eventItems(g.Events)}
		}
		stories := side.Tell(library.Strings.Name(rec.Map), matchup, builds, later)
		made := buildingsMade(dg, int8(p.Slot))
		rush, rushed, hasRush := rushBefore(detail.GameEvents, id, detail.DurationSeconds+1)
		blame := func(t *buildstory.Timing) {
			if t != nil && hasRush && rushed {
				t.Why, t.UsualWhy = rushWhy(t.Why, rush), rushWhy(t.UsualWhy, rush)
			}
		}
		for _, g := range groups {
			story := stories[g.FeatureKey]
			for i := range g.Events {
				g.Events[i].Timing = story.Steps[g.Events[i].Key]
				blame(g.Events[i].Timing)
			}
			for _, t := range story.Later {
				blame(t)
			}
			g.Later, g.Made = story.Later, made
		}
	}
}

func enemiesOf(rec *library.Replay, p *library.Player) ([]int8, byte) {
	var slots []int8
	var race byte
	for i := range rec.Players {
		if o := &rec.Players[i]; !o.IsObserver() && o.Team != p.Team {
			slots = append(slots, int8(o.Slot))
			race = o.Race.String()[0]
		}
	}
	if len(slots) != 1 {
		race = 0
	}
	return slots, race
}

func eventItems(events []workflowMarkerEvent) []buildstory.Item {
	var out []buildstory.Item
	for _, e := range events {
		if !e.Found {
			continue
		}
		i := buildstory.Item{Key: e.Key, Subject: e.Subject, Research: e.Research, Second: int(e.ActualSecond), Lag: e.lag(e.ActualSecond)}
		if !e.NoExpert && !e.Unmeasured {
			i.Pro = &buildstory.Range{Low: int(e.TargetSecond - e.ToleranceEarlySeconds), Mid: int(e.TargetSecond), High: int(e.TargetSecond + e.ToleranceLateSeconds)}
		}
		if e.UsualSecond > 0 {
			i.Usual = &buildstory.Range{Low: int(e.UsualLowSecond), Mid: int(e.UsualSecond), High: int(max(e.UsualHighSecond, e.UsualSecond))}
		}
		out = append(out, i)
	}
	return out
}

func milestoneItems(rows []workflowMilestoneRow) []buildstory.Item {
	var out []buildstory.Item
	for _, r := range rows {
		if r.Reached {
			out = append(out, buildstory.Item{
				Key: r.Key, Subject: r.Subject, Research: r.Kind == "research", Second: int(r.Second), Lag: r.lag(r.Second),
				Pro: r.Pro.story(), Usual: r.Usual.story(),
			})
		}
	}
	return out
}

func (t workflowRealTimes) lag(ordered int64) int {
	if t.PlacedSecond == 0 {
		return 0
	}
	return int(t.PlacedSecond - ordered)
}

func (r *workflowMilestoneRange) story() *buildstory.Range {
	if r == nil {
		return nil
	}
	return &buildstory.Range{Low: int(r.Low), Mid: int(r.Mid), High: int(r.High)}
}

func buildingsMade(dg *engine.Digest, slot int8) []workflowMadeBuilding {
	var out []workflowMadeBuilding
	for _, p := range dg.Productions {
		at := frameSecond(p.Start)
		if p.Owner != slot || !buildstory.IsBuilding(p.Type) || p.Cancel != engine.NoFrame || at <= 0 || at > buildingsUntilSecond {
			continue
		}
		u := repcmd.UnitByID(p.Type)
		if u == nil {
			continue
		}
		b := workflowMadeBuilding{Subject: u.Name, Second: at, Done: at}
		if p.Complete != engine.NoFrame {
			b.Done = frameSecond(p.Complete)
		} else {
			b.Done += int64(buildSecondsOf(u.Name))
		}
		out = append(out, b)
	}
	slices.SortStableFunc(out, func(a, b workflowMadeBuilding) int { return int(a.Second - b.Second) })
	return out
}

// rushLossSeconds is how far from a rush's second the first loss of a late step may be and still be the rush's.
// The event is dated when the rush was seen, which can come after the first workers fell.
const rushLossSeconds = 90

// rushWhy tells losses the player suffered to a rush they faced as that rush, keeping what was lost under it.
func rushWhy(why *buildstory.Why, rush workflowGameEvent) *buildstory.Why {
	if why == nil || why.Kind != "lost" || len(why.Events) == 0 || abs64(int64(why.Events[0].Second)-rush.Second) > rushLossSeconds {
		return why
	}
	unit := milestones.RushUnit(rush.Type)
	at := int(rush.Second)
	head := buildstory.Event{Kind: "rush", Word: rush.Type, Second: at, Done: at, End: at, Units: []buildstory.Count{{Name: unit}}}
	return &buildstory.Why{Kind: "rush", Unit: unit, Word: rush.Type, Events: append([]buildstory.Event{head}, why.Events...)}
}

func abs64(n int64) int64 { return max(n, -n) }
