package dashboard

import (
	"math"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/skill"
)

// Skill status of a game. The model was fitted on 1v1 ladder games of 8:00 or more on regular maps; team
// games and money maps are still rated, with caveats the tab shows, but short and custom-rules games are not.
const (
	skillStatusOK       = "ok"
	skillStatusTooShort = "too_short"
	skillStatusCustom   = "custom_rules"

	skillCaveatTeamGame = "team_game"
	skillCaveatMoneyMap = "money_map"
)

// workflowPlayerSkill places one player's game on the four skill tiers. Metrics hold every measured metric;
// the engine ones (unspent resources against income, idle production) only exist in engine mode.
type workflowPlayerSkill struct {
	Combined  *skill.Placement           `json:"combined,omitempty"`
	Confident bool                       `json:"confident"`
	Metrics   map[string]skill.Placement `json:"metrics"`
}

func (d *Dashboard) populateSkill(detail *workflowGameDetail) {
	model, err := skill.Load()
	if err != nil {
		crashreport.Handle(err, nil, false)
		return
	}
	if d.library == nil {
		return
	}
	rec, ok := d.library.lib.Snapshot().ByID(detail.ReplayID)
	if !ok {
		return
	}
	g := rateGame(model, rec)
	detail.SkillStatus, detail.SkillCaveats = g.status, g.caveats
	if g.status == skillStatusOK {
		detail.SkillModel = skillModelSummary(model)
	}
	for ordinal, r := range g.players {
		id := library.PlayerID(rec.ID, uint8(ordinal))
		for i := range detail.Players {
			if detail.Players[i].PlayerID == id {
				detail.Players[i].Skill = &workflowPlayerSkill{Combined: r.result.Combined, Confident: r.result.Confident, Metrics: r.result.Metrics}
			}
		}
	}
	for ordinal := range g.leftEarly {
		id := library.PlayerID(rec.ID, uint8(ordinal))
		for i := range detail.Players {
			if detail.Players[i].PlayerID == id {
				detail.Players[i].SkillLeftEarly = true
			}
		}
	}
}

type ratedGame struct {
	status  string
	caveats []string
	players map[int]ratedPlayer
	// leftEarly are the humans not rated because they played less than skill.MinGameSeconds.
	leftEarly map[int]bool
}

type ratedPlayer struct {
	race   string
	date   time.Time
	values map[string]float64
	result skill.Result
}

// rateGame rates every human of a game with trusted engine data; status is empty when the game has no
// Skill tab at all.
func rateGame(model *skill.Model, rec *library.Replay) ratedGame {
	var humans []int
	for i := range rec.Players {
		if p := &rec.Players[i]; p.IsHuman() && !p.IsObserver() {
			humans = append(humans, i)
		}
	}
	// Skill is an engine feature: without trusted engine data the game simply has no Skill tab.
	if rec.EngineData == nil || rec.EngineData.LowConfidence || len(humans) < 2 {
		return ratedGame{}
	}
	switch {
	case rec.MapKind == library.MapKindUseMapSettings:
		return ratedGame{status: skillStatusCustom}
	case int(rec.Duration) < skill.MinGameSeconds:
		return ratedGame{status: skillStatusTooShort}
	}
	g := ratedGame{status: skillStatusOK, caveats: []string{}, players: map[int]ratedPlayer{}, leftEarly: map[int]bool{}}
	if len(humans) != 2 {
		g.caveats = append(g.caveats, skillCaveatTeamGame)
	}
	if rec.MapKind == library.MapKindMoney {
		g.caveats = append(g.caveats, skillCaveatMoneyMap)
	}
	scorecards := map[uint8]library.EnginePlayer{}
	for _, p := range rec.EngineData.Players {
		scorecards[p.Slot] = p
	}
	for _, ordinal := range humans {
		p := &rec.Players[ordinal]
		if p.APM < skill.MinAPM || p.IsBot() {
			continue
		}
		race := skillRace(p.Race)
		if race == "" {
			continue
		}
		// The model was fitted on players who played 8:00 or more; in a team game a player eliminated at 4:00
		// keeps a few busy Gateways for two minutes and would read Pro.
		if e, ok := scorecards[p.Slot]; ok && playedSeconds(e) < skill.MinGameSeconds {
			g.leftEarly[ordinal] = true
			continue
		}
		values := skillValues(p)
		if e, ok := scorecards[p.Slot]; ok {
			addFinite(values, skill.UnspentPerIncome, e.UnspentPerIncome)
			addFinite(values, skill.ProductionIdle, e.ProductionIdleShare)
			addFinite(values, skill.IdleArmy, e.IdleArmyShare)
			if micro, ok := values[skill.MicroActions]; ok {
				values[skill.MicroActions] = skill.ScaledMicro(micro, float64(e.ArmyValue))
			}
			if cadence, ok := values[skill.ArmyCadence]; ok {
				values[skill.ArmyCadence] = skill.StartedCadence(cadence, float64(e.ArmyStartCadence))
			}
		}
		g.players[ordinal] = ratedPlayer{race: race, date: rec.Date, values: values, result: model.Evaluate(race, opponentRace(rec, humans, ordinal), skillContext(rec, len(humans)), values)}
	}
	return g
}

// rateGameOrOwnCopy is rateGame, except that a complete copy without usable engine data is rated from the
// user's own recording of the game when the engine could run that one. Players stay keyed by rec's ordinals.
func rateGameOrOwnCopy(model *skill.Model, snap *library.Snapshot, rec *library.Replay) ratedGame {
	own, ok := ownCopyForSkill(snap, rec)
	if !ok {
		return rateGame(model, rec)
	}
	g := rateGame(model, own)
	ordinalByKey := make(map[string]int, len(rec.Players))
	for i := range rec.Players {
		ordinalByKey[rec.Players[i].Key] = i
	}
	players := make(map[int]ratedPlayer, len(g.players))
	for ownOrdinal, r := range g.players {
		if ordinal, ok := ordinalByKey[own.Players[ownOrdinal].Key]; ok {
			players[ordinal] = r
		}
	}
	leftEarly := make(map[int]bool, len(g.leftEarly))
	for ownOrdinal := range g.leftEarly {
		if ordinal, ok := ordinalByKey[own.Players[ownOrdinal].Key]; ok {
			leftEarly[ordinal] = true
		}
	}
	g.players, g.leftEarly = players, leftEarly
	return g
}

func ownCopyForSkill(snap *library.Snapshot, rec *library.Replay) (*library.Replay, bool) {
	if snap == nil || !rec.Flags.Has(library.FlagIsCompleteCopy) || rec.EngineData != nil && !rec.EngineData.LowConfidence {
		return nil, false
	}
	ownPath, ok := library.CompleteBasePath(rec.Path())
	if !ok {
		return nil, false
	}
	own, ok := snap.ByPath(ownPath)
	if !ok || own == rec || own.EngineData == nil || own.EngineData.LowConfidence {
		return nil, false
	}
	return own, true
}

// skillValues are the fast-pass metrics, measured as scripts/skill-mine measured them.
func skillValues(p *library.Player) map[string]float64 {
	values := map[string]float64{skill.EAPM: float64(p.EAPM)}
	if p.Flags.Has(library.PlayerHasSkillCommands) {
		values[skill.UsedRecalls] = float64(p.UsedRecalls)
		values[skill.CheckRecalls] = float64(p.CheckRecalls)
		values[skill.ArmyRecalls] = float64(p.ArmyRecalls)
		values[skill.ProdRecalls] = float64(p.ProductionRecalls)
		values[skill.ArmyCadence] = float64(p.ArmyCadence)
		values[skill.MicroActions] = float64(p.MicroActions)
	}
	return values
}

func addFinite(values map[string]float64, key string, v float32) {
	if f := float64(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
		values[key] = f
	}
}

// opponentRace is the other player's race in a 1v1, and "" in team games.
func opponentRace(rec *library.Replay, humans []int, ordinal int) string {
	if len(humans) != 2 {
		return ""
	}
	for _, o := range humans {
		if o != ordinal {
			return skillRace(rec.Players[o].Race)
		}
	}
	return ""
}

func skillRace(r library.Race) string {
	switch r {
	case library.RaceTerran:
		return "T"
	case library.RaceProtoss:
		return "P"
	case library.RaceZerg:
		return "Z"
	}
	return ""
}

func skillContext(rec *library.Replay, humans int) string {
	switch {
	case rec.MapKind == library.MapKindMoney:
		return skill.ContextMoney
	case humans != 2:
		return skill.ContextTeamRegular
	}
	return skill.ContextOneVsOne
}

// playedSeconds converts the scorecard's length, counted in economy samples, into game seconds.
func playedSeconds(e library.EnginePlayer) int {
	return engine.Second(int32(e.Seconds) * engine.EconomyEveryFrames)
}
