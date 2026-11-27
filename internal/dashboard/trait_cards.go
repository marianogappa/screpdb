package dashboard

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/prodstyle"
	"github.com/marianogappa/screpdb/internal/skill"
)

// traitNormsJSON holds how ladder players of each level play, measured on the screpharvest ladder corpus for
// 1v1 and on a corpus of team games for 2v2 and Big Game Hunters, where levels are quartiles of the skill score.
//
//go:embed trait_norms.json
var traitNormsJSON []byte

type traitNorm struct {
	// Curve is the typical value at each of the 12 sublevels, Beginner- to Pro+.
	Curve []float64 `json:"curve"`
	// Spread is the interquartile range across all games of the race.
	Spread float64 `json:"spread"`
	// Separation is how far apart the lowest and highest levels sit, in interquartile ranges.
	Separation float64 `json:"separation"`
	// WorseThanMost is, per sublevel, the value three quarters of nearby players beat; null with too few games.
	WorseThanMost []*float64 `json:"worse_than_most"`
}

type traitHabitNorm struct {
	ArmyGroups float64 `json:"army_groups"`
}

type traitNormsFile struct {
	Rel           map[string]float64                          `json:"rel"`
	Act           map[string]float64                          `json:"act"`
	EligibleJumps map[string]map[string][3]float64            `json:"eligible_jumps"`
	Formats       map[string]map[string]map[string]*traitNorm `json:"formats"`
	TeamLevelCuts map[string][3]float64                       `json:"team_level_cuts"`
	HabitNorm     map[string][4]traitHabitNorm                `json:"habit_norm"`
	LeftBehind    map[string][]float64                        `json:"left_behind"`
}

var traitNorms = sync.OnceValue(func() *traitNormsFile {
	var n traitNormsFile
	if err := json.Unmarshal(traitNormsJSON, &n); err != nil {
		panic(fmt.Sprintf("trait_norms.json: %v", err))
	}
	return &n
})

const (
	traitWindow            = 63 * 24 * time.Hour
	traitMinGames          = 8
	traitSeparationMin     = 1.0
	traitFundamentalMax    = 5
	traitMinJump           = 0.25
	traitProLevel          = 9
	traitWorseNeighbours   = 1
	traitBank8Limit        = 1500
	traitFundamentalPrio   = 100
	traitFundamentalShare  = 2.0 / 3
	traitLeftBehindPrio    = 60
	traitLeftBehindGames   = 6
	traitLeftBehindShare   = 0.5
	traitLeftBehindMinDrop = 0.1
	traitLateGameSecond    = 14 * 60
	// A sudden supply loss up to two minutes after the instant means the player was hit hard early: their workers
	// and bank at that instant say more about the attack than about their habits.
	traitAttackDrop     = 12
	traitAttackFrac     = 0.25
	traitAttackAfterMin = 2
)

// Only Advanced players get "keys left behind": below that the habit is still common and there are bigger
// things to fix first.
var traitLeftBehindLevels = [2]int{6, 8}

var traitTeamFormats = []string{"2v2", "2v2v2v2-money"}

type traitGame struct {
	ref      library.PlayerRef
	format   string
	race     string
	combined float64
	values   map[string]float64
	style    prodstyle.Style
	series   *traitSeries
}

func (g traitGame) value(k string) (float64, bool) {
	v, ok := g.values[k]
	return v, ok
}

// minuteAt is a series value at index m, or not ok when the game is too short or the player was hit hard early.
func (g traitGame) minuteAt(m int, workers bool) (float64, bool) {
	s := g.series
	if s == nil || len(s.workers) <= m || g.hitEarly(m) {
		return 0, false
	}
	if workers {
		return s.workers[m], true
	}
	inc := s.gathered[m] - s.gathered[m-1]
	if inc <= 0 {
		return 0, false
	}
	return s.bank[m] / inc * 60, true
}

func (g traitGame) hitEarly(m int) bool {
	sup := g.series.supply
	for k := 1; k < min(len(sup), m+traitAttackAfterMin+1); k++ {
		if sup[k-1]-sup[k] >= math.Max(traitAttackDrop, traitAttackFrac*sup[k-1]) {
			return true
		}
	}
	return false
}

func (g traitGame) allRecalls() float64 {
	return g.values[skill.UsedRecalls] + g.values[skill.CheckRecalls]
}

type traitMetric struct {
	key, unit, focus string
	sign             float64
	value            func(traitGame) (float64, bool)
}

var traitMetrics = []traitMetric{
	{"idle6", "s", "economy|idle|at=360", -1, func(g traitGame) (float64, bool) { return g.minuteAt(6, false) }},
	{"idle10", "s", "economy|idle|at=600", -1, func(g traitGame) (float64, bool) { return g.minuteAt(10, false) }},
	{"army_hotkeys", "/min", "hotkeys|army", 1, func(g traitGame) (float64, bool) { return g.value(skill.ArmyRecalls) }},
	{"production_hotkeys", "/min", "hotkeys|building", 1, func(g traitGame) (float64, bool) { return g.value(skill.ProdRecalls) }},
	{"production_idle", "%", "economy|production", -1, func(g traitGame) (float64, bool) { return g.value(skill.ProductionIdle) }},
}

type traitExample struct {
	game  traitGame
	focus string
}

// traitCard is one insight about a player in one format, before it becomes a workflowPlayerInsight.
type traitCard struct {
	id, key, habit, kind, unit, race, format string
	fundamental                              bool
	you, aim, youLevel                       float64
	level, games, left                       int
	priority                                 float64
	first, last                              time.Time
	examples                                 []traitExample
	// sign and curve are kept for the gates.
	sign  float64
	curve []float64
}

// traitApproved are the cards the owner checked on real players in the app; a card ships only once it is here.
var traitApproved = map[string]bool{
	"unused_production_keys":         true,
	"hotkeys:fundamental":            true,
	"production_hotkeys:fundamental": true,
	"army_hotkeys:fundamental":       true,
	"army_hotkeys":                   true,
	"production_idle":                true,
	"idle10":                         true,
}

func (c traitCard) approvalKey() string {
	if c.fundamental {
		return c.key + ":fundamental"
	}
	return c.key
}

// traitCards are the player's insights in every format they play enough, the strongest suggestion first.
func (d *Dashboard) traitCards(playerKey string) []traitCard {
	games, all := d.traitGames(playerKey)
	if len(all) == 0 {
		return nil
	}
	byFormat := map[string][]traitGame{}
	for _, g := range games {
		byFormat[g.format] = append(byFormat[g.format], g)
	}
	var cards []traitCard
	for _, f := range append([]string{"1v1"}, traitTeamFormats...) {
		fg := byFormat[f]
		if len(fg) < traitMinGames {
			continue
		}
		race := mostCommonRace(fg)
		var same []traitGame
		for _, g := range fg {
			if g.race == race {
				same = append(same, g)
			}
		}
		cards = append(cards, traitFormatCards(same, race, f)...)
	}
	if c := traitNoHotkeysAnyFormat(cards, games, all); c != nil {
		cards = append(cards, *c)
	}
	var weak []traitCard
	for _, c := range cards {
		if c.kind == "suggest" {
			weak = append(weak, c)
		}
	}
	sort.SliceStable(weak, func(i, j int) bool { return weak[i].priority > weak[j].priority })
	return weak
}

// traitNoHotkeysAnyFormat reads "Start using hotkeys" over every game the player played, whatever the format,
// as going without hotkeys is a habit of the player rather than of a format. Like the Skill card, it falls back
// to every game when the last nine weeks hold too few.
func traitNoHotkeysAnyFormat(cards []traitCard, recent, all []traitGame) *traitCard {
	for _, c := range cards {
		if c.key == "hotkeys" && c.kind == "suggest" {
			return nil
		}
	}
	games := recent
	if len(games) < traitMinGames {
		games = all
	}
	if len(games) < traitMinGames {
		return nil
	}
	combined := make([]float64, len(games))
	for i, g := range games {
		combined[i] = g.combined
	}
	level := traitSublevel(median(combined))
	if level > traitFundamentalMax {
		return nil
	}
	c := traitFundamental(games, mostCommonRace(games), level, "", "hotkeys", "none", "hotkeys",
		func(g traitGame) (bool, bool) { return g.allRecalls() < 1, true }, traitGame.allRecalls)
	if c != nil {
		c.id = "any:hotkeys:fundamental"
	}
	return c
}

func mostCommonRace(games []traitGame) string {
	counts := map[string]int{}
	var order []string
	for _, g := range games {
		if counts[g.race] == 0 {
			order = append(order, g.race)
		}
		counts[g.race]++
	}
	best := order[0]
	for _, r := range order[1:] {
		if counts[r] > counts[best] {
			best = r
		}
	}
	return best
}

// traitGames are the player's rated games with engine data from the last nine weeks they played, and all of
// them.
func (d *Dashboard) traitGames(playerKey string) (recent, all []traitGame) {
	if d.library == nil {
		return nil, nil
	}
	model, err := skill.Load()
	if err != nil {
		return nil, nil
	}
	var out []traitGame
	for _, ref := range d.library.lib.View().PlayerGames(playerKey) {
		rec, me := ref.Replay, ref.Player()
		if me.IsObserver() || !me.IsHuman() {
			continue
		}
		if rec.MapKind == library.MapKindUseMapSettings || int(rec.Duration) < skill.MinGameSeconds {
			continue
		}
		rp, ok := rateGame(model, rec).players[int(ref.Ordinal)]
		if !ok || rp.result.Combined == nil {
			continue
		}
		series := d.traitSeriesOf(rec, me)
		if series == nil {
			continue
		}
		values := rp.values
		if me.Flags.Has(library.PlayerHasRecallHabits) {
			values[traitArmyGroups] = float64(me.ArmyGroups)
		}
		format := gameFormat(rec)
		if rec.MapKind != library.MapKindRegular {
			format += "-" + strings.ToLower(rec.MapKind.String())
		}
		out = append(out, traitGame{ref: ref, format: format, race: rp.race, combined: rp.result.Combined.Position,
			values: values, style: me.ProductionStyle, series: series})
	}
	var latest time.Time
	for _, g := range out {
		if g.ref.Replay.Date.After(latest) {
			latest = g.ref.Replay.Date
		}
	}
	recent = nil
	for _, g := range out {
		if !g.ref.Replay.Date.Before(latest.Add(-traitWindow)) {
			recent = append(recent, g)
		}
	}
	return recent, out
}

const traitArmyGroups = "army_groups"

func traitFormatCards(games []traitGame, race, format string) []traitCard {
	n := traitNorms()
	norms := n.Formats[format][race]
	team := format != "1v1"
	combined := make([]float64, len(games))
	for i, g := range games {
		combined[i] = g.combined
	}
	level := traitSublevel(median(combined))
	if team {
		level = traitTeamLevel(n.TeamLevelCuts[format], median(combined))
	}
	var cards []traitCard
	for _, m := range traitMetrics {
		norm := norms[m.key]
		var per []traitValue
		for _, g := range games {
			if v, ok := m.value(g); ok {
				per = append(per, traitValue{v, g})
			}
		}
		if len(per) < traitMinGames || norm == nil || len(norm.Curve) != 12 {
			continue
		}
		eligible := true
		if !team {
			eligible = n.EligibleJumps[race][m.key][min(2, level/3)] >= traitMinJump
		}
		cards = append(cards, traitMetricCard(m, per, norm, race, format, level, eligible, team))
	}
	return traitGates(cards, games, race, level, format)
}

type traitValue struct {
	v float64
	g traitGame
}

func traitMetricCard(m traitMetric, per []traitValue, norm *traitNorm, race, format string, level int, eligible, team bool) traitCard {
	n := traitNorms()
	vals := make([]float64, len(per))
	for i, p := range per {
		vals[i] = p.v
	}
	you := median(vals)
	youLevel := traitLevelOf(you, norm.Curve, m.sign)
	aim := norm.Curve[level]
	gap := float64(level) - youLevel
	worseThanBelow := level == 0 || m.sign*you < m.sign*norm.Curve[level-1]
	minGap := map[string]float64{"s": 3, "": 1, "%": 0.03, "/min": 0.2}[m.unit]
	meaningful := math.Abs(you-aim) >= math.Max(0.25*norm.Spread, minGap)
	rel := traitReliability(n.Rel[m.key], len(per))
	kind := "none"
	switch {
	case worseThanBelow && meaningful && eligible && (team || level < traitProLevel):
		kind = "suggest"
	case youLevel >= float64(level+2) && meaningful:
		kind = "strength"
	}
	priority := 0.0
	if eligible {
		priority = round3(math.Max(0, gap) * rel * n.Act[m.key])
	}
	worst := append([]traitValue(nil), per...)
	sort.SliceStable(worst, func(i, j int) bool { return m.sign*worst[i].v < m.sign*worst[j].v })
	c := traitCard{id: format + ":" + m.key, key: m.key, kind: kind, unit: m.unit, race: race, format: format, you: you, aim: aim,
		youLevel: math.Round(youLevel*100) / 100, level: level, games: len(per), priority: priority, sign: m.sign, curve: norm.Curve}
	c.first, c.last = traitDates(per)
	for _, p := range worst[:min(10, len(worst))] {
		c.examples = append(c.examples, traitExample{p.g, traitFocus(fmt.Sprintf("%s|you=%.3f|aim=%.3f|level=%d", m.focus, p.v, aim, level), p.g)})
	}
	if m.key == "army_hotkeys" || m.key == "production_hotkeys" {
		c.habit = traitHabit(m.key, race, level, per)
	}
	return c
}

func traitDates(per []traitValue) (first, last time.Time) {
	for i, p := range per {
		d := p.g.ref.Replay.Date
		if i == 0 || d.Before(first) {
			first = d
		}
		if i == 0 || d.After(last) {
			last = d
		}
	}
	return first, last
}

// traitHabit names what the player does with hotkeys, so the advice fits it.
func traitHabit(key, race string, level int, per []traitValue) string {
	norm := traitNorms().HabitNorm[race][min(3, level/3)]
	med := func(k string) (float64, bool) {
		var vs []float64
		for _, p := range per {
			if v, ok := p.g.values[k]; ok {
				vs = append(vs, v)
			}
		}
		if len(vs) == 0 {
			return 0, false
		}
		return median(vs), true
	}
	if key == "army_hotkeys" {
		if r, _ := med(skill.ArmyRecalls); r < 1 {
			return "none"
		}
		if g, ok := med(traitArmyGroups); ok && g < norm.ArmyGroups-0.5 {
			return "few_groups"
		}
		return "low"
	}
	if r, _ := med(skill.ProdRecalls); r < 0.3 {
		return "none"
	}
	return "low"
}

// traitGates keep a suggestion only when the trait separates levels, the player is behind most players of
// their level and not so far behind that the number is more likely broken than true, and add the fundamentals
// every player below Intermediate+ should get first.
func traitGates(cards []traitCard, games []traitGame, race string, level int, format string) []traitCard {
	norms := traitNorms().Formats[format][race]
	for i := range cards {
		c := &cards[i]
		if c.kind != "suggest" {
			continue
		}
		norm := norms[c.key]
		worse := false
		if t := norm.WorseThanMost[level]; t != nil {
			worse = c.sign*c.you < c.sign**t
		}
		farOff := level >= 3 && c.sign*c.you < c.sign*c.curve[0]
		if norm.Separation < traitSeparationMin || !worse || farOff {
			c.kind = "none"
		}
	}
	var extra []traitCard
	add := func(c *traitCard) bool {
		if c != nil {
			extra = append(extra, *c)
		}
		return c != nil
	}
	if level <= traitFundamentalMax {
		noHotkeys := add(traitFundamental(games, race, level, format, "hotkeys", "none", "hotkeys",
			func(g traitGame) (bool, bool) { return g.allRecalls() < 1, true }, traitGame.allRecalls))
		if !noHotkeys {
			add(traitFundamental(games, race, level, format, "army_hotkeys", "none", "hotkeys|army",
				func(g traitGame) (bool, bool) { v, ok := g.value(skill.ArmyRecalls); return v < 1, ok },
				func(g traitGame) float64 { return g.values[skill.ArmyRecalls] }))
			add(traitFundamental(games, race, level, format, "production_hotkeys", "none", "hotkeys|building",
				func(g traitGame) (bool, bool) { v, ok := g.value(skill.ProdRecalls); return v < 0.3, ok },
				func(g traitGame) float64 { return g.values[skill.ProdRecalls] }))
		}
		if format == "1v1" {
			add(traitFundamental(games, race, level, format, "bank8", "", "economy|idle|at=480", traitBank8,
				func(g traitGame) float64 { return -g.series.bank[8] }))
		}
	}
	add(traitLeftBehind(games, race, level, format))
	covered := map[string]bool{}
	for _, e := range extra {
		covered[e.key] = true
	}
	if covered["hotkeys"] {
		covered["army_hotkeys"], covered["production_hotkeys"] = true, true
	}
	for i := range cards {
		if covered[cards[i].key] && cards[i].kind == "suggest" {
			cards[i].kind = "none"
		}
	}
	return append(extra, cards...)
}

func traitBank8(g traitGame) (bool, bool) {
	b := g.series.bank
	if len(b) <= 8 || g.hitEarly(8) {
		return false, false
	}
	return b[8] > traitBank8Limit, true
}

// traitFundamental fires when at least two thirds of the player's games miss a basic habit: at half, the other
// half shows the player already has it, and the count reads as a coin toss.
func traitFundamental(games []traitGame, race string, level int, format, key, habit, focus string, test func(traitGame) (bool, bool), value func(traitGame) float64) *traitCard {
	var measured, hits []traitGame
	for _, g := range games {
		if hit, ok := test(g); ok {
			measured = append(measured, g)
			if hit {
				hits = append(hits, g)
			}
		}
	}
	if len(measured) < traitMinGames || float64(len(hits))/float64(len(measured)) < traitFundamentalShare {
		return nil
	}
	sort.SliceStable(hits, func(i, j int) bool { return value(hits[i]) < value(hits[j]) })
	c := &traitCard{id: format + ":" + key + ":fundamental", key: key, habit: habit, fundamental: true, kind: "suggest", race: race, format: format,
		you: float64(len(hits)) / float64(len(measured)), level: level, games: len(measured), left: len(hits), priority: traitFundamentalPrio}
	c.first, c.last = gameDates(measured)
	for _, g := range hits[:min(10, len(hits))] {
		c.examples = append(c.examples, traitExample{g, traitFocus(focus, g)})
	}
	return c
}

func gameDates(games []traitGame) (first, last time.Time) {
	per := make([]traitValue, len(games))
	for i, g := range games {
		per[i] = traitValue{g: g}
	}
	return traitDates(per)
}

// traitLeftBehind fires when production hotkeys stay bound after 14:00 but are barely pressed again. Its rate
// falls with level in every race (Beginner to Pro: Terran 38% to 8%, Protoss 42% to 23%, Zerg 18% to 0% of long
// games) and none of the top 30 progamers does it.
func traitLeftBehind(games []traitGame, race string, level int, format string) *traitCard {
	if format != "1v1" || level < traitLeftBehindLevels[0] || level > traitLeftBehindLevels[1] {
		return nil
	}
	var measured, hits []traitGame
	for _, g := range games {
		if g.style == prodstyle.Unknown || g.style == prodstyle.NoProductionKeys {
			continue
		}
		measured = append(measured, g)
		if g.style == prodstyle.KeysLeftBehind {
			hits = append(hits, g)
		}
	}
	if len(measured) < traitLeftBehindGames || traitWilsonLower(len(hits), len(measured)) < traitLeftBehindShare {
		return nil
	}
	curve := traitNorms().LeftBehind[race]
	if len(curve) != 12 || curve[0]-curve[11] < traitLeftBehindMinDrop {
		return nil
	}
	you := float64(len(hits)) / float64(len(measured))
	c := &traitCard{id: format + ":unused_production_keys", key: "unused_production_keys", kind: "suggest", unit: "%", race: race, format: format,
		you: you, aim: curve[level], youLevel: traitLevelOf(you, curve, -1), level: level, games: len(measured), left: len(hits), priority: traitLeftBehindPrio}
	c.first, c.last = gameDates(measured)
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].ref.Replay.Date.After(hits[j].ref.Replay.Date) })
	for _, g := range hits[:min(10, len(hits))] {
		c.examples = append(c.examples, traitExample{g, traitFocus(fmt.Sprintf("hotkeys|all|at=%d", traitLateGameSecond), g)})
	}
	return c
}

// traitFocus scrolls the Hotkeys tab to the player, as a team game shows up to eight of them.
func traitFocus(focus string, g traitGame) string {
	if strings.HasPrefix(focus, "hotkeys|") {
		return focus + "|player=" + g.ref.Player().Name
	}
	return focus
}

// traitLevelOf places a value on a level curve, between 0 (Beginner-) and 11 (Pro+).
func traitLevelOf(v float64, curve []float64, sign float64) float64 {
	ys := make([]float64, len(curve))
	for i, c := range curve {
		ys[i] = sign * c
	}
	x := sign * v
	if x <= ys[0] {
		return 0
	}
	if x >= ys[len(ys)-1] {
		return float64(len(ys) - 1)
	}
	j := sort.Search(len(ys), func(i int) bool { return ys[i] > x }) - 1
	return float64(j) + (x-ys[j])/(ys[j+1]-ys[j])
}

func traitSublevel(position float64) int {
	return int(math.Floor(math.Max(0, math.Min(3.999, position)) * 3))
}

// traitTeamLevel reads team levels from the quartiles of the skill score, as the skill model is fitted on 1v1
// ladder games and reads nearly every Big Game Hunters player as Beginner.
func traitTeamLevel(cuts [3]float64, combined float64) int {
	tier := sort.Search(3, func(i int) bool { return cuts[i] > combined })
	return tier*3 + 1
}

// traitReliability is the Spearman-Brown reliability of n games from that of ten.
func traitReliability(r10 float64, n int) float64 {
	r10 = math.Min(math.Max(r10, 0.05), 0.97)
	r1 := r10 / (10 - 9*r10)
	return float64(n) * r1 / (1 + float64(n-1)*r1)
}

// traitWilsonLower is the lower end of a one-sided 90% Wilson interval for k of n.
func traitWilsonLower(k, n int) float64 {
	if n == 0 {
		return 0
	}
	const z = 1.2816
	p, nf := float64(k)/float64(n), float64(n)
	return (p + z*z/(2*nf) - z*math.Sqrt(p*(1-p)/nf+z*z/(4*nf*nf))) / (1 + z*z/nf)
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

func median(vs []float64) float64 {
	s := append([]float64(nil), vs...)
	sort.Float64s(s)
	n := len(s)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// traitInsight turns the strongest card into what the Insights tab shows.
func (d *Dashboard) traitInsight(playerKey string) *workflowPlayerInsight {
	var c *traitCard
	for _, card := range d.traitCards(playerKey) {
		if traitApproved[card.approvalKey()] {
			c = &card
			break
		}
	}
	if c == nil {
		return nil
	}
	params := map[string]any{"key": c.key, "id": c.id, "kind": "focus", "race": c.race, "format": c.format, "unit": c.unit,
		"you": c.you, "aim": c.aim, "you_level": c.youLevel, "level": c.level, "games": c.games,
		"first_date": c.first.UTC().Format(time.RFC3339), "last_date": c.last.UTC().Format(time.RFC3339)}
	if c.habit != "" {
		params["habit"] = c.habit
	}
	if c.fundamental {
		params["fundamental"] = true
	}
	if c.left > 0 {
		params["count"] = c.left
	}
	in := workflowPlayerInsight{Key: "trait:" + c.id, Params: params, Games: c.games, Examples: []workflowInsightExample{}}
	for _, ex := range c.examples {
		if len(in.Examples) == insightExamples {
			break
		}
		r, me := ex.game.ref.Replay, ex.game.ref.Player()
		opp := ""
		for i := range r.Players {
			if i != int(ex.game.ref.Ordinal) && !r.Players[i].IsObserver() {
				opp = r.Players[i].Name
			}
		}
		in.Examples = append(in.Examples, workflowInsightExample{
			ReplayID: r.ID, Opponent: opp, Map: library.Strings.Name(r.Map),
			Won: me.PlayerOutcome() == models.OutcomeWon, Date: r.Date.UTC().Format(time.RFC3339), Tab: ex.focus,
		})
	}
	return &in
}
