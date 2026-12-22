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

func TestHandlerAutoCamNoteAppendsALine(t *testing.T) {
	dir := t.TempDir()
	if err := iofacade.AllowDir(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "notes.jsonl")
	was := autoCamNotesPath
	autoCamNotesPath = func() (string, error) { return path, nil }
	t.Cleanup(func() { autoCamNotesPath = was })
	d := &Dashboard{}
	post := func(body, contentType string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/custom/autocam-notes", strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		d.handlerAutoCamNote(rec, req)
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
