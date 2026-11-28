package db

import "time"

// SessionCandidateRow is one of the user's games, with just enough to decide
// whether it belongs to the current session.
type SessionCandidateRow struct {
	ReplayID   int64
	ReplayDate string
	FilePath   string
	PlayerKey  string
	PlayerName string
}

// SessionReplayRow is the game-level half of a session game.
type SessionReplayRow struct {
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
	Matchup             string
	TeamStacking        bool
	TeamInfoIncomplete  bool
}

// SessionPlayerAPMRow carries the per-game APM the session summary averages.
type SessionPlayerAPMRow struct {
	ReplayID  int64
	PlayerKey string
	APM       int64
	EAPM      int64
	// LeaveSec is when this player left, in seconds from the start. Zero means
	// they never left: an SC:R replay keeps recording after a player drops, so
	// the replay's own length is the whole game, not this player's share of it.
	LeaveSec int64
	// Dropped records that this player's Leave Game carried the "Dropped"
	// reason: they lost the connection rather than deciding to stop playing.
	Dropped bool
}

// CoPlayerRow is one person the user has shared games with, and how often.
type CoPlayerRow struct {
	PlayerKey  string
	PlayerName string
	Games      int
	LastPlayed time.Time
}
