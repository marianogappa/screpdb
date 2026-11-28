package dashboard

import (
	"math"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/prodstyle"
	"github.com/marianogappa/screpdb/internal/skill"
)

func TestTraitNormsLoad(t *testing.T) {
	n := traitNorms()
	for _, f := range append([]string{"1v1"}, traitTeamFormats...) {
		for _, race := range []string{"T", "P", "Z"} {
			for _, m := range traitMetrics {
				norm := n.Formats[f][race][m.key]
				if norm == nil || len(norm.WorseThanMost) != 12 {
					t.Fatalf("%s %s %s: missing norm", f, race, m.key)
				}
			}
		}
	}
	for _, race := range []string{"T", "P", "Z"} {
		if len(n.LeftBehind[race]) != 12 {
			t.Fatalf("%s: missing left behind curve", race)
		}
		for _, m := range traitMetrics {
			if _, ok := n.EligibleJumps[race][m.key]; !ok {
				t.Fatalf("%s %s: missing eligibility", race, m.key)
			}
		}
	}
}

func TestTraitLevelOf(t *testing.T) {
	curve := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	cases := []struct {
		v, sign, want float64
	}{
		{-5, 1, 0}, {20, 1, 11}, {2.5, 1, 2.5}, {7, 1, 7},
	}
	for _, c := range cases {
		if got := traitLevelOf(c.v, curve, c.sign); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v: got %v, want %v", c.v, got, c.want)
		}
	}
	falling := []float64{0.4, 0.4, 0.3, 0.3, 0.3, 0.2, 0.2, 0.2, 0.1, 0.1, 0.1, 0.05}
	if got := traitLevelOf(0.6, falling, -1); got != 0 {
		t.Errorf("worse than every level: got %v", got)
	}
	if got := traitLevelOf(0.3, falling, -1); got != 4 {
		t.Errorf("a flat stretch places at its last level: got %v", got)
	}
}

func TestTraitLevels(t *testing.T) {
	if got := traitSublevel(2.5); got != 7 {
		t.Errorf("sublevel of 2.5: got %d", got)
	}
	if got := traitSublevel(5); got != 11 {
		t.Errorf("sublevel caps at Pro+: got %d", got)
	}
	cuts := [3]float64{0.2, 0.4, 0.7}
	for v, want := range map[float64]int{0.1: 1, 0.2: 4, 0.5: 7, 0.9: 10} {
		if got := traitTeamLevel(cuts, v); got != want {
			t.Errorf("team level of %v: got %d, want %d", v, got, want)
		}
	}
}

func TestTraitStatistics(t *testing.T) {
	if got := median([]float64{3, 1, 2, 10}); got != 2.5 {
		t.Errorf("median: got %v", got)
	}
	if got := traitReliability(0.5, 10); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("ten games keep the ten-game reliability: got %v", got)
	}
	if traitWilsonLower(5, 6) < 0.5 || traitWilsonLower(3, 6) >= 0.5 {
		t.Error("5 of 6 is a confident majority, 3 of 6 is not")
	}
}

func traitTestGame(day int, style prodstyle.Style, values map[string]float64) traitGame {
	rec := &library.Replay{Date: time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC), Players: []library.Player{{Name: "me"}}}
	return traitGame{ref: library.PlayerRef{Replay: rec}, format: "1v1", race: "T", style: style, values: values,
		series: &traitSeries{workers: make([]float64, 13), supply: make([]float64, 13), bank: make([]float64, 13), gathered: make([]float64, 13)}}
}

func TestTraitLeftBehind(t *testing.T) {
	var games []traitGame
	for i := range 10 {
		style := prodstyle.KeysLeftBehind
		if i >= 8 {
			style = prodstyle.KeyThenClick
		}
		games = append(games, traitTestGame(i+1, style, nil))
	}
	games = append(games, traitTestGame(20, prodstyle.NoProductionKeys, nil))
	c := traitLeftBehind(games, "T", 7, "1v1")
	if c == nil || c.games != 10 || c.left != 8 || c.examples[0].game.ref.Replay.Date.Day() != 8 {
		t.Fatalf("got %+v", c)
	}
	if c.examples[0].focus != "hotkeys|all|at=840|player=me" {
		t.Errorf("focus: %s", c.examples[0].focus)
	}
	for _, level := range []int{5, 9} {
		if traitLeftBehind(games, "T", level, "1v1") != nil {
			t.Errorf("level %d must not get it", level)
		}
	}
	if traitLeftBehind(games, "T", 7, "2v2") != nil {
		t.Error("team games must not get it")
	}
}

func TestTraitNoHotkeysCoversHotkeyCards(t *testing.T) {
	var games []traitGame
	for i := range 10 {
		games = append(games, traitTestGame(i+1, prodstyle.Unknown, map[string]float64{
			skill.UsedRecalls: 0.2, skill.CheckRecalls: 0.1, skill.ArmyRecalls: 0.1, skill.ProdRecalls: 0,
		}))
	}
	cards := traitGates([]traitCard{{key: "army_hotkeys", kind: "suggest", sign: 1, curve: make([]float64, 12)}}, games, "T", 1, "1v1")
	if cards[0].key != "hotkeys" || !cards[0].fundamental || cards[0].kind != "suggest" {
		t.Fatalf("first card: %+v", cards[0])
	}
	for _, c := range cards[1:] {
		if (c.key == "army_hotkeys" || c.key == "production_hotkeys") && c.kind == "suggest" {
			t.Fatalf("%s must yield to Start using hotkeys", c.key)
		}
	}
}

func TestTraitHabit(t *testing.T) {
	per := func(v map[string]float64) []traitValue {
		out := make([]traitValue, 8)
		for i := range out {
			out[i] = traitValue{g: traitTestGame(i+1, prodstyle.Unknown, v)}
		}
		return out
	}
	if got := traitHabit("army_hotkeys", "T", 4, per(map[string]float64{skill.ArmyRecalls: 0.5})); got != "none" {
		t.Errorf("army none: %s", got)
	}
	if got := traitHabit("army_hotkeys", "T", 4, per(map[string]float64{skill.ArmyRecalls: 10, traitArmyGroups: 0})); got != "few_groups" {
		t.Errorf("army few groups: %s", got)
	}
	if got := traitHabit("production_hotkeys", "T", 4, per(map[string]float64{skill.ProdRecalls: 3})); got != "low" {
		t.Errorf("production low: %s", got)
	}
}

func TestTraitNoHotkeysAnyFormat(t *testing.T) {
	var all []traitGame
	for i := range 10 {
		g := traitTestGame(i+1, prodstyle.Unknown, map[string]float64{skill.UsedRecalls: 0.1, skill.CheckRecalls: 0.2})
		g.format = []string{"other", "2v2v2v2-money"}[i%2]
		all = append(all, g)
	}
	c := traitNoHotkeysAnyFormat(nil, all[:3], all)
	if c == nil || c.games != 10 || c.format != "" {
		t.Fatalf("too few recent games fall back to every game: %+v", c)
	}
	if traitNoHotkeysAnyFormat([]traitCard{{key: "hotkeys", kind: "suggest"}}, all, all) != nil {
		t.Error("a format card already says it")
	}
	for i := range all {
		all[i].combined = 2
	}
	if traitNoHotkeysAnyFormat(nil, all, all) != nil {
		t.Error("only players up to Intermediate get it")
	}
}

func TestTraitFundamentalNeedsTwoThirds(t *testing.T) {
	var games []traitGame
	for i := range 18 {
		v := 2.0
		if i < 9 {
			v = 0.5
		}
		games = append(games, traitTestGame(i+1, prodstyle.Unknown, map[string]float64{skill.ArmyRecalls: v}))
	}
	test := func(g traitGame) (bool, bool) { return g.values[skill.ArmyRecalls] < 1, true }
	value := func(g traitGame) float64 { return g.values[skill.ArmyRecalls] }
	if traitFundamental(games, "P", 4, "1v1", "army_hotkeys", "none", "hotkeys|army", test, value) != nil {
		t.Error("9 of 18 games is not most of them")
	}
	for i := 9; i < 12; i++ {
		games[i].values[skill.ArmyRecalls] = 0.5
	}
	if c := traitFundamental(games, "P", 4, "1v1", "army_hotkeys", "none", "hotkeys|army", test, value); c == nil || c.left != 12 {
		t.Errorf("12 of 18 games: %+v", c)
	}
}

func TestTraitApprovalKey(t *testing.T) {
	if k := (traitCard{key: "hotkeys", fundamental: true}).approvalKey(); k != "hotkeys:fundamental" {
		t.Errorf("fundamental: %s", k)
	}
	if !traitApproved[(traitCard{key: "unused_production_keys"}).approvalKey()] {
		t.Error("keys left behind is approved")
	}
}
