package db

import (
	"context"
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/models"
)

func oneVsOne(r *library.Replay) { r.TeamFormat = library.Strings.Intern("1v1") }

func tvp(tank int, opts ...librarytest.Option) *library.Replay {
	return melee("tvp", append([]librarytest.Option{
		oneVsOne,
		librarytest.WithProd(0, 150, library.ProdBuild, models.GeneralUnitFactory),
		librarytest.WithProd(0, tank, library.ProdTrain, models.GeneralUnitSiegeTankTankMode),
		librarytest.WithEvent("expansion", 200, 0, library.NoPlayer),
	}, opts...)...)
}

func rowByKey(rows []MilestoneRow, key string) MilestoneRow {
	for _, r := range rows {
		if r.Key == key {
			return r
		}
	}
	return MilestoneRow{}
}

func TestListGameMilestonesTimesBothPlayersBesideUsualAndOpponent(t *testing.T) {
	game := tvp(260,
		librarytest.WithProd(0, 270, library.ProdTech, models.TechSpiderMines),
		librarytest.WithProd(1, 130, library.ProdBuild, models.GeneralUnitCyberneticsCore),
		librarytest.WithProd(1, 330, library.ProdTrain, models.GeneralUnitObserver),
	)
	s := newTestLibStore(t, game, tvp(250), tvp(270), tvp(290))

	got, err := s.ListGameMilestones(context.Background(), game.ID, map[int64][]int{game.PlayerID(1): {230}}, nil)
	if err != nil || len(got) != 2 {
		t.Fatalf("ListGameMilestones = %+v, %v", got, err)
	}
	flash := got[0]
	if flash.Matchup != "TvP" || flash.Line != "" {
		t.Fatalf("flash = %s %q", flash.Matchup, flash.Line)
	}
	natural := rowByKey(flash.Rows, "natural")
	if !natural.Reached || natural.Second != 200 || natural.Kind != "base" || natural.Subject != models.GeneralUnitCommandCenter {
		t.Errorf("natural = %+v", natural)
	}
	tank := rowByKey(flash.Rows, models.GeneralUnitSiegeTankTankMode)
	if !tank.Reached || tank.Second != 260 || tank.Kind != "unit" || tank.Usual == nil || tank.Usual[1] != 270 || tank.UsualGames != 3 {
		t.Errorf("tank = %+v usual %v", tank, tank.Usual)
	}
	mines := rowByKey(flash.Rows, models.TechSpiderMines)
	if mines.Kind != "research" || mines.OppSubject != models.GeneralUnitObserver || mines.OppKind != "unit" || !mines.OppReached || mines.OppSecond != 330 {
		t.Errorf("mines = %+v", mines)
	}
	if third := rowByKey(flash.Rows, "third"); third.Reached {
		t.Errorf("third = %+v", third)
	}
	if natural := rowByKey(got[1].Rows, "natural"); !natural.Reached || natural.Second != 230 || natural.Subject != models.GeneralUnitNexus {
		t.Errorf("the engine's bases replace the replay's for Bisu: %+v", natural)
	}
}

func TestListGameMilestonesSkipsGamesThatAreNotOneVsOne(t *testing.T) {
	game := melee("team")
	s := newTestLibStore(t, game)
	got, err := s.ListGameMilestones(context.Background(), game.ID, nil, nil)
	if err != nil || len(got) != 0 {
		t.Errorf("ListGameMilestones = %+v, %v", got, err)
	}
	if _, err := s.ListGameMilestones(context.Background(), 12345, nil, nil); err == nil {
		t.Error("an unknown replay is an error")
	}
}

func TestMilestoneHelpers(t *testing.T) {
	if got := milestoneQuantile([]int64{10, 20, 30, 40}, .5); got != 25 {
		t.Errorf("milestoneQuantile = %d", got)
	}
	if got := milestoneQuantile([]int64{10}, .75); got != 10 {
		t.Errorf("milestoneQuantile of one = %d", got)
	}
	if kindName(milestones.KindResearch, "") != "research" || kindName(milestones.KindProduce, models.GeneralUnitFactory) != "building" || kindName(milestones.KindProduce, "Marine") != "unit" {
		t.Error("kindName")
	}
	if oppKind("third", "") != "base" || oppKind(models.TechSpiderMines, "") != "research" || oppKind("Factory", models.GeneralUnitFactory) != "building" {
		t.Error("oppKind")
	}
}
