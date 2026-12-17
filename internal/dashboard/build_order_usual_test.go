package dashboard

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

func TestApplyUsualTimingsUsesMedianOfOtherGames(t *testing.T) {
	payload := func(pylon, gate string) string {
		return `{"expert_actuals":[{"second":` + pylon + `,"found":true},` + gate + `]}`
	}
	history := []db.PlayerBuildOrderPayload{
		{ReplayID: 1, Payload: payload("50", `{"second":90,"found":true}`)},
		{ReplayID: 2, Payload: payload("60", `{"found":false}`)},
		{ReplayID: 3, Payload: payload("70", `{"second":100,"found":true}`)},
		{ReplayID: 4, Payload: payload("80", `{"second":110,"found":true}`)},
		{ReplayID: 9, Payload: payload("999", `{"second":999,"found":true}`)},
	}
	bo := &markers.Marker{Expert: []markers.ExpertEvent{{Key: "Pylon"}, {Key: "Gateway"}}}
	events := []workflowMarkerEvent{{Key: "Pylon"}, {Key: "Gateway"}}

	applyUsualTimings(events, openingTimesOf(bo, history, 9))

	if events[0].UsualSecond != 65 || events[0].UsualGames != 4 {
		t.Fatalf("pylon usual = %ds over %d games, want 65s over 4", events[0].UsualSecond, events[0].UsualGames)
	}
	if events[0].UsualLowSecond != 58 || events[0].UsualHighSecond != 73 {
		t.Fatalf("pylon usual range = %d..%d, want 58..73", events[0].UsualLowSecond, events[0].UsualHighSecond)
	}
	if events[1].UsualSecond != 100 || events[1].UsualGames != 3 {
		t.Fatalf("gateway usual = %ds over %d games, want 100s over 3", events[1].UsualSecond, events[1].UsualGames)
	}
}

func TestApplyUsualTimingsNeedsEnoughGames(t *testing.T) {
	history := []db.PlayerBuildOrderPayload{
		{ReplayID: 1, Payload: `{"expert_actuals":[{"second":50,"found":true}]}`},
		{ReplayID: 2, Payload: `{"expert_actuals":[{"second":60,"found":true}]}`},
	}
	bo := &markers.Marker{Expert: []markers.ExpertEvent{{Key: "Pylon"}, {Key: "Gateway"}}}
	events := []workflowMarkerEvent{{Key: "Pylon"}}

	applyUsualTimings(events, openingTimesOf(bo, history, 9))

	if events[0].UsualSecond != 0 || events[0].UsualGames != 0 {
		t.Fatalf("two games should not set a usual timing, got %ds over %d", events[0].UsualSecond, events[0].UsualGames)
	}
}

func TestUsualOpeningsCoverEverySupplyOfTheBuild(t *testing.T) {
	var games []*library.Replay
	played := func(feature string, n int) {
		for range n {
			games = append(games, librarytest.Replay(librarytest.WithPlayer("Bisu", librarytest.Race(library.RaceProtoss)), librarytest.WithPlayer("Flash"),
				librarytest.WithMarker(feature, 0, 100, `{"expert_actuals":[{"second":47,"found":true},{"second":106,"found":true}]}`)))
		}
	}
	played("bo_12_nexus", 3)
	played("bo_nexus_first", 2)
	played("bo_2_gate", 1)
	d := newTestDashboardWithReplays(t, games...)
	for _, feature := range []string{"bo_12_nexus", "bo_nexus_first"} {
		got := d.usualOpenings(markers.ByFeatureKey(feature), "bisu", games[0].ID)
		if len(got) != 4 || got[0]["Nexus"] != 106 {
			t.Fatalf("%s: want the four other Nexus First games, got %v", feature, got)
		}
	}
}
