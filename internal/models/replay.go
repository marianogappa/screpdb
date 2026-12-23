package models

import (
	"time"

	"github.com/marianogappa/screpdb/internal/botdetect"
	"github.com/marianogappa/screpdb/internal/prodstyle"
	"github.com/marianogappa/screpdb/internal/skill"
)

// Replay represents the main replay metadata
type Replay struct {
	// TeamOutcomeReason says which rule decided the coalition results and on what
	// evidence, and BnetOutcomeSource says what Battle.net contributed — including
	// when it contributed nothing, since a silent override is what hides a bug.
	TeamOutcomeReason string `json:"team_outcome_reason,omitempty"`
	BnetOutcomeSource string `json:"bnet_outcome_source,omitempty"`

	ID           int64     `json:"id"`
	FilePath     string    `json:"file_path"`
	FileChecksum string    `json:"file_checksum"`
	FileName     string    `json:"file_name"`
	CreatedAt    time.Time `json:"created_at"`

	// StarCraft: Brood War specific fields
	ReplayDate      time.Time `json:"replay_date"`
	Title           string    `json:"title"`
	Host            string    `json:"host"`
	MapName         string    `json:"map_name"`
	MapWidth        uint16    `json:"map_width"`        // in TILES (×32 for pixels)
	MapHeight       uint16    `json:"map_height"`       // in TILES (×32 for pixels)
	DurationSeconds int       `json:"duration_seconds"` // in seconds
	FrameCount      int32     `json:"frame_count"`
	EngineVersion   string    `json:"engine_version"`
	Engine          string    `json:"engine"`      // StarCraft or Brood War
	GameSpeed       string    `json:"game_speed"`  // Slowest, Slower, Slow, Normal, Fast, Faster, Fastest
	GameType        string    `json:"game_type"`   // Melee, FFA, 1on1, CTF, etc.
	MapKind         string    `json:"map_kind"`    // Regular, Money, UseMapSettings
	GameSource      string    `json:"game_source"` // AssumedBattleNet, ShieldBattery, PreSCR, SinglePlayer, Unknown
	LobbyKind       string    `json:"lobby_kind"`  // Matchmaking, Custom, Unknown
	TeamFormat      string    `json:"team_format"` // 1v1, 2v2, 3v3, 2v2v2, 2v2v2v2, etc.
	Matchup         string    `json:"matchup"`     // PvT, PvZ, PTvZZ, etc. Race initials sorted within team, teams sorted lex.
	AvailSlotsCount byte      `json:"avail_slots_count"`
	// On Melee & Free for all this is always 1, and on Top vs Bottom it's what the game creator set for the home team.
	HomeTeamSize uint16 `json:"home_team_size"` // Team size

	// Alliance-derived flags (Melee with >2 active players only).
	TeamStacking       bool `json:"team_stacking"`        // a stacking band (uneven non-solo team sizes) lasted >5min
	TeamInfoIncomplete bool `json:"team_info_incomplete"` // some players still unaffiliated after our derivation

	Players []*Player `json:"-"`
}

// Player represents a player in the replay
// Outcome is a result a replay frequently cannot establish: StarCraft
// records who chose to leave, never who was destroyed, and the recording stops
// when its saver exits. OutcomeUnknown is therefore a normal answer, not a
// failure — roughly a third of a real corpus for the team question.
type Outcome uint8

const (
	OutcomeUnknown Outcome = iota
	OutcomeWon
	OutcomeLost
	// OutcomeDisconnected is a player losing the connection, which is neither a
	// loss nor an unknown: the game carries on without them and resolves, just
	// not on their recording.
	OutcomeDisconnected
	// OutcomeNotScored is a game that has no result and should not be given
	// one: a match against the computer. Distinct from OutcomeUnknown, which
	// means we asked and could not tell.
	OutcomeNotScored
)

func (o Outcome) String() string {
	switch o {
	case OutcomeWon:
		return "won"
	case OutcomeLost:
		return "lost"
	case OutcomeDisconnected:
		return "disconnected"
	case OutcomeNotScored:
		return "not scored"
	default:
		return "unknown"
	}
}

// Known reports whether the outcome was established at all.
func (o Outcome) Known() bool { return o == OutcomeWon || o == OutcomeLost || o == OutcomeDisconnected }

// Scored reports whether the game is one screpdb keeps a result for at all.
func (o Outcome) Scored() bool { return o != OutcomeNotScored }

type Player struct {
	ID         int64  `json:"id"`
	ReplayID   int64  `json:"replay_id"`
	SlotID     uint16 `json:"slot_id"`
	PlayerID   byte   `json:"player_id"` // This is the replay's player_id (not the database player id). Computer players all have ID=255
	Name       string `json:"name"`
	Race       string `json:"race"`  // Terran, Protoss, Zerg
	Type       string `json:"type"`  // Human, Computer, Inactive, etc.
	Color      string `json:"color"` // Red, Blue, Teal, etc.
	Team       byte   `json:"team"`
	IsObserver bool   `json:"is_observer"`

	// Computed fields
	APM  int `json:"apm"`
	EAPM int `json:"eapm"` // Effective APM (APM excluding actions deemed ineffective)

	// Two different results, because they are two different questions and a
	// replay can answer one without the other. PlayerOutcome is what happened to
	// this player; TeamOutcome is what happened to their side. They diverge whenever
	// someone leaves a game their team goes on to win or lose without them, so
	// they only coincide by necessity in 1v1.
	PlayerOutcome Outcome `json:"player_outcome"`
	TeamOutcome   Outcome `json:"team_outcome"`

	// PlayerOutcomeReason says why PlayerOutcome is what it is, in one sentence.
	// Every result on this page is an inference from thin evidence, so the
	// reasoning is carried with it rather than left in the code.
	PlayerOutcomeReason string `json:"player_outcome_reason,omitempty"`

	// Start location (if available)
	StartLocationX      *int `json:"start_location_x,omitempty"`
	StartLocationY      *int `json:"start_location_y,omitempty"`
	StartLocationOclock *int `json:"start_location_oclock,omitempty"` // Clock position: 11, 12, 1, 3, 5, 6, 7, 9

	Replay *Replay `json:"-"`
}

// Command represents a player command/action in the game
type Command struct {
	ID                   int64 `json:"id"`
	ReplayID             int64 `json:"replay_id"`
	PlayerID             int64 `json:"player_id"`
	Frame                int32 `json:"frame"`
	SecondsFromGameStart int   `json:"secondsFromGameStart"`

	// Command details
	ActionType string `json:"action_type"`       // Build, Move, Attack, etc.
	UnitID     *byte  `json:"unit_id,omitempty"` // Unit type ID (properly filled)

	// Position data, in RAW screp units — PIXELS for most commands, but
	// TILES for Build and Land (1 tile = 32px). This mixed convention is
	// stored as-is (incl. in the commands.x/y DB column); the detection
	// pipeline normalizes to pixels at cmdenrich.Classify. Consumers reading
	// these raw fields for Build/Land must convert (×32+16) themselves.
	X *int `json:"x"`
	Y *int `json:"y"`

	// Common fields (used by multiple command types)
	IsQueued  *bool   `json:"is_queued,omitempty"`
	OrderID   *byte   `json:"order_id,omitempty"`
	OrderName *string `json:"order_name,omitempty"`

	// Unit information (normalized fields)
	UnitType  *string `json:"unit_type,omitempty"`  // Single unit type
	UnitTypes *string `json:"unit_types,omitempty"` // JSON array of unit types for multiple units
	UnitIDs   *string `json:"unit_ids,omitempty"`   // JSON array of unit IDs for multiple units

	// SelectedUnits is how many units of the issuing player's selection at this
	// command could have morphed (set by the parser from reconstructed selection
	// state, see unittags.MorphSelection). A single Zerg larva-morph command
	// morphs every selected larva at once, so one command can create several
	// units — this is the intended multiplicity.
	SelectedUnits int `json:"-"`
	// MorphUnitCount is how many units this command actually produced, set by
	// the early-game filter after capping SelectedUnits by available larva and
	// minerals. Zero means "not computed" and is treated as 1 by consumers.
	MorphUnitCount int `json:"-"`
	// MorphTags is the selection of a larva-morph command; ProvenDrones is how
	// many of those tags provably became Drones (see unittags.MorphSelection).
	MorphTags    []uint16 `json:"-"`
	ProvenDrones int      `json:"-"`
	// CancelledEggs is how many Overlord eggs of this morph were cancelled, and
	// MorphCancelled marks a Cancel Morph that cancelled one of them (see
	// unittags.MorphSelection).
	CancelledEggs  int  `json:"-"`
	MorphCancelled bool `json:"-"`

	// Tech command fields
	TechName *string `json:"tech_name,omitempty"`

	// Upgrade command fields
	UpgradeName *string `json:"upgrade_name,omitempty"`

	// Hotkey command fields
	HotkeyType  *string `json:"hotkey_type,omitempty"`
	HotkeyGroup *byte   `json:"hotkey_group,omitempty"`

	// Game Speed command fields
	GameSpeed *string `json:"game_speed,omitempty"`

	VisionPlayerIDs *[]int64 `json:"vision_player_ids,omitempty"` // Array of player IDs

	// Alliance command fields
	AlliancePlayerIDs *[]int64 `json:"alliance_player_ids,omitempty"` // Array of player IDs
	IsAlliedVictory   *bool    `json:"is_allied_victory,omitempty"`

	// General command fields (for unhandled commands)
	GeneralData *string `json:"general_data,omitempty"` // Hex string of raw data

	// Chat and leave game fields
	ChatMessage *string `json:"chat_message,omitempty"` // Chat message content
	LeaveReason *string `json:"leave_reason,omitempty"` // Reason for leaving game

	// Transient (in-memory only) target-unit fields populated by RightClick and
	// TargetedOrder handlers when the order targeted a specific unit. These are
	// consumed by the worldstate Load/Drop detection pass and never persisted.
	TargetUnitTag  *uint16 `json:"-"`
	TargetUnitType *string `json:"-"`

	Replay *Replay `json:"-"`
	Player *Player `json:"-"`
}

// PlayerFingerprintVector is one player's scfingerprint feature vector for a
// single game, extracted at parse time. Vectors are only comparable within a
// FeatureVersion; ModelTag identifies the trained scoring model bundled with
// the extractor at extraction time.
type PlayerFingerprintVector struct {
	PlayerID       byte      `json:"player_id"` // replay player_id, not the database player id
	Race           string    `json:"race"`
	Vector         []float64 `json:"vector"`
	Frames         int       `json:"frames"`
	CmdCount       int       `json:"cmd_count"`
	FeatureVersion int       `json:"feature_version"`
	ModelTag       string    `json:"model_tag"`
	// Archive marks a pre-Remastered replay. Its Vector is scfingerprint's
	// ArchiveVector, which only the archive model and catalog can score.
	Archive bool `json:"archive,omitempty"`
}

// ReplayData represents the complete parsed replay data
type ReplayData struct {
	Replay              *Replay                     `json:"replay"`
	Players             []*Player                   `json:"players"`
	Commands            []*Command                  `json:"commands"`
	FingerprintVectors  []PlayerFingerprintVector   `json:"-"`
	HotkeyStreams       map[byte][]byte             `json:"-"` // Encoded players.hotkey_stream blobs keyed by replay player ID
	SkillCommands       map[byte]skill.Commands     `json:"-"` // Skill metrics from each player's commands, keyed by replay player ID
	BotSignals          map[byte]botdetect.Signal   `json:"-"` // Players whose commands no human can produce, keyed by replay player ID
	RecallHabits        map[byte]skill.RecallHabits `json:"-"` // How each player uses hotkeys beyond how often, keyed by replay player ID
	ProductionStyles    map[byte]prodstyle.Style    `json:"-"` // Late-game production style of each player's game, keyed by replay player ID
	AllianceSnapshots   []AllianceSnapshot          `json:"-"` // Alliance topology timeline for multi-player melee; empty otherwise. Not persisted.
	MapContext          *ReplayMapContext           `json:"-"` // Runtime-only map context (not persisted)
	PatternOrchestrator any                         `json:"-"` // Pattern orchestrator (type *patterns.Orchestrator), not serialized
	SaverDisconnect     *SaverDisconnect            `json:"-"` // Set when the replay ended because the saver's connection died. Not persisted.
	ShieldBattery       *ShieldBatteryGame          `json:"-"` // Set for games played on ShieldBattery. Not persisted.
	SaverPlayerID       *byte                       `json:"-"` // Replay player ID of whoever recorded the file, when chat reveals it. Not persisted.
}

// ShieldBatteryGame names a ShieldBattery game the way its server does: the game's id, and each player's
// account keyed by replay player ID. Account names can change, so the ids are what ties a replay player to
// the server's records.
type ShieldBatteryGame struct {
	GameID  string
	UserIDs map[byte]uint32
}

// SaverDisconnect records that this replay ended when the player who saved it
// lost their connection (issue #358). Their client has no Leave Game of its
// own — it records every remaining player leaving at once instead — so the one
// player who actually dropped is the only one the file does not say so about,
// and the ones it does say so about did not.
type SaverDisconnect struct {
	SaverPlayerID byte
	Second        int
}

// MapResourcePosition stores a resource position in pixels.
type MapResourcePosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// MapStartLocation stores a map start location in pixels and owner slot.
type MapStartLocation struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	SlotID byte `json:"slot_id"`
}

// MapPolygonPoint stores a polygon vertex in pixels.
type MapPolygonPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// MapContextBase stores one base area and metadata from map analysis.
type MapContextBase struct {
	Name             string              `json:"-"`
	Kind             string              `json:"-"`
	Clock            int                 `json:"-"`
	Center           MapResourcePosition `json:"-"`
	Polygon          []MapPolygonPoint   `json:"-"`
	MineralOnly      bool                `json:"-"`
	NaturalExpansion string              `json:"-"`
	Chokes           []MapContextChoke   `json:"-"`
}

// MapContextChoke is a narrow passage out of a base's terrain in map pixels, and the name of the base it
// leads to, if any.
type MapContextChoke struct {
	X, Y       int
	ConnectsTo string
}

// MapContextLayout stores high-level map geometry from external analyzers.
type MapContextLayout struct {
	Bases       []MapContextBase `json:"-"`
	WidthTiles  int              `json:"-"` // Map width in map-tiles (1 tile = 32 px = 4 minitiles)
	HeightTiles int              `json:"-"` // Map height in map-tiles
	// Resources are the map's mineral fields and geysers in pixels.
	Resources []MapResourcePosition `json:"-"`
}

// ReplayMapContext stores runtime-only map geometry/resource info used by detectors.
type ReplayMapContext struct {
	MineralFields  []MapResourcePosition `json:"-"`
	Geysers        []MapResourcePosition `json:"-"`
	StartLocations []MapStartLocation    `json:"-"`
	Layout         *MapContextLayout     `json:"-"`
}
