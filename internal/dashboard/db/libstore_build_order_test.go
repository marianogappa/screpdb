package db

import (
	"context"
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestUsualBuildOrderTimingsOnlyMixGamesOfTheSameKind(t *testing.T) {
	opened := librarytest.WithMarker("bo_2_gate", 0, 100, `{}`)
	format := func(name string) librarytest.Option {
		return func(r *library.Replay) { r.TeamFormat = library.Strings.Intern(name) }
	}
	ladder := melee("ladder", opened, format("1v1"))
	ladder2 := melee("ladder2", opened, format("1v1"))
	team := melee("team", opened, format("2v2"))
	fourTeams := melee("fourTeams", opened, format("2v2v2v2"))
	money := melee("money", opened, format("2v2"), librarytest.WithMapKind(library.MapKindMoney))
	s := newTestLibStore(t, ladder, ladder2, team, fourTeams, money)

	for _, c := range []struct {
		game *library.Replay
		want int
	}{{ladder, 2}, {team, 2}, {money, 1}} {
		got, err := s.ListPlayerBuildOrderPayloads(context.Background(), "flash", "bo_2_gate", c.game.ID)
		if err != nil || len(got) != c.want {
			t.Errorf("%s: got %d games, %v; want %d", library.Strings.Name(c.game.TeamFormat), len(got), err, c.want)
		}
	}
}
