package dashboard

import (
	"bufio"
	"bytes"
	"encoding/json"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/marianogappa/screpdb/internal/appdata"
	"github.com/marianogappa/screpdb/internal/iofacade"
)

const maxReviewNoteBytes = 64 << 10

// viewerNotesPath is the file a reviewer's notes on what the Replay Viewer shows go to, one JSON object a line.
var viewerNotesPath = func() (string, error) {
	dir, err := appdata.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "viewer-notes.jsonl"), nil
}

// handlerViewerNote keeps a reviewer's note on what the Replay Viewer showed at a moment of a game. The file is only
// added to: a line with the id of an earlier one replaces it, or takes it away when it says deleted.
func (d *Dashboard) handlerViewerNote(w http.ResponseWriter, r *http.Request) {
	appendReviewNote(w, r, viewerNotesPath)
}

func (d *Dashboard) handlerViewerNotes(w http.ResponseWriter, r *http.Request) {
	replayID, err := strconv.ParseInt(r.URL.Query().Get("replay"), 10, 64)
	if err != nil {
		http.Error(w, "bad replay", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"notes": readViewerNotes(replayID)})
}

// readViewerNotes is the notes on a replay as they stand, in the order they were first taken.
func readViewerNotes(replayID int64) []json.RawMessage {
	out := []json.RawMessage{}
	path, err := viewerNotesPath()
	if err != nil {
		return out
	}
	data, err := iofacade.ReadFile(path)
	if err != nil {
		return out
	}
	var ids []string
	latest := map[string]json.RawMessage{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64<<10), maxReviewNoteBytes*2)
	for scanner.Scan() {
		var note struct {
			ID       string `json:"id"`
			ReplayID int64  `json:"replay_id"`
			Deleted  bool   `json:"deleted"`
		}
		if json.Unmarshal(scanner.Bytes(), &note) != nil || note.ID == "" || note.ReplayID != replayID {
			continue
		}
		if _, known := latest[note.ID]; !known {
			ids = append(ids, note.ID)
		}
		latest[note.ID] = nil
		if !note.Deleted {
			latest[note.ID] = bytes.Clone(scanner.Bytes())
		}
	}
	for _, id := range ids {
		if latest[id] != nil {
			out = append(out, latest[id])
		}
	}
	return out
}

// appendReviewNote adds the JSON object a reviewer sent, stamped with the time, as a line of the file at path.
// Only JSON, as a cross-site form cannot send it.
func appendReviewNote(w http.ResponseWriter, r *http.Request, path func() (string, error)) {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "want JSON", http.StatusUnsupportedMediaType)
		return
	}
	var note map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReviewNoteBytes)).Decode(&note); err != nil {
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
