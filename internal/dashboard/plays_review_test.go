package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/iofacade"
)

func useReviewFile(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := iofacade.AllowDir(dir); err != nil {
		t.Fatal(err)
	}
	was := playsReviewPath
	playsReviewPath = func() (string, error) { return filepath.Join(dir, "review.jsonl"), nil }
	t.Cleanup(func() { playsReviewPath = was })
}

func TestReviewVerdictsKeepTheLastOne(t *testing.T) {
	useReviewFile(t)
	d := &Dashboard{}
	for _, body := range []string{`{"key":"1:eraser:5:2","verdict":"great"}`, `{"key":"1:eraser:5:2","verdict":"not_a_highlight"}`, `{"key":"3:drop:9:4","verdict":"camera"}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/custom/plays/review", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		d.handlerPlaysReviewVerdict(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("%d", rec.Code)
		}
	}
	got := readReviewVerdicts()
	if got["1:eraser:5:2"] != "not_a_highlight" || got["3:drop:9:4"] != "camera" || len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

func TestHandlerPlaysReview(t *testing.T) {
	useReviewFile(t)
	dash := newTestDashboard(t)
	for _, order := range []string{"", "random"} {
		rec := httptest.NewRecorder()
		dash.handlerPlaysReview(rec, httptest.NewRequest(http.MethodGet, "/x?games=5&order="+order, nil))
		var got struct{ Plays []reviewPlay }
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Plays == nil {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	}
}

func TestBestOfAndKeyOrder(t *testing.T) {
	mk := func(actor int64, score float64) play {
		return play{Event: workflowGameEvent{Actor: &workflowGameEventPlayer{PlayerID: actor}}, Score: score}
	}
	plays := []play{mk(1, 9), mk(2, 8), mk(1, 7), mk(1, 6)}
	if got := bestOf(plays, 1, 2); len(got) != 2 || got[1].Score != 7 {
		t.Fatalf("%v", got)
	}
	if got := bestOf(plays, 0, 3); len(got) != 3 || got[1].Score != 8 {
		t.Fatalf("%v", got)
	}
	if keyHash("a") == keyHash("b") {
		t.Error("hash")
	}
}

func TestByKindTakesTurns(t *testing.T) {
	of := func(kind string, rank int) reviewPlay {
		return reviewPlay{play: play{Event: workflowGameEvent{Type: kind}}, Rank: rank}
	}
	got := byKind([]reviewPlay{of("attack", 1), of("attack", 2), of("attack", 3), of("eraser", 4), of("muta_micro", 5), of("eraser", 6)})
	var ranks []int
	for _, p := range got {
		ranks = append(ranks, p.Rank)
	}
	if !slices.Equal(ranks, []int{1, 4, 5, 2, 6, 3}) {
		t.Fatalf("ranks %v", ranks)
	}
}
