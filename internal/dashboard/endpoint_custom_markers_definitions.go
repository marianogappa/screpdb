package dashboard

import (
	"encoding/json"
	"net/http"

	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

// markerDefinition is the JSON shape the frontend consumes. Mirrors markers.Marker
// minus the Rule/Custom/Expert fields which are backend-only behaviour.
type markerDefinition struct {
	FeatureKey    string        `json:"feature_key"`
	Name          string        `json:"name"`
	Kind          string        `json:"kind"`
	Race          string        `json:"race,omitempty"`
	Matchup       []string      `json:"matchup,omitempty"`
	MapKind       []string      `json:"map_kind,omitempty"`
	SummaryPlayer *markers.Pill `json:"summary_player,omitempty"`
	SummaryReplay *markers.Pill `json:"summary_replay,omitempty"`
	GamesList     *markers.Pill `json:"games_list,omitempty"`
	EventsList    *markers.Pill `json:"events_list,omitempty"`
	// Curated is true when the detection should NOT be flagged "beta" — either a
	// human verified it against a real replay (a tier-1 premise in
	// GOLDEN_TIERS.md) or it is beta-exempt (a deterministic measurement like
	// hotkey usage that can't be human-checked). When false the frontend flags
	// the detection as "beta".
	Curated bool `json:"curated"`
	// WholeGame marks a measurement over the whole game, like never upgrading, which has no moment to show.
	WholeGame bool `json:"whole_game,omitempty"`
}

// wholeGameMarkers are the markers that measure a whole game rather than spot a moment in it.
var wholeGameMarkers = map[string]bool{
	"never_researched": true, "never_upgraded": true, "never_used_hotkeys": true, "viewport_multitasking": true,
}

// gameEventFeature covers the game-event-only featuring chips (cannon_rush,
// bunker_rush, zergling_rush, mind_control) that aren't markers but still need
// a frontend-renderable entry in the Featuring strip.
//
// IconKeys (multi-icon) wins over IconKey when both are populated — mirrors
// the marker-filter chip layout so subtype pills (cliff drop) can
// surface a shuttle + payload-unit pair like the games-list filter row.
type gameEventFeature struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	IconKey  string   `json:"icon_key,omitempty"`
	IconKeys []string `json:"icon_keys,omitempty"`
}

type markersDefinitionsResponse struct {
	Markers           map[string]markerDefinition `json:"markers"`
	FeaturingOrder    []string                    `json:"featuring_order"`
	GameEventFeatures []gameEventFeature          `json:"game_event_features"`
}

// staticGameEventFeatures enumerates the featuring-chip entries the FE needs
// for narrative game_events that aren't markers. These still live in
// replay_events (event_kind='game_event') and share the featuring-strip UI
// surface with markers.
var staticGameEventFeatures = []gameEventFeature{
	{Key: "cannon_rush", Label: "Cannon rush", IconKey: "photoncannon"},
	{Key: "bunker_rush", Label: "Bunker rush", IconKey: "bunker"},
	{Key: "zergling_rush", Label: "Zergling rush", IconKey: "zergling"},
	{Key: "proxy_gate", Label: "Proxy gateway", IconKey: "gateway"},
	{Key: "proxy_rax", Label: "Proxy barracks", IconKey: "barracks"},
	{Key: "proxy_factory", Label: "Proxy factory", IconKey: "factory"},
	{Key: "proxy_starport", Label: "Proxy starport", IconKey: "starport"},
	{Key: "drop", Label: "Drop", IconKey: "shuttle"},
	{Key: "reaver_drop", Label: "Reaver drop", IconKey: "reaver"},
	{Key: "dt_drop", Label: "DT drop", IconKey: "darktemplar"},
	{Key: "ht_drop", Label: "HT drop", IconKey: "hightemplar"},
	{Key: "lurker_drop", Label: "Lurker drop", IconKey: "lurker"},
	{Key: "mind_control", Label: "Mind control", IconKey: "darkarchon"},
}

// staticFeaturingOrder fixes the display order of featuring chips. Mixes game-
// event-only keys with marker FeatureKeys so the FE can render a single
// ordered strip without a parallel lookup table.
var staticFeaturingOrder = []string{
	// game-event-only chips (sourced from worldstate, not markers)
	"cannon_rush",
	"bunker_rush",
	"zergling_rush",
	"proxy_gate",
	"proxy_rax",
	"proxy_factory",
	"proxy_starport",
	"manner_pylon",
	"drop",
	"reaver_drop",
	"dt_drop",
	"ht_drop",
	"lurker_drop",
	"mind_control",
	// late-game custom-evaluator markers
	"threw_nukes",
	"made_recalls",
	"made_maelstrom",
	"offensive_nydus",
	// initial build orders, ordered by race + ascending supply / aggression
	"bo_4_pool",
	"bo_5_pool",
	"bo_6_pool",
	"bo_7_pool",
	"bo_8_pool",
	"bo_9_pool",
	"bo_9_pool_speed",
	"bo_9_pool_then_hatch",
	"bo_9_overpool",
	"bo_10_pool",
	"bo_11_pool",
	"bo_12_pool",
	"bo_13_pool",
	"bo_9_gas_8_pool",
	"bo_9_gas_9_pool",
	"bo_9_gas_10_pool",
	"bo_9_gas_11_pool",
	"bo_10_gas_9_pool",
	"bo_9_pool_hatch",
	"bo_early_hatch",
	"bo_9_hatch",
	"bo_10_hatch",
	"bo_11_hatch",
	"bo_12_hatch",
	"bo_13_hatch",
	"bo_14_hatch",
	// N Hatch {Hydra|Muta|Lurker} composition markers (issue #245) — the base
	// count at the economy→army transition, layered on top of the supply opener.
	"nhatch_hydra",
	"nhatch_muta",
	"nhatch_lurker",
	"bo_2_gate",
	"bo_9_9_gate",
	"bo_10_12_gate",
	"bo_1_gate_core",
	"bo_gate_core_expand",
	"bo_17_nexus",
	"bo_18_nexus",
	"bo_19_nexus",
	"bo_20_nexus",
	"bo_21_nexus",
	"bo_22_nexus",
	"bo_23_nexus",
	"bo_1_gate_robo",
	"bo_1_gate_citadel",
	"bo_1_gate_stargate",
	"bo_gate_core_gate",
	"bo_nexus_first",
	"bo_11_nexus",
	"bo_12_nexus",
	"bo_13_nexus",
	"bo_nexus_forge",
	"bo_11_nexus_forge",
	"bo_12_nexus_forge",
	"bo_13_nexus_forge",
	"bo_gate_expand",
	"bo_forge_nexus_cannon",
	"bo_forge_cannon_nexus",
	"bo_p_cannon_rush_expand",
	// Preferred Protoss tech-pathway openers (issue #182).
	"bo_p_1gate_reaver",
	"bo_p_1gate_expand_reaver",
	"bo_p_gate_forge_cannon",
	"bo_p_forge_cannon_gate",
	"bo_p_forge_gate_cannon",
	"bo_bbs",
	"bo_cc_first",
	"bo_13_cc",
	"bo_14_cc",
	// Terran openers named by building sequence, then the army composition at
	// 10:00 as separate markers.
	"bo_t_1fact",
	"bo_t_2fact",
	"bo_t_fact_expand_1",
	"bo_t_fact_expand_2",
	"bo_t_fact_expand_3",
	"bo_t_fact_expand_4",
	"bo_t_fact_expand_5",
	"bo_t_fact_expand_6plus",
	"bo_t_111",
	"bo_t_rax_cc",
	"bo_15_cc",
	"bo_16_cc",
	"bo_17_cc",
	"bo_18_cc",
	"bo_19_cc",
	"bo_20_cc",
	"bo_t_rax_cc_fact",
	"bo_15_cc_fact",
	"bo_16_cc_fact",
	"bo_17_cc_fact",
	"bo_18_cc_fact",
	"bo_19_cc_fact",
	"bo_20_cc_fact",
	"bo_t_rax_cc_academy",
	"bo_15_cc_academy",
	"bo_16_cc_academy",
	"bo_17_cc_academy",
	"bo_18_cc_academy",
	"bo_19_cc_academy",
	"bo_20_cc_academy",
	"bo_t_rax_cc_rax",
	"bo_15_cc_rax",
	"bo_16_cc_rax",
	"bo_17_cc_rax",
	"bo_18_cc_rax",
	"bo_19_cc_rax",
	"bo_20_cc_rax",
	"bo_t_2rax",
	"t_comp_mech",
	"t_comp_tankless",
	"t_comp_goliath",
	"t_comp_bio",
	// Preferred Terran air openers (N Starport cluster).
	"bo_t_2starport_wraith",
	"bo_t_2starport_valk",
	"bo_t_3starport_wraith",
	"bo_t_3starport_valk",
	// late-game / signature markers.
	"double_stargate",
	"crazy_zerg",
	"guardians",
	// money-map markers — rendered last so regular markers take priority on
	// mixed/regular game listings; on Money games they trail Mind Control etc.
	"carriers",
	"battlecruisers",
	"ten_plus_scouts",
	"cliff_drop",
}

// GameEventFeatureSpec is the exported, package-stable view of one non-marker
// "game event" featuring chip (cannon_rush, drop, …). Used by the
// SPECIFICATION.md generator. IconKeys collapses the internal single/multi icon
// fields into one ordered list.
type GameEventFeatureSpec struct {
	Key      string
	Label    string
	IconKeys []string
}

// AllGameEventFeatures returns the non-marker game-event featuring chips in
// their declared order. Used by the SPECIFICATION.md generator.
func AllGameEventFeatures() []GameEventFeatureSpec {
	out := make([]GameEventFeatureSpec, 0, len(staticGameEventFeatures))
	for _, f := range staticGameEventFeatures {
		icons := f.IconKeys
		if len(icons) == 0 && f.IconKey != "" {
			icons = []string{f.IconKey}
		}
		out = append(out, GameEventFeatureSpec{Key: f.Key, Label: f.Label, IconKeys: icons})
	}
	return out
}

// FeaturingOrder returns the fixed display order of every featuring-strip chip
// (a mix of marker FeatureKeys and game-event keys). Used by the
// SPECIFICATION.md generator and cross-consistency tests.
func FeaturingOrder() []string {
	out := make([]string, len(staticFeaturingOrder))
	copy(out, staticFeaturingOrder)
	return out
}

// handlerMarkersDefinitions serves the per-marker Pill metadata plus ordering
// and game-event feature metadata. The frontend fetches it once per session.
func (d *Dashboard) handlerMarkersDefinitions(w http.ResponseWriter, _ *http.Request) {
	all := markers.Markers()
	out := make(map[string]markerDefinition, len(all))
	for i := range all {
		m := &all[i]
		out[m.FeatureKey] = markerDefinition{
			FeatureKey:    m.FeatureKey,
			Name:          m.Name,
			Kind:          string(m.Kind),
			Race:          string(m.Race),
			Matchup:       m.Matchup,
			MapKind:       m.MapKind,
			SummaryPlayer: m.SummaryPlayer,
			SummaryReplay: m.SummaryReplay,
			GamesList:     m.GamesList,
			EventsList:    m.EventsList,
			Curated:       markers.IsCurated(m.FeatureKey) || markers.IsBetaExempt(m.FeatureKey),
			WholeGame:     wholeGameMarkers[m.FeatureKey],
		}
	}

	resp := markersDefinitionsResponse{
		Markers:           out,
		FeaturingOrder:    staticFeaturingOrder,
		GameEventFeatures: staticGameEventFeatures,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
