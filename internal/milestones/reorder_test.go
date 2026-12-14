package milestones

import "testing"

func lineOf(usual, reordered int) []map[string]int {
	var sides []map[string]int
	for i := range usual {
		sides = append(sides, map[string]int{"Observer": 300 + i, "Reaver": 360 + i})
	}
	for i := range reordered {
		sides = append(sides, map[string]int{"Reaver": 330 + i, "Observer": 400 + i})
	}
	return sides
}

func TestNewReordersKeepsOnlyTheMinorityOrder(t *testing.T) {
	got := NewReorders(lineOf(60, 25))
	r, ok := got["Observer"]["Reaver"]
	if !ok || r.N != 25 || r.P[2] != 412 {
		t.Fatalf("got %+v %v, want Observer over the 25 sides that went Reaver first", r, ok)
	}
	if _, ok := got["Reaver"]["Observer"]; ok {
		t.Fatal("Observer before Reaver is the usual order and needs no range of its own")
	}
}

func TestReorderedUsesTheSameOrderRangeOrHidesIt(t *testing.T) {
	for _, tc := range []struct {
		reordered, wantN int
		wantOK           bool
	}{{25, 25, true}, {10, 10, false}} {
		p := &ProRanges{Reorders: map[string]map[string]map[string]map[string]Range{"PvT": {"line": NewReorders(lineOf(60, tc.reordered))}}}
		r, reordered, ok := p.Reordered("PvT", "line", "Observer", map[string]int{"Reaver": 340, "Observer": 420})
		if !reordered || ok != tc.wantOK || r.N != tc.wantN {
			t.Fatalf("%d reordered sides: got %+v reordered=%v ok=%v", tc.reordered, r, reordered, ok)
		}
		if _, reordered, _ := p.Reordered("PvT", "line", "Observer", map[string]int{"Observer": 300, "Reaver": 360}); reordered {
			t.Fatal("the usual order keeps the line's range")
		}
	}
}

func TestReorderedFollowsTheRarestOrderThePlayerTook(t *testing.T) {
	p := &ProRanges{Reorders: map[string]map[string]map[string]map[string]Range{"ZvZ": {"line": {
		"Metabolic Boost (Zergling Speed)": {"Lair": {N: 54, P: [5]int{150, 160, 170, 180, 190}}, "Spire": {N: 8}},
	}}}}
	if _, reordered, ok := p.Reordered("ZvZ", "line", "Metabolic Boost (Zergling Speed)", map[string]int{"Lair": 128, "Spire": 193, "Metabolic Boost (Zergling Speed)": 420}); !reordered || ok {
		t.Fatalf("reordered=%v ok=%v, want the range hidden: only 8 progamers took Spire before speed", reordered, ok)
	}
	if r, _, ok := p.Reordered("ZvZ", "line", "Metabolic Boost (Zergling Speed)", map[string]int{"Lair": 128, "Metabolic Boost (Zergling Speed)": 200}); !ok || r.N != 54 {
		t.Fatalf("got %+v ok=%v, want the Lair first range", r, ok)
	}
}

func TestComparableNeedsEnoughProgamersOfTheOpener(t *testing.T) {
	p := &ProRanges{OpenerGames: map[string]map[string]int{"ZvP": {"bo_9_pool": 108, "bo_5_pool": 2}}}
	for opener, want := range map[string]bool{"bo_9_pool": true, "bo_5_pool": false, "bo_unseen": false, "": true} {
		if got := p.Comparable("ZvP", opener); got != want {
			t.Errorf("Comparable(%q) = %v, want %v", opener, got, want)
		}
	}
}
