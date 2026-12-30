package dashboard

import (
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gorilla/mux"
	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

func TestMomentsOfFollowsEachSecondAndWhatDiedInTheArea(t *testing.T) {
	ling := uint16(bwgame.UnitTypesZergZergling)
	muta := uint16(bwgame.UnitTypesZergMutalisk)
	killed := func(second int, owner int8, unit uint16, x int32) engine.Death {
		return engine.Death{Frame: engine.FrameAt(second), Owner: owner, KillerOwner: 1 - owner, Type: unit, X: x, Y: 10, Reason: uint8(openbw.ReasonDamage)}
	}
	dg := &engine.Digest{
		Economy: []engine.EconomySample{
			{Frame: engine.FrameAt(10), Owner: 0, Minerals: 900, Gas: 100, SupplyUsed: 40, SupplyMax: 40, Workers: 12},
			{Frame: engine.FrameAt(10), Owner: 1, Minerals: 50, SupplyUsed: 30, SupplyMax: 50},
			{Frame: engine.FrameAt(11), Owner: 0, Minerals: 1, SupplyUsed: 42, SupplyMax: 48},
		},
		Army: []engine.ArmySnapshot{{Frame: engine.FrameAt(9), Units: []engine.ArmyUnit{{Owner: 0, Type: muta}}}},
		Deaths: []engine.Death{
			killed(10, 1, ling, 10),
			killed(11, 1, muta, 12),
			killed(11, 0, ling, 900),
			killed(30, 0, ling, 10),
			{Frame: engine.FrameAt(11), Owner: 1, KillerOwner: 1, Type: ling, X: 10, Y: 10, Reason: uint8(openbw.ReasonSpell)},
		},
	}
	players := map[int8]int64{0: 100, 1: 101}
	got := momentsOf(dg, nil, []int8{0, 1}, players, momentWindow{from: 9, to: 11, hasArea: true, area: image.Rect(0, 0, 100, 100)})
	want := engineMoments{
		Seconds: []momentSecond{
			{Second: 9},
			{Second: 10, Players: []momentPlayer{
				{PlayerID: 100, SupplyUsed: 40, SupplyMax: 40, Blocked: true, Minerals: 900, Gas: 100, Workers: 12, ArmyValue: 200, Army: []momentUnit{{Unit: "Mutalisk", Count: 1}}},
				{PlayerID: 101, SupplyUsed: 30, SupplyMax: 50, Minerals: 50},
			}},
			{Second: 11, Players: []momentPlayer{
				{PlayerID: 100, SupplyUsed: 42, SupplyMax: 48, Minerals: 1, ArmyValue: 200, Army: []momentUnit{{Unit: "Mutalisk", Count: 1}}},
				{PlayerID: 101, SupplyUsed: 30, SupplyMax: 50, Minerals: 50},
			}},
		},
		Deaths: []momentDeath{
			{Second: 10, PlayerID: 101, Unit: "Zergling", Value: 25, X: 10, Y: 10},
			{Second: 11, PlayerID: 101, Unit: "Mutalisk", Value: 200, X: 12, Y: 10},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("moments\n%+v\nwant\n%+v", got, want)
	}
}

func TestMomentsOfFlagsABankBiggerThanAMinuteOfIncomeOnlyMidGame(t *testing.T) {
	sample := func(second int, minerals, gathered, gas int32) engine.EconomySample {
		return engine.EconomySample{Frame: engine.FrameAt(second), Minerals: minerals, GatheredMinerals: gathered, Gas: gas, GatheredGas: 1000}
	}
	dg := &engine.Digest{Economy: []engine.EconomySample{
		sample(100, 0, 0, 0), sample(140, 900, 0, 350),
		sample(240, 0, 1000, 0), sample(300, 900, 2000, 350),
		sample(840, 0, 1000, 0), sample(900, 900, 2000, 350),
	}}
	over := func(sec int) (bool, bool) {
		p := momentsOf(dg, nil, []int8{0}, map[int8]int64{0: 1}, momentWindow{from: sec, to: sec}).Seconds[0].Players[0]
		return p.MineralsOver, p.GasOver
	}
	if m, g := over(140); m || g {
		t.Fatal("flagged before the mid game")
	}
	if m, g := over(300); m || !g {
		t.Fatalf("at 5:00 minerals over %v, gas over %v; want only gas, banked with no gas income", m, g)
	}
	if m, g := over(900); m || g {
		t.Fatal("flagged once big banks are normal")
	}
}

func TestHandlerEngineMomentRefusesBadRequests(t *testing.T) {
	d := &Dashboard{}
	for url, code := range map[string]int{
		"/api/custom/games/x/moment?from=1&to=2":                 http.StatusBadRequest,
		"/api/custom/games/1/moment?from=-1&to=2":                http.StatusBadRequest,
		"/api/custom/games/1/moment?from=5&to=2":                 http.StatusBadRequest,
		"/api/custom/games/1/moment?from=0&to=500":               http.StatusBadRequest,
		"/api/custom/games/1/moment?from=0&to=1&x=0&y=0&w=1":     http.StatusBadRequest,
		"/api/custom/games/1/moment?from=0&to=1":                 http.StatusNotFound,
		"/api/custom/games/1/moment?from=0&to=1&x=0&y=0&w=1&h=1": http.StatusNotFound,
	} {
		r := mux.NewRouter()
		r.HandleFunc("/api/custom/games/{replayID}/moment", d.handlerEngineMoment)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != code {
			t.Errorf("%s: %d, want %d", url, rec.Code, code)
		}
	}
}

func TestMomentsOfCarriesTheAPMOfEachSecond(t *testing.T) {
	dg := &engine.Digest{Economy: []engine.EconomySample{{Owner: 0}, {Owner: 1}}}
	actions := engine.Actions{0: {engine.FrameAt(58), engine.FrameAt(59), engine.FrameAt(60)}}
	got := momentsOf(dg, actions, []int8{0, 1}, map[int8]int64{0: 100, 1: 101}, momentWindow{from: 59, to: 60})
	for i, want := range []int{4, 6} {
		players := got.Seconds[i].Players
		if *players[0].APM != want || *players[1].APM != 0 {
			t.Errorf("second %d: APM %d and %d, want %d and 0", got.Seconds[i].Second, *players[0].APM, *players[1].APM, want)
		}
	}
}

func TestActionsMemoReadsAGameOnceAndForgets(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "testdata", "replays", "SomaJyJ.rep"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "game.rep")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	rec := &library.Replay{Checksum: [32]byte{1}, Paths: []library.FileRef{{Path: path}}}
	m := &actionsMemo{}
	if len(m.get(rec)) != 2 {
		t.Fatal("the commands of both players were not read")
	}
	if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m.get(rec) == nil {
		t.Error("the game was read again")
	}
	m.clear()
	if m.get(rec) != nil {
		t.Error("a broken file has commands")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if m.get(rec) != nil {
		t.Error("a missing file has commands")
	}
}
