package dashboard

import (
	"image"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gorilla/mux"
	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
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
	got := momentsOf(dg, []int8{0, 1}, players, momentWindow{from: 9, to: 11, hasArea: true, area: image.Rect(0, 0, 100, 100)})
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
		p := momentsOf(dg, []int8{0}, map[int8]int64{0: 1}, momentWindow{from: sec, to: sec}).Seconds[0].Players[0]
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

func TestWinChanceFavoursThePlayerAheadAndStartsWithTheModel(t *testing.T) {
	if _, ok := winChance(winVector{}, winVector{}, 30); ok {
		t.Fatal("a chance before the model's first minute")
	}
	even, ok := winChance(winVector{}, winVector{}, 600)
	if !ok || even != 0.5 {
		t.Fatalf("even game: %v %v", even, ok)
	}
	ahead := winVector{featGatheredMinerals: 4000, featWorkers: 20}
	if p, _ := winChance(ahead, winVector{}, 630); p <= 0.6 {
		t.Fatalf("ahead in economy: %v", p)
	}
	if p, _ := winChance(winVector{}, ahead, 5000); p >= 0.4 {
		t.Fatalf("behind late: %v", p)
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
