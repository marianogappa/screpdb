package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/skill"
)

// A gaming session is a run of games played in one sitting. Three constants
// define it:
//
//	gamingSessionGap     the quiet period that ends a session. Games closer
//	                     together than this belong to the same sitting.
//	gamingSessionRecency how recently the last game must have been for the
//	                     session to still count as live, which is what decides
//	                     whether the nav entry reads "Gaming Session" or
//	                     "Last Session".
//	gamingSessionMaxAge  how far back a finished session may be and still be
//	                     worth surfacing at all.
//
// The first two are the same span deliberately: a live session is "games no
// more than this far apart, ending no longer ago than this". The third is a
// separate judgement: a sitting from last year is history, not something the
// user is still coming back to.
const (
	gamingSessionGap     = 3 * time.Hour
	gamingSessionRecency = 3 * time.Hour
	gamingSessionMaxAge  = 90 * 24 * time.Hour
)

// gamingSessionPlayer is someone met during the session. Opponents and allies
// are the same shape but are reported separately: a win/loss record only means
// something against an opponent, and mixing the two made the list read as if
// the user had beaten their own team-mates.
type gamingSessionPlayer struct {
	PlayerKey   string   `json:"player_key"`
	PlayerName  string   `json:"player_name"`
	CountryCode string   `json:"country_code,omitempty"`
	Games       int      `json:"games"`
	Wins        int      `json:"wins"`
	Losses      int      `json:"losses"`
	Races       []string `json:"races,omitempty"`
	APM         int      `json:"apm,omitempty"`
	// PrimaryBadge is the same fingerprint/account identity mark the games and
	// players lists carry, resolved through the one shared resolver so a
	// player is never labelled differently on two surfaces.
	PrimaryBadge *IdentityBadge     `json:"primary_badge,omitempty"`
	Profile      *bnetProfileDetail `json:"profile,omitempty"`
	Skill        *skill.Placement   `json:"skill,omitempty"`
	BotGames     int64              `json:"bot_games,omitempty"`
}

type gamingSessionStats struct {
	Games     int `json:"games"`
	Wins      int `json:"wins"`
	Losses    int `json:"losses"`
	Undecided int `json:"undecided"`
	// Dropped counts the games the user lost the connection in. It is a
	// separate outcome from Undecided: a dropped game often does resolve, and
	// the resolution is a loss, but losing the link is not losing the game and
	// booking it as one would make a flaky night read as a bad one.
	Dropped int     `json:"dropped"`
	WinRate float64 `json:"win_rate"`
	// MedianAPM and MedianEAPM are medians rather than means because a game
	// the user quit in its first minute or two carries opening spam that reads
	// as 250+ APM and drags a mean far from how they actually played.
	MedianAPM  float64 `json:"median_apm"`
	MedianEAPM float64 `json:"median_eapm"`
	// APMByRace is the user's median APM in each race they played this session.
	// A race-switching session hides more than it shows behind one number:
	// Zerg and Protoss APM are not the same quantity, and pooling them makes
	// a number that describes neither.
	APMByRace map[string]float64 `json:"apm_by_race,omitempty"`
	// Skill is the median of the user's per-game Skill this session, once
	// sessionSkillMinGames of its games are rated. A player's profile tier
	// reads months of games and barely moves in one night; this one does.
	Skill      *skill.Placement `json:"skill,omitempty"`
	SkillGames int              `json:"skill_games,omitempty"`
	// ProfileSkill is the tier the user's profile reads, so the session's can
	// say whether tonight went above or below it.
	ProfileSkill    *skill.Placement `json:"profile_skill,omitempty"`
	DurationSeconds int64            `json:"duration_seconds"`
	PlayedSeconds   int64            `json:"played_seconds"`
	StartedAt       string           `json:"started_at"`
	EndedAt         string           `json:"ended_at"`
	Matchups        map[string]int   `json:"matchups"`
	RacesPlayed     map[string]int   `json:"races_played"`
	Maps            map[string]int   `json:"maps"`
}

type gamingSessionResponse struct {
	HasSession bool   `json:"has_session"`
	Active     bool   `json:"active"`
	PlayerKey  string `json:"player_key,omitempty"`
	// YouPlayerKey is the user's profile in their latest played game, session or not.
	YouPlayerKey string                 `json:"you_player_key,omitempty"`
	Stats        gamingSessionStats     `json:"stats"`
	Opponents    []gamingSessionPlayer  `json:"opponents"`
	Allies       []gamingSessionPlayer  `json:"allies"`
	Games        []workflowGameListItem `json:"games"`
	Regulars     []sessionRegular       `json:"regulars"`
}

// sessionGameRow is one of the user's games, as the session builder needs it.
type sessionGameRow struct {
	ReplayID   int64
	PlayedAt   time.Time
	PlayerKey  string
	PlayerName string
}

// gamingSessionWindow walks the user's games newest-first and returns the
// bounds of the most recent session: every game reachable from the newest one
// without a gap longer than gamingSessionGap. It says nothing about how long
// ago that was; gamingSessionIsLive and gamingSessionIsRecentEnough answer
// that, so a finished sitting can still be shown as the last session.
func gamingSessionWindow(rows []sessionGameRow) (start, end time.Time, count int, ok bool) {
	if len(rows) == 0 {
		return time.Time{}, time.Time{}, 0, false
	}
	latest := rows[0].PlayedAt
	earliest := latest
	count = 1
	for i := 1; i < len(rows); i++ {
		if earliest.Sub(rows[i].PlayedAt) > gamingSessionGap {
			break
		}
		earliest = rows[i].PlayedAt
		count++
	}
	return earliest, latest, count, true
}

// gamingSessionIsLive reports whether the session ending at end is still the
// one the user is sitting in, rather than one they have walked away from.
func gamingSessionIsLive(end, now time.Time) bool {
	return now.Sub(end) <= gamingSessionRecency
}

// gamingSessionIsRecentEnough bounds how stale a finished session may be before
// it stops being offered. Without it a user who played once and stopped would
// keep a "Last Session" entry pointing at a sitting from years ago.
func gamingSessionIsRecentEnough(end, now time.Time) bool {
	return now.Sub(end) <= gamingSessionMaxAge
}

// autosaveOnly reports whether a replay came from StarCraft's own Autosave
// folder. Only autosaved replays evidence that the user actually sat down and
// played: a replay they downloaded or were sent says nothing about their
// session.
func autosaveOnly(filePath string) bool {
	normalized := strings.ReplaceAll(filePath, "\\", "/")
	return strings.Contains(strings.ToLower(normalized), "/autosave/")
}

func (d *Dashboard) gamingSession(ctx context.Context) (*gamingSessionResponse, error) {
	empty := &gamingSessionResponse{
		Opponents: []gamingSessionPlayer{},
		Allies:    []gamingSessionPlayer{},
		Games:     []workflowGameListItem{},
		Regulars:  []sessionRegular{},
		Stats:     gamingSessionStats{Matchups: map[string]int{}, RacesPlayed: map[string]int{}, Maps: map[string]int{}},
	}
	youKeys := d.loadYouKeys()
	if len(youKeys) == 0 {
		return empty, nil
	}
	if view := d.corpusView(); view != nil {
		empty.YouPlayerKey = latestPlayedKey(view.Snapshot(), youKeys)
	}
	rows, err := d.dbStore.ListRecentAutosaveGamesForPlayers(ctx, sortedKeys(youKeys), gamingSessionCandidateLimit)
	if err != nil {
		return nil, fmt.Errorf("loading session candidates: %w", err)
	}
	candidates := make([]sessionGameRow, 0, len(rows))
	for _, row := range rows {
		if !autosaveOnly(row.FilePath) {
			continue
		}
		playedAt, err := parseReplayDate(row.ReplayDate)
		if err != nil {
			continue
		}
		candidates = append(candidates, sessionGameRow{
			ReplayID:   row.ReplayID,
			PlayedAt:   playedAt,
			PlayerKey:  row.PlayerKey,
			PlayerName: row.PlayerName,
		})
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].PlayedAt.After(candidates[j].PlayedAt) })

	now := time.Now()
	// The regulars list is about who the user plays with, not about this
	// sitting, so it is built whether or not a session is showable.
	regulars, err := d.sessionRegulars(ctx, youKeys, now)
	if err != nil {
		return nil, err
	}
	empty.Regulars = regulars
	d.refreshRegularsInBackground(regulars, now)

	_, end, count, ok := gamingSessionWindow(candidates)
	if !ok || count == 0 || !gamingSessionIsRecentEnough(end, now) {
		return empty, nil
	}
	sessionRows := candidates[:count]
	replayIDs := make([]int64, 0, len(sessionRows))
	for _, row := range sessionRows {
		replayIDs = append(replayIDs, row.ReplayID)
	}

	games, err := d.workflowGameListItemsByReplayIDs(replayIDs)
	if err != nil {
		return nil, err
	}
	apmByGamePlayer, err := d.sessionAPMByGamePlayer(ctx, replayIDs)
	if err != nil {
		return nil, err
	}
	resp := empty
	resp.HasSession = true
	resp.Active = gamingSessionIsLive(end, now)
	resp.PlayerKey = sessionRows[0].PlayerKey
	resp.Games = games
	resp.Stats = summarizeGamingSession(sessionRows, games, apmByGamePlayer, youKeys)
	resp.Stats.Skill, resp.Stats.SkillGames = d.sessionSkill(replayIDs, youKeys)
	if resp.Stats.Skill != nil {
		if profile := d.playerSkill(resp.PlayerKey); profile != nil {
			resp.Stats.ProfileSkill = &profile.Combined
		}
	}
	opponents, allies := gamingSessionPlayers(games, apmByGamePlayer, youKeys)
	resp.Opponents = d.withBnetProfiles(ctx, opponents)
	resp.Allies = d.withBnetProfiles(ctx, allies)
	return resp, nil
}

// sessionSkillMinGames is how many rated games a session needs before it shows
// a Skill tier: fewer and one unusual game decides it.
const sessionSkillMinGames = 3

// sessionSkill is the median of the user's per-game Skill over the session's
// rated games, and how many games were rated. It is nil below
// sessionSkillMinGames, and while the engine is off, since Skill is an engine
// feature.
func (d *Dashboard) sessionSkill(replayIDs []int64, youKeys map[string]struct{}) (*skill.Placement, int) {
	if d.library == nil || !d.enginePassEnabled {
		return nil, 0
	}
	model, err := skill.Load()
	if err != nil {
		crashreport.Handle(err, nil, false)
		return nil, 0
	}
	view := d.library.lib.View()
	var placements []skill.Placement
	for _, id := range replayIDs {
		rec, ok := view.ByID(id)
		if !ok {
			continue
		}
		for ordinal, rated := range rateGameOrOwnCopy(model, view.Snapshot(), rec).players {
			if _, mine := youKeys[rec.Players[ordinal].Key]; mine && rated.result.Combined != nil {
				placements = append(placements, *rated.result.Combined)
				break
			}
		}
	}
	if len(placements) < sessionSkillMinGames {
		return nil, len(placements)
	}
	placement := gamesPlacement(model, "", placements)
	return &placement, len(placements)
}

// gamingSessionCandidateLimit bounds the newest-first scan the session builder
// walks. A session cannot plausibly contain more games than this, and the walk
// stops at the first gap anyway, so it only ever caps pathological data.
const gamingSessionCandidateLimit = 300

func sortedKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// gameWinnerKnown mirrors the frontend's `players.some(team_won)` derivation:
// a game where nobody won was never resolved, which is a different fact from a
// loss.
func gameWinnerKnown(game workflowGameListItem) bool {
	for _, player := range game.Players {
		if player.TeamWon {
			return true
		}
	}
	return false
}

// playerTimeInGame is how long the user was actually in a game. An SC:R replay
// keeps recording after a player drops, so its own length is the whole game and
// counting it as time played overstates a session badly: a run of team games
// the user died early in can sum to more wall-clock time than the sitting
// lasted. Their leave stamp is the real answer; zero means they were still
// there at the end, which is the replay's full length.
func playerTimeInGame(replaySeconds, leaveSec int64) int64 {
	if leaveSec <= 0 || leaveSec > replaySeconds {
		return replaySeconds
	}
	return leaveSec
}

func replayDurationSeconds(games []workflowGameListItem, replayID int64) int64 {
	for _, game := range games {
		if game.ReplayID == replayID {
			return game.DurationSeconds
		}
	}
	return 0
}

func summarizeGamingSession(rows []sessionGameRow, games []workflowGameListItem, apm map[gamePlayerKey]sessionAPM, youKeys map[string]struct{}) gamingSessionStats {
	stats := gamingSessionStats{
		Matchups:    map[string]int{},
		RacesPlayed: map[string]int{},
		Maps:        map[string]int{},
	}
	if len(rows) == 0 {
		return stats
	}
	stats.Games = len(games)
	first, last := rows[len(rows)-1], rows[0]
	stats.StartedAt = first.PlayedAt.Format(time.RFC3339)

	userSeconds := map[int64]int64{}
	var apms, eapms []float64
	apmsByRace := map[string][]float64{}
	for _, game := range games {
		if game.MapName != "" {
			stats.Maps[game.MapName]++
		}
		if game.Matchup != "" {
			stats.Matchups[game.Matchup]++
		}
		for _, player := range game.Players {
			if _, mine := youKeys[normalizePlayerKey(player.PlayerKey)]; !mine {
				continue
			}
			if player.Race != "" {
				stats.RacesPlayed[player.Race]++
			}
			own, haveOwn := apm[gamePlayerKey{ReplayID: game.ReplayID, PlayerKey: normalizePlayerKey(player.PlayerKey)}]
			// The record is about the user, so it reads their own outcome rather
			// than their team's: they can lose a game their side goes on to win,
			// and a replay establishes the personal result far more often than the
			// team one. The per-game glyph in the list beside it reads the same
			// field, so the two always agree.
			switch {
			case own.Dropped || player.PlayerOutcome == models.OutcomeDisconnected.String():
				stats.Dropped++
			case player.PlayerOutcome == models.OutcomeWon.String():
				stats.Wins++
			case player.PlayerOutcome == models.OutcomeLost.String():
				stats.Losses++
			default:
				stats.Undecided++
			}
			if haveOwn && own.APM > 0 {
				apms = append(apms, float64(own.APM))
				eapms = append(eapms, float64(own.EAPM))
				if player.Race != "" {
					apmsByRace[player.Race] = append(apmsByRace[player.Race], float64(own.APM))
				}
			}
			userSeconds[game.ReplayID] = playerTimeInGame(game.DurationSeconds, own.LeaveSec)
			stats.PlayedSeconds += userSeconds[game.ReplayID]
		}
	}
	// A replay is dated from its start, so the sitting runs to when the user
	// left the last game, not to the moment it began. That is their own time in
	// it, not the replay's length: a complete copy keeps recording long after
	// they quit.
	lastSeconds, ok := userSeconds[last.ReplayID]
	if !ok {
		lastSeconds = replayDurationSeconds(games, last.ReplayID)
	}
	sessionEnd := last.PlayedAt.Add(time.Duration(lastSeconds) * time.Second)
	stats.EndedAt = sessionEnd.Format(time.RFC3339)
	stats.DurationSeconds = int64(sessionEnd.Sub(first.PlayedAt).Seconds())
	if len(apms) > 0 {
		stats.MedianAPM = medianFloat(apms)
		stats.MedianEAPM = medianFloat(eapms)
	}
	if len(apmsByRace) > 1 {
		stats.APMByRace = make(map[string]float64, len(apmsByRace))
		for race, values := range apmsByRace {
			stats.APMByRace[race] = medianFloat(values)
		}
	}
	// Over every game the user actually played out, undecided ones included,
	// because that is the number the tile sits beside: a rate out of the
	// decided games alone reads as wrong next to a record that carries them.
	// Dropped games are the exception, and they are excluded for the same
	// reason they are not booked as losses — the user never got to play them to
	// a finish, so counting them would be scoring a game that did not happen.
	if rated := stats.Games - stats.Dropped; rated > 0 {
		stats.WinRate = float64(stats.Wins) / float64(rated)
	}
	return stats
}

// gamingSessionPlayers splits everyone the user shared a game with into the
// people they played against and the people they played with. Wins and losses
// are from the user's point of view and are only tallied for opponents; an ally
// shares the user's result, so a record against them would be meaningless. A
// game with no determined winner tallies no record either: reading the user's
// missing win as a loss would invent a win for the opponent. A game the user
// dropped out of is skipped for the same reason it is kept out of the session
// record: whatever the replay resolved to, the connection decided it.
func gamingSessionPlayers(games []workflowGameListItem, apm map[gamePlayerKey]sessionAPM, youKeys map[string]struct{}) (opponents, allies []gamingSessionPlayer) {
	type accumulator struct {
		player  *gamingSessionPlayer
		races   map[string]struct{}
		apmSum  int
		apmSeen int
	}
	opponentAcc := map[string]*accumulator{}
	allyAcc := map[string]*accumulator{}

	for _, game := range games {
		winnerKnown := gameWinnerKnown(game)
		youWon := false
		youDropped := false
		var youTeam int64 = -1
		for _, player := range game.Players {
			key := normalizePlayerKey(player.PlayerKey)
			if _, mine := youKeys[key]; !mine {
				continue
			}
			youWon = player.PlayerOutcome == models.OutcomeWon.String()
			youDropped = apm[gamePlayerKey{ReplayID: game.ReplayID, PlayerKey: key}].Dropped
			youTeam = player.Team
			break
		}
		if youTeam < 0 {
			continue
		}
		for _, player := range game.Players {
			key := normalizePlayerKey(player.PlayerKey)
			if _, mine := youKeys[key]; mine || key == "" {
				continue
			}
			isAlly := player.Team == youTeam
			bucket := opponentAcc
			if isAlly {
				bucket = allyAcc
			}
			entry, ok := bucket[key]
			if !ok {
				entry = &accumulator{
					player: &gamingSessionPlayer{PlayerKey: key, PlayerName: player.Name, CountryCode: player.CountryCode},
					races:  map[string]struct{}{},
				}
				bucket[key] = entry
			}
			entry.player.Games++
			if entry.player.CountryCode == "" {
				entry.player.CountryCode = player.CountryCode
			}
			if player.Race != "" {
				entry.races[player.Race] = struct{}{}
			}
			if stat, ok := apm[gamePlayerKey{ReplayID: game.ReplayID, PlayerKey: key}]; ok && stat.APM > 0 {
				entry.apmSum += int(stat.APM)
				entry.apmSeen++
			}
			if isAlly || !winnerKnown || youDropped {
				continue
			}
			if youWon {
				entry.player.Losses++
			} else {
				entry.player.Wins++
			}
		}
	}

	finish := func(bucket map[string]*accumulator) []gamingSessionPlayer {
		out := make([]gamingSessionPlayer, 0, len(bucket))
		for _, entry := range bucket {
			races := make([]string, 0, len(entry.races))
			for race := range entry.races {
				races = append(races, race)
			}
			sort.Strings(races)
			entry.player.Races = races
			if entry.apmSeen > 0 {
				entry.player.APM = entry.apmSum / entry.apmSeen
			}
			out = append(out, *entry.player)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Games != out[j].Games {
				return out[i].Games > out[j].Games
			}
			return strings.ToLower(out[i].PlayerName) < strings.ToLower(out[j].PlayerName)
		})
		return out
	}
	return finish(opponentAcc), finish(allyAcc)
}

// withBnetProfiles attaches whatever cached Battle.net profile we already hold
// for each player. Cache-only, so it spends no bridge budget.
func (d *Dashboard) withBnetProfiles(ctx context.Context, players []gamingSessionPlayer) []gamingSessionPlayer {
	if len(players) == 0 {
		return players
	}
	keys := make([]string, 0, len(players))
	for _, player := range players {
		keys = append(keys, player.PlayerKey)
	}
	details := d.bnetProfileDetailsByPlayerKeys(ctx, keys)
	skillByPlayer := d.skillByPlayer(ctx)
	botGames := d.botGamesByPlayerKey()
	for i := range players {
		players[i].PrimaryBadge = d.primaryIdentityBadge(players[i].PlayerKey)
		players[i].BotGames = botGames[players[i].PlayerKey]
		if s, ok := skillByPlayer[players[i].PlayerKey]; ok {
			players[i].Skill = &s
		}
		detail, ok := details[players[i].PlayerKey]
		if !ok {
			continue
		}
		d.fillLocalPlayerKeys(ctx, detail)
		players[i].Profile = detail
		if players[i].CountryCode == "" {
			players[i].CountryCode = detail.CountryCode
		}
	}
	return players
}

func (d *Dashboard) handlerGamingSession(w http.ResponseWriter, r *http.Request) {
	session, err := d.gamingSession(r.Context())
	if err != nil {
		http.Error(w, "failed to build gaming session", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(session)
}

// sessionAPM is one player's APM in one game.
type sessionAPM struct {
	APM      int64
	EAPM     int64
	LeaveSec int64
	Dropped  bool
}

// gamePlayerKey identifies one player in one game, which is the grain the
// session needs: the same person appears in several games, and the same game
// holds several people.
type gamePlayerKey struct {
	ReplayID  int64
	PlayerKey string
}

func (d *Dashboard) sessionAPMByGamePlayer(ctx context.Context, replayIDs []int64) (map[gamePlayerKey]sessionAPM, error) {
	rows, err := d.dbStore.ListPlayerAPMByReplayIDs(ctx, replayIDs)
	if err != nil {
		return nil, fmt.Errorf("loading session APM: %w", err)
	}
	out := make(map[gamePlayerKey]sessionAPM, len(rows))
	for _, row := range rows {
		out[gamePlayerKey{ReplayID: row.ReplayID, PlayerKey: row.PlayerKey}] = sessionAPM{APM: row.APM, EAPM: row.EAPM, LeaveSec: row.LeaveSec, Dropped: row.Dropped}
	}
	return out, nil
}

// workflowGameListItemsByReplayIDs builds the same game rows the games list
// renders, for an explicit set of replays, so the session view can reuse that
// rendering wholesale instead of growing a second shape for the same thing.
func (d *Dashboard) workflowGameListItemsByReplayIDs(replayIDs []int64) ([]workflowGameListItem, error) {
	rows, err := d.dbStore.ListReplaysByIDs(d.ctx, replayIDs)
	if err != nil {
		return nil, fmt.Errorf("loading session games: %w", err)
	}
	items := make([]workflowGameListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, workflowGameListItem{
			ReplayID:            row.ReplayID,
			ReplayDate:          row.ReplayDate,
			FileName:            row.FileName,
			MapName:             row.MapName,
			MapKind:             row.MapKind,
			GameSource:          row.GameSource,
			LobbyKind:           row.LobbyKind,
			DurationSeconds:     row.DurationSeconds,
			FullDurationSeconds: row.FullDurationSeconds,
			GameType:            row.GameType,
			Matchup:             row.Matchup,
			TeamStacking:        row.TeamStacking,
			TeamInfoIncomplete:  row.TeamInfoIncomplete,
			Players:             []workflowGameListPlayer{},
			Featuring:           []string{},
		})
	}
	if err := d.populateWorkflowGameListPlayers(items); err != nil {
		return nil, err
	}
	if err := d.populateWorkflowGameListFeaturing(items); err != nil {
		return nil, err
	}
	return items, nil
}

// replayDateLayouts accepts the RFC3339 form the store emits, plus older
// layouts so a legacy value still parses rather than silently dropping a game
// out of the session.
var replayDateLayouts = []string{
	time.RFC3339,
	"2006-01-02 15:04:05 -0700 MST",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05",
}

func parseReplayDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range replayDateLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised replay date %q", value)
}
