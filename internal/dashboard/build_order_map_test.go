package dashboard

import "testing"

func TestBuildOrderMapDataCollapsesRepeatedClicks(t *testing.T) {
	placements := []buildOrderMapPlacement{
		{building: "Hatchery", second: 123, tileX: 110, tileY: 88},
		{building: "Hatchery", second: 124, tileX: 110, tileY: 88},
		{building: "Spawning Pool", second: 108, tileX: 121, tileY: 113},
	}
	got := buildOrderMapData(placements, &[2]int{3808, 3792})
	if len(got.Buildings) != 2 {
		t.Fatalf("want 2 buildings, got %d: %+v", len(got.Buildings), got.Buildings)
	}
	if got.Buildings[0].Second != 123 {
		t.Fatalf("want the first click kept, got second %d", got.Buildings[0].Second)
	}
	if got.Start == nil || got.Start.X != 117*tilePixels || got.Start.Y != 117*tilePixels {
		t.Fatalf("unexpected start %+v", got.Start)
	}
}

func TestBuildOrderMapDataEmpty(t *testing.T) {
	got := buildOrderMapData(nil, nil)
	if got.Start != nil || len(got.Buildings) != 0 {
		t.Fatalf("want empty, got %+v", got)
	}
}

func TestBuildOrderMapFootprintsUseRealBuildingSizes(t *testing.T) {
	for building, want := range map[string][2]int{"Pylon": {2, 2}, "Assimilator": {4, 2}, "Photon Cannon": {2, 2}, "Supply Depot": {3, 2}, "Gateway": {4, 3}} {
		if got := footprintOf(building); got != want {
			t.Errorf("%s footprint = %v, want %v", building, got, want)
		}
	}
}

func TestRelocateReplacedMovesToTheQuickReplacement(t *testing.T) {
	kept := []buildOrderMapPlacement{{building: "Spawning Pool", second: 77, tileX: 10, tileY: 11}}
	raw := []buildOrderMapPlacement{
		{building: "Spawning Pool", second: 77, tileX: 10, tileY: 11},
		{building: "Spawning Pool", second: 80, tileX: 5, tileY: 10},
	}
	got := relocateReplaced(kept, raw)
	if got[0].tileX != 5 || got[0].tileY != 10 || got[0].second != 77 {
		t.Fatalf("want the pool moved to 5,10 and dated 77, got %+v", got[0])
	}
}

func TestRelocateReplacedKeepsDistinctBuildings(t *testing.T) {
	kept := []buildOrderMapPlacement{
		{building: "Gateway", second: 82, tileX: 53, tileY: 113},
		{building: "Gateway", second: 86, tileX: 49, tileY: 113},
	}
	raw := append([]buildOrderMapPlacement{}, kept...)
	raw = append(raw, buildOrderMapPlacement{building: "Gateway", second: 120, tileX: 40, tileY: 100})
	got := relocateReplaced(kept, raw)
	if got[0] != kept[0] || got[1] != kept[1] {
		t.Fatalf("want both gateways where they were placed, got %+v", got)
	}
}
