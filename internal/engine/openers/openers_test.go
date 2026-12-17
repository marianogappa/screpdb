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
