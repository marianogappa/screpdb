package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestPlayScore(t *testing.T) {
	engine := &workflowEngineEvent{}
	cases := []struct {
		name string
		e    workflowGameEvent
		want func(float64) bool
	}{
		{"unknown kind", workflowGameEvent{Type: "expansion", Engine: engine}, func(s float64) bool { return s == 0 }},
		{"not from the engine", workflowGameEvent{Type: "eraser"}, func(s float64) bool { return s == 0 }},
		{"rare play, no outcome", workflowGameEvent{Type: "elevator", Engine: engine}, func(s float64) bool { return s == 6 }},
		{"an eraser that killed nothing", workflowGameEvent{Type: "eraser", Engine: engine}, func(s float64) bool { return s == 0 }},
		{"a Dark Templar drop that killed a few workers", workflowGameEvent{Type: "dt_drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 300}}, func(s float64) bool { return s == 0 }},
		{"a Dark Templar drop that killed many", workflowGameEvent{Type: "dt_drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 1000}}, func(s float64) bool { return s > 0 }},
		{"a Zergling runby that killed four Drones", workflowGameEvent{Type: "zergling_runby", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 200}}, func(s float64) bool { return s == 0 }},
		{"a recall into an empty base", workflowGameEvent{Type: "recall", UnitCount: 16, Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 400}}, func(s float64) bool { return s == 0 }},
		{"lost the trade", workflowGameEvent{Type: "drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 300, Lost: 400}}, func(s float64) bool { return s == 0 }},
		{"won the trade", workflowGameEvent{Type: "drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 600, Lost: 100}}, func(s float64) bool { return s > 4 }},
		{"a generic attack", workflowGameEvent{Type: "attack", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 600, Lost: 100}}, func(s float64) bool { return s == 0 }},
		{"a stolen worker that died at once", workflowGameEvent{Type: "worker_stolen", Result: "killed", Engine: engine}, func(s float64) bool { return s == 0 }},
	}
	for _, c := range cases {
		if got := playScore(c.e); !c.want(got) {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	small := playScore(workflowGameEvent{Type: "drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 200, Lost: 0}})
	big := playScore(workflowGameEvent{Type: "drop", Engine: engine, Outcome: &workflowGameEventOutcome{Killed: 200, Lost: 0, Workers: 8, TownHall: true}})
	if big <= small {
		t.Errorf("workers and a town hall make a play bigger: %v <= %v", big, small)
	}
}

func TestRankPlaysDiscountsRepeats(t *testing.T) {
	var all []play
	for range 3 {
		all = append(all, play{Event: workflowGameEvent{Type: "attack"}, Score: 10})
	}
	all = append(all, play{Event: workflowGameEvent{Type: "eraser"}, Score: 9})
	got := rankPlays(all, playsShown)
	if got[0].Event.Type != "attack" || got[1].Event.Type != "eraser" {
		t.Errorf("a second attack ranks below a first eraser: %+v", got)
	}
	many := make([]play, playsShown+5)
	for i := range many {
		many[i] = play{Event: workflowGameEvent{Type: "attack"}, Score: float64(i)}
	}
	if len(rankPlays(many, playsShown)) != playsShown {
		t.Error("the list is capped")
	}
}

func TestHandlerPlayerPlays(t *testing.T) {
	dash := newTestDashboard(t)
	key := dash.library.lib.View().Replays()[0].Players[0].Key
	req := mux.SetURLVars(httptest.NewRequest(http.MethodGet, "/x", nil), map[string]string{"playerKey": key})
	rec := httptest.NewRecorder()
	dash.handlerPlayerPlays(rec, req)
	var got struct{ Plays []play }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Plays == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if _, ok := dash.plays.get(0); ok {
		t.Error("no game has id 0")
	}
	dash.plays.put(1, []play{{Score: 1}})
	if p, ok := dash.plays.get(1); !ok || len(p) != 1 {
		t.Error("cache")
	}
}
