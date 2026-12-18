package markers

import (
	"encoding/json"
	"slices"

	"github.com/marianogappa/screpdb/internal/cmdenrich"
)

const FeatureOpenerUnresolved = "opener_unresolved"

func (m *Marker) IsOpening() bool {
	return m.Kind == KindInitialBuildOrder || m.FeatureKey == FeatureOpenerUnresolved
}

type OpeningGame struct {
	Race       Race
	Matchup    string
	TeamFormat string
	MapKind    string
	Duration   int
	HasEvent   func(eventType string) bool
	// SupplyAt is the supply at the player's nth subject.
	SupplyAt func(subject string, nth int) (int, bool)
}

type Opening struct {
	Marker  *Marker
	Second  int
	Payload json.RawMessage
}

// InferOpenings names a player's opening from the complete, frame-ordered list of what they made, the way
// the streaming detectors name it from commands. ordered is the same list on the clock of the player's
// commands, which is what the Expert targets were measured on.
func InferOpenings(made, ordered []cmdenrich.EnrichedCommand, game OpeningGame) []Opening {
	var out []Opening
	best := TierBackup
	for i := range markerList {
		m := &markerList[i]
		if !m.IsOpening() || m.isRung() || !m.admits(game) {
			continue
		}
		n := len(made)
		if end := slices.IndexFunc(made, func(f cmdenrich.EnrichedCommand) bool { return f.Second > m.RuleDeadline }); end >= 0 {
			n = end
		}
		second, ok := decide(m.Rule, made[:n], game.Duration)
		if !ok {
			continue
		}
		m = m.rungFor(game)
		o := Opening{Marker: m, Second: second}
		modifiers := m.heldModifiers(made[:n], game)
		if len(m.Expert) > 0 || len(modifiers) > 0 {
			if payload, err := EncodeBuildOrderPayload(m.ResolveExpert(ordered[:n]), modifiers); err == nil {
				o.Payload = payload
			}
		}
		if m.Kind == KindInitialBuildOrder {
			best = min(best, m.Tier)
		}
		out = append(out, o)
	}
	return slices.DeleteFunc(out, func(o Opening) bool {
		return o.Marker.Kind == KindInitialBuildOrder && o.Marker.Tier > best
	})
}

func (m *Marker) admits(game OpeningGame) bool {
	return (m.Race == "" || m.Race == game.Race) &&
		MatchupAdmits(m.Matchup, game.Matchup, game.TeamFormat) &&
		(len(m.MapKind) == 0 || slices.Contains(m.MapKind, game.MapKind)) &&
		(m.RequireWorldstateEvent == "" || game.HasEvent(m.RequireWorldstateEvent))
}

func (m *Marker) heldModifiers(facts []cmdenrich.EnrichedCommand, game OpeningGame) []string {
	var out []string
	for _, mod := range m.Modifiers {
		if mod.Rule != nil && mod.Rule.Eval(facts) || mod.WorldstateEvent != "" && game.HasEvent(mod.WorldstateEvent) {
			out = append(out, mod.Name)
		}
	}
	return out
}

func decide(rule Predicate, facts []cmdenrich.EnrichedCommand, duration int) (int, bool) {
	state := rule()
	for _, f := range facts {
		state.Observe(f)
		switch state.Decision(f.Second) {
		case Matched:
			return f.Second, true
		case Rejected:
			return 0, false
		}
	}
	return duration, state.Finalize() == Matched
}
