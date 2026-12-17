package markers

import (
	"fmt"
	"slices"
)

// SupplyAt is the supply a player had when they placed their nth Subject, as the game's own counter shows it:
// what is in production counts.
type SupplyAt struct {
	Subject string
	Nth     int
	Supply  int
}

type rung struct {
	of       string
	key      string
	label    string
	supplies []SupplyAt
	matchup  []string
	// timings replace the broad opener's, for rungs placed too far from its usual game to share them.
	timings []ExpertEvent
}

func openerRungs() []rung {
	nexus := func(supply int) []SupplyAt { return []SupplyAt{{subjNexus, 1, supply}} }
	cc := func(supply int) []SupplyAt { return []SupplyAt{{subjCommandCenter, 1, supply}} }
	gates := func(first, second int) []SupplyAt {
		return []SupplyAt{{subjGateway, 1, first}, {subjGateway, 2, second}}
	}
	at := func(key, subject string, second int, tol Tolerance) ExpertEvent {
		return ExpertEvent{Key: key, Match: MatchBuild(subject), TargetSecond: second, Tolerance: tol}
	}
	pylon := at("Pylon", subjPylon, 47, Sym(2))
	rungs := []rung{
		{of: "bo_2_gate", key: "bo_9_9_gate", label: "9/9 Gate", supplies: gates(9, 9)},
		{of: "bo_2_gate", key: "bo_10_12_gate", label: "10/12 Gate", supplies: gates(10, 12)},
		// Ladder MMR≥2000, p10/50/90: n=18, Nexus 100/102/104, Gateway 114/116/128.
		{of: "bo_nexus_first", key: "bo_11_nexus", label: "11 Nexus", supplies: nexus(11), timings: []ExpertEvent{
			pylon, at("Nexus", subjNexus, 102, Sym(2)), at("Gateway", subjGateway, 116, Asym(2, 12)),
		}},
		{of: "bo_nexus_first", key: "bo_12_nexus", label: "12 Nexus", supplies: nexus(12)},
		// n=32, Nexus 109/116/123, Gateway 127/133/141.
		{of: "bo_nexus_first", key: "bo_13_nexus", label: "13 Nexus", supplies: nexus(13), timings: []ExpertEvent{
			pylon, at("Nexus", subjNexus, 116, Sym(7)), at("Gateway", subjGateway, 133, Asym(6, 8)),
		}},
		// n=93, Nexus 101/103/106, Forge 114/116/120.
		{of: "bo_nexus_forge", key: "bo_11_nexus_forge", label: "11 Nexus Forge", supplies: nexus(11), timings: []ExpertEvent{
			pylon, at("Nexus", subjNexus, 103, Asym(2, 3)), at("Forge", subjForge, 116, Asym(2, 4)),
		}},
		{of: "bo_nexus_forge", key: "bo_12_nexus_forge", label: "12 Nexus Forge", supplies: nexus(12)},
		// n=20, Nexus 114/118/121, Forge 133/137/149.
		{of: "bo_nexus_forge", key: "bo_13_nexus_forge", label: "13 Nexus Forge", supplies: nexus(13), timings: []ExpertEvent{
			pylon, at("Nexus", subjNexus, 118, Asym(4, 3)), at("Forge", subjForge, 137, Asym(4, 12)),
		}},
		{of: "bo_cc_first", key: "bo_13_cc", label: "13 CC", supplies: cc(13)},
		// n=67, Command Center 119/122/126, Barracks 133/137/141.
		{of: "bo_cc_first", key: "bo_14_cc", label: "14 CC", supplies: cc(14), timings: []ExpertEvent{
			at("Supply Depot", subjSupplyDepot, 55, Sym(2)), at("Command Center", subjCommandCenter, 122, Asym(3, 4)), at("Barracks", subjBarracks, 137, Sym(4)),
		}},
	}
	// Only PvT names this Nexus by supply. Up to 23 most games of a number made the same units first; from 24 on
	// each number mixes several builds, so those keep the broad name.
	for supply := 17; supply <= 23; supply++ {
		rungs = append(rungs, rung{
			of: "bo_gate_core_expand", key: fmt.Sprintf("bo_%d_nexus", supply), label: fmt.Sprintf("%d Nexus", supply),
			supplies: nexus(supply), matchup: []string{"PvT"},
		})
	}
	for _, follow := range []struct{ key, label string }{{"", ""}, {"_fact", " Fact"}, {"_academy", " Academy"}, {"_rax", " Rax"}} {
		for supply := 15; supply <= 20; supply++ {
			rungs = append(rungs, rung{
				of: "bo_t_rax_cc" + follow.key, key: fmt.Sprintf("bo_%d_cc%s", supply, follow.key),
				label: fmt.Sprintf("%d CC%s", supply, follow.label), supplies: cc(supply),
			})
		}
	}
	return rungs
}

// withRungs lists each broad opener's rungs right after it.
func withRungs(ms []Marker) []Marker {
	out := make([]Marker, 0, len(ms))
	rungs := openerRungs()
	for _, m := range ms {
		out = append(out, m)
		for _, r := range rungs {
			if r.of != m.FeatureKey {
				continue
			}
			named := m
			named.Name, named.PatternName, named.FeatureKey = r.label, InitialBuildOrderPatternNamePrefix+r.label, r.key
			named.Rule, named.Refines, named.Supplies = nil, r.of, r.supplies
			if r.matchup != nil {
				named.Matchup = r.matchup
			}
			if r.timings != nil {
				named.Expert, named.OwnTimings = r.timings, true
			}
			pill := &Pill{Label: r.label, IconKey: m.SummaryPlayer.IconKey}
			named.SummaryPlayer, named.GamesList = pill, pill
			out = append(out, named)
		}
	}
	return out
}

func (m *Marker) isRung() bool { return len(m.Supplies) > 0 }

// rungFor is the rung of m the player's supply names, or m itself.
func (m *Marker) rungFor(game OpeningGame) *Marker {
	if game.SupplyAt == nil {
		return m
	}
	for i := range markerList {
		r := &markerList[i]
		if r.isRung() && r.Refines == m.FeatureKey && r.admits(game) && !slices.ContainsFunc(r.Supplies, func(s SupplyAt) bool {
			supply, ok := game.SupplyAt(s.Subject, s.Nth)
			return !ok || supply != s.Supply
		}) {
			return r
		}
	}
	return m
}

// Family is the opener whose progamer games a marker is compared against: the broad one a rung refines.
func (m *Marker) Family() string {
	if m.Refines != "" {
		return m.Refines
	}
	return m.FeatureKey
}

// FamilyKeys is a marker's feature key and those of its rungs.
func FamilyKeys(featureKey string) []string {
	keys := []string{featureKey}
	for i := range markerList {
		if markerList[i].Refines == featureKey {
			keys = append(keys, markerList[i].FeatureKey)
		}
	}
	return keys
}
