package hotkeystream

import (
	"slices"
	"testing"
)

func hallOnKey(key byte, minutes int32) []Event {
	events := []Event{{Sec: 5, Type: TypeAssignBuilding, Group: key, Building: BuildingID("Hatchery"), TileX: 10, TileY: 10}}
	for sec := int32(10); sec < minutes*60; sec += 10 {
		events = append(events, Event{Sec: sec, Type: TypeSelect, Group: key})
	}
	return events
}

func repeat(n int, game []Event) [][]Event {
	out := make([][]Event, n)
	for i := range out {
		out[i] = game
	}
	return out
}

func TestTypicalGamesPicksTheMajorityLayout(t *testing.T) {
	games := append(repeat(3, hallOnKey(4, 12)), hallOnKey(1, 12))
	typical, alternate := TypicalGames(games, nil)
	if typical == nil || typical.Matches != 3 {
		t.Fatalf("typical = %+v, want 3 matches", typical)
	}
	if len(typical.Keys) != 1 || typical.Keys[0].Key != 4 {
		t.Fatalf("typical keys = %+v, want key 4 only", typical.Keys)
	}
	run := typical.Keys[0].Runs[0]
	if run.Category != CategoryHall || run.StartMin != 0 || run.EndMin != 11 {
		t.Fatalf("run = %+v, want hall over minutes 0-11", run)
	}
	if alternate != nil {
		t.Fatalf("alternate = %+v, want none when most games match", alternate)
	}
}

func TestTypicalGamesFindsASecondStyle(t *testing.T) {
	games := slices.Concat(repeat(4, hallOnKey(4, 12)), repeat(4, hallOnKey(1, 12)), repeat(3, hallOnKey(7, 12)))
	typical, alternate := TypicalGames(games, nil)
	if typical == nil || typical.Matches != 4 {
		t.Fatalf("typical = %+v, want 4 matches", typical)
	}
	if alternate == nil || alternate.Matches != 4 || alternate.Keys[0].Key == typical.Keys[0].Key {
		t.Fatalf("alternate = %+v, want the other 4-game layout", alternate)
	}
}

func TestTypicalGamesNeedsEnoughGamesForASecondStyle(t *testing.T) {
	games := slices.Concat(repeat(3, hallOnKey(4, 12)), repeat(3, hallOnKey(1, 12)), repeat(2, hallOnKey(7, 12)))
	if _, alternate := TypicalGames(games, nil); alternate != nil {
		t.Fatalf("alternate = %+v, want none from 8 games", alternate)
	}
}

func TestTypicalGamesShowsTheLargerStyleFirst(t *testing.T) {
	games := slices.Concat(repeat(4, hallOnKey(4, 20)), repeat(7, hallOnKey(1, 10)))
	typical, alternate := TypicalGames(games, nil)
	if typical.Keys[0].Key != 1 || typical.Matches != 7 || alternate == nil || alternate.Matches != 4 {
		t.Fatalf("typical = %+v, alternate = %+v, want the 7-game style first", typical, alternate)
	}
}

func TestTypicalGamesSkipsShortGames(t *testing.T) {
	games := append(repeat(3, hallOnKey(4, 3)), hallOnKey(4, 15))
	typical, _ := TypicalGames(games, nil)
	if got := typical.Keys[0].Runs[0].EndMin; got != 14 {
		t.Fatalf("typical game ends at minute %d, want the 15-minute game", got)
	}
}

func TestTypicalGamesPrefersGamesReachingTheLateGame(t *testing.T) {
	games := append(repeat(10, hallOnKey(4, 8)), repeat(3, hallOnKey(4, 20))...)
	typical, alternate := TypicalGames(games, nil)
	if got := typical.Keys[0].Runs[0].EndMin; got != 19 {
		t.Fatalf("typical game ends at minute %d, want a 20-minute game", got)
	}
	if typical.Matches != 13 || alternate != nil {
		t.Fatalf("typical = %+v, alternate = %+v, want short games to match the long one", typical, alternate)
	}
}

func TestTypicalGamesLabelsStylesThatSplitByMatchup(t *testing.T) {
	games := slices.Concat(repeat(5, hallOnKey(4, 20)), repeat(5, hallOnKey(1, 20)), repeat(2, hallOnKey(7, 20)))
	opponents := []string{"Zerg", "Zerg", "Zerg", "Zerg", "Zerg", "Protoss", "Protoss", "Protoss", "Terran", "Terran", "Zerg", "Protoss"}
	typical, alternate := TypicalGames(games, opponents)
	if alternate == nil {
		t.Fatalf("want two styles")
	}
	want := map[int][]string{4: {"Zerg"}, 1: {"Terran", "Protoss"}}
	for _, style := range []*TypicalGame{typical, alternate} {
		if got := style.Opponents; !slices.Equal(got, want[style.Keys[0].Key]) {
			t.Fatalf("key %d style opponents = %v, want %v", style.Keys[0].Key, got, want[style.Keys[0].Key])
		}
	}
}

func TestTypicalGamesLeavesMixedMatchupStylesUnlabelled(t *testing.T) {
	games := slices.Concat(repeat(5, hallOnKey(4, 20)), repeat(5, hallOnKey(1, 20)), repeat(2, hallOnKey(7, 20)))
	opponents := []string{"Zerg", "Terran", "Protoss", "Zerg", "Terran", "Protoss", "Zerg", "Terran", "Protoss", "Zerg", "Zerg", "Protoss"}
	typical, alternate := TypicalGames(games, opponents)
	if typical.Opponents != nil || alternate.Opponents != nil {
		t.Fatalf("opponents = %v / %v, want no labels", typical.Opponents, alternate.Opponents)
	}
}
