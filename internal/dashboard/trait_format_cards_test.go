package dashboard

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/prodstyle"
	"github.com/marianogappa/screpdb/internal/skill"
)

func traitIntermediateGames(n int, army, prod, idleShare, bank float64) []traitGame {
	var games []traitGame
	for i := range n {
		g := traitTestGame(i+1, prodstyle.KeyThenClick, map[string]float64{
			skill.UsedRecalls: 10, skill.CheckRecalls: 5,
			skill.ArmyRecalls: army + float64(i)*0.01, skill.ProdRecalls: prod, skill.ProductionIdle: idleShare,
		})
		g.combined = 1.5
		for m := range g.series.workers {
			g.series.workers[m] = float64(4 + 3*m)
			g.series.supply[m] = float64(8 + 4*m)
			g.series.gathered[m] = float64(600 * m)
			g.series.bank[m] = bank
		}
		games = append(games, g)
	}
	return games
}

func traitCardsByID(cards []traitCard) map[string]traitCard {
	out := map[string]traitCard{}
	for _, c := range cards {
		out[c.id] = c
	}
	return out
}

func TestTraitFormatCardsIntermediateTerran(t *testing.T) {
	cards := traitCardsByID(traitFormatCards(traitIntermediateGames(12, 4, 6, 0.45, 300), "T", "1v1"))
	army, ok := cards["1v1:army_hotkeys"]
	if !ok || army.kind != "suggest" || army.level != 4 || army.games != 12 || army.habit != "low" {
		t.Fatalf("few army hotkeys for an Intermediate is the suggestion: %+v", army)
	}
	if len(army.examples) != 10 || army.examples[0].game.ref.Replay.Date.Day() != 1 {
		t.Errorf("examples are the ten worst games, worst first: %d, first day %d", len(army.examples), army.examples[0].game.ref.Replay.Date.Day())
	}
	if army.first.Day() != 1 || army.last.Day() != 12 {
		t.Errorf("dates span the measured games: %v to %v", army.first, army.last)
	}
	if prod := cards["1v1:production_hotkeys"]; prod.kind != "strength" || prod.priority != 0 {
		t.Errorf("production hotkeys well above the level are a strength with no priority: %+v", prod)
	}
	if idle := cards["1v1:idle6"]; idle.kind != "none" || idle.you != 30 {
		t.Errorf("an idle bank worse than even Beginners reads as noise, not advice: %+v", idle)
	}
	if _, ok := cards["1v1:hotkeys:fundamental"]; ok {
		t.Error("a player who uses hotkeys gets no Start using hotkeys card")
	}
}

func TestTraitFormatCardsNeedEnoughGames(t *testing.T) {
	if cards := traitFormatCards(traitIntermediateGames(traitMinGames-1, 4, 6, 0.45, 300), "T", "1v1"); len(cards) != 0 {
		t.Fatalf("too few games yield no card: %+v", cards)
	}
}

func TestTraitFormatCardsFloatingBank(t *testing.T) {
	cards := traitCardsByID(traitFormatCards(traitIntermediateGames(12, 4, 6, 0.45, 2000), "T", "1v1"))
	bank, ok := cards["1v1:bank8:fundamental"]
	if !ok || bank.kind != "suggest" || bank.left != 12 || bank.priority != traitFundamentalPrio {
		t.Fatalf("a bank over %d at 8:00 in every game is a fundamental: %+v", traitBank8Limit, bank)
	}
}

func TestTraitFormatCardsSkipMinutesAfterAnEarlyHit(t *testing.T) {
	games := traitIntermediateGames(12, 4, 6, 0.45, 300)
	for _, g := range games {
		g.series.supply[5] = 40
		g.series.supply[6] = 10
	}
	cards := traitCardsByID(traitFormatCards(games, "T", "1v1"))
	if _, ok := cards["1v1:idle6"]; ok {
		t.Error("a supply crash at 6:00 means the bank then says nothing about habits")
	}
	if _, ok := cards["1v1:army_hotkeys"]; !ok {
		t.Error("hotkey cards don't depend on the economy series")
	}
}

func TestTraitFormatCardsTeamGames(t *testing.T) {
	games := traitIntermediateGames(12, 4, 6, 0.45, 300)
	for i := range games {
		games[i].format = "2v2"
	}
	cards := traitFormatCards(games, "T", "2v2")
	if len(cards) == 0 {
		t.Fatal("team games get cards too")
	}
	cuts := traitNorms().TeamLevelCuts["2v2"]
	want := traitTeamLevel(cuts, 1.5)
	for _, c := range cards {
		if c.format != "2v2" || c.level != want {
			t.Errorf("%s: team level comes from the team cuts, want %d: %+v", c.id, want, c)
		}
		if c.key == "bank8" {
			t.Error("the 8:00 bank fundamental is 1v1 only")
		}
	}
}
