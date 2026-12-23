package persist

import (
	"testing"
	"time"
)

func TestHighlightsRoundTrip(t *testing.T) {
	root := t.TempDir()
	got, err := LoadHighlights(root)
	if err != nil || len(got) != 0 {
		t.Fatalf("missing file: %v %v", got, err)
	}
	want := []Highlight{{ID: "a", Checksum: "c", Type: "eraser", Second: 300, Actor: 1, Title: "Big one", TrimIn: 1.5, Order: 2, StarredAt: time.Unix(10, 0).UTC()}}
	if err := SaveHighlights(root, want); err != nil {
		t.Fatal(err)
	}
	got, err = LoadHighlights(root)
	if err != nil || len(got) != 1 || got[0] != want[0] {
		t.Fatalf("got %+v %v", got, err)
	}
}
