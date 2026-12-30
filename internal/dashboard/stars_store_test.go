package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
)

func TestStarStoreStarsAndUnstarsAcrossRestarts(t *testing.T) {
	root := t.TempDir()
	if err := iofacade.AllowDir(root); err != nil {
		t.Fatal(err)
	}
	r := &library.Replay{Checksum: [32]byte{1, 2, 3}, Paths: []library.FileRef{{Path: "/replays/sub/../game.rep"}}}

	s := newStarStore(root)
	if s.count() != 0 || s.hasPath("/replays/game.rep") {
		t.Fatal("a fresh store holds nothing")
	}
	star, err := s.set(r, true, "first note")
	if err != nil || star.Note != "first note" || star.StarredAt.IsZero() {
		t.Fatalf("starring: %+v, %v", star, err)
	}
	firstAt := star.StarredAt
	if !s.hasPath("/replays/game.rep") {
		t.Error("the loader must find the starred file by its cleaned path")
	}
	if star, _ = s.set(r, true, "edited"); star.Note != "edited" || !star.StarredAt.Equal(firstAt) {
		t.Errorf("editing the note keeps when it was starred: %+v", star)
	}

	reopened := newStarStore(root)
	if got, ok := reopened.get(r.Checksum); !ok || got.Note != "edited" || reopened.count() != 1 {
		t.Fatalf("stars survive a restart: %+v, %v", got, ok)
	}
	if _, err := reopened.set(r, false, ""); err != nil {
		t.Fatal(err)
	}
	if reopened.count() != 0 || reopened.hasPath("/replays/game.rep") {
		t.Error("unstarring forgets the game and its path")
	}
	if newStarStore(root).count() != 0 {
		t.Error("unstarring is saved")
	}

	var none *starStore
	if none.hasPath("x") || none.count() != 0 {
		t.Error("a missing store answers empty")
	}
	if _, ok := none.get(r.Checksum); ok {
		t.Error("a missing store has no star")
	}
}

func TestHandlerSetStar(t *testing.T) {
	dash := newTestDashboard(t)
	replay := dash.library.lib.View().Replays()[0]
	call := func(id, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/custom/games/"+id+"/star", strings.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"replayID": id})
		rec := httptest.NewRecorder()
		dash.handlerSetStar(rec, req)
		return rec
	}
	id := strconv.FormatInt(replay.ID, 10)

	rec := call(id, `{"starred": true, "note": "  `+strings.Repeat("가", starNoteMaxRunes+5)+`  "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("star: %d %s", rec.Code, rec.Body.String())
	}
	var got starResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Starred || got.ReplayID != replay.ID || len([]rune(got.Note)) != starNoteMaxRunes {
		t.Errorf("the note is trimmed and capped at %d characters, not bytes: %+v", starNoteMaxRunes, got)
	}
	if _, ok := dash.starOf(replay.ID); !ok {
		t.Error("the game is starred")
	}
	if ids := dash.starredReplayIDs(); len(ids) != 1 {
		t.Errorf("starred ids: %v", ids)
	}
	if rec := call(id, `{"starred": false}`); rec.Code != http.StatusOK {
		t.Fatalf("unstar: %d", rec.Code)
	}
	if _, ok := dash.starOf(replay.ID); ok {
		t.Error("the game is no longer starred")
	}

	for _, c := range []struct {
		id, body string
		want     int
	}{
		{"abc", `{}`, http.StatusBadRequest},
		{id, `not json`, http.StatusBadRequest},
		{"999999999", `{"starred": true}`, http.StatusNotFound},
	} {
		if rec := call(c.id, c.body); rec.Code != c.want {
			t.Errorf("%s %s: got %d, want %d", c.id, c.body, rec.Code, c.want)
		}
	}
}

func TestAStarredGameKeepsItsEngineData(t *testing.T) {
	root := t.TempDir()
	if err := iofacade.AllowDir(root); err != nil {
		t.Fatal(err)
	}
	r := &library.Replay{Checksum: [32]byte{1}, Paths: []library.FileRef{{Path: "/replays/game.rep"}}}
	s := newStarStore(root)
	if _, err := s.set(r, true, ""); err != nil {
		t.Fatal(err)
	}
	if !s.keeps(r.Checksum) || s.keeps([32]byte{2}) || (*starStore)(nil).keeps(r.Checksum) {
		t.Fatal("only the starred game's data is kept")
	}
	if !(&starStore{unread: true}).keeps([32]byte{2}) {
		t.Fatal("with the stars unread every game may be starred")
	}
}
