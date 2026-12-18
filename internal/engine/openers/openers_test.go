package openers

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func unitType(t *testing.T, name string) uint16 {
	t.Helper()
	for _, u := range repcmd.Units {
		if u.Name == name {
			return u.ID
		}
	}
	t.Fatalf("no unit %q", name)
	return 0
}

type built struct {
	name   string
	sec    int
	cancel int
}

func digest(t *testing.T, seconds int, productions ...built) *engine.Digest {
	d := &engine.Digest{
		LastFrame: engine.FrameAt(seconds),
		Players:   []engine.Player{{Slot: 0}},
		Drift:     engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
	}
	for _, m := range productions {
		p := engine.Production{Owner: 0, Type: unitType(t, m.name), Start: engine.FrameAt(m.sec), Complete: engine.NoFrame, Cancel: engine.NoFrame}
		if m.cancel > 0 {
			p.Cancel = engine.FrameAt(m.cancel)
		}
		d.Productions = append(d.Productions, p)
	}
	return d
}

func drones(n int, rest ...built) []built {
	out := []built{{name: "Overlord", sec: 40}}
	for i := range n {
		out = append(out, built{name: "Drone", sec: 5 + i*8})
	}
	return append(out, rest...)
}

func zergGame(opts ...librarytest.Option) *library.Replay {
	return librarytest.Replay(append([]librarytest.Option{
		librarytest.WithPlayer("z", librarytest.Race(library.RaceZerg)),
		librarytest.WithPlayer("p", librarytest.Race(library.RaceProtoss)),
		librarytest.WithMatchup("PvZ"),
		librarytest.WithMarker("bo_12_pool", 0, 100, ""),
		librarytest.WithMarker("bo_2_gate", 1, 100, ""),
		librarytest.WithMarker("never_upgraded", 0, 800, ""),
	}, opts...)...)
}

func named(ms []library.Marker, ordinal uint8) []string {
	var out []string
	for _, m := range ms {
		if m.Player == ordinal {
			out = append(out, library.Features.Name(m.Feature))
		}
	}
	slices.Sort(out)
	return out
}

func TestOpeningIsRenamedFromWhatWasBuilt(t *testing.T) {
	got := Markers(digest(t, 900, drones(5, built{name: "Spawning Pool", sec: 75}, built{name: "Hatchery", sec: 120})...), zergGame())
	if want := []string{"bo_9_overpool", "never_upgraded"}; !slices.Equal(named(got, 0), want) {
		t.Fatalf("got %v, want %v", named(got, 0), want)
	}
	if !slices.Equal(named(got, 1), []string{"bo_2_gate"}) {
		t.Fatalf("a player the digest does not know lost their build order: %v", named(got, 1))
	}
}

func TestACancelledHatcheryStillOpensUnlessItWasAMistake(t *testing.T) {
	for cancel, want := range map[int]string{100 + meantSeconds: "bo_12_hatch", 100 + meantSeconds - 1: "bo_12_pool"} {
		d := digest(t, 900, drones(8, built{name: "Hatchery", sec: 100, cancel: cancel}, built{name: "Spawning Pool", sec: 125})...)
		if got := named(Markers(d, zergGame()), 0); !slices.Contains(got, want) {
			t.Errorf("cancelled at %ds: got %v, want %s", cancel, got, want)
		}
	}
}

func TestAnUntrustedDigestChangesNothingUnlessItHeldThroughTheOpening(t *testing.T) {
	d := digest(t, 900, drones(8, built{name: "Spawning Pool", sec: 100})...)
	d.Drift.DesyncFrame = engine.FrameAt(settledBySecond - 1)
	if Markers(d, zergGame()) != nil {
		t.Fatal("renamed from a digest that drifted during the opening")
	}
	d.Drift.DesyncFrame = engine.FrameAt(settledBySecond)
	if Markers(d, zergGame()) == nil {
		t.Fatal("ignored a digest that only drifted after the opening")
	}
}

func TestTimingsStayOnTheClockOfTheOrders(t *testing.T) {
	rec := zergGame(
		librarytest.WithProd(0, 60, library.ProdBuild, "Hatchery"),
		librarytest.WithProd(0, 97, library.ProdBuild, "Hatchery"),
		librarytest.WithProd(0, 50, library.ProdBuild, "Spawning Pool"),
	)
	d := digest(t, 900, drones(8, built{name: "Hatchery", sec: 100}, built{name: "Spawning Pool", sec: 115})...)
	var payload struct {
		Actuals []struct {
			Second int  `json:"second"`
			Found  bool `json:"found"`
		} `json:"expert_actuals"`
	}
	for _, m := range Markers(d, rec) {
		if library.Features.Name(m.Feature) == "bo_12_hatch" {
			if err := json.Unmarshal(m.Payload, &payload); err != nil {
				t.Fatal(err)
			}
		}
	}
	var seconds []int
	for _, a := range payload.Actuals {
		if a.Found {
			seconds = append(seconds, a.Second)
		}
	}
	if !slices.Contains(seconds, 97) || !slices.Contains(seconds, 115) {
		t.Fatalf("want the Hatchery at its last order (97) and the Pool, with no order near it, when it went down (115): %v", seconds)
	}
}

func TestARushStillNeedsItsEvent(t *testing.T) {
	game := func(opts ...librarytest.Option) *library.Replay {
		return librarytest.Replay(append([]librarytest.Option{
			librarytest.WithPlayer("t"),
			librarytest.WithPlayer("z", librarytest.Race(library.RaceZerg)),
			librarytest.WithMatchup("TvZ"),
		}, opts...)...)
	}
	d := digest(t, 400, built{name: "Barracks", sec: 57}, built{name: "Supply Depot", sec: 77},
		built{name: "Bunker", sec: 140}, built{name: "Bunker", sec: 160})
	if got := named(Markers(d, game()), 0); slices.Contains(got, "bo_bunker_rush") {
		t.Fatalf("bunkers at home read as a rush: %v", got)
	}
	if got := named(Markers(d, game(librarytest.WithEvent("bunker_rush", 160, 0, 1))), 0); !slices.Equal(got, []string{"bo_bunker_rush"}) {
		t.Fatalf("got %v", got)
	}
}

func TestNothingBuiltIsUnresolved(t *testing.T) {
	if got := named(Markers(digest(t, 60, drones(3)...), zergGame()), 0); !slices.Contains(got, "opener_unresolved") || slices.Contains(got, "bo_12_pool") {
		t.Fatalf("got %v", got)
	}
}

func supplied(d *engine.Digest, steps ...[2]int) *engine.Digest {
	for _, s := range steps {
		d.Economy = append(d.Economy, engine.EconomySample{Owner: 0, Frame: engine.FrameAt(s[0]), SupplyUsed: int32(s[1] * supplyUnit)})
	}
	return d
}

func protossGame(matchup string, opponent library.Race, opts ...librarytest.Option) *library.Replay {
	return librarytest.Replay(append([]librarytest.Option{
		librarytest.WithPlayer("p", librarytest.Race(library.RaceProtoss)),
		librarytest.WithPlayer("o", librarytest.Race(opponent)),
		librarytest.WithMatchup(matchup),
	}, opts...)...)
}

func TestProtossOpenersAreNamedBySupply(t *testing.T) {
	nexusFirst := []built{{name: "Pylon", sec: 47}, {name: "Nexus", sec: 106}, {name: "Gateway", sec: 125}}
	coreExpand := []built{{name: "Pylon", sec: 47}, {name: "Gateway", sec: 75}, {name: "Cybernetics Core", sec: 118}, {name: "Nexus", sec: 200}}
	twoGate := []built{{name: "Pylon", sec: 47}, {name: "Gateway", sec: 73}, {name: "Gateway", sec: 98}}
	terran, zerg := library.RaceTerran, library.RaceZerg
	for _, c := range []struct {
		want     string
		built    []built
		supplies [][2]int
		matchup  string
		opponent library.Race
	}{
		{"bo_12_nexus", nexusFirst, [][2]int{{100, 11}, {105, 12}, {107, 13}}, "PvT", terran},
		{"bo_13_nexus", nexusFirst, [][2]int{{105, 13}}, "PvT", terran},
		{"bo_nexus_first", nexusFirst, [][2]int{{105, 15}}, "PvT", terran},
		{"bo_nexus_first", nexusFirst, nil, "PvT", terran},
		{"bo_21_nexus", coreExpand, [][2]int{{199, 21}}, "PvT", terran},
		{"bo_gate_core_expand", coreExpand, [][2]int{{199, 24}}, "PvT", terran},
		{"bo_gate_core_expand", coreExpand, [][2]int{{199, 21}}, "PvP", library.RaceProtoss},
		{"bo_9_9_gate", twoGate, [][2]int{{72, 9}}, "PvZ", zerg},
		{"bo_10_12_gate", twoGate, [][2]int{{72, 10}, {97, 12}}, "PvZ", zerg},
		{"bo_2_gate", twoGate, [][2]int{{72, 10}, {97, 11}}, "PvZ", zerg},
	} {
		if got := named(Markers(supplied(digest(t, 900, c.built...), c.supplies...), protossGame(c.matchup, c.opponent)), 0); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%v in %s: got %v, want %s", c.supplies, c.matchup, got, c.want)
		}
	}
}

func TestAFastExpandBehindACannonRushIsItsOwnBuild(t *testing.T) {
	d := digest(t, 900, built{name: "Pylon", sec: 47}, built{name: "Forge", sec: 93}, built{name: "Photon Cannon", sec: 146}, built{name: "Nexus", sec: 209}, built{name: "Gateway", sec: 230})
	if got := named(Markers(d, protossGame("PvZ", library.RaceZerg)), 0); !slices.Equal(got, []string{"bo_forge_cannon_nexus"}) {
		t.Fatalf("got %v", got)
	}
	if got := named(Markers(d, protossGame("PvZ", library.RaceZerg, librarytest.WithEvent("cannon_rush", 146, 0, 1))), 0); !slices.Equal(got, []string{"bo_p_cannon_rush_expand"}) {
		t.Fatalf("got %v", got)
	}
}

func TestTerranExpansionsAreNamedBySupply(t *testing.T) {
	ccFirst := []built{{name: "Supply Depot", sec: 55}, {name: "Command Center", sec: 117}, {name: "Barracks", sec: 136}}
	academy := []built{{name: "Supply Depot", sec: 55}, {name: "Barracks", sec: 85}, {name: "Supply Depot", sec: 130}, {name: "Command Center", sec: 163}, {name: "Academy", sec: 220}}
	factFirst := []built{{name: "Supply Depot", sec: 55}, {name: "Barracks", sec: 85}, {name: "Refinery", sec: 98}, {name: "Factory", sec: 149}, {name: "Command Center", sec: 200}}
	for _, c := range []struct {
		want   string
		built  []built
		at     int
		supply int
	}{
		{"bo_13_cc", ccFirst, 116, 13},
		{"bo_14_cc", ccFirst, 116, 14},
		{"bo_cc_first", ccFirst, 116, 12},
		{"bo_18_cc_academy", academy, 162, 18},
		{"bo_t_rax_cc_academy", academy, 162, 21},
		{"bo_t_fact_expand_1", factFirst, 199, 20},
	} {
		r := librarytest.Replay(librarytest.WithPlayer("t", librarytest.Race(library.RaceTerran)), librarytest.WithPlayer("o", librarytest.Race(library.RaceZerg)), librarytest.WithMatchup("TvZ"))
		if got := named(Markers(supplied(digest(t, 900, c.built...), [2]int{c.at, c.supply}), r), 0); !slices.Equal(got, []string{c.want}) {
			t.Errorf("supply %d: got %v, want %s", c.supply, got, c.want)
		}
	}
}

func TestZergOpenersSayWhatTheyLedTo(t *testing.T) {
	overpool := func(rest ...built) []built {
		return append([]built{{name: "Overlord", sec: 40}, {name: "Drone", sec: 5}, {name: "Drone", sec: 12}, {name: "Drone", sec: 20}, {name: "Drone", sec: 30}, {name: "Drone", sec: 45},
			{name: "Spawning Pool", sec: 75}, {name: "Hatchery", sec: 120}}, rest...)
	}
	label := func(d *engine.Digest) string {
		for _, m := range Markers(d, zergGame()) {
			if m.Player == 0 && library.Features.Name(m.Feature) == "bo_9_overpool" {
				var p struct{ Label string }
				if err := json.Unmarshal(m.Payload, &p); err != nil {
					t.Fatal(err)
				}
				return p.Label
			}
		}
		t.Fatal("not an Overpool")
		return ""
	}
	tech := []built{{name: "Lair", sec: 210}, {name: "Spire", sec: 285}, {name: "Mutalisk", sec: 400}, {name: "Hatchery", sec: 300}}
	if got := label(digest(t, 900, overpool(append(tech, built{name: "Hatchery", sec: 170})...)...)); got != "Overpool into 3 Hatch Spire" {
		t.Errorf("got %q", got)
	}
	if got := label(digest(t, 900, overpool(append(tech, built{name: "Hatchery", sec: 170, cancel: 200})...)...)); got != "Overpool into 2 Hatch Muta" {
		t.Errorf("a cancelled Hatchery was counted: %q", got)
	}
	if got := label(digest(t, 900, overpool()...)); got != "" {
		t.Errorf("no tech: %q", got)
	}
	lost := digest(t, 900, overpool(append(tech, built{name: "Hatchery", sec: 170})...)...)
	lost.Drift.DesyncFrame = engine.FrameAt(200)
	for _, m := range Markers(lost, zergGame()) {
		if m.Player == 0 && len(m.Payload) > 0 && slices.Contains([]string{"bo_9_overpool"}, library.Features.Name(m.Feature)) {
			var p struct{ Label string }
			if json.Unmarshal(m.Payload, &p); p.Label != "" {
				t.Errorf("named from a part the engine got wrong: %q", p.Label)
			}
		}
	}
}

func TestNinePoolIntoSpeedNeedsTheSpeed(t *testing.T) {
	pool := []built{{name: "Drone", sec: 5}, {name: "Drone", sec: 12}, {name: "Drone", sec: 20}, {name: "Drone", sec: 30}, {name: "Drone", sec: 45}, {name: "Spawning Pool", sec: 62}, {name: "Extractor", sec: 74}}
	d := digest(t, 900, pool...)
	if got := named(Markers(d, zergGame()), 0); !slices.Contains(got, "bo_9_pool") {
		t.Fatalf("gas alone: %v", got)
	}
	d.Research = append(d.Research, engine.Research{Owner: 0, Upgrade: true, ID: 0x1b, Start: engine.FrameAt(150), Cancel: engine.NoFrame})
	if got := named(Markers(d, zergGame()), 0); !slices.Contains(got, "bo_9_pool_speed") {
		t.Fatalf("gas and speed: %v", got)
	}
}
