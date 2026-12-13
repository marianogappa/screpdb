package persist

import (
	"os"
	"testing"
	"time"
)

func TestStarsRoundTrip(t *testing.T) {
	root := t.TempDir()
	if got, err := LoadStars(root); err != nil || len(got) != 0 {
		t.Fatalf("no file yet is an empty set: %v, %v", got, err)
	}
	at := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	want := map[string]Star{"ab12": {Path: "/r/a.rep", Note: "great game", StarredAt: at}}
	if err := SaveStars(root, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadStars(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["ab12"].Note != "great game" || !got["ab12"].StarredAt.Equal(at) || got["ab12"].Path != "/r/a.rep" {
		t.Fatalf("got %+v", got)
	}
}

func TestStarsMalformedFileIsEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(StarsPath(root), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadStars(root)
	if err != nil || len(got) != 0 {
		t.Fatalf("a torn file loses the stars rather than failing startup: %v, %v", got, err)
	}
}
