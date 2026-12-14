package milestones

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
)

func pvtReplay(t *testing.T) *library.Replay {
	t.Helper()
	r := &library.Replay{
		TeamFormat: library.Strings.Intern("1v1"),
		Players: []library.Player{
			{Race: library.RaceProtoss, Type: library.PlayerTypeHuman},
			{Race: library.RaceTerran, Type: library.PlayerTypeHuman},
		},
	}
	train := func(sec uint16, player uint8, kind library.ProdKind, name string) {
		r.Prod.Append(sec, player, kind, kind.Table().Intern(name), 1)
	}
	train(110, 0, library.ProdBuild, models.GeneralUnitCyberneticsCore)
	train(300, 0, library.ProdTrain, models.GeneralUnitObserver)
	train(340, 0, library.ProdTrain, models.GeneralUnitReaver)
	train(320, 1, library.ProdTech, models.TechSpiderMines)
	r.Prod.SortBySecond()
	expansion := library.EventTypes.Intern("expansion")
	r.Events = []library.GameEvent{
		{Type: expansion, Sec: 150, Source: 1},
		{Type: expansion, Sec: 190, Source: 0},
		{Type: expansion, Sec: 400, Source: 0},
	}
	return r
}

func TestMeasure(t *testing.T) {
	r := pvtReplay(t)
	matchup, opp, ok := Matchup(r, 0)
	if !ok || matchup != "PvT" || opp != 1 {
		t.Fatalf("Matchup = %q, %d, %v", matchup, opp, ok)
	}
	got := Measure(r, 0, matchup)
	want := map[string]Timing{
		Natural:                    {Second: 190, Reached: true, Variant: VariantBefore},
		Third:                      {Second: 400, Reached: true},
		models.GeneralUnitObserver: {Second: 300, Reached: true},
		models.GeneralUnitReaver:   {Second: 340, Reached: true, Variant: VariantBefore},
	}
	for key, w := range want {
		if got[key] != w {
			t.Errorf("%s = %+v, want %+v", key, got[key], w)
		}
	}
	for _, m := range ByMatchup[matchup] {
		if m.Key != models.GeneralUnitObserver {
			continue
		}
		if sec, ok := OpponentTiming(r, opp, m); !ok || sec != 320 {
			t.Errorf("opponent Spider Mines = %d, %v", sec, ok)
		}
	}
}

func TestMatchupNeedsOneVsOne(t *testing.T) {
	r := pvtReplay(t)
	r.TeamFormat = library.Strings.Intern("2v2")
	if _, _, ok := Matchup(r, 0); ok {
		t.Fatal("a team game has no milestones")
	}
}

func TestProRangesFallBackToPooled(t *testing.T) {
	p := &ProRanges{Matchups: map[string]map[string]map[string]Range{
		"PvT": {models.GeneralUnitReaver: {
			VariantPooled: {N: 200, P: [5]int{1, 2, 3, 4, 5}},
			VariantBefore: {N: 140, P: [5]int{6, 7, 8, 9, 10}},
			VariantAfter:  {N: 5, P: [5]int{11, 12, 13, 14, 15}},
		}},
	}}
	if r, _ := p.For("PvT", models.GeneralUnitReaver, VariantBefore); r.P[2] != 8 {
		t.Errorf("before variant = %+v", r)
	}
	if r, _ := p.For("PvT", models.GeneralUnitReaver, VariantAfter); r.P[2] != 3 {
		t.Errorf("thin variant should fall back to pooled, got %+v", r)
	}
}

func TestEmbeddedProRangesCoverEveryMilestone(t *testing.T) {
	pro := Pro()
	for matchup, defs := range ByMatchup {
		for _, m := range defs {
			if pro.Matchups[matchup][m.Key][VariantPooled].N < MinRangeGames {
				t.Errorf("%s %s has no progamer range", matchup, m.Key)
			}
		}
	}
}
