package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/iofacade"
)

func TestHandlerViewerNoteAppendsALine(t *testing.T) {
	dir := t.TempDir()
	if err := iofacade.AllowDir(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "notes.jsonl")
	was := viewerNotesPath
	viewerNotesPath = func() (string, error) { return path, nil }
	t.Cleanup(func() { viewerNotesPath = was })
	d := &Dashboard{}
	post := func(body, contentType string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/custom/viewer-notes", strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		d.handlerViewerNote(rec, req)
		return rec.Code
	}
	if code := post(`{"note":"x"}`, "text/plain"); code != http.StatusUnsupportedMediaType {
		t.Fatalf("form post %d", code)
	}
	if code := post(`{`, "application/json"); code != http.StatusBadRequest {
		t.Fatalf("bad json %d", code)
	}
	for _, note := range []string{"show the drop", "too slow"} {
		if code := post(`{"note":"`+note+`","second":42}`, "application/json"); code != http.StatusNoContent {
			t.Fatalf("note %d", code)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var got map[string]any
	if len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &got) != nil || got["note"] != "too slow" || got["second"] != 42.0 || got["at"] == "" {
		t.Fatalf("notes %q", b)
	}
}

func TestHandlerViewerNotesListsNotesAsTheyStand(t *testing.T) {
	dir := t.TempDir()
	if err := iofacade.AllowDir(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "notes.jsonl")
	was := viewerNotesPath
	viewerNotesPath = func() (string, error) { return path, nil }
	t.Cleanup(func() { viewerNotesPath = was })
	d := &Dashboard{}
	list := func(replay string) (int, []string) {
		rec := httptest.NewRecorder()
		d.handlerViewerNotes(rec, httptest.NewRequest(http.MethodGet, "/api/custom/viewer-notes?replay="+replay, nil))
		var got struct {
			Notes []struct {
				Note string `json:"note"`
			} `json:"notes"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		texts := []string{}
		for _, n := range got.Notes {
			texts = append(texts, n.Note)
		}
		return rec.Code, texts
	}
	if code, _ := list("x"); code != http.StatusBadRequest {
		t.Fatalf("bad replay %d", code)
	}
	if code, texts := list("7"); code != http.StatusOK || len(texts) != 0 {
		t.Fatalf("no file: %d %v", code, texts)
	}
	lines := `{"id":"a","replay_id":7,"note":"first"}
{"id":"b","replay_id":7,"note":"second"}
{"id":"c","replay_id":8,"note":"another game"}
not json
{"replay_id":7,"note":"no id"}
{"id":"d","replay_id":7,"note":"third"}
{"id":"a","replay_id":7,"note":"first, reworded"}
{"id":"b","replay_id":7,"deleted":true}
`
	if err := os.WriteFile(path, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, texts := list("7"); strings.Join(texts, "|") != "first, reworded|third" {
		t.Fatalf("notes %q", texts)
	}
}
