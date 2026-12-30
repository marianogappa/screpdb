package dashboard

import (
	"encoding/json"
	"github.com/marianogappa/screpdb/internal/buildstory"
	"github.com/marianogappa/screpdb/internal/milestones"

	"github.com/marianogappa/screpdb/internal/skill"
)

const workflowSummaryVersion = "v2"

type workflowGameListItem struct {
	ReplayID        int64  `json:"replay_id"`
	ReplayDate      string `json:"replay_date"`
	FileName        string `json:"file_name"`
	MapName         string `json:"map_name"`
	MapKind         string `json:"map_kind,omitempty"`
	GameSource      string `json:"game_source"`
	LobbyKind       string `json:"lobby_kind"`
	DurationSeconds int64  `json:"duration_seconds"`
	// FullDurationSeconds is set on a complete copy the user left before its end: DurationSeconds is then
	// how long they played, and this how long the game ran.
	FullDurationSeconds int64                     `json:"full_duration_seconds,omitempty"`
	GameType            string                    `json:"game_type"`
	TeamFormat          string                    `json:"team_format,omitempty"`
	PlayersLabel        string                    `json:"players_label"`
	WinnersLabel        string                    `json:"winners_label"`
	Matchup             string                    `json:"matchup"`
	TeamStacking        bool                      `json:"team_stacking"`
	TeamInfoIncomplete  bool                      `json:"team_info_incomplete"`
	Players             []workflowGameListPlayer  `json:"players"`
	Featuring           []string                  `json:"featuring"`
	FeaturingKeys       []string                  `json:"featuring_keys,omitempty"`
	CurrentPlayer       *workflowRecentGamePlayer `json:"current_player,omitempty"`
	Starred             bool                      `json:"starred,omitempty"`
	StarNote            string                    `json:"star_note,omitempty"`
	workflowEngineFields
}

type workflowGameListPlayer struct {
	PlayerID  int64  `json:"player_id"`
	PlayerKey string `json:"player_key"`
	Name      string `json:"name"`
	Race      string `json:"race"`
	Team      int64  `json:"team"`
	// TeamWon is a property of the match: did this player's side take it.
	// Outcome is a property of the player: how did they personally do. They
	// differ whenever someone leaves a game their side goes on to win, which is
	// exactly the confusion the old "is_winner" name invited.
	TeamWon       bool   `json:"team_won"`
	PlayerOutcome string `json:"player_outcome,omitempty"`
	Dropped       bool   `json:"dropped,omitempty"`
	// Filled only when the server runs with --debug.
	OutcomeTrace []string       `json:"outcome_trace,omitempty"`
	CountryCode  string         `json:"country_code,omitempty"`
	PrimaryBadge *IdentityBadge `json:"primary_badge,omitempty"`
	IsBot        bool           `json:"is_bot,omitempty"`
}

type workflowRecentGamePlayer struct {
	PlayerID         int64                         `json:"player_id"`
	PlayerKey        string                        `json:"player_key"`
	Name             string                        `json:"name"`
	Race             string                        `json:"race"`
	TeamWon          bool                          `json:"team_won"`
	Disconnected     bool                          `json:"disconnected,omitempty"`
	APM              int64                         `json:"apm"`
	EAPM             int64                         `json:"eapm"`
	DetectedPatterns []workflowPatternValue        `json:"detected_patterns"`
	Composition      []workflowGameUnitComposition `json:"composition,omitempty"`
}

type workflowGamesListFilters struct {
	PlayerKeys      []string
	MapNames        []string
	DurationBuckets []string
	FeaturingKeys   []string
	MatchupKeys     []string
	MapKindKeys     []string
	NameContains    string
	OnlyStarred     bool
}

type workflowGamesListFilterOption struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Games     int64    `json:"games"`
	IconKey   string   `json:"icon_key,omitempty"`
	IconKeys  []string `json:"icon_keys,omitempty"`
	IconLabel string   `json:"icon_label,omitempty"`
	Emoji     string   `json:"emoji,omitempty"`
	Group     string   `json:"group,omitempty"`
	Race      string   `json:"race,omitempty"`
}

type workflowGamesListFilterOptions struct {
	Players   []workflowGamesListFilterOption `json:"players"`
	Maps      []workflowGamesListFilterOption `json:"maps"`
	Durations []workflowGamesListFilterOption `json:"durations"`
	Featuring []workflowGamesListFilterOption `json:"featuring"`
	Matchups  []workflowGamesListFilterOption `json:"matchups"`
	MapKinds  []workflowGamesListFilterOption `json:"map_kinds"`
	Starred   []workflowGamesListFilterOption `json:"starred"`
}

// TvZ==ZvT and PvZ==ZvP, so the key is always the alphabetically-sorted form.
var workflowMatchupFilters = []struct {
	Key   string
	Label string
}{
	{Key: "pvp", Label: "PvP"},
	{Key: "pvt", Label: "PvT"},
	{Key: "pvz", Label: "PvZ"},
	{Key: "tvt", Label: "TvT"},
	{Key: "tvz", Label: "TvZ"},
	{Key: "zvz", Label: "ZvZ"},
}

// The chips on the games-list filter bar. Group splits the row visually:
// "marker" is always visible, "bo" collapses under a disclosure by default.
// IconKeys (multi-icon) wins over IconKey when both are present; IconLabel adds
// short text next to the icon(s) for disambiguation.
var workflowFeaturingFilters = []struct {
	Key       string
	Label     string
	Group     string
	IconKey   string
	IconKeys  []string
	IconLabel string
	Emoji     string
	// Race groups the "bo" chips under per-race disclosures. Empty for "marker".
	Race string
}{
	// The former Terran style markers (mech / sk_terran / one_one_one /
	// mech_transition) are now first-class composition BOs in the "bo" group
	// below (issue #155).
	{Key: "hydra_bust", Label: "Hydra bust", Group: "marker", IconKey: "hydralisk", IconLabel: "Bust"},
	{Key: "vulture_runby", Label: "Vulture run-by", Group: "marker", IconKey: "vulture", IconLabel: "Run-by"},
	{Key: "zergling_runby", Label: "Zergling run-by", Group: "marker", IconKey: "zergling", IconLabel: "Run-by"},
	{Key: "maelstrom", Label: "Maelstrom on Mutas", Group: "marker", IconKey: "darkarchon", IconLabel: "On Mutas"},
	{Key: "hold_lurkers", Label: "Hold Lurkers", Group: "marker", IconKey: "lurker", IconLabel: "Hold"},
	{Key: "carrier_switch", Label: "Carrier switch", Group: "marker", IconKey: "carrier", IconLabel: "Switch"},
	{Key: "cannon_rush", Label: "Cannon Rush", Group: "marker", IconKey: "photoncannon", IconLabel: "Rush"},
	{Key: "bunker_rush", Label: "Bunker Rush", Group: "marker", IconKey: "bunker", IconLabel: "Rush"},
	{Key: "zergling_rush", Label: "Zergling Rush", Group: "marker", IconKey: "zergling", IconLabel: "Rush"},
	{Key: "proxy_gate", Label: "Proxy Gateway", Group: "marker", IconKey: "gateway", IconLabel: "Proxy"},
	{Key: "proxy_rax", Label: "Proxy Barracks", Group: "marker", IconKey: "barracks", IconLabel: "Proxy"},
	{Key: "proxy_factory", Label: "Proxy Factory", Group: "marker", IconKey: "factory", IconLabel: "Proxy"},
	{Key: "proxy_starport", Label: "Proxy Starport", Group: "marker", IconKey: "starport", IconLabel: "Proxy"},
	{Key: "manner_pylon", Label: "Manner Pylon", Group: "marker", IconKey: "pylon", IconLabel: "Manner"},
	// "drop" matches ANY drop variant; the subtype chips match only their own.
	{Key: "drop", Label: "Drop", Group: "marker", IconKey: "shuttle"},
	{Key: "reaver_drop", Label: "Reaver drop", Group: "marker", IconKey: "reaver", IconLabel: "Drop"},
	{Key: "dt_drop", Label: "DT drop", Group: "marker", IconKey: "darktemplar", IconLabel: "Drop"},
	{Key: "ht_drop", Label: "HT drop", Group: "marker", IconKey: "hightemplar", IconLabel: "Drop"},
	{Key: "lurker_drop", Label: "Lurker drop", Group: "marker", IconKey: "lurker", IconLabel: "Drop"},
	{Key: "mind_control", Label: "Mind Control", Group: "marker", IconKey: "darkarchon", IconLabel: "Mind Control"},
	{Key: "made_maelstrom", Label: "Maelstrom", Group: "marker", IconKey: "darkarchon", IconLabel: "Maelstrom"},
	{Key: "crazy_zerg", Label: "Crazy Zerg", Group: "marker", IconKey: "ultralisk", IconLabel: "Crazy Zerg"},
	{Key: "nukes", Label: "Nukes", Group: "marker", IconKey: "ghost", IconLabel: "Nuke"},
	{Key: "recalls", Label: "Recalls", Group: "marker", IconKey: "arbiter", IconLabel: "Recall"},
	{Key: "offensive_nydus", Label: "Offensive Nydus", Group: "marker", IconKey: "nyduscanal", IconLabel: "Nydus"},
	{Key: "team_stacking", Label: "Team stacking", Group: "marker", Emoji: "😈"},
	{Key: "bot", Label: "Bot", Group: "marker", Emoji: "🤖"},
	// Money-map markers, last so regular markers take priority.
	{Key: "carriers", Label: "Carrier", Group: "marker", IconKey: "carrier"},
	{Key: "battlecruisers", Label: "Battlecruiser", Group: "marker", IconKey: "battlecruiser"},
	{Key: "double_stargate", Label: "Double Stargate", Group: "marker", IconKey: "corsair", IconLabel: "2 Stargate"},
	{Key: "t_comp_mech", Label: "Mech", Group: "marker", IconKey: "siegetank"},
	{Key: "t_comp_tankless", Label: "Tankless Mech", Group: "marker", IconKey: "vulture"},
	{Key: "t_comp_goliath", Label: "Goliath", Group: "marker", IconKey: "goliath"},
	{Key: "t_comp_bio", Label: "Bio", Group: "marker", IconKey: "marine"},
	{Key: "wraiths", Label: "Wraith", Group: "marker", IconKey: "wraith"},
	{Key: "ten_plus_scouts", Label: "10+ Scouts", Group: "marker", IconKey: "scout", IconLabel: "10+"},
	{Key: "cliff_drop", Label: "Cliff drop", Group: "marker", IconKey: "dropship", IconLabel: "Cliff drop"},
	{Key: "muta_hitnrun", Label: "Muta hit-n-run", Group: "marker", IconKey: "mutalisk", IconLabel: "Muta hit-n-run"},
	{Key: "elevator", Label: "Elevator", Group: "marker", IconKey: "dropship", IconLabel: "Elevator"},
	{Key: "eraser", Label: "Eraser", Group: "marker", IconKey: "sciencevessel", IconLabel: "Eraser"},
	{Key: "defilers_irradiated", Label: "Irradiated Defilers", Group: "marker", IconKey: "defiler", IconLabel: "Irradiated"},
	{Key: "nydus_denied", Label: "Nydus denied", Group: "marker", IconKey: "nyduscanal", IconLabel: "Denied"},
	{Key: "lurker_contain", Label: "Lurker contain", Group: "marker", IconKey: "lurker", IconLabel: "Contain"},
	{Key: "mech_transition", Label: "Mech transition", Group: "marker", IconKey: "factory", IconLabel: "Mech"},
	// Keys and labels are kept in sync with internal/markers. Suppressed in render
	// for Money maps on the featuring strips; the BO tab and per-player summary
	// pills still show them.
	{Key: "bo_4_pool", Label: "4 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_5_pool", Label: "5 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_6_pool", Label: "6 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_7_pool", Label: "7 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_8_pool", Label: "8 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_pool", Label: "9 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_pool_speed", Label: "9 Pool into Speed", Group: "bo", Race: "zerg"},
	{Key: "bo_9_pool_then_hatch", Label: "9 Pool into Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_9_overpool", Label: "Overpool", Group: "bo", Race: "zerg"},
	{Key: "bo_10_pool", Label: "10 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_11_pool", Label: "11 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_12_pool", Label: "12 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_13_pool", Label: "13 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_gas_8_pool", Label: "9 Gas 8 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_gas_9_pool", Label: "9 Gas 9 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_gas_10_pool", Label: "9 Gas 10 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_gas_11_pool", Label: "9 Gas 11 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_10_gas_9_pool", Label: "10 Gas 9 Pool", Group: "bo", Race: "zerg"},
	{Key: "bo_9_pool_hatch", Label: "9 Pool 9 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_early_hatch", Label: "Early Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_9_hatch", Label: "9 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_10_hatch", Label: "10 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_11_hatch", Label: "11 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_12_hatch", Label: "12 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_13_hatch", Label: "13 Hatch", Group: "bo", Race: "zerg"},
	{Key: "bo_14_hatch", Label: "14 Hatch", Group: "bo", Race: "zerg"},
	{Key: "nhatch_hydra", Label: "N Hatch Hydra", Group: "marker", IconKey: "hydralisk", IconLabel: "N Hatch Hydra"},
	{Key: "nhatch_muta", Label: "N Hatch Muta", Group: "marker", IconKey: "mutalisk", IconLabel: "N Hatch Muta"},
	{Key: "nhatch_lurker", Label: "N Hatch Lurker", Group: "marker", IconKey: "lurker", IconLabel: "N Hatch Lurker"},
	{Key: "bo_1_gate_core", Label: "1 Gate Core", Group: "bo", Race: "protoss"},
	{Key: "bo_gate_core_expand", Label: "Gate Core Expand", Group: "bo", Race: "protoss"},
	{Key: "bo_17_nexus", Label: "17 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_18_nexus", Label: "18 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_19_nexus", Label: "19 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_20_nexus", Label: "20 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_21_nexus", Label: "21 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_22_nexus", Label: "22 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_23_nexus", Label: "23 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_1_gate_robo", Label: "1 Gate Robo", Group: "bo", Race: "protoss"},
	{Key: "bo_1_gate_citadel", Label: "1 Gate Citadel", Group: "bo", Race: "protoss"},
	{Key: "bo_1_gate_stargate", Label: "1 Gate Stargate", Group: "bo", Race: "protoss"},
	{Key: "bo_gate_core_gate", Label: "Gate Core Gate", Group: "bo", Race: "protoss"},
	{Key: "bo_2_gate", Label: "2 Gate", Group: "bo", Race: "protoss"},
	{Key: "bo_9_9_gate", Label: "9/9 Gate", Group: "bo", Race: "protoss"},
	{Key: "bo_10_12_gate", Label: "10/12 Gate", Group: "bo", Race: "protoss"},
	{Key: "bo_nexus_first", Label: "Nexus First", Group: "bo", Race: "protoss"},
	{Key: "bo_11_nexus", Label: "11 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_12_nexus", Label: "12 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_13_nexus", Label: "13 Nexus", Group: "bo", Race: "protoss"},
	{Key: "bo_nexus_forge", Label: "Nexus Forge", Group: "bo", Race: "protoss"},
	{Key: "bo_11_nexus_forge", Label: "11 Nexus Forge", Group: "bo", Race: "protoss"},
	{Key: "bo_12_nexus_forge", Label: "12 Nexus Forge", Group: "bo", Race: "protoss"},
	{Key: "bo_13_nexus_forge", Label: "13 Nexus Forge", Group: "bo", Race: "protoss"},
	{Key: "bo_gate_expand", Label: "Gate Expand", Group: "bo", Race: "protoss"},
	{Key: "bo_forge_nexus_cannon", Label: "FFE (Nexus first)", Group: "bo", Race: "protoss"},
	{Key: "bo_forge_cannon_nexus", Label: "FFE (Cannon first)", Group: "bo", Race: "protoss"},
	{Key: "bo_p_cannon_rush_expand", Label: "Cannon Rush Expand", Group: "bo", Race: "protoss"},
	{Key: "bo_p_1gate_reaver", Label: "1 Gate Reaver", Group: "bo", Race: "protoss"},
	{Key: "bo_p_1gate_expand_reaver", Label: "1 Gate Expand Reaver", Group: "bo", Race: "protoss"},
	{Key: "bo_p_gate_forge_cannon", Label: "Gate Forge Cannon (before expa)", Group: "bo", Race: "protoss"},
	{Key: "bo_p_forge_cannon_gate", Label: "Forge Cannon Gate (before expa)", Group: "bo", Race: "protoss"},
	{Key: "bo_p_forge_gate_cannon", Label: "Forge Gate Cannon (before expa)", Group: "bo", Race: "protoss"},
	{Key: "bo_t_1fact", Label: "1 Fact", Group: "bo", Race: "terran"},
	{Key: "bo_t_2fact", Label: "2 Fact", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_1", Label: "1 Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_2", Label: "2 Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_3", Label: "3 Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_4", Label: "4 Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_5", Label: "5 Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_fact_expand_6plus", Label: "6+ Fact Expand", Group: "bo", Race: "terran"},
	{Key: "bo_t_111", Label: "1-1-1", Group: "bo", Race: "terran"},
	{Key: "bo_t_rax_cc", Label: "1 Rax FE", Group: "bo", Race: "terran"},
	{Key: "bo_15_cc", Label: "15 CC", Group: "bo", Race: "terran"},
	{Key: "bo_16_cc", Label: "16 CC", Group: "bo", Race: "terran"},
	{Key: "bo_17_cc", Label: "17 CC", Group: "bo", Race: "terran"},
	{Key: "bo_18_cc", Label: "18 CC", Group: "bo", Race: "terran"},
	{Key: "bo_19_cc", Label: "19 CC", Group: "bo", Race: "terran"},
	{Key: "bo_20_cc", Label: "20 CC", Group: "bo", Race: "terran"},
	{Key: "bo_t_rax_cc_fact", Label: "1 Rax FE Fact", Group: "bo", Race: "terran"},
	{Key: "bo_15_cc_fact", Label: "15 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_16_cc_fact", Label: "16 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_17_cc_fact", Label: "17 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_18_cc_fact", Label: "18 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_19_cc_fact", Label: "19 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_20_cc_fact", Label: "20 CC Fact", Group: "bo", Race: "terran"},
	{Key: "bo_t_rax_cc_academy", Label: "1 Rax FE Academy", Group: "bo", Race: "terran"},
	{Key: "bo_15_cc_academy", Label: "15 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_16_cc_academy", Label: "16 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_17_cc_academy", Label: "17 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_18_cc_academy", Label: "18 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_19_cc_academy", Label: "19 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_20_cc_academy", Label: "20 CC Academy", Group: "bo", Race: "terran"},
	{Key: "bo_t_rax_cc_rax", Label: "1 Rax FE Rax", Group: "bo", Race: "terran"},
	{Key: "bo_15_cc_rax", Label: "15 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_16_cc_rax", Label: "16 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_17_cc_rax", Label: "17 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_18_cc_rax", Label: "18 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_19_cc_rax", Label: "19 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_20_cc_rax", Label: "20 CC Rax", Group: "bo", Race: "terran"},
	{Key: "bo_t_2rax", Label: "2 Rax", Group: "bo", Race: "terran"},
	{Key: "bo_t_2starport_wraith", Label: "2 Port Wraith", Group: "bo", Race: "terran"},
	{Key: "bo_t_2starport_valk", Label: "2 Port Valkyrie", Group: "bo", Race: "terran"},
	{Key: "bo_t_3starport_wraith", Label: "3 Port Wraith", Group: "bo", Race: "terran"},
	{Key: "bo_t_3starport_valk", Label: "3 Port Valkyrie", Group: "bo", Race: "terran"},
	{Key: "bo_cc_first", Label: "CC First", Group: "bo", Race: "terran"},
	{Key: "bo_13_cc", Label: "13 CC", Group: "bo", Race: "terran"},
	{Key: "bo_14_cc", Label: "14 CC", Group: "bo", Race: "terran"},
	{Key: "bo_bbs", Label: "BBS", Group: "bo", Race: "terran"},
}

var workflowDurationFilterBuckets = []struct {
	Key   string
	Label string
}{
	{Key: "under_10m", Label: "<10m"},
	{Key: "10m_plus", Label: "10m+"},
}

var workflowMapKindFilters = []struct {
	Key   string
	Label string
}{
	{Key: "money", Label: "Money maps"},
	{Key: "regular", Label: "Regular maps"},
}

type workflowGamePlayer struct {
	PlayerID         int64                  `json:"player_id"`
	PlayerKey        string                 `json:"player_key"`
	Name             string                 `json:"name"`
	Color            string                 `json:"color,omitempty"`
	Race             string                 `json:"race"`
	Team             int64                  `json:"team"`
	TeamWon          bool                   `json:"team_won"`
	APM              int64                  `json:"apm"`
	EAPM             int64                  `json:"eapm"`
	DetectedPatterns []workflowPatternValue `json:"detected_patterns"`
	// LeftSecond is the earliest second the player became inactive: an explicit
	// Leave Game command, or the inactivity-derived player_stopped_playing event.
	// Nil when the player played to the end.
	LeftSecond *int64 `json:"left_second,omitempty"`
	// LeaveReason mirrors the LeaveGameCmd reason when LeftSecond comes from a
	// leave_game event, or "Stopped" when it comes from player_stopped_playing.
	LeaveReason      string                    `json:"leave_reason,omitempty"`
	FingerprintMatch *workflowFingerprintMatch `json:"fingerprint_match,omitempty"`
	CountryCode      string                    `json:"country_code,omitempty"`
	PrimaryBadge     *IdentityBadge            `json:"primary_badge,omitempty"`
	SecondaryBadge   *IdentityBadge            `json:"secondary_badge,omitempty"`
	IsBot            bool                      `json:"is_bot,omitempty"`
	// Skill places this player's game on the skill tiers; null when the game or the player cannot be measured.
	Skill *workflowPlayerSkill `json:"skill"`
	// SkillLeftEarly is true when the game is rated but this player is not, for playing less than 8:00.
	SkillLeftEarly bool `json:"skill_left_early,omitempty"`
	// SupplyCurve is the real supply used and cap at each second either changes; null in fast mode.
	SupplyCurve []workflowSupplyPoint `json:"supply_curve"`
	// EconomyCurve samples workers, money in the bank and income every economyStepSeconds; null in fast mode.
	EconomyCurve []workflowEconomyPoint `json:"economy_curve"`
}

type workflowEconomyPoint struct {
	Second  int64 `json:"second"`
	Workers int32 `json:"workers"`
	// Bank is unspent minerals plus gas.
	Bank int32 `json:"bank"`
	// IncomePerMinute is what was gathered over the last minute, or the game so far scaled to a minute.
	IncomePerMinute int32 `json:"income_per_minute"`
	ProductionIdle  int32 `json:"production_idle"`
}

type workflowSupplyPoint struct {
	Second int64   `json:"second"`
	Used   float64 `json:"used"`
	Cap    float64 `json:"cap"`
}

// workflowPatternValue is one detected_patterns[] entry on the game-summary
// response. EventType is the marker FeatureKey and is the stable identifier;
// the FE uses DetectedSecond to render "{minute}" interpolations on pill labels.
type workflowPatternValue struct {
	EventType      string          `json:"event_type"`
	DetectedSecond int             `json:"detected_second"`
	Payload        json.RawMessage `json:"payload,omitempty"`
}

type workflowGameDetail struct {
	SummaryVersion string `json:"summary_version"`
	matchup        string
	// EnginePending is true while the game waits for, or is in, its engine pass.
	EnginePending bool `json:"engine_pending,omitempty"`
	// EngineUnavailable is true once the engine pass gave up on the game: it failed, or drifted from the real game.
	EngineUnavailable bool `json:"engine_unavailable,omitempty"`
	// EngineUpgrading is true while a game with engine data is redone on a newer engine version; the page
	// shows the older data until it lands.
	EngineUpgrading bool `json:"engine_upgrading,omitempty"`
	// CompleteCopyUnplayable is true when the page shows the user's own recording because the engine could
	// not run the game's complete copy.
	CompleteCopyUnplayable bool `json:"complete_copy_unplayable,omitempty"`
	// CanStage is true when the replay folder is one StarCraft lists, so a staged replay shows up in game.
	CanStage bool   `json:"can_stage,omitempty"`
	Starred  bool   `json:"starred,omitempty"`
	StarNote string `json:"star_note,omitempty"`
	// SkillStatus says whether the skill tiers apply: ok, too_short or custom_rules (empty: no humans to rate).
	SkillStatus string `json:"skill_status"`
	// SkillModel feeds the Skill explainer; set with SkillStatus ok.
	SkillModel *workflowSkillModel `json:"skill_model,omitempty"`
	// SkillCaveats are why the tiers may be off for this game: team_game, money_map.
	SkillCaveats    []string `json:"skill_caveats,omitempty"`
	ReplayID        int64    `json:"replay_id"`
	ReplayDate      string   `json:"replay_date"`
	FileName        string   `json:"file_name"`
	FilePath        string   `json:"file_path"`
	OwnCopyFileName string   `json:"own_copy_file_name,omitempty"`
	// CompleteCopy is a game whose full recording was downloaded from a co-player (issue #341).
	CompleteCopy       bool                   `json:"complete_copy,omitempty"`
	MapName            string                 `json:"map_name"`
	MapKind            string                 `json:"map_kind,omitempty"`
	GameSource         string                 `json:"game_source"`
	LobbyKind          string                 `json:"lobby_kind"`
	MapVisual          workflowMapVisual      `json:"map_visual"`
	MapWidthPixels     int64                  `json:"map_width_pixels,omitempty"`
	MapHeightPixels    int64                  `json:"map_height_pixels,omitempty"`
	DurationSeconds    int64                  `json:"duration_seconds"`
	GameType           string                 `json:"game_type"`
	TeamStacking       bool                   `json:"team_stacking"`
	TeamInfoIncomplete bool                   `json:"team_info_incomplete"`
	Players            []workflowGamePlayer   `json:"players"`
	ReplayPatterns     []workflowPatternValue `json:"replay_patterns"`
	GameEvents         []workflowGameEvent    `json:"game_events"`
	// BuildingCounts are the army buildings the Replay Viewer counts as they start, on a game the engine has read.
	BuildingCounts []workflowBuildingCount `json:"building_counts,omitempty"`
	// CancelledResearch is the upgrades and techs that never finished, for the Replay Viewer to say so.
	CancelledResearch []workflowCancelledResearch `json:"cancelled_research,omitempty"`
	// MaxedOut is when each player first reached 200 supply, for the Replay Viewer to say so.
	MaxedOut                         []workflowMaxedOut                 `json:"maxed_out,omitempty"`
	UnitsBySlice                     []workflowUnitSlice                `json:"units_by_slice"`
	UnitsEarlyEvents                 []workflowUnitEarlyEventPlayer     `json:"units_early_events"`
	ProductionTimeline               []workflowProductionTimelinePlayer `json:"production_timeline"`
	Timings                          workflowReplayTimings              `json:"timings"`
	Markers                          []workflowMarkerPlayer             `json:"build_orders"`
	Milestones                       []workflowPlayerMilestones         `json:"milestones,omitempty"`
	MutaliskTiming                   []workflowMarkerPlayer             `json:"mutalisk_timing_chart,omitempty"`
	MutaliskTimingSummary            *workflowMutaliskTimingSummary     `json:"mutalisk_timing_summary,omitempty"`
	AllianceTimeline                 []workflowAllianceSnapshot         `json:"alliance_timeline,omitempty"`
	AllianceStackingThresholdSeconds int64                              `json:"alliance_stacking_threshold_seconds,omitempty"`
	// AllianceTabChat is the full per-replay chat stream, surfaced only for the
	// Alliances tab's context panel. Empty for non-melee or ≤2-player games.
	AllianceTabChat []workflowAllianceChat `json:"alliance_tab_chat,omitempty"`

	// These split the game-events list into Early/Mid/Late sections (see
	// populatePhaseMarkersForGameDetail). Zero means no boundary was detected, and
	// the frontend collapses the empty section header.
	EarlyGameEndsAtSecond int64 `json:"early_game_ends_at_second,omitempty"`
	MidGameEndsAtSecond   int64 `json:"mid_game_ends_at_second,omitempty"`

	// A flat list of (player, phase) rows, sourced from replay_events with
	// event_type LIKE 'unit_composition_%'. The frontend aggregates them into three
	// replay-level pills at display time and renders per-player rows on the strips.
	UnitCompositionMarkers []workflowGameUnitComposition `json:"unit_composition_markers,omitempty"`

	// A flat per-player stream of "this unit became alive at this second" samples,
	// used by the event-map overlay. Workers and Overlord are filtered out at build
	// time; Second is the command second shifted forward by the unit's build
	// duration (Fastest speed). The frontend pre-indexes and binary-searches it.
	TrainedUnitsTimeline []workflowTrainedUnitSample `json:"trained_units_timeline,omitempty"`
	workflowEngineFields
}

type workflowTrainedUnitSample struct {
	PlayerID int64  `json:"player_id"`
	Second   int64  `json:"second"`
	UnitType string `json:"unit_type"`
}

// workflowAllianceSnapshot is valid from Sec until the next snapshot's Sec (or
// duration_seconds for the last). Teams hold player_ids — the DB row id, not
// the screp player_id.
type workflowAllianceSnapshot struct {
	Sec      int64     `json:"sec"`
	Teams    [][]int64 `json:"teams"`
	Stacking bool      `json:"stacking"`
}

// Player_id matches players[].player_id (the DB row id). Message is raw text;
// the frontend handles escaping.
type workflowAllianceChat struct {
	Second   int64  `json:"second"`
	PlayerID int64  `json:"player_id"`
	Message  string `json:"message"`
}

// Populated by populateMarkersForGameDetail in endpoint_main_game_detail.go.
type workflowMarkerPlayer struct {
	PlayerID   int64                 `json:"player_id"`
	PlayerKey  string                `json:"player_key"`
	Name       string                `json:"name"`
	Race       string                `json:"race"`
	Marker     string                `json:"build_order"` // e.g. "9 pool"
	FeatureKey string                `json:"feature_key"` // e.g. "bo_9_pool"
	Events     []workflowMarkerEvent `json:"events"`
	Modifiers  []string              `json:"modifiers,omitempty"` // e.g. ["all-in","proxy"]
	// Later times the milestones after this opening, by milestone key, and Made is every building up to the
	// end of the timeline. Both need the engine.
	Later map[string]*buildstory.Timing `json:"later,omitempty"`
	Made  []workflowMadeBuilding        `json:"made,omitempty"`
}

// NoExpert=true rows come from the player's command stream rather than the
// marker definition's Expert template, so they render without the golden band.
type workflowMarkerEvent struct {
	Key                   string `json:"key"`     // e.g. "Spawning Pool"
	Subject               string `json:"subject"` // canonical unit/building name for icon lookup (e.g. "Zergling")
	Research              bool   `json:"research,omitempty"`
	TargetSecond          int64  `json:"target_second"`
	ToleranceEarlySeconds int64  `json:"tolerance_early_seconds"`
	ToleranceLateSeconds  int64  `json:"tolerance_late_seconds"`
	ActualSecond          int64  `json:"actual_second"` // valid only when Found
	Found                 bool   `json:"found"`
	DeltaSeconds          int64  `json:"delta_seconds"` // actual - target; + late, - early
	WithinTolerance       bool   `json:"within_tolerance"`
	NoExpert              bool   `json:"no_expert,omitempty"` // true = no golden range; render actual only
	Unmeasured            bool   `json:"unmeasured,omitempty"`
	UsualSecond           int64  `json:"usual_second,omitempty"`
	UsualLowSecond        int64  `json:"usual_low_second,omitempty"`
	UsualHighSecond       int64  `json:"usual_high_second,omitempty"`
	UsualGames            int    `json:"usual_games,omitempty"`
	// When >0 the chart renders a span from the start tick to start+BuildTime,
	// making it visually obvious that the tick is "build started" while the
	// unit is only available at the end. 0 renders without a span bar.
	BuildTimeSeconds int64 `json:"build_time_seconds,omitempty"`
	// These override the naive "Actual/Target + BuildTime" finish calculation, for
	// markers whose subject has prerequisites: a Mutalisk morph queued before its
	// Spire finishes effectively starts when the Spire pops, not when the click
	// registered. The frontend falls back to start + BuildTimeSeconds when unset.
	ActualBuiltSecond int64 `json:"actual_built_second,omitempty"`
	TargetBuiltSecond int64 `json:"target_built_second,omitempty"`
	// Timing is this step's range for this game and why it came late; absent without the engine.
	Timing *buildstory.Timing `json:"timing,omitempty"`
	workflowRealTimes
}

// workflowRealTimes is when the thing really went down and finished, by the engine. The other seconds are
// of the order, which is what progamer ranges were measured on.
type workflowRealTimes struct {
	PlacedSecond int64 `json:"placed_second,omitempty"`
	DoneSecond   int64 `json:"done_second,omitempty"`
}

// The gap is (turret_finished - mutalisk_finished): how much later the first
// Missile Turret completes than the first Mutalisk hatches. Progamers aim to
// finish turrets just-in-time for muta arrival, so the median gap is a few
// seconds. Below ExpertGapMin the turrets were built too early (wasted
// economy); above ExpertGapMax they are late and the mutas threaten the main.
type workflowMutaliskTimingSummary struct {
	ExpertGapSeconds    int64 `json:"expert_gap_seconds"`     // median (sweet spot center)
	ExpertGapMinSeconds int64 `json:"expert_gap_min_seconds"` // p25 of corpus distribution
	ExpertGapMaxSeconds int64 `json:"expert_gap_max_seconds"` // p75 of corpus distribution
	ActualGapSeconds    int64 `json:"actual_gap_seconds"`     // turret_done - muta_done in this game
	HasActual           bool  `json:"has_actual"`             // false when one side missing
	// Engine is when the Mutalisks actually reached the Terran and what they did, for engine games only.
	Engine *workflowMutaWave `json:"engine,omitempty"`
}

type workflowMapVisual struct {
	Available      bool    `json:"available"`
	URL            string  `json:"url,omitempty"`
	ThumbnailURL   string  `json:"thumbnail_url,omitempty"`
	MatchedImage   string  `json:"matched_image,omitempty"`
	MatchedScore   float64 `json:"matched_score,omitempty"`
	RequestedMap   string  `json:"requested_map,omitempty"`
	ResolutionNote string  `json:"resolution_note,omitempty"`
}

type workflowCarrierBuild struct {
	StartSecond int64 `json:"start_second"`
	DoneSecond  int64 `json:"done_second"`
}

// Seconds are -1 when the Terran never did it.
type workflowCarrierReaction struct {
	BeaconSecond     int64                  `json:"beacon_second"`
	BeaconDoneSecond int64                  `json:"beacon_done_second"`
	Carriers         []workflowCarrierBuild `json:"carriers"`
	GoliathsAtBeacon int64                  `json:"goliaths_at_beacon"`
	GoliathsMade     []workflowCarrierBuild `json:"goliaths_made"`
	SeenSecond       int64                  `json:"seen_second"`
	SeenCarrier      bool                   `json:"seen_carrier,omitempty"`
	CarriersAtSeen   int64                  `json:"carriers_at_seen"`
	GoliathsAtSeen   int64                  `json:"goliaths_at_seen"`
	GoliathSeconds   []int64                `json:"goliath_seconds"`
	GoliathSecond    int64                  `json:"goliath_second"`
	NearMaxed        bool                   `json:"near_maxed,omitempty"`
	ChargeSecond     int64                  `json:"charge_second"`
	EndSecond        int64                  `json:"end_second"`
	Decided          bool                   `json:"decided,omitempty"`
	AtBeacon         workflowCarrierArmy    `json:"at_beacon"`
	AtSeen           workflowCarrierArmy    `json:"at_seen"`
	AtCharge         workflowCarrierArmy    `json:"at_charge"`
}

type workflowCarrierArmy struct {
	Goliaths int64 `json:"goliaths"`
	Carriers int64 `json:"carriers"`
}

// workflowHydraTimings is a Hydra bust's builds and face-offs; a build's done_second is -1 when it never finished.
type workflowHydraTimings struct {
	ArrivalSecond int64                `json:"arrival_second"`
	EndSecond     int64                `json:"end_second"`
	Builds        []workflowMutaBuild  `json:"builds"`
	Upgrades      []workflowMutaBuild  `json:"upgrades"`
	AtDen         workflowHydraArmy    `json:"at_den"`
	PeakSecond    int64                `json:"peak_second"`
	AtPeak        workflowHydraArmy    `json:"at_peak"`
	Committed     workflowHydraArmy    `json:"committed"`
	Killed        []workflowUnitCount  `json:"killed"`
	Lost          []workflowUnitCount  `json:"lost"`
	DarkTemplar   *workflowDarkTemplar `json:"dark_templar,omitempty"`
	Attacks       []int64              `json:"attacks"`
	ForgeKills    []workflowForgeKill  `json:"forge_kills"`
}

// workflowForgeKill is a Forge upgrade a Hydra bust stopped by killing the Forge researching it.
type workflowForgeKill struct {
	Upgrade     string `json:"upgrade"`
	Level       int64  `json:"level"`
	StartSecond int64  `json:"start_second"`
	Second      int64  `json:"second"`
	CostLost    bool   `json:"cost_lost"`
}

// workflowDarkTemplar is when Dark Templar the Zerg could not see broke a Hydra bust up.
type workflowDarkTemplar struct {
	Second    int64  `json:"second"`
	Kills     int64  `json:"kills"`
	Detection string `json:"detection"`
}

// workflowHydraArmy is every unit standing at the Protoss front, per side, costliest first.
type workflowHydraArmy struct {
	Zerg    []workflowUnitCount `json:"zerg"`
	Protoss []workflowUnitCount `json:"protoss"`
}

type workflowGameEvent struct {
	Type             string                   `json:"type"`
	Second           int64                    `json:"second"`
	Actor            *workflowGameEventPlayer `json:"actor,omitempty"`
	Target           *workflowGameEventPlayer `json:"target,omitempty"`
	Base             *workflowGameEventBase   `json:"base,omitempty"`
	ActorOrigin      *workflowGameEventPoint  `json:"actor_origin,omitempty"`
	ActorStartClock  *int64                   `json:"actor_start_clock,omitempty"`
	TargetStartClock *int64                   `json:"target_start_clock,omitempty"`
	Ownership        []workflowGameOwnership  `json:"ownership,omitempty"`
	AttackUnitTypes  []string                 `json:"attack_unit_types,omitempty"`
	AttackCastCounts map[string]int64         `json:"attack_cast_counts,omitempty"`
	// Recall-only fields; the source of truth is the recall event's payload JSON
	// written by worldstate.emitRecallEvents.
	SourcePoint      *workflowGameEventPoint  `json:"source_point,omitempty"`
	TargetPoint      *workflowGameEventPoint  `json:"target_point,omitempty"`
	TargetBase       *workflowGameEventBase   `json:"target_base,omitempty"`
	TargetOwner      *workflowGameEventPlayer `json:"target_owner,omitempty"`
	RecallTargetVia  string                   `json:"recall_target_via,omitempty"`  // "a" | "p" | "t"
	RecallCount      int64                    `json:"recall_count,omitempty"`       // omitted when 1
	RecallLastSecond int64                    `json:"recall_last_second,omitempty"` // omitted when equal to Second
	// SourceBase is drops-only: drops store the destination polygon in event.base,
	// so the source comes from the payload's `sb` field. Recalls keep their source
	// on event.base.
	SourceBase *workflowGameEventBase `json:"source_base,omitempty"`
	// Drop-only fields; the source of truth is the drop event's payload JSON
	// written by worldstate.emitDropEvents.
	DropTargetVia  string `json:"drop_target_via,omitempty"`  // "a" | "p"
	DropCount      int64  `json:"drop_count,omitempty"`       // omitted when 1
	DropLastSecond int64  `json:"drop_last_second,omitempty"` // omitted when equal to Second
	// late_alliance events only. Each entry is one team grouping at the moment the
	// topology changed; solos are filtered for clarity.
	AllianceTeams [][]workflowGameEventPlayer `json:"alliance_teams,omitempty"`
	// The consolidated "bo_openers" event at second 0 only — one entry per
	// (player × detected opener BO). The FE groups by player to render one line
	// each and label their starting location. BO timing is deliberately dropped.
	BuildOrders []workflowGameEventBuildOrder `json:"build_orders,omitempty"`
	// Engine is set on events the game engine found; the browser snapshots the map at SnapshotSecond.
	Engine *workflowEngineEvent `json:"engine,omitempty"`
	// Outcome is what an engine attack, drop or harass did.
	Outcome *workflowGameEventOutcome `json:"outcome,omitempty"`
	// Consequence is whether a rush or gas steal arguably slowed either player's milestones, judged against progamers.
	Consequence *workflowEventConsequence `json:"consequence,omitempty"`
	// Parts are the events folded into this one (moments.Combine): the kills a drop's Lurkers made undetected.
	Parts []workflowGameEvent `json:"parts,omitempty"`
	// RebuiltAfterSecond is when the base an attack or drop hit last fell before the target rebuilt it.
	RebuiltAfterSecond int64 `json:"rebuilt_after_second,omitempty"`
	// CarrierReaction is the Terran's answer to a Carrier switch, on carrier_switch and carrier_spotted.
	CarrierReaction *workflowCarrierReaction `json:"carrier_reaction,omitempty"`
	// MutaArrival is what met the first Mutalisks, on muta_arrival.
	MutaArrival *workflowMutaArrival `json:"muta_arrival,omitempty"`
	// HydraTimings is how a Hydra bust was built and what it met, on hydra_bust.
	HydraTimings *workflowHydraTimings `json:"hydra_timings,omitempty"`
	// DurationSeconds is how long a span event (a long supply block) lasted.
	DurationSeconds int64 `json:"duration_seconds,omitempty"`
	// Result is how an engine nuke or recall ended (moments.Nuke*, moments.Recall*).
	Result string `json:"result,omitempty"`
	// UnitCount is how many units an engine recall brought; Hallucinated, the hallucinated Arbiters with it.
	UnitCount    int64 `json:"unit_count,omitempty"`
	Hallucinated int64 `json:"hallucinated,omitempty"`
	// Chained marks a recall whose recalled Arbiter then recalled again.
	Chained bool `json:"chained,omitempty"`
	// Key events are the few the tab shows by default; the rest show on request.
	Key bool `json:"key"`
	// Why marks the insight that explains why the loser left.
	Why bool `json:"why,omitempty"`
	// WhyRoles say which turning point the event is: "you", the viewer's own, and "final", why the game ended.
	WhyRoles []string `json:"why_roles,omitempty"`
	// WhyAfterAlly is set when the viewer's turning point is an ally's: the viewer left soon after that ally.
	WhyAfterAlly *workflowGameEventPlayer `json:"why_after_ally,omitempty"`
	// WhyLeaver is the viewer who followed WhyAfterAlly out.
	WhyLeaver *workflowGameEventPlayer `json:"why_leaver,omitempty"`
	// WhyYou is the viewer, so a turning point can say "you" for them.
	WhyYou *workflowGameEventPlayer `json:"why_you,omitempty"`
	// WhyAllies is how many of the viewer's allies were still playing at their turning point.
	WhyAllies int64             `json:"why_allies,omitempty"`
	WhyForce  *workflowWhyForce `json:"why_force,omitempty"`
	// WhyBreaks is set when the turning point is the fight that broke a ZvZ: "target", or "actor" for the loser's
	// own attack, thrown away.
	WhyBreaks string `json:"why_breaks,omitempty"`
	// WhyTargetBases is how many bases the turning point's target had when it began.
	WhyTargetBases int64 `json:"why_target_bases,omitempty"`
	// Path draws an insight on the map, in map pixels: an elevator's unloads, an Eraser's kills.
	Path []workflowGameEventPoint `json:"path,omitempty"`
	// Defenders is how many anti-air units stood in a base an undefended air harass hit.
	Defenders int64 `json:"defenders,omitempty"`
}

type workflowGameEventOutcome struct {
	Killed    int64 `json:"killed"`
	Lost      int64 `json:"lost"`
	Workers   int64 `json:"workers,omitempty"`
	Buildings int64 `json:"buildings,omitempty"`
	TownHall  bool  `json:"town_hall,omitempty"`
	First     bool  `json:"first,omitempty"`
	// TownHallUnit names the first town hall killed.
	TownHallUnit string `json:"town_hall_unit,omitempty"`
	// KilledUnits is how many of the target's units died.
	KilledUnits int64 `json:"killed_units,omitempty"`
}

type workflowEngineEvent struct {
	SnapshotSecond int64 `json:"snapshot_second"`
	EndSecond      int64 `json:"end_second"`
	// ActionEndSecond is when the killing the event started stops, when that is after Second.
	ActionEndSecond int64                 `json:"action_end_second,omitempty"`
	Region          *workflowEngineRegion `json:"region,omitempty"`
	// Focus is the part of Region the event is about; the map dims around it.
	Focus *workflowEngineRegion   `json:"focus,omitempty"`
	Point *workflowGameEventPoint `json:"point,omitempty"`
	// Subject is the units the event is about, for the clip's camera to follow.
	Subject *workflowEngineSubject `json:"subject,omitempty"`
	// StartSecond is when the clip starts, when the event's own lead-up began before its second.
	StartSecond int64 `json:"start_second,omitempty"`
	// ClipSeconds is the clip's span when the event sets it outright, as from and to seconds.
	ClipSeconds []int64 `json:"clip_seconds,omitempty"`
	// peakEnd is when the killing around SnapshotSecond stops, 0 when the clip does not play that moment.
	peakEnd int64
}

// workflowEngineSubject is the slot's units of Types and the units with IDs Units.
type workflowEngineSubject struct {
	Slot  int8     `json:"slot"`
	Types []uint16 `json:"types,omitempty"`
	Units []uint32 `json:"units,omitempty"`
}

// workflowEngineRegion is a rectangle of the map in pixels.
type workflowEngineRegion struct {
	X int64 `json:"x"`
	Y int64 `json:"y"`
	W int64 `json:"w"`
	H int64 `json:"h"`
}

type workflowGameEventBuildOrder struct {
	PlayerID      int64    `json:"player_id"`
	Name          string   `json:"name"`
	Color         string   `json:"color,omitempty"`
	Race          string   `json:"race,omitempty"`
	TeamWon       bool     `json:"team_won,omitempty"`
	Team          int64    `json:"team"`
	StartLocation string   `json:"start_location,omitempty"`
	BuildOrder    string   `json:"build_order"`
	FeatureKey    string   `json:"feature_key"`
	Modifiers     []string `json:"modifiers,omitempty"`
}

type workflowGameEventPlayer struct {
	PlayerID int64  `json:"player_id"`
	Name     string `json:"name"`
	Color    string `json:"color,omitempty"`
}

type workflowGameEventPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type workflowGameEventBase struct {
	Name           string                   `json:"name"`
	Kind           string                   `json:"kind,omitempty"`
	Clock          int64                    `json:"clock,omitempty"`
	NaturalOfClock *int64                   `json:"natural_of_clock,omitempty"`
	MineralOnly    *bool                    `json:"mineral_only,omitempty"`
	Center         workflowGameEventPoint   `json:"center"`
	Polygon        []workflowGameEventPoint `json:"polygon,omitempty"`
	// OpenField says where a place away from any base is, for the browser to put in words.
	OpenField *workflowOpenField `json:"open_field,omitempty"`
}

// workflowOpenField is a place away from bases: near a base (Ref is its name), on a player's side of the
// map or near their base (Ref is the player's name), or in the middle of the map.
type workflowOpenField struct {
	Relation string `json:"relation"`
	Ref      string `json:"ref,omitempty"`
	// near is the base a near_base place is near, so its name can follow who holds it at the event's time.
	near *workflowGameEventBase
}

type workflowGameOwnership struct {
	Base  workflowGameEventBase    `json:"base"`
	Owner *workflowGameEventPlayer `json:"owner,omitempty"`
}

type workflowUnitSlice struct {
	SliceStartSecond int64                     `json:"slice_start_second"`
	SliceLabel       string                    `json:"slice_label"`
	Players          []workflowUnitSlicePlayer `json:"players"`
}

type workflowUnitSlicePlayer struct {
	PlayerID  int64               `json:"player_id"`
	PlayerKey string              `json:"player_key"`
	Name      string              `json:"name"`
	Units     []workflowUnitCount `json:"units"`
}

type workflowUnitCount struct {
	UnitType string `json:"unit_type"`
	Count    int64  `json:"count"`
}

// One player's individual production events for the first 4 minutes, rendered
// as a vertical time-scaled chart so users can compare production efficiency
// between same-race builds.
type workflowUnitEarlyEventPlayer struct {
	PlayerID  int64                    `json:"player_id"`
	PlayerKey string                   `json:"player_key"`
	Name      string                   `json:"name"`
	Events    []workflowUnitEarlyEvent `json:"events"`
}

// One Train/Morph command as an individual event, not aggregated into a slice
// count. Label is pre-formatted ("5th SCV") for workers, empty otherwise. Count
// is 2 for a Zergling Morph (one larva → two zerglings) so the frontend can
// render an "x2" badge without re-implementing the rule.
type workflowUnitEarlyEvent struct {
	Second     int64  `json:"second"`
	UnitType   string `json:"unit_type"`
	IsBuilding bool   `json:"is_building"`
	Label      string `json:"label,omitempty"`
	Count      int64  `json:"count"`
	// CompletedSecond and Cancelled come from engine data only; in fast mode they are null and false.
	CompletedSecond *int64 `json:"completed_second"`
	Cancelled       bool   `json:"cancelled,omitempty"`
}

// One player's full-game production stream. Unlike units_by_slice, which
// buckets and discards per-event timing after 4 minutes, this keeps every
// event's exact second so the frontend can scrub army construction over time.
// Same row set, no extra query.
type workflowProductionTimelinePlayer struct {
	PlayerID  int64                     `json:"player_id"`
	PlayerKey string                    `json:"player_key"`
	Name      string                    `json:"name"`
	Events    []workflowProductionEvent `json:"events"`
}

type workflowProductionEvent struct {
	Second     int64  `json:"second"`
	UnitType   string `json:"unit_type"`
	IsBuilding bool   `json:"is_building"`
	Count      int64  `json:"count"`
	DoneSecond int64  `json:"done_second,omitempty"`
}

// workflowBuildingCount is one more building of a kind its player already has (see moments.BuildingCounts), from the
// frame it starts to the frame it is done.
type workflowBuildingCount struct {
	PlayerID  int64  `json:"player_id"`
	Type      uint16 `json:"type"`
	Building  string `json:"building"`
	Count     int    `json:"count"`
	X         int32  `json:"x"`
	Y         int32  `json:"y"`
	FromFrame int32  `json:"from_frame"`
	ToFrame   int32  `json:"to_frame"`
}

// workflowCancelledResearch is an upgrade or a tech its player cancelled or lost with its building (see
// moments.CancelledResearches).
type workflowCancelledResearch struct {
	PlayerID  int64  `json:"player_id"`
	Kind      string `json:"kind"`
	Research  string `json:"research"`
	Level     int32  `json:"level"`
	X         int32  `json:"x"`
	Y         int32  `json:"y"`
	Frame     int32  `json:"frame"`
	Destroyed bool   `json:"destroyed"`
}

type workflowMaxedOut struct {
	PlayerID int64 `json:"player_id"`
	Frame    int32 `json:"frame"`
}

type workflowReplayTimings struct {
	Gas       []workflowPlayerTimingSeries `json:"gas"`
	Expansion []workflowPlayerTimingSeries `json:"expansion"`
	Upgrades  []workflowPlayerTimingSeries `json:"upgrades"`
	Tech      []workflowPlayerTimingSeries `json:"tech"`
}

type workflowPlayerTimingSeries struct {
	PlayerID  int64                 `json:"player_id"`
	PlayerKey string                `json:"player_key"`
	Name      string                `json:"name"`
	Points    []workflowTimingPoint `json:"points"`
}

type workflowTimingPoint struct {
	Second     int64  `json:"second"`
	Order      int64  `json:"order"`
	Label      string `json:"label,omitempty"`
	DoneSecond int64  `json:"done_second,omitempty"`
}

type workflowPlayerRaceBreakdown struct {
	Race      string `json:"race"`
	GameCount int64  `json:"game_count"`
	Wins      int64  `json:"wins"`
}

// Confidence buckets the sample size — low (<5), medium (5–14), high (15+) —
// so the UI can dim cells with too few games to be informative.
type workflowPlayerMatchupCell struct {
	OwnRace    string  `json:"own_race"`
	OppRace    string  `json:"opp_race"`
	Games      int64   `json:"games"`
	Wins       int64   `json:"wins"`
	WinRate    float64 `json:"win_rate"`
	Confidence string  `json:"confidence"`
}

// Median + sample size, rather than a full histogram: per-player distributions
// are usually too sparse to warrant one.
type workflowPlayerEarlyTiming struct {
	Race          string  `json:"race"`
	MapKind       string  `json:"map_kind"`
	Milestone     string  `json:"milestone"`
	Games         int64   `json:"games"`
	MedianSeconds float64 `json:"median_seconds"`
}

// Reports how many of a player's games contributed scfingerprint vectors under
// the current feature version, which is what explains why identification is or
// isn't available: short games and low-command players yield no vector.
type workflowFingerprintCoverage struct {
	GamesWithVectors int64 `json:"games_with_vectors"`
	FeatureVersion   int   `json:"feature_version"`
	// MinVectors is how many contributing games identification needs before it
	// is even attempted, so the page can say how far off a player is.
	MinVectors int `json:"min_vectors"`
	// NoMatchReason says why no match is attached, and is empty when one is.
	// Without it every reason renders as the same blank space.
	NoMatchReason string `json:"no_match_reason,omitempty"`
}

type workflowFingerprintMatch struct {
	Label          string                   `json:"label"`
	NameKo         string                   `json:"name_ko,omitempty"`
	Liquipedia     string                   `json:"liquipedia,omitempty"`
	Z              float64                  `json:"z"`
	EvidenceN      int                      `json:"evidence_n"`
	SearchFPR      float64                  `json:"search_fpr"`
	Tier           string                   `json:"tier"`
	Registry       *workflowRegistryOpinion `json:"registry,omitempty"`
	Confidence     string                   `json:"confidence"`
	ModelSynthetic bool                     `json:"model_is_synthetic"`
}

type workflowRegistryOpinion struct {
	Name     string `json:"name"`
	Toon     string `json:"toon"`
	AuroraID int64  `json:"aurora_id"`
	Agrees   bool   `json:"agrees"`
}

type IdentityBadge struct {
	Kind         string   `json:"kind"`
	Tier         string   `json:"tier"`
	Label        string   `json:"label"`
	NameKo       string   `json:"name_ko,omitempty"`
	Liquipedia   string   `json:"liquipedia,omitempty"`
	EvidenceKey  string   `json:"evidence_key"`
	EvidenceArgs []string `json:"evidence_args,omitempty"`
}

type workflowPlayerOverview struct {
	// Engine is how many of this player's games have engine data; nil for a featured pro, who has no local games.
	Engine *engineCoverage `json:"engine,omitempty"`
	// Skill averages the player's rated engine games; nil below minSkillGames.
	Skill               *workflowPlayerSkillSummary   `json:"skill,omitempty"`
	Insights            []workflowPlayerInsight       `json:"insights,omitempty"`
	SummaryVersion      string                        `json:"summary_version"`
	PlayerKey           string                        `json:"player_key"`
	PlayerName          string                        `json:"player_name"`
	BotGames            int64                         `json:"bot_games,omitempty"`
	GamesPlayed         int64                         `json:"games_played"`
	Wins                int64                         `json:"wins"`
	Undecided           int64                         `json:"undecided"`
	WinRate             float64                       `json:"win_rate"`
	AverageAPM          float64                       `json:"average_apm"`
	AverageEAPM         float64                       `json:"average_eapm"`
	HotkeyUsageRate     float64                       `json:"hotkey_usage_rate"`
	CarrierCommandCount int64                         `json:"carrier_command_count"`
	RaceBreakdown       []workflowPlayerRaceBreakdown `json:"race_breakdown"`
	FingerprintMetrics  []workflowComparativeMetric   `json:"fingerprint_metrics"`
	FingerprintCoverage workflowFingerprintCoverage   `json:"fingerprint_coverage"`
	FingerprintMatch    *workflowFingerprintMatch     `json:"fingerprint_match,omitempty"`
	PrimaryBadge        *IdentityBadge                `json:"primary_badge,omitempty"`
	SecondaryBadge      *IdentityBadge                `json:"secondary_badge,omitempty"`
	CountryCode         string                        `json:"country_code,omitempty"`
	BnetProfile         *bnetProfileDetail            `json:"bnet_profile,omitempty"`
	BnetRefreshing      bool                          `json:"bnet_refreshing,omitempty"`
	// SBProfile is set for ShieldBattery players, who never have a Battle.net
	// section, and for built-in pros with a known ShieldBattery account.
	SBProfile    *sbProfileDetail `json:"sb_profile,omitempty"`
	SBRefreshing bool             `json:"sb_refreshing,omitempty"`
	// YouProfiles lists the user's other profiles, set only on the user's own pages.
	YouProfiles []workflowYouProfile `json:"you_profiles,omitempty"`
	// The summary tab shows its Battle.net section only when this is non-zero.
	BnetGames int64 `json:"bnet_games"`
	// Set only for built-in progamer profiles (internal/propack); carries what the
	// page needs to explain where the data comes from.
	Featured      *featuredProfile              `json:"featured,omitempty"`
	RecentGames   []workflowGameListItem        `json:"recent_games"`
	ChatSummary   workflowPlayerChatSummary     `json:"chat_summary"`
	Matchups      []workflowPlayerMatchupCell   `json:"matchups"`
	RaceOrders    []workflowRaceOrderSummary    `json:"race_orders"`
	MatchupOrders []workflowMatchupOrderSummary `json:"matchup_orders"`
	EarlyTimings  []workflowPlayerEarlyTiming   `json:"early_timings"`
}

// Counts are raw: the frontend renders proportional fill across a fixed-size
// slot strip rather than percentages.
type workflowUnitCompositionUnit struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// The same unit can appear several times across a phase's Spells when it cast
// distinct spells (Science Vessel → Irradiate + EMP Shockwave).
type workflowUnitCompositionSpell struct {
	Unit  string `json:"unit"`
	Spell string `json:"spell"`
}

// One per-(player, phase) row, computed at request time from the persisted
// phase boundaries plus the Train / Unit Morph / Cast stream (see
// unit_composition.go).
//
// Spells is deduped by (unit, spell) and surfaced in the "Spellcasts" pill, not
// the composition bars. Spellcaster and signature non-army units are kept out of
// Units; Battlecruiser surfaces only via its Yamato Gun spell.
type workflowGameUnitComposition struct {
	PlayerID int64                          `json:"player_id"`
	Phase    string                         `json:"phase"`
	Units    []workflowUnitCompositionUnit  `json:"units"`
	Spells   []workflowUnitCompositionSpell `json:"spells,omitempty"`
}

type workflowPlayerChatSummary struct {
	TotalMessages   int64                   `json:"total_messages"`
	GamesWithChat   int64                   `json:"games_with_chat"`
	DistinctTerms   int64                   `json:"distinct_terms"`
	TopTerms        []workflowChatTermCount `json:"top_terms"`
	ExampleMessages []string                `json:"example_messages"`
}

type workflowChatTermCount struct {
	Term  string `json:"term"`
	Count int64  `json:"count"`
}

type workflowComparativeMetric struct {
	Metric      string  `json:"metric"`
	PlayerValue float64 `json:"player_value"`
}

type workflowRaceOrderSummary struct {
	Race         string   `json:"race"`
	TechOrder    []string `json:"tech_order"`
	UpgradeOrder []string `json:"upgrade_order"`
}

// Games is the sample size used to pick the top sequence; the UI dims rows with
// Games < 5 to flag low confidence.
type workflowMatchupOrderSummary struct {
	OwnRace      string   `json:"own_race"`
	OppRace      string   `json:"opp_race"`
	Games        int64    `json:"games"`
	TechOrder    []string `json:"tech_order"`
	UpgradeOrder []string `json:"upgrade_order"`
}

type workflowPlayersListFilters struct {
	NameContains      string
	OnlyFivePlus      bool
	LastPlayedBuckets []string
	Races             []string
	ApmBuckets        []string
	GamesBuckets      []string
}

type workflowPlayersListSort struct {
	Column string
	Desc   bool
}

type workflowPlayersListItem struct {
	PlayerKey         string           `json:"player_key"`
	PlayerName        string           `json:"player_name"`
	Race              string           `json:"race"`
	GamesPlayed       int64            `json:"games_played"`
	AverageAPM        float64          `json:"average_apm"`
	LastPlayed        string           `json:"last_played"`
	LastPlayedDaysAgo int64            `json:"last_played_days_ago"`
	CountryCode       string           `json:"country_code,omitempty"`
	PrimaryBadge      *IdentityBadge   `json:"primary_badge,omitempty"`
	Skill             *skill.Placement `json:"skill,omitempty"`
	BotGames          int64            `json:"bot_games,omitempty"`
}

type workflowPlayersListFilterOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type workflowPlayersListFilterOptions struct {
	Races      []workflowPlayersListFilterOption `json:"races"`
	Apm        []workflowPlayersListFilterOption `json:"apm"`
	Games      []workflowPlayersListFilterOption `json:"games"`
	LastPlayed []workflowPlayersListFilterOption `json:"last_played"`
}

type workflowWhyForce struct {
	Value   int64                  `json:"value"`
	Defence int64                  `json:"defence"`
	Count   int64                  `json:"count"`
	Units   []workflowWhyForceUnit `json:"units,omitempty"`
	// Mostly is the unit the force is mostly made of, Class its class ("air", "bio", "mech") when no single
	// unit is, and Pair its two main units when neither is.
	Mostly  string   `json:"mostly,omitempty"`
	Class   string   `json:"class,omitempty"`
	Pair    []string `json:"pair,omitempty"`
	Recalls int64    `json:"recalls,omitempty"`
}

type workflowWhyForceUnit struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type workflowMutaArrival struct {
	Mutas           int64 `json:"mutas"`
	TurretsUp       int64 `json:"turrets_up"`
	TurretsBuilding int64 `json:"turrets_building"`
}

type workflowEventConsequence struct {
	Victim           workflowGameEventPlayer `json:"victim"`
	VictimSlowed     *workflowMilestoneRef   `json:"victim_slowed,omitempty"`
	VictimOnSchedule bool                    `json:"victim_on_schedule,omitempty"`
	ActorSlowed      *workflowMilestoneRef   `json:"actor_slowed,omitempty"`
}

type workflowMilestoneRef struct {
	Key     string `json:"key"`
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
}

type workflowPlayerMilestones struct {
	PlayerID int64                   `json:"player_id"`
	Matchup  string                  `json:"matchup"`
	Rows     []workflowMilestoneRow  `json:"rows"`
	Drift    *workflowMilestoneDrift `json:"drift,omitempty"`
}

// workflowMilestoneDrift explains the first late milestone, at Second and Behind seconds past the progamer
// middle: each reason is what the player did past what progamers on the line rarely do, in seconds.
type workflowMilestoneDrift struct {
	Key     string                    `json:"key"`
	Second  int64                     `json:"second"`
	Behind  int64                     `json:"behind"`
	Reasons []workflowMilestoneReason `json:"reasons"`
}

type workflowMilestoneReason struct {
	Kind    string             `json:"kind"`
	Rush    string             `json:"rush,omitempty"`
	Seconds int                `json:"seconds"`
	Events  []milestones.Event `json:"events,omitempty"`
	Spans   [][2]int           `json:"spans,omitempty"`
	Series  [][3]float64       `json:"series,omitempty"`
}

type workflowMilestoneRow struct {
	Key          string                     `json:"key"`
	Kind         string                     `json:"kind"`
	Subject      string                     `json:"subject"`
	Reached      bool                       `json:"reached"`
	Second       int64                      `json:"second"`
	BuildSeconds int                        `json:"build_seconds,omitempty"`
	Pro          *workflowMilestoneRange    `json:"pro,omitempty"`
	Usual        *workflowMilestoneRange    `json:"usual,omitempty"`
	Opponent     *workflowMilestoneOpponent `json:"opponent,omitempty"`
	workflowRealTimes
}

// workflowMilestoneRange is a spread of seconds; the progamer range also carries its outer 10th and 90th percentiles.
type workflowMilestoneRange struct {
	Low   int64   `json:"low"`
	Mid   int64   `json:"mid"`
	High  int64   `json:"high"`
	Floor int64   `json:"floor,omitempty"`
	Ceil  int64   `json:"ceil,omitempty"`
	Games int     `json:"games"`
	Reach float64 `json:"reach,omitempty"`
}

type workflowMilestoneOpponent struct {
	Subject      string `json:"subject"`
	Kind         string `json:"kind"`
	Reached      bool   `json:"reached"`
	Second       int64  `json:"second"`
	BuildSeconds int    `json:"build_seconds,omitempty"`
	workflowRealTimes
}
