package dashboard

import (
	"sort"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/skill"
)

// minSkillGames is how many rated games a player needs before their page shows a Skill average: one game
// is a guess, a handful starts to say something about the player.
const minSkillGames = 5

// skillWindow is how far back from a player's latest rated game their Skill average reads, so an improving
// player is not held back by their old games. It runs from the latest game rather than today, so a player who
// stopped playing still has an average.
const skillWindow = 91 * 24 * time.Hour

// workflowPlayerSkillSummary averages a player's rated games: positions on the tier axis, so a Zerg's
// numbers and a Terran's average on one scale.
type workflowPlayerSkillSummary struct {
	Games    int                        `json:"games"`
	Combined skill.Placement            `json:"combined"`
	Metrics  map[string]skill.Placement `json:"metrics"`
	Pills    []workflowSkillPill        `json:"pills"`
	Model    *workflowSkillModel        `json:"model"`
	// Timeline is every rated game, oldest first, for the evolution chart.
	Timeline []workflowSkillPoint `json:"timeline"`
	// WindowFrom is where the games the average reads start, when skillWindow left older games out.
	WindowFrom string `json:"window_from,omitempty"`
}

type workflowSkillPoint struct {
	ReplayID int64   `json:"replay_id"`
	Date     string  `json:"date"`
	Position float64 `json:"position"`
}

// workflowSkillPill is a habit seen in most of a player's rated games.
type workflowSkillPill struct {
	Key   string `json:"key"`
	Games int    `json:"games"`
	Of    int    `json:"of"`
}

// skillHabits are the habits that set players apart in the ladder games: each held in a fifth or more of one
// tier's games and almost none of another's. A habit becomes a pill when most of a player's games show it.
var skillHabits = []struct {
	key  string
	seen func(v map[string]float64) (bool, bool)
}{
	{"no_hotkeys", func(v map[string]float64) (bool, bool) {
		used, ok1 := v[skill.UsedRecalls]
		checks, ok2 := v[skill.CheckRecalls]
		return used+checks < 1, ok1 && ok2
	}},
	{"never_checks_hotkeys", func(v map[string]float64) (bool, bool) {
		used, ok1 := v[skill.UsedRecalls]
		checks, ok2 := v[skill.CheckRecalls]
		return used >= 3 && checks < 1, ok1 && ok2
	}},
	{"hotkey_cycler", func(v map[string]float64) (bool, bool) {
		checks, ok := v[skill.CheckRecalls]
		return checks >= 100, ok
	}},
	{"nonstop_production", func(v map[string]float64) (bool, bool) {
		cadence, ok := v[skill.ArmyCadence]
		return cadence >= 0.55, ok
	}},
	{"banks_resources", func(v map[string]float64) (bool, bool) {
		unspent, ok := v[skill.UnspentPerIncome]
		return unspent >= 1, ok
	}},
}

const habitShare = 0.6

func (d *Dashboard) playerSkill(playerKey string) *workflowPlayerSkillSummary {
	return d.playerSkillAs(playerKey, "", true)
}

// playerSkillAs is playerSkill over the games a player played as race only, or every game when race is empty.
// recent reads only the games within skillWindow.
func (d *Dashboard) playerSkillAs(playerKey, race string, recent bool) *workflowPlayerSkillSummary {
	if d.library == nil || d.playerIsBot(playerKey) {
		return nil
	}
	model, err := skill.Load()
	if err != nil {
		crashreport.Handle(err, nil, false)
		return nil
	}
	var rated []ratedPlayer
	var timeline []workflowSkillPoint
	view := d.library.lib.View()
	for _, ref := range view.PlayerGames(playerKey) {
		if ref.Player().IsObserver() || race != "" && ref.Player().Race.String() != race {
			continue
		}
		if r, ok := rateGameOrOwnCopy(model, view.Snapshot(), ref.Replay).players[int(ref.Ordinal)]; ok && r.result.Combined != nil {
			rated = append(rated, r)
			timeline = append(timeline, workflowSkillPoint{ReplayID: ref.Replay.ID, Date: ref.Replay.Date.UTC().Format(time.RFC3339), Position: r.result.Combined.Position})
		}
	}
	var from time.Time
	if recent {
		rated, from = recentSkillGames(rated)
	}
	out := summarizeSkill(model, rated)
	if out == nil {
		return nil
	}
	sort.SliceStable(timeline, func(i, j int) bool { return timeline[i].Date < timeline[j].Date })
	out.Model, out.Timeline = skillModelSummary(model), timeline
	if !from.IsZero() {
		out.WindowFrom = from.UTC().Format(time.RFC3339)
	}
	return out
}

// recentSkillGames is the games within skillWindow of the latest one, and where that window starts. A player
// with too few games in the window keeps every game, and from is zero whenever no game was left out.
func recentSkillGames(rated []ratedPlayer) ([]ratedPlayer, time.Time) {
	var latest time.Time
	for _, r := range rated {
		if r.date.After(latest) {
			latest = r.date
		}
	}
	from := latest.Add(-skillWindow)
	recent := make([]ratedPlayer, 0, len(rated))
	for _, r := range rated {
		if !r.date.Before(from) {
			recent = append(recent, r)
		}
	}
	if len(recent) < minSkillGames || len(recent) == len(rated) {
		return rated, time.Time{}
	}
	return recent, from
}

func summarizeSkill(model *skill.Model, rated []ratedPlayer) *workflowPlayerSkillSummary {
	if len(rated) < minSkillGames {
		return nil
	}
	out := &workflowPlayerSkillSummary{Games: len(rated), Metrics: map[string]skill.Placement{}, Pills: []workflowSkillPill{}}
	byMetric := map[string][]skill.Placement{}
	shares := map[string]float64{}
	for _, r := range rated {
		for k, p := range r.result.Metrics {
			byMetric[k] = append(byMetric[k], p)
		}
		for k, share := range model.Shares(r.race) {
			shares[k] += share / float64(len(rated))
		}
	}
	// A metric only some games measure, like spell usage in games with spellcasters, needs as many games as
	// the tier itself: one or two would decide it on their own.
	for k, ps := range byMetric {
		if len(ps) >= minSkillGames {
			out.Metrics[k] = gamesPlacement(model, k, ps)
		}
	}
	headline := model.Headline(shares, out.Metrics)
	if headline == nil {
		return nil
	}
	out.Combined = *headline
	for _, h := range skillHabits {
		held, measured := 0, 0
		for _, r := range rated {
			if yes, ok := h.seen(r.values); ok {
				measured++
				if yes {
					held++
				}
			}
		}
		if measured >= minSkillGames && float64(held) >= habitShare*float64(measured) {
			out.Pills = append(out.Pills, workflowSkillPill{Key: h.key, Games: held, Of: measured})
		}
	}
	return out
}

// gamesPlacement is the median of a player's game placements, with the tier its position falls in. Per-game
// positions stop at the axis ends, so a mean would pull strong and weak players toward the middle tiers.
func gamesPlacement(model *skill.Model, key string, ps []skill.Placement) skill.Placement {
	m := medianPlacement(model, key, ps)
	return skill.Placement{Value: m.Value, Position: m.Position, Tier: min(skill.TierPro, int(m.Position))}
}

// workflowSkillModel is what the Skill explainer shows of the model: how many ladder games it was fitted
// on, how closely each metric follows MMR, and each metric's share of the estimate per race.
type workflowSkillModel struct {
	Games   int                   `json:"games"`
	Players int                   `json:"players"`
	Metrics []workflowSkillMetric `json:"metrics"`
}

type workflowSkillMetric struct {
	Key            string             `json:"key"`
	Rho            float64            `json:"rho"`
	HigherIsBetter bool               `json:"higher_is_better"`
	Share          map[string]float64 `json:"share"`
	// Step is the precision the strip placed the metric's values at, and so the precision to print them at.
	Step float64 `json:"step"`
}

func skillModelSummary(m *skill.Model) *workflowSkillModel {
	out := &workflowSkillModel{Games: m.Games, Players: m.Players}
	totals := map[string]float64{}
	for race, cr := range m.Combined.Races {
		for _, w := range cr.Weights {
			totals[race] += max(w, -w)
		}
	}
	for i, key := range m.Combined.Features {
		mc := m.Metrics[key]
		metric := workflowSkillMetric{Key: key, Rho: mc.Rho, HigherIsBetter: mc.HigherIsBetter, Share: map[string]float64{}, Step: skill.Step[key]}
		for race, cr := range m.Combined.Races {
			if totals[race] > 0 && i < len(cr.Weights) {
				metric.Share[race] = max(cr.Weights[i], -cr.Weights[i]) / totals[race]
			}
		}
		out.Metrics = append(out.Metrics, metric)
	}
	return out
}
