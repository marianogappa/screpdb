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
