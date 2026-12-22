package dashboard

import (
	"encoding/json"
	"mime"
	"net/http"
	"path/filepath"
	"time"

	"github.com/marianogappa/screpdb/internal/appdata"
	"github.com/marianogappa/screpdb/internal/iofacade"
)

const maxAutoCamNoteBytes = 64 << 10

// autoCamNotesPath is the file a reviewer's notes on the Auto-cam's choices go to, one JSON object a line.
var autoCamNotesPath = func() (string, error) {
	dir, err := appdata.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autocam-notes.jsonl"), nil
}

// handlerAutoCamNote keeps a reviewer's note on what the Auto-cam showed at a moment of a game, with what it
// was showing and why, so its choices can be tuned from them.
func (d *Dashboard) handlerAutoCamNote(w http.ResponseWriter, r *http.Request) {
	appendReviewNote(w, r, autoCamNotesPath)
}

// appendReviewNote adds the JSON object a reviewer sent, stamped with the time, as a line of the file at path.
// Only JSON, as a cross-site form cannot send it.
func appendReviewNote(w http.ResponseWriter, r *http.Request, path func() (string, error)) {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "want JSON", http.StatusUnsupportedMediaType)
		return
	}
	var note map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAutoCamNoteBytes)).Decode(&note); err != nil {
		http.Error(w, "bad note", http.StatusBadRequest)
		return
	}
	note["at"] = time.Now().UTC().Format(time.RFC3339)
	line, err := json.Marshal(note)
	if err != nil {
		http.Error(w, "bad note", http.StatusBadRequest)
		return
	}
	file, err := path()
	if err == nil {
		err = iofacade.AppendFile(file, append(line, '\n'), 0o644)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
