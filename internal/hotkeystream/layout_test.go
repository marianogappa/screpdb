package hotkeystream

import "testing"

func TestGameRates(t *testing.T) {
	events := []Event{
		{Sec: 10, Type: TypeAssignUnits, Group: 1},
		{Sec: 20, Type: TypeSelect, Group: 1},
		{Sec: 30, Type: TypeSelect, Group: 1},
		{Sec: 40, Type: TypeAssignBuilding, Group: 4},
		{Sec: 50, Type: TypeSelect, Group: 12},
		{Sec: 800, Type: TypeSelect, Group: 1},
	}
	got, ok := GameRates(events, 1200)
	if !ok || got.PressesPerMinute != 2.0/12 || got.RebindsPerMinute != 1.0/12 {
		t.Fatalf("rates %+v ok=%v, want 2 presses and 1 rebind over 12 minutes", got, ok)
	}
	short, _ := GameRates(events[:3], 60)
	if short.PressesPerMinute != 2 || short.RebindsPerMinute != 1 {
		t.Fatalf("a one-minute game's rates %+v, want per its own minute", short)
	}
	if _, ok := GameRates(events, 0); ok {
		t.Fatal("a game with no length has no rates")
	}
	if m := MedianRates([]Rates{{1, 1}, {3, 9}, {2, 4}}); m.PressesPerMinute != 2 || m.RebindsPerMinute != 4 {
		t.Fatalf("median %+v", m)
	}
}

func TestLayoutVectorSpreadsPressesOverPhases(t *testing.T) {
	cats := len(layoutCategories)
	at := func(key, bucket int, cat string) int {
		for i, c := range layoutCategories {
			if c == cat {
				return (key*layoutBuckets+bucket)*cats + i
			}
		}
		t.Fatalf("unknown category %s", cat)
		return -1
	}
	sig := &Signature{Keys: []KeySignature{
		{Key: 1, Runs: []KeyRun{{StartMin: 2, EndMin: 3, Category: CategoryUnits + unitSep + "Marine", Presses: 10}}},
		{Key: 4, Runs: []KeyRun{{StartMin: 20, EndMin: 20, Category: CategoryProd, Presses: 3}}},
		{Key: 5, Runs: []KeyRun{{StartMin: 1, EndMin: 1, Category: "assign", Presses: 9}, {StartMin: 3, EndMin: 2, Category: CategoryHall, Presses: 9}}},
		{Key: 12, Runs: []KeyRun{{StartMin: 1, EndMin: 1, Category: CategoryHall, Presses: 9}}},
	}}
	v := LayoutVector(sig)
	if len(v) != 10*layoutBuckets*cats {
		t.Fatalf("length %d", len(v))
	}
	if v[at(1, 0, CategoryUnits)] != 5 || v[at(1, 1, CategoryUnits)] != 5 {
		t.Errorf("a run across a phase boundary splits its presses per minute, and a unit suffix keeps its base category")
	}
	if v[at(4, layoutBuckets-1, CategoryProd)] != 3 {
		t.Error("late minutes fold into the last phase")
	}
	total := 0.0
	for _, x := range v {
		total += x
	}
	if total != 13 {
		t.Errorf("unknown categories, empty spans and keys past 9 add nothing: total %v", total)
	}
	if got := LayoutVector(nil); len(got) != len(v) {
		t.Error("no signature is an all-zero vector of the same length")
	}
}

func TestTypeName(t *testing.T) {
	for typ, want := range map[byte]string{TypeSelect: "Select", TypeAssignUnits: "Assign", TypeAdd: "Add", TypeAssignBuilding: "AssignBuilding", 250: "UNKNOWN"} {
		if got := TypeName(typ); got != want {
			t.Errorf("TypeName(%d) = %s, want %s", typ, got, want)
		}
	}
}
