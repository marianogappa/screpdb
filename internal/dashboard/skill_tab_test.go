package dashboard

import (
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/skill"
)

func TestPlayersOutBeforeEightMinutesAreNotRated(t *testing.T) {
	model, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	rec := &library.Replay{Duration: 1200, MapKind: library.MapKindRegular, EngineData: &library.EngineData{}}
	for slot, seconds := range []uint16{1200, 1200, 1200, 287} {
		rec.Players = append(rec.Players, library.Player{Slot: uint8(slot), Race: library.RaceProtoss, Type: library.PlayerTypeHuman, APM: 150, EAPM: 120})
		rec.EngineData.Players = append(rec.EngineData.Players, library.EnginePlayer{Slot: uint8(slot), Seconds: seconds})
	}
	g := rateGame(model, rec)
	if g.status != skillStatusOK {
		t.Fatalf("status %q", g.status)
	}
	if _, ok := g.players[3]; ok {
		t.Fatal("a player eliminated at 4:47 must not be rated: the model only knows players who played 8:00")
	}
	if len(g.players) != 3 {
		t.Fatalf("rated %d players, want the 3 who played the whole game", len(g.players))
	}
	if !g.leftEarly[3] || len(g.leftEarly) != 1 {
		t.Fatalf("leftEarly %v, want only the player out at 4:47, so the page can say why they have no tier", g.leftEarly)
	}
}

func TestCompleteCopyWithoutEngineDataIsRatedFromTheOwnCopy(t *testing.T) {
	model, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	players := func(names ...string) []librarytest.Option {
		var out []librarytest.Option
		for _, name := range names {
			out = append(out, librarytest.WithPlayer(name, librarytest.Race(library.RaceProtoss), librarytest.APM(150, 120)))
		}
		return out
	}
	own := librarytest.Replay(append([]librarytest.Option{librarytest.WithDate(date), librarytest.WithDuration(1200), librarytest.WithMapKind(library.MapKindRegular), librarytest.WithPath("/replays/game.rep", date)}, players("Me", "Foe")...)...)
	own.EngineData = &library.EngineData{Players: []library.EnginePlayer{{Slot: 0, Seconds: 1200}, {Slot: 1, Seconds: 1200}}}
	complete := librarytest.Replay(append([]librarytest.Option{librarytest.WithDate(date), librarytest.WithDuration(2400), librarytest.WithMapKind(library.MapKindRegular), librarytest.WithPath("/replays/game-complete.rep", date)}, players("Foe", "Me")...)...)
	lib := library.New(library.Options{})
	t.Cleanup(lib.Close)
	lib.Add(0, own, complete)
	lib.Flush()
	snap := lib.Snapshot()
	completeRec, _ := snap.ByPath("/replays/game-complete.rep")

	if g := rateGame(model, completeRec); len(g.players) != 0 {
		t.Fatalf("the complete copy has no engine data, yet rated %d players", len(g.players))
	}
	g := rateGameOrOwnCopy(model, snap, completeRec)
	if len(g.players) != 2 {
		t.Fatalf("rated %d players from the own copy, want 2", len(g.players))
	}
	// The complete copy lists Foe first: ratings are keyed by its ordinals, not the own copy's.
	if completeRec.Players[1].Key != own.Players[0].Key {
		t.Fatal("fixture: Me must be ordinal 1 in the complete copy")
	}
	if _, ok := g.players[1]; !ok {
		t.Fatal("Me is not rated at their complete-copy ordinal")
	}
}

// Engine scorecards count 24-frame samples, which run 0.8% slower than game seconds: a player who stayed
// to the end of an 8:01 game has only 477 of them.
func TestPlayerWhoStayedForEightMinutesIsNotLeftEarly(t *testing.T) {
	model, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	rec := &library.Replay{Duration: 481, MapKind: library.MapKindRegular, EngineData: &library.EngineData{}}
	for slot := range 2 {
		rec.Players = append(rec.Players, library.Player{Slot: uint8(slot), Race: library.RaceProtoss, Type: library.PlayerTypeHuman, APM: 150, EAPM: 120})
		rec.EngineData.Players = append(rec.EngineData.Players, library.EnginePlayer{Slot: uint8(slot), Seconds: 477})
	}
	if g := rateGame(model, rec); len(g.leftEarly) != 0 || len(g.players) != 2 {
		t.Fatalf("leftEarly %v rated %d, want both players rated", g.leftEarly, len(g.players))
	}
}
