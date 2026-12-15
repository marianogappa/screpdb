package dashboard

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestUnitCountsWithoutEngineCountEveryLarvaAndPair(t *testing.T) {
	r := librarytest.Replay(
		librarytest.WithID(9),
		librarytest.WithDuration(600),
		librarytest.WithPlayer("Jaedong", librarytest.Race(library.RaceZerg)),
		librarytest.WithProdCount(0, 100, library.ProdUnitMorph, "Zergling", 2),
		librarytest.WithProdCount(0, 110, library.ProdUnitMorph, "Scourge", 1),
		librarytest.WithProdCount(0, 120, library.ProdUnitMorph, "Drone", 3),
		librarytest.WithProd(0, 130, library.ProdUnitMorph, "Hydralisk"),
	)
	d := newTestDashboardWithReplays(t, r)
	playerID := library.PlayerID(r.ID, 0)
	detail := workflowGameDetail{ReplayID: r.ID, DurationSeconds: 600, Players: []workflowGamePlayer{{PlayerID: playerID}}}
	if err := d.populateUnitsBySliceForGameDetail(&detail); err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, e := range detail.ProductionTimeline[0].Events {
		got[e.UnitType] += e.Count
	}
	want := map[string]int64{"Zergling": 4, "Scourge": 2, "Drone": 3, "Hydralisk": 1}
	for unit, n := range want {
		if got[unit] != n {
			t.Errorf("%s = %d, want %d (all: %v)", unit, got[unit], n, got)
		}
	}
}

func TestWorkerLabelsCountEveryDroneOfAMultiLarvaMorph(t *testing.T) {
	d := &workflowGameDetail{DurationSeconds: 600, Players: []workflowGamePlayer{{PlayerID: 1}}}
	buildUnitsBySlice(d, []unitProductionRow{
		{PlayerID: 1, Second: 10, UnitType: "Drone", Count: 3},
		{PlayerID: 1, Second: 20, UnitType: "Drone", Count: 1},
	})
	var labels []string
	for _, e := range d.UnitsEarlyEvents[0].Events {
		labels = append(labels, e.Label)
	}
	if len(labels) != 2 || labels[0] != "5th Drone" || labels[1] != "8th Drone" {
		t.Fatalf("labels %v, want the drone after three to be the 8th", labels)
	}
}

func TestUnfinishedProductionsStayOutOfWhatWasMade(t *testing.T) {
	done := int64(320)
	d := &workflowGameDetail{DurationSeconds: 600, Players: []workflowGamePlayer{{PlayerID: 1}}}
	buildUnitsBySlice(d, []unitProductionRow{
		{PlayerID: 1, Second: 100, UnitType: "Photon Cannon", Count: 1, Unfinished: true},
		{PlayerID: 1, Second: 300, UnitType: "Lurker", Count: 1, CompletedSecond: &done},
		{PlayerID: 1, Second: 310, UnitType: "Lurker", Count: 1, Unfinished: true},
	})
	if n := len(d.ProductionTimeline[0].Events); n != 1 {
		t.Fatalf("timeline has %d events, want only the Lurker that hatched", n)
	}
	var lurkers int64
	for _, s := range d.UnitsBySlice {
		for _, p := range s.Players {
			for _, u := range p.Units {
				if u.UnitType == "Lurker" {
					lurkers += u.Count
				}
			}
		}
	}
	if lurkers != 1 {
		t.Fatalf("slices count %d Lurkers, want 1", lurkers)
	}
	if early := d.UnitsEarlyEvents[0].Events; len(early) != 1 || early[0].Cancelled {
		t.Fatalf("early build order %+v, want the Cannon killed while warping in, not marked cancelled", early)
	}
}
