package milestones

import (
	"maps"
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
)

func TestCorrectFirstsTakesTheEngineOnlyWhenTheCommandsCameLateOrNever(t *testing.T) {
	firsts := map[string]int{"Assimilator": 365, "Gateway": 54, "Dragoon": 200}
	engine := map[string]int{"Assimilator": 132, "Gateway": 55, "Dragoon": 199, "Cybernetics Core": 144}
	got := CorrectFirsts(firsts, engine)
	want := map[string]int{"Assimilator": 132, "Gateway": 54, "Dragoon": 200, "Cybernetics Core": 144}
	if !maps.Equal(got, want) {
		t.Fatalf("CorrectFirsts = %v, want %v", got, want)
	}
}

func TestSeenFirstsWithoutTheEngineIsTheCommands(t *testing.T) {
	r := pvtReplay(t)
	if got := SeenFirsts(r, 0, nil); !maps.Equal(got, FirstSeconds(r, 0)) {
		t.Fatalf("SeenFirsts = %v", got)
	}
}

func gateExpandReplay(t *testing.T, gateway uint16) *library.Replay {
	t.Helper()
	r := &library.Replay{
		TeamFormat: library.Strings.Intern("1v1"),
		Players: []library.Player{
			{Race: library.RaceProtoss, Type: library.PlayerTypeHuman},
			{Race: library.RaceProtoss, Type: library.PlayerTypeHuman},
		},
		Markers: []library.Marker{{Feature: library.Features.Intern("bo_gate_expand"), Player: 0}},
	}
	r.Prod.Append(gateway, 0, library.ProdBuild, library.ProdBuild.Table().Intern(models.GeneralUnitGateway), 1)
	r.Prod.SortBySecond()
	return r
}

func TestAnEarlyGatewayGateExpandIsTimedOnItsOwnLine(t *testing.T) {
	if got := Line(gateExpandReplay(t, 54), 0, "PvP"); got != "bo_gate_expand@"+EarlyGateway {
		t.Errorf("Gateway at 0:54: line = %q", got)
	}
	if got := Line(gateExpandReplay(t, 74), 0, "PvP"); got != "bo_gate_expand" {
		t.Errorf("Gateway at 1:14: line = %q", got)
	}
}
