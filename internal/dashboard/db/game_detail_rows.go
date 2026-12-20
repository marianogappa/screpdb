package db

import "github.com/marianogappa/screpdb/internal/botdetect"

type ReplaySummaryRow struct {
	ReplayID           int64
	ReplayDate         string
	FileName           string
	FilePath           string
	FileChecksum       string
	MapName            string
	MapKind            string
	MapTileWidth       int
	MapTileHeight      int
	GameSource         string
	LobbyKind          string
	DurationSeconds    int64
	GameType           string
	Matchup            string
	TeamStacking       bool
	TeamInfoIncomplete bool
}

type ReplayPlayerDetailRow struct {
	PlayerID            int64
	PlayerKey           string
	Name                string
	Color               string
	Race                string
	Team                int64
	TeamWon             bool
	StartLocationOclock *int64
	APM                 int64
	EAPM                int64
	BotSignals          botdetect.Signal
}

type PatternValueRow struct {
	PatternName    string
	Value          string
	DetectedSecond int64
	Payload        string
}

type PlayerPatternValueRow struct {
	PlayerID       int64
	PatternName    string
	Value          string
	DetectedSecond int64
	Payload        string
}

type ReplayEventRow struct {
	EventType              string
	Second                 int64
	SourcePlayerID         *int64
	SourcePlayerName       string
	SourcePlayerColor      string
	TargetPlayerID         *int64
	TargetPlayerName       string
	TargetPlayerColor      string
	LocationBaseType       *string
	LocationBaseOclock     *int64
	LocationNaturalOfClock *int64
	LocationMineralOnly    *bool
	AttackUnitTypes        *string
	AttackCastCounts       *string
	Payload                *string
}

type PlayerOverviewSummaryRow struct {
	PlayerName  string
	GamesPlayed int64
	Wins        int64
	Undecided   int64
	AverageAPM  float64
	AverageEAPM float64
}

type PlayerRecentGameRow struct {
	ReplayID        int64
	ReplayDate      string
	FileName        string
	MapName         string
	MapKind         string
	GameSource      string
	LobbyKind       string
	DurationSeconds int64
	// FullDurationSeconds is the complete copy's length when DurationSeconds is the user's own, shorter one.
	FullDurationSeconds int64
	GameType            string
	TeamFormat          string
	Matchup             string
	TeamStacking        bool
	TeamInfoIncomplete  bool
	PlayersLabel        string
	WinnersLabel        string
}

type PlayerApmAggregateRow struct {
	PlayerKey   string
	PlayerName  string
	AverageAPM  float64
	GamesPlayed int64
}

type ReplayAllianceSnapshotRow struct {
	Second   int64
	Teams    [][]int64 // player row ids; a player in two cliques appears in both
	Stacking bool
}
