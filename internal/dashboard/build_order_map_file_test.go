//go:build !js

package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
)

func TestHandlerBuildOrderMapDataReadsTheReplayCommands(t *testing.T) {
	dash := newTestDashboard(t)
	call := func(query string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		dash.handlerBuildOrderMapData(rec, httptest.NewRequest(http.MethodGet, "/api/custom/build-order-map?"+query, nil))
		return rec
	}
	var withBuildings int
	for _, r := range dash.library.lib.View().Replays() {
		for ordinal := range r.Players {
			if r.Players[ordinal].IsObserver() {
				continue
			}
			rec := call(fmt.Sprintf("replay_id=%d&player_id=%d&until=600", r.ID, library.PlayerID(r.ID, uint8(ordinal))))
			if rec.Code != http.StatusOK {
				t.Fatalf("replay %d player %d: %d %s", r.ID, ordinal, rec.Code, rec.Body.String())
			}
			var out buildOrderMapWire
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if out.Source != buildOrderMapSourceCommands {
				t.Errorf("without an engine pass placements come from Build commands, got %q", out.Source)
			}
			last := -1
			for _, b := range out.Buildings {
				if b.Second > 600 || b.Second < last || b.Building == "" || b.Footprint.W <= 0 {
					t.Fatalf("buildings are in order, inside the window, with a footprint: %+v", out.Buildings)
				}
				last = b.Second
			}
			if len(out.Buildings) > 0 {
				withBuildings++
			}
		}
	}
	if withBuildings == 0 {
		t.Fatal("the committed replays place buildings")
	}

	r := dash.library.lib.View().Replays()[0]
	player := library.PlayerID(r.ID, 0)
	for query, want := range map[string]int{
		"player_id=1":                     http.StatusBadRequest,
		fmt.Sprintf("replay_id=%d", r.ID): http.StatusBadRequest,
		fmt.Sprintf("replay_id=%d&player_id=%d&until=0", r.ID, player): http.StatusBadRequest,
		fmt.Sprintf("replay_id=999999999&player_id=%d", player):        http.StatusNotFound,
		fmt.Sprintf("replay_id=%d&player_id=999999999", r.ID):          http.StatusNotFound,
	} {
		if rec := call(query); rec.Code != want {
			t.Errorf("%s: got %d, want %d", query, rec.Code, want)
		}
	}
}
