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
	var openings []library.Marker
	for i := range r.Players {
		p := &r.Players[i]
		if p.IsObserver() || !seen[int8(p.Slot)] {
			continue
		}
		ordinal := uint8(i)
		inferred[ordinal] = true
		openings = append(openings, playerOpenings(d, r, ordinal)...)
	}
	out := make([]library.Marker, 0, len(r.Markers)+1)
	for _, m := range r.Markers {
		def := markers.ByFeatureKey(library.Features.Name(m.Feature))
		if def != nil && def.IsOpening() && inferred[m.Player] {
			continue
		}
		out = append(out, m)
	}
	return append(out, openings...)
}

func playerOpenings(d *engine.Digest, r *library.Replay, ordinal uint8) []library.Marker {
	made := made(d, int8(r.Players[ordinal].Slot))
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
	})
	out := make([]library.Marker, 0, len(found))
	for _, o := range found {
		out = append(out, library.Marker{
			Feature: library.Features.Intern(o.Marker.FeatureKey),
			Player:  ordinal,
			Sec:     library.ClampU16(o.Second),
			Payload: o.Payload,
		})
	}
	return out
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
