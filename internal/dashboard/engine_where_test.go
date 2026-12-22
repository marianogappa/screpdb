package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func TestWhereMadeFindsTheNearestOfThatKindAndWhereItsResearchStood(t *testing.T) {
	stargate := uint16(bwgame.UnitTypesProtossStargate)
	corsair := uint16(bwgame.UnitTypesProtossCorsair)
	tank := uint16(bwgame.UnitTypesTerranSiegeTankTankMode)
	made := func(owner int8, unit uint32, kind uint16, x int32, start, done int) engine.Production {
		return engine.Production{Owner: owner, Unit: unit, Type: kind, X: x, Y: 7, Start: engine.FrameAt(start), Complete: engine.FrameAt(done), Cancel: engine.NoFrame}
	}
	cancelled := made(0, 9, stargate, 999, 100, 160)
	cancelled.Cancel = engine.FrameAt(120)
	dg := &engine.Digest{
		Initial: []engine.InitialUnit{{Unit: 1, Owner: 0, X: 50, Y: 60}},
		Productions: []engine.Production{
			cancelled,
			made(0, 2, stargate, 300, 200, 260),
			made(0, 3, stargate, 400, 400, 460),
			made(1, 4, stargate, 500, 255, 315),
			made(0, 5, corsair, 310, 270, 300),
			made(0, 6, tank, 600, 500, 530),
		},
		Research: []engine.Research{{Owner: 0, Upgrade: true, ID: 0, Producer: 1, Start: engine.FrameAt(600), Complete: engine.FrameAt(700), Cancel: engine.NoFrame}},
	}
	for _, c := range []struct {
		subject string
		second  int
		want    engineWhere
		ok      bool
	}{
		{"Stargate", 150, engineWhere{Start: 200, Done: 260, X: 300, Y: 7}, true},
		{"stargate", 450, engineWhere{Start: 400, Done: 460, X: 400, Y: 7}, true},
		{"corsair", 300, engineWhere{Start: 270, Done: 300, X: 310, Y: 7}, true},
		{"Siege Tank", 530, engineWhere{Start: 500, Done: 530, X: 600, Y: 7}, true},
		{"Terran Infantry Armor", 700, engineWhere{Start: 600, Done: 700, X: 50, Y: 60}, true},
		{"Corsair", 2000, engineWhere{}, false},
		{"Carrier", 300, engineWhere{}, false},
	} {
		got, ok := whereMade(dg, 0, subjectKey(c.subject), c.second)
		if ok != c.ok || got != c.want {
			t.Errorf("%s at %d: %+v %v, want %+v %v", c.subject, c.second, got, ok, c.want, c.ok)
		}
	}
}

func TestHandlerEngineWhereRefusesBadRequests(t *testing.T) {
	d := &Dashboard{}
	for url, code := range map[string]int{
		"/api/custom/games/x/where?player_id=1&subject=Pylon&second=1": http.StatusBadRequest,
		"/api/custom/games/1/where?subject=Pylon&second=1":             http.StatusBadRequest,
		"/api/custom/games/1/where?player_id=1&subject=Pylon":          http.StatusBadRequest,
		"/api/custom/games/1/where?player_id=1&subject=+&second=1":     http.StatusBadRequest,
		"/api/custom/games/1/where?player_id=1&subject=Pylon&second=1": http.StatusNotFound,
	} {
		r := mux.NewRouter()
		r.HandleFunc("/api/custom/games/{replayID}/where", d.handlerEngineWhere)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != code {
			t.Errorf("%s: %d, want %d", url, rec.Code, code)
		}
	}
}
