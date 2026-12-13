package dashboard

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

func TestMinuteSeriesSamplesEachMinute(t *testing.T) {
	const minute = 24 * 60
	d := &engine.Digest{
		EndFrame:  4 * minute,
		LastFrame: 4 * minute,
		Drift:     engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
		Players:   []engine.Player{{Slot: 0, Race: 1}, {Slot: 1, Race: 1}},
		Initial:   []engine.InitialUnit{{Type: 106, Owner: 0}, {Type: 106, Owner: 1}},
		Productions: []engine.Production{
			{Owner: 0, Type: 111, Start: 600, Complete: 1200, Cancel: engine.NoFrame},
			{Owner: 0, Type: 106, Start: 1500, Complete: 2 * minute, Cancel: engine.NoFrame},
			{Owner: 0, Type: 111, Start: 1500, Complete: engine.NoFrame, Cancel: 1700},
			{Owner: 1, Type: 111, Start: 600, Complete: 1200, Cancel: engine.NoFrame},
		},
		Deaths: []engine.Death{{Frame: 3*minute - 10, Type: 106, Owner: 0}},
	}
	for f := int32(24); f <= 4*minute; f += 24 {
		supplyMax := int32(20)
		if f > 2*minute+600 {
			supplyMax = 40
		}
		d.Economy = append(d.Economy, engine.EconomySample{
			Frame: f, Owner: 0, Minerals: 50, Gas: 25, GatheredMinerals: f / 2, GatheredGas: f / 8,
			SupplyUsed: min(20, 8+f/240), SupplyMax: supplyMax, Workers: 4 + f/240,
		})
		d.Economy = append(d.Economy, engine.EconomySample{Frame: f, Owner: 1, Workers: 99})
	}
	s := minuteSeries(d, 0)
	if len(s["workers"]) != 3 {
		t.Fatalf("want one sample per completed minute, got %d: %v", len(s["workers"]), s["workers"])
	}
	if got := s["workers"]; got[0] != 4+minute/240 || got[0] == 99 {
		t.Errorf("workers come from the player's own sample at the minute: %v", got)
	}
	if got := s["bank"][0]; got != 75 {
		t.Errorf("bank is minerals plus gas: %v", got)
	}
	if got := s["supply"][0]; got != 7 {
		t.Errorf("supply is halved to the in-game count: %v", s["supply"])
	}
	if got := s["bases"]; got[0] != 1 || got[1] != 2 || got[2] != 1 {
		t.Errorf("bases count the start, the expansion once finished, and drop the one that died: %v", got)
	}
	if got := s["production"]; got[0] != 1 || got[2] != 1 {
		t.Errorf("a cancelled Barracks never counts: %v", got)
	}
	blocked := s["blocked_seconds"]
	if blocked[0] != 0 || blocked[1] != 0 || blocked[2] != 26 {
		t.Errorf("supply blocked from 2:00 until the next sample after the cap rises is 26s: %v", blocked)
	}
	if len(s["production_idle"]) == 0 {
		t.Error("production idle is sampled per minute")
	}
}

func TestGameFormat(t *testing.T) {
	game := func(teams ...uint8) *library.Replay {
		r := &library.Replay{}
		for _, team := range teams {
			r.Players = append(r.Players, library.Player{Team: team})
		}
		return r
	}
	cases := []struct {
		rec  *library.Replay
		want string
	}{
		{game(1, 2), "1v1"},
		{game(1, 1, 2, 2), "2v2"},
		{game(1, 1, 2, 2, 3, 3, 4, 4), "2v2v2v2"},
		{game(1, 1, 1, 2, 2, 2), "3v3"},
		{game(1, 1, 1, 1, 2, 2, 2, 2), "4v4"},
		{game(1, 2, 2), "other"},
	}
	for _, c := range cases {
		if got := gameFormat(c.rec); got != c.want {
			t.Errorf("teams %v: got %s, want %s", c.rec.Players, got, c.want)
		}
	}
	observed := game(1, 2)
	observed.Players = append(observed.Players, library.Player{Team: 3, Flags: library.PlayerObserver})
	if got := gameFormat(observed); got != "1v1" {
		t.Errorf("observers are not a team: %s", got)
	}
}
