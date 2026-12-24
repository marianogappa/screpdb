package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
)

func TestHighlightStoreStarsEditsAndSurvivesRestarts(t *testing.T) {
	root := t.TempDir()
	if err := iofacade.AllowDir(root); err != nil {
		t.Fatal(err)
	}
	r := &library.Replay{Checksum: [32]byte{9}, Paths: []library.FileRef{{Path: "/replays/a/../game.rep"}}}
	s := newHighlightStore(root)
	if len(s.list()) != 0 || s.hasPath("/replays/game.rep") {
		t.Fatal("a fresh store holds nothing")
	}
	for _, sec := range []int64{100, 200, 300} {
		if err := s.star(r, "attack", sec, 1, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.star(r, "attack", 100, 1, true); err != nil || len(s.list()) != 3 {
		t.Fatalf("starring twice keeps one: %v %d", err, len(s.list()))
	}
	if !s.hasPath("/replays/game.rep") {
		t.Error("the loader must keep a file with a highlight")
	}
	items := s.list()
	edits := []highlightEdit{{ID: items[2].ID, Title: " " + strings.Repeat("x", highlightTitleMaxRunes+3), TrimIn: 2, TrimOut: -1, Cut: "full"}, {ID: items[0].ID, Cut: "sideways"}}
	if err := s.edit(edits); err != nil {
		t.Fatal(err)
	}
	got := newHighlightStore(root).list()
	if got[0].Second != 300 || got[1].Second != 100 || got[2].Second != 200 {
		t.Fatalf("order: %+v", got)
	}
	if len(got[0].Title) != highlightTitleMaxRunes || got[0].TrimIn != 2 || got[0].TrimOut != 0 || got[0].Cut != "full" || got[1].Cut != "" {
		t.Errorf("edit: %+v", got[0])
	}
	if err := s.star(r, "attack", 300, 1, false); err != nil || len(s.list()) != 2 || s.list()[0].Second != 100 {
		t.Errorf("unstar: %v %+v", err, s.list())
	}
	var none *highlightStore
	if none.hasPath("x") || none.list() != nil {
		t.Error("a missing store answers empty")
	}
}

func TestHighlightHandlers(t *testing.T) {
	dash := newTestDashboard(t)
	replay := dash.library.lib.View().Replays()[0]
	actor := library.PlayerID(replay.ID, 0)
	call := func(method, path, body, kind string, h http.HandlerFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", kind)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	decode := func(rec *httptest.ResponseRecorder) []highlightResponse {
		t.Helper()
		var got struct{ Highlights []highlightResponse }
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		return got.Highlights
	}
	star := func(second int64, starred bool) []highlightResponse {
		body := fmt.Sprintf(`{"replay_id":%d,"type":"attack","second":%d,"actor_player_id":%d,"starred":%v}`, replay.ID, second, actor, starred)
		return decode(call(http.MethodPost, "/api/custom/highlights/star", body, "application/json", dash.handlerStarHighlight))
	}
	star(10, true)
	got := star(20, true)
	if len(got) != 2 || got[0].ReplayID != replay.ID || got[0].ActorPlayerID != actor || got[1].Second != 20 {
		t.Fatalf("star: %+v", got)
	}
	edit := fmt.Sprintf(`{"highlights":[{"id":%q,"title":"Second","trim_in":1,"trim_out":2}]}`, got[1].ID)
	got = decode(call(http.MethodPut, "/api/custom/highlights", edit, "application/json", dash.handlerEditHighlights))
	if got[0].Second != 20 || got[0].Title != "Second" || got[0].TrimIn != 1 || got[0].TrimOut != 2 {
		t.Fatalf("edit: %+v", got)
	}
	if got = decode(call(http.MethodGet, "/api/custom/highlights", "", "", dash.handlerHighlights)); len(got) != 2 {
		t.Fatalf("list: %+v", got)
	}
	if got = star(20, false); len(got) != 1 || got[0].Second != 10 {
		t.Fatalf("unstar: %+v", got)
	}
	for _, c := range []struct {
		body, kind string
		h          http.HandlerFunc
		want       int
	}{
		{`{}`, "text/plain", dash.handlerStarHighlight, http.StatusUnsupportedMediaType},
		{`{}`, "text/plain", dash.handlerEditHighlights, http.StatusUnsupportedMediaType},
		{`{"replay_id":1}`, "application/json", dash.handlerStarHighlight, http.StatusBadRequest},
		{`{"replay_id":999999999,"type":"attack"}`, "application/json", dash.handlerStarHighlight, http.StatusNotFound},
		{`nope`, "application/json", dash.handlerEditHighlights, http.StatusBadRequest},
	} {
		if rec := call(http.MethodPost, "/x", c.body, c.kind, c.h); rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.body, rec.Code, c.want)
		}
	}
}
