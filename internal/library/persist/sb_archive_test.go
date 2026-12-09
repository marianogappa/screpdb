package persist

import (
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/sbfacade"
)

func TestSBArchiveKeepsEveryGameNewestFirst(t *testing.T) {
	root := t.TempDir()
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	store := NewSBArchive(root)
	if err := store.Merge(7, []sbfacade.RecentGame{{ID: "a", StartTime: at}, {ID: "b", StartTime: at.Add(time.Hour)}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Merge(7, []sbfacade.RecentGame{{ID: "b", StartTime: at.Add(time.Hour), MapName: "settled"}, {ID: "c", StartTime: at.Add(2 * time.Hour)}}); err != nil {
		t.Fatal(err)
	}
	games, err := NewSBArchive(root).List(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 3 || games[0].ID != "c" || games[1].ID != "b" || games[1].MapName != "settled" || games[2].ID != "a" {
		t.Fatalf("got %+v", games)
	}
	if other, _ := store.List(8); len(other) != 0 {
		t.Fatalf("another user's games leaked: %+v", other)
	}
}
