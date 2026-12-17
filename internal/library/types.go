// Package library is the dashboard's in-memory replay corpus: compact
// immutable records, an atomically swapped snapshot with indexes, and
// filtered views that memoise aggregates.
package library

import (
	"errors"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/marianogappa/screpdb/internal/botdetect"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/prodstyle"
)

// ErrNotFound is returned by lookups for ids that are not in the corpus.
var ErrNotFound = errors.New("library: not found")

type Race uint8

const (
	RaceUnknown Race = iota
	RaceZerg
	RaceTerran
	RaceProtoss
)

func ParseRace(s string) Race {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "zerg":
		return RaceZerg
	case "terran":
		return RaceTerran
	case "protoss":
		return RaceProtoss
	}
	return RaceUnknown
}

func (r Race) String() string {
	switch r {
	case RaceZerg:
		return "Zerg"
	case RaceTerran:
		return "Terran"
	case RaceProtoss:
		return "Protoss"
	}
	return ""
}

type PlayerType uint8

const (
	PlayerTypeUnknown PlayerType = iota
	PlayerTypeInactive
	PlayerTypeComputer
	PlayerTypeHuman
	PlayerTypeRescuePassive
	PlayerTypeUnused
	PlayerTypeComputerControlled
	PlayerTypeOpen
	PlayerTypeNeutral
	PlayerTypeClosed
)

var playerTypeNames = map[string]PlayerType{
	"inactive":            PlayerTypeInactive,
	"computer":            PlayerTypeComputer,
	"human":               PlayerTypeHuman,
	"rescue passive":      PlayerTypeRescuePassive,
	"(unused)":            PlayerTypeUnused,
	"computer controlled": PlayerTypeComputerControlled,
	"open":                PlayerTypeOpen,
	"neutral":             PlayerTypeNeutral,
	"closed":              PlayerTypeClosed,
}

func ParsePlayerType(s string) PlayerType {
	return playerTypeNames[strings.ToLower(strings.TrimSpace(s))]
}

func (t PlayerType) String() string {
	for name, v := range playerTypeNames {
		if v == t {
			return name
		}
	}
	return ""
}

// IsComputer mirrors the dashboard's global filter, which treats both
// 'computer' and 'computer controlled' as AI players.
func (t PlayerType) IsComputer() bool {
	return t == PlayerTypeComputer || t == PlayerTypeComputerControlled
}

type MapKind uint8

const (
	MapKindUnknown MapKind = iota
	MapKindRegular
	MapKindMoney
	MapKindUseMapSettings
)

func ParseMapKind(s string) MapKind {
	switch strings.TrimSpace(s) {
	case "Regular":
		return MapKindRegular
	case "Money":
		return MapKindMoney
	case "UseMapSettings":
		return MapKindUseMapSettings
	}
	return MapKindUnknown
}

func (k MapKind) String() string {
	switch k {
	case MapKindRegular:
		return "Regular"
	case MapKindMoney:
		return "Money"
	case MapKindUseMapSettings:
		return "UseMapSettings"
	}
	return ""
}

type Flags uint8

const (
	FlagTeamStacking Flags = 1 << iota
	FlagTeamInfoIncomplete
	FlagHasComputer
	FlagIsOneOnOne
	FlagIsAutosave
	// FlagIsCompleteCopy marks a downloaded co-player copy of the game
	// (a "-complete" file, issue #341). Path-derived, like FlagIsAutosave.
	FlagIsCompleteCopy
	// FlagSuperseded marks the user's own copy of a game whose complete copy
	// is in the corpus. The global filter hides it; the record stays in the
	// snapshot so the file remains addressable.
	FlagSuperseded
	// FlagSaverDisconnect marks a recording that ends with its saver losing
	// the connection, whose last burst of leaves is not anyone leaving.
	FlagSaverDisconnect
)

func (f Flags) Has(flag Flags) bool { return f&flag != 0 }

type PlayerFlags uint16

const (
	PlayerObserver PlayerFlags = 1 << iota
	PlayerDropped
	PlayerLeft
	PlayerHasStartLocation
	PlayerHasViewport
	// Two results, two pairs of bits, because each is independently unknown far
	// too often to encode as a bool. See models.Outcome.
	// Two axes, named so neither can be read as the other: PlayerResult* is how
	// this player personally fared, TeamResult* is how their side fared. They
	// differ whenever someone leaves a game their side goes on to win.
	PlayerResultWon
	PlayerResultLost
	PlayerResultDisconnected
	// PlayerResultNotScored marks a game screpdb keeps no result for at all.
	PlayerResultNotScored
	TeamResultWon
	TeamResultLost
	PlayerHasSkillCommands
	// PlayerSaver marks whoever recorded the file: the chat lines a replay keeps
	// are the ones its saver received.
	PlayerSaver
	PlayerHasRecallHabits
)

func (f PlayerFlags) Has(flag PlayerFlags) bool { return f&flag != 0 }

// FileRef is one on-disk file holding a replay. Several files with the same
// checksum share one Replay record.
type FileRef struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Replay is one parsed game. Records are immutable once committed to a
// snapshot; the committer replaces them with shallow copies when file paths
// change.
// YourDuration is how long the user played the game: their own recording's
// length when this is a complete copy that kept recording after they left.
func (r *Replay) YourDuration() uint16 {
	if r.OwnDuration > 0 {
		return r.OwnDuration
	}
	return r.Duration
}

type Replay struct {
	ID       int64
	Checksum [32]byte
	Paths    []FileRef
	Date     time.Time
	Duration uint16
	// OwnDuration is, on a complete copy, the length of the user's own
	// recording of the game: how long they were in it. Zero otherwise.
	OwnDuration uint16
	Frames      uint32
	Flags       Flags
	// TeamOutcomeReason and BnetOutcomeSource explain the coalition results and
	// what Battle.net contributed, for the debug overlay.
	TeamOutcomeReason string
	BnetOutcomeSource string
	MapKind           MapKind

	HomeTeamSize uint8
	AvailSlots   uint8
	MapWidth     uint16
	MapHeight    uint16

	Title         string
	Host          uint16
	Map           uint16
	GameType      uint16
	GameSpeed     uint16
	Engine        uint16
	EngineVersion uint16
	GameSource    uint16
	LobbyKind     uint16
	TeamFormat    uint16
	Matchup       uint16

	Players  []Player
	Markers  []Marker
	Events   []GameEvent
	Prod     ProdColumns
	Chat     []ChatLine
	Alliance *AllianceTimeline
	Layout   *MapLayout

	// EngineData is nil until the engine pass upgrades the replay ("engine" mode over "fast").
	EngineData *EngineData

	// ShieldBattery is set for games played on ShieldBattery.
	ShieldBattery *models.ShieldBatteryGame

	// parsed keeps the parser's results while the engine's or Battle.net's override them.
	parsed *parsedOutcomes
	// fastMarkers keeps the command-inferred markers while the engine's override them.
	fastMarkers []Marker
	bnetResults []BnetResult
	bnetSource  string
}

// EngineData is what the library keeps of an engine pass. The full digest stays in the digest cache file
// and is read on demand; only what lists and aggregates need lives here.
type EngineData struct {
	EngineVersion int32
	LowConfidence bool
	// TrustedUntil is the first frame whose engine data may disagree with the real game.
	TrustedUntil uint32
	Players      []EnginePlayer
	// Features are the game-event types the engine found that the games list shows and filters on
	// (drop, reaver_drop, dt_drop, ht_drop, lurker_drop). Nil means they were not computed, so the command-inferred ones stand.
	Features []string
	// ResultsKnown says Results can be trusted to settle who won, which only a pass that kept in step
	// with the real game can.
	ResultsKnown bool
	Results      []EngineResult
	// Markers replace the replay's command-inferred ones, with each build order named from what the engine
	// saw built. Nil means the command-inferred ones stand.
	Markers []Marker
}

// EnginePlayer is one player's macro scorecard; a ratio is NaN when the game gives it no basis.
type EnginePlayer struct {
	Slot                 uint8
	Seconds              uint16
	SupplyBlockedSeconds uint16
	SupplyBlocks         uint16
	BlocksPer100Supply   float32
	SpareSupply          float32
	SpendingQuotient     float32
	IncomePerMinute      float32
	AverageUnspent       float32
	UnspentPerIncome     float32
	WorkerIdleShare      float32
	ProductionIdleShare  float32
	WorkersBy6Min        uint16
	SecondsTo40Workers   float32
	FloatSeconds         uint16
	// HallBusy (Terran, Protoss) and LarvaPerHatch (Zerg) measure worker production from 2:00 to 10:00;
	// NaN when they do not apply or the window is not covered.
	HallBusy      float32
	LarvaPerHatch float32
	// BankedShare is the share of the game spent floating resources (the first 20 minutes on money maps).
	BankedShare float32
	// IdleArmyShare and ArmyValue are macro.ArmyUse: the army standing idle from 8:00 and its average worth.
	IdleArmyShare float32
	ArmyValue     float32
	// ArmyStartCadence is macro.ArmyStartCadence: the share of 10-second windows in which army units started.
	ArmyStartCadence float32
	// MutaArrivalKnown says the Muta* fields hold a 1v1 TvZ Terran's view of the first Mutalisks reaching
	// one of their bases: Turrets complete then, and how many seconds earlier the first Turret finished
	// (NoTurretLead when none finished within a minute of the arrival).
	MutaArrivalKnown     bool
	TurretsAtMutaArrival uint8
	TurretLeadOnMutas    int16
	WorkersLostToMutas   uint16
	// Income is minerals plus gas gathered in each full minute; Workers is the workers alive at each minute.
	Income  []uint16
	Workers []uint16
}

const NoTurretLead = math.MinInt16

// Path is the newest file holding this replay.
func (r *Replay) Path() string {
	if len(r.Paths) == 0 {
		return ""
	}
	return r.Paths[0].Path
}

func (r *Replay) FileName() string { return filepath.Base(r.Path()) }

func (r *Replay) ModTime() time.Time {
	if len(r.Paths) == 0 {
		return time.Time{}
	}
	return r.Paths[0].ModTime
}

func (r *Replay) PlayerID(ordinal uint8) int64 { return PlayerID(r.ID, ordinal) }

// OneOnOne mirrors the global filter's definition: exactly two non-observer
// players on two distinct teams.
func (r *Replay) OneOnOne() bool {
	count := 0
	var teams [2]uint8
	distinct := 0
	for i := range r.Players {
		p := &r.Players[i]
		if p.IsObserver() {
			continue
		}
		count++
		if count > 2 {
			return false
		}
		seen := false
		for j := 0; j < distinct; j++ {
			if teams[j] == p.Team {
				seen = true
			}
		}
		if !seen {
			teams[distinct] = p.Team
			distinct++
		}
	}
	return count == 2 && distinct == 2
}

// HasNonObserverComputer mirrors the global filter's "exclude computers" test.
// FingerprintEligible reports whether this game is inside the fingerprinting
// model's domain. The model is calibrated on two-human games on regular maps;
// money maps and bigger lobbies produce confident nonsense, so the player page
// never matches on them and compaction does not keep their vectors.
func (r *Replay) FingerprintEligible() bool {
	return r.MapKind != MapKindMoney && r.Flags.Has(FlagIsOneOnOne)
}

func (r *Replay) HasBot() bool {
	for i := range r.Players {
		if r.Players[i].IsBot() {
			return true
		}
	}
	return false
}

func (r *Replay) HasNonObserverComputer() bool {
	for i := range r.Players {
		if !r.Players[i].IsObserver() && r.Players[i].Type.IsComputer() {
			return true
		}
	}
	return false
}

// SortPaths orders files newest ModTime first, then by path for determinism.
func SortPaths(paths []FileRef) {
	sort.SliceStable(paths, func(i, j int) bool {
		if !paths[i].ModTime.Equal(paths[j].ModTime) {
			return paths[i].ModTime.After(paths[j].ModTime)
		}
		return paths[i].Path < paths[j].Path
	})
}

// IsAutosavePath reports whether a file lives under StarCraft's Autosave
// folder, the only evidence that the user actually played the game.
func IsAutosavePath(path string) bool {
	normalized := strings.ReplaceAll(path, "\\", "/")
	return strings.Contains(strings.ToLower(normalized), "/autosave/")
}

// PlayerKey is the corpus-wide identity of a Battle.net player name.
func PlayerKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// SBKeyPrefix marks the key of a ShieldBattery account. A player is either a Battle.net name or a
// ShieldBattery account, never both: the same name on the two servers is two different people, and a
// ShieldBattery account keeps its key when it is renamed.
const SBKeyPrefix = "sb:"

func SBPlayerKey(userID uint32) string { return SBKeyPrefix + strconv.FormatUint(uint64(userID), 10) }

// SBUserIDFromKey returns the ShieldBattery account a key names, if it names one.
func SBUserIDFromKey(key string) (uint32, bool) {
	rest, ok := strings.CutPrefix(key, SBKeyPrefix)
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseUint(rest, 10, 32)
	return uint32(id), err == nil && id != 0
}

func IsSBKey(key string) bool { return strings.HasPrefix(key, SBKeyPrefix) }

type Player struct {
	Name           string
	Key            string
	Race           Race
	Type           PlayerType
	Team           uint8
	Slot           uint8
	ReplayPlayerID uint8
	Flags          PlayerFlags
	// PlayerOutcomeReason explains this player's result in one sentence, for the
	// debug overlay. Empty unless the parser filled it.
	PlayerOutcomeReason string
	Color               uint16
	APM                 uint16
	EAPM                uint16
	StartX              uint16
	StartY              uint16
	StartOclock         uint8
	LeaveSec            uint16
	LeaveReason         uint16
	Viewport            float32
	// UsedRecalls, CheckRecalls, ArmyRecalls, ProductionRecalls, ArmyCadence and MicroActions are skill.Commands, set with
	// PlayerHasSkillCommands.
	UsedRecalls       float32
	CheckRecalls      float32
	ArmyRecalls       float32
	ProductionRecalls float32
	ArmyCadence       float32
	MicroActions      float32
	// ArmyGroups is skill.RecallHabits, set with PlayerHasRecallHabits.
	ArmyGroups uint8
	// ProductionStyle is how the player kept producing after 14:00, Unknown when the game says too little.
	ProductionStyle prodstyle.Style
	HotkeyStream    []byte
	Fingerprint     *Fingerprint
	Cadence         *Cadence
	BotSignals      botdetect.Signal
}

func (p *Player) IsObserver() bool { return p.Flags.Has(PlayerObserver) }

func (p *Player) IsBot() bool { return p.BotSignals != 0 }

// Outcome is what happened to this player; TeamOutcome is what happened to
// their side. They differ whenever someone leaves a game their team then wins
// or loses without them, so only 1v1 guarantees they agree.
// PlayerOutcome is how this player personally fared; TeamOutcome is how their
// side fared. Never read one for the other.
func (p *Player) PlayerOutcome() models.Outcome {
	switch {
	case p.Flags.Has(PlayerResultNotScored):
		return models.OutcomeNotScored
	case p.Flags.Has(PlayerResultDisconnected):
		return models.OutcomeDisconnected
	}
	return outcomeOf(p.Flags, PlayerResultWon, PlayerResultLost)
}

func (p *Player) TeamOutcome() models.Outcome {
	if p.Flags.Has(PlayerResultNotScored) {
		return models.OutcomeNotScored
	}
	return outcomeOf(p.Flags, TeamResultWon, TeamResultLost)
}

func outcomeOf(flags, won, lost PlayerFlags) models.Outcome {
	switch {
	case flags.Has(won):
		return models.OutcomeWon
	case flags.Has(lost):
		return models.OutcomeLost
	default:
		return models.OutcomeUnknown
	}
}

// OutcomeFlags encodes an outcome into the won/lost bit pair it belongs in.
// A disconnect only applies to the player's own result, so the team pair maps
// it to nothing.
func OutcomeFlags(o models.Outcome, won, lost PlayerFlags) PlayerFlags {
	switch o {
	case models.OutcomeWon:
		return won
	case models.OutcomeLost:
		return lost
	case models.OutcomeDisconnected:
		if won == PlayerResultWon {
			return PlayerResultDisconnected
		}
		return 0
	case models.OutcomeNotScored:
		if won == PlayerResultWon {
			return PlayerResultNotScored
		}
		return 0
	default:
		return 0
	}
}
func (p *Player) IsHuman() bool    { return p.Type == PlayerTypeHuman }
func (p *Player) IsComputer() bool { return p.Type.IsComputer() }

// Fingerprint is one player's scfingerprint feature vector for a game.
type Fingerprint struct {
	Race           Race
	FeatureVersion uint16
	ModelTag       uint16
	Archive        bool
	Frames         int32
	CmdCount       int32
	Vector         []float64
}

// Cadence holds the army production rhythm metrics for one player in one
// game over the unit cadence window. Nil on Player when the window is empty
// or the player produced nothing eligible.
type Cadence struct {
	WindowSec     uint16
	Units         uint16
	Gaps          uint16
	RatePerMinute float64
	CVGap         float64
	Burstiness    float64
	Idle20Ratio   float64
	Score         float64
}

// NoPlayer marks a replay-level marker or an event with no source/target.
const NoPlayer uint8 = 255

type Marker struct {
	Feature uint16
	Sec     uint16
	Player  uint8
	Payload []byte
}

type CastCount struct {
	Order uint16
	Count uint16
}

// GameEvent is one worldstate timeline entry. The rarely populated attack
// composition and payload live behind Detail so the common event costs 16
// bytes instead of 88.
type GameEvent struct {
	Type                  uint16
	Sec                   uint16
	LocationBaseType      uint16
	Source                uint8
	Target                uint8
	LocationOclock        uint8
	LocationNaturalOclock uint8
	LocationMineralOnly   bool
	Detail                *EventDetail
}

type EventDetail struct {
	AttackUnits []uint16
	CastCounts  []CastCount
	Payload     []byte
}

func (e *GameEvent) AttackUnits() []uint16 {
	if e.Detail == nil {
		return nil
	}
	return e.Detail.AttackUnits
}

func (e *GameEvent) CastCounts() []CastCount {
	if e.Detail == nil {
		return nil
	}
	return e.Detail.CastCounts
}

func (e *GameEvent) Payload() []byte {
	if e.Detail == nil {
		return nil
	}
	return e.Detail.Payload
}

type ProdKind uint8

const (
	ProdTrain ProdKind = iota + 1
	ProdUnitMorph
	ProdBuildingMorph
	ProdBuild
	ProdTech
	ProdUpgrade
	ProdCast
)

func (k ProdKind) String() string {
	switch k {
	case ProdTrain:
		return "Train"
	case ProdUnitMorph:
		return "Unit Morph"
	case ProdBuildingMorph:
		return "Building Morph"
	case ProdBuild:
		return "Build"
	case ProdTech:
		return "Tech"
	case ProdUpgrade:
		return "Upgrade"
	case ProdCast:
		return "Targeted Order"
	}
	return ""
}

// Table returns the symbol table that Subject ids of this kind index.
func (k ProdKind) Table() *Table {
	switch k {
	case ProdTech:
		return Techs
	case ProdUpgrade:
		return Upgrades
	case ProdCast:
		return Orders
	}
	return Units
}

// ProdColumns is the struct-of-arrays production stream (7 bytes per event),
// sorted by second with original command order preserved within a second.
type ProdColumns struct {
	Sec     []uint16
	Player  []uint8
	Kind    []ProdKind
	Subject []uint16
	Count   []uint8
}

func (p *ProdColumns) Len() int { return len(p.Sec) }

func (p *ProdColumns) Append(sec uint16, player uint8, kind ProdKind, subject uint16, count uint8) {
	p.Sec = append(p.Sec, sec)
	p.Player = append(p.Player, player)
	p.Kind = append(p.Kind, kind)
	p.Subject = append(p.Subject, subject)
	p.Count = append(p.Count, count)
}

func (p *ProdColumns) Swap(i, j int) {
	p.Sec[i], p.Sec[j] = p.Sec[j], p.Sec[i]
	p.Player[i], p.Player[j] = p.Player[j], p.Player[i]
	p.Kind[i], p.Kind[j] = p.Kind[j], p.Kind[i]
	p.Subject[i], p.Subject[j] = p.Subject[j], p.Subject[i]
	p.Count[i], p.Count[j] = p.Count[j], p.Count[i]
}

func (p *ProdColumns) Less(i, j int) bool { return p.Sec[i] < p.Sec[j] }

// SortBySecond orders events by second, keeping original order within a second.
func (p *ProdColumns) SortBySecond() { sort.Stable(p) }

// Clip reallocates every column to its exact length, dropping the slack that
// incremental appends leave behind.
func (p *ProdColumns) Clip() {
	p.Sec = slices.Clone(p.Sec)
	p.Player = slices.Clone(p.Player)
	p.Kind = slices.Clone(p.Kind)
	p.Subject = slices.Clone(p.Subject)
	p.Count = slices.Clone(p.Count)
}

// SubjectName resolves event i's subject through the table for its kind.
func (p *ProdColumns) SubjectName(i int) string {
	return p.Kind[i].Table().Name(p.Subject[i])
}

type ChatLine struct {
	Player uint8
	Sec    uint16
	Text   string
}

type AllianceTimeline struct {
	Snapshots []AllianceSnapshot
}

// AllianceSnapshot is one observed team topology; Teams hold player ordinals.
type AllianceSnapshot struct {
	Sec      uint16
	Stacking bool
	Teams    [][]uint8
}

// MapLayout is interned per map so replays on the same map share a pointer.
type MapLayout struct {
	Name        string
	WidthTiles  uint16
	HeightTiles uint16
	Bases       []MapBase
}

type MapBase struct {
	Name             string
	Kind             string
	NaturalExpansion string
	Clock            uint8
	MineralOnly      bool
	CenterX          int32
	CenterY          int32
	Polygon          []MapPoint
	Chokes           []MapChoke
}

// MapChoke is a narrow passage out of a base's terrain, and the index in MapLayout.Bases of the base it
// leads to, or -1.
type MapChoke struct {
	X, Y int32
	To   int
}

type MapPoint struct {
	X int32
	Y int32
}

// ClampU16 narrows an int to uint16, saturating at both ends.
func ClampU16(v int) uint16 {
	if v < 0 {
		return 0
	}
	if v > 0xFFFF {
		return 0xFFFF
	}
	return uint16(v)
}

// ClampU8 narrows an int to uint8, saturating at both ends.
func ClampU8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 0xFF {
		return 0xFF
	}
	return uint8(v)
}
