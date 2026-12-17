// Package openers names each player's opening build order from an engine digest: what was really built and
// when, instead of what the commands asked for.
package openers

import (
	"slices"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/cmdenrich"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

// Every opener rule is settled by 10:00, so a game that drifts from the real one after that still names its
// openers right.
const settledBySecond = 600

// maxWalkSeconds is the longest a worker plausibly walks between the order and the building going down.
const maxWalkSeconds = 30

// meantSeconds is how long something is under way before its cancellation stops reading as a mistake, an
// extractor trick or a fake. A Hatchery cancelled later than that was the plan until the opponent stopped it.
const meantSeconds = 20

// supplyUnit is what the engine counts one supply as, so that a Zergling can be half.
const supplyUnit = 2

// Markers are r's markers with the openings re-inferred from the digest, or nil when the digest cannot be
// trusted for them.
func Markers(d *engine.Digest, r *library.Replay) []library.Marker {
	if d.Confidence() == engine.ConfidenceLow && d.TrustedUntil() < engine.FrameAt(settledBySecond) {
		return nil
	}
	seen := map[int8]bool{}
	for _, p := range d.Players {
		seen[p.Slot] = true
	}
	inferred := map[uint8]bool{}
	plans := map[uint8]string{}
	var openings []library.Marker
	for i := range r.Players {
		p := &r.Players[i]
		if p.IsObserver() || !seen[int8(p.Slot)] {
			continue
		}
		ordinal := uint8(i)
		inferred[ordinal] = true
		if markers.Race(p.Race.String()) == markers.RaceZerg {
			plans[ordinal] = zergPlan(d, int8(p.Slot), library.Strings.Name(r.Matchup))
		}
		openings = append(openings, playerOpenings(d, r, ordinal, plans[ordinal])...)
	}
	out := make([]library.Marker, 0, len(r.Markers)+1)
	for _, m := range r.Markers {
		def := markers.ByFeatureKey(library.Features.Name(m.Feature))
		if def != nil && inferred[m.Player] {
			if def.IsOpening() {
				continue
			}
			m.Payload = def.WithPlanCount(m.Payload, plans[m.Player])
		}
		out = append(out, m)
	}
	return append(out, openings...)
}

func playerOpenings(d *engine.Digest, r *library.Replay, ordinal uint8, plan string) []library.Marker {
	slot := int8(r.Players[ordinal].Slot)
	made := made(d, slot)
	found := markers.InferOpenings(made, onCommandClock(made, r, ordinal), markers.OpeningGame{
		Race:       markers.Race(r.Players[ordinal].Race.String()),
		Matchup:    library.Strings.Name(r.Matchup),
		TeamFormat: library.Strings.Name(r.TeamFormat),
		MapKind:    r.MapKind.String(),
		Duration:   int(r.Duration),
		HasEvent: func(eventType string) bool {
			return slices.ContainsFunc(r.Events, func(e library.GameEvent) bool {
				return e.Source == ordinal && library.EventTypes.Name(e.Type) == eventType
			})
		},
		SupplyAt: func(subject string, nth int) (int, bool) { return supplyAt(d, slot, made, subject, nth) },
	})
	out := make([]library.Marker, 0, len(found))
	for _, o := range found {
		out = append(out, library.Marker{
			Feature: library.Features.Intern(o.Marker.FeatureKey),
			Player:  ordinal,
			Sec:     library.ClampU16(o.Second),
			Payload: o.Marker.WithPlan(o.Payload, plan),
		})
	}
	return out
}

// zergPlan reads only what the engine got right, and counts only Hatcheries that were not cancelled.
func zergPlan(d *engine.Digest, slot int8, matchup string) string {
	var plan markers.ZergPlan
	var hatcheries []int
	for _, f := range made(d, slot) {
		if f.Frame >= d.TrustedUntil() {
			break
		}
		plan.Observe(f)
	}
	for _, p := range d.Productions {
		if p.Owner == slot && p.Type == repcmd.UnitIDHatchery && p.Cancel == engine.NoFrame {
			hatcheries = append(hatcheries, engine.Second(p.Start))
		}
	}
	return plan.Name(matchup, hatcheries)
}

func supplyAt(d *engine.Digest, slot int8, made []cmdenrich.EnrichedCommand, subject string, nth int) (int, bool) {
	for _, f := range made {
		if f.Subject != subject {
			continue
		}
		if nth--; nth > 0 {
			continue
		}
		supply, known := 0, false
		for _, s := range d.Economy {
			if s.Frame >= f.Frame {
				break
			}
			if s.Owner == slot {
				supply, known = int(s.SupplyUsed)/supplyUnit, true
			}
		}
		return supply, known
	}
	return 0, false
}

func made(d *engine.Digest, slot int8) []cmdenrich.EnrichedCommand {
	var out []cmdenrich.EnrichedCommand
	for _, pr := range d.Productions {
		if pr.Owner != slot {
			continue
		}
		unit := repcmd.UnitByID(pr.Type)
		if unit == nil || !markers.IsSubjectOfInterest(unit.Name) {
			continue
		}
		if pr.Cancel != engine.NoFrame && pr.Cancel-pr.Start < engine.FrameAt(meantSeconds) {
			continue
		}
		kind := cmdenrich.KindMakeUnit
		if milestones.IsStructure(unit.Name) {
			kind = cmdenrich.KindMakeBuilding
		}
		out = append(out, cmdenrich.EnrichedCommand{
			Kind: kind, Subject: unit.Name, Frame: pr.Start, Second: engine.Second(pr.Start), Count: 1, Exact: true,
		})
	}
	for _, r := range d.Research {
		if r.Owner != slot || r.Cancel != engine.NoFrame {
			continue
		}
		fact := cmdenrich.EnrichedCommand{Frame: r.Start, Second: engine.Second(r.Start), Count: 1, Exact: true}
		if r.Upgrade {
			if u := repcmd.UpgradeByID(r.ID); u != nil {
				fact.Kind, fact.Subject = cmdenrich.KindUpgrade, u.Name
			}
		} else if t := repcmd.TechByID(r.ID); t != nil {
			fact.Kind, fact.Subject = cmdenrich.KindTech, t.Name
		}
		if fact.Subject != "" {
			out = append(out, fact)
		}
	}
	slices.SortStableFunc(out, func(a, b cmdenrich.EnrichedCommand) int { return int(a.Frame - b.Frame) })
	return out
}

// onCommandClock dates each fact by the player's last order for it before it happened. Progamer targets were
// measured on orders, a second or more before the worker gets there, so engine times would all read as late.
func onCommandClock(facts []cmdenrich.EnrichedCommand, r *library.Replay, ordinal uint8) []cmdenrich.EnrichedCommand {
	orders := map[string][]int{}
	for i := range r.Prod.Len() {
		if r.Prod.Player[i] == ordinal {
			name := r.Prod.SubjectName(i)
			orders[name] = append(orders[name], int(r.Prod.Sec[i]))
		}
	}
	out := slices.Clone(facts)
	for i := range out {
		f := &out[i]
		secs := orders[f.Subject]
		after, _ := slices.BinarySearch(secs, f.Second+1)
		if after > 0 && f.Second-secs[after-1] <= maxWalkSeconds {
			f.Second = secs[after-1]
		}
	}
	return out
}
