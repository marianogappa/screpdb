package dashboard

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/persist"
)

const (
	highlightTitleMaxRunes = 60
	maxHighlightBodyBytes  = 256 << 10
	noActor                = -1
)

type highlightStore struct {
	root string

	mu    sync.RWMutex
	items []persist.Highlight
	paths map[string]struct{}
}

func newHighlightStore(root string) *highlightStore {
	items, err := persist.LoadHighlights(root)
	if err != nil {
		items = nil
	}
	s := &highlightStore{root: root, items: items}
	s.reindexLocked()
	return s
}

func (s *highlightStore) reindexLocked() {
	slices.SortStableFunc(s.items, func(a, b persist.Highlight) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
		return a.StarredAt.Compare(b.StarredAt)
	})
	for i := range s.items {
		s.items[i].Order = i
	}
	s.paths = make(map[string]struct{}, len(s.items))
	for _, h := range s.items {
		if h.Path != "" {
			s.paths[filepath.Clean(h.Path)] = struct{}{}
		}
	}
}

// hasPath tells the loader to read a file with a highlight even past the newest-replays cap.
func (s *highlightStore) hasPath(path string) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.paths[filepath.Clean(path)]
	return ok
}

func (s *highlightStore) list() []persist.Highlight {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.items)
}

func highlightID(sum [32]byte, eventType string, second int64, actor int) string {
	return fmt.Sprintf("%s:%s:%d:%d", hex.EncodeToString(sum[:8]), eventType, second, actor)
}

func (s *highlightStore) star(r *library.Replay, eventType string, second int64, actor int, starred bool) error {
	id := highlightID(r.Checksum, eventType, second, actor)
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.items, func(h persist.Highlight) bool { return h.ID == id })
	switch {
	case !starred && at >= 0:
		s.items = slices.Delete(s.items, at, at+1)
	case starred && at < 0:
		h := persist.Highlight{
			ID: id, Checksum: hex.EncodeToString(r.Checksum[:]), Type: eventType, Second: second, Actor: actor,
			Order: len(s.items), StarredAt: time.Now().UTC(),
		}
		if len(r.Paths) > 0 {
			h.Path = r.Paths[0].Path
		}
		s.items = append(s.items, h)
	default:
		return nil
	}
	s.reindexLocked()
	return persist.SaveHighlights(s.root, s.items)
}

type highlightEdit struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	TrimIn  float64 `json:"trim_in"`
	TrimOut float64 `json:"trim_out"`
	Skip    bool    `json:"skip"`
	Cut     string  `json:"cut"`
}

// edit applies the reel's order (that of edits) and each clip's title, trims and whether the video leaves it out; highlights edits leave out
// keep their place after the ones it names.
func (s *highlightStore) edit(edits []highlightEdit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rank := make(map[string]int, len(edits))
	for i, e := range edits {
		rank[e.ID] = i
	}
	for i := range s.items {
		h := &s.items[i]
		at, ok := rank[h.ID]
		if !ok {
			h.Order = len(edits) + i
			continue
		}
		e := edits[at]
		h.Order = at
		h.Title = clampRunes(strings.TrimSpace(e.Title), highlightTitleMaxRunes)
		h.TrimIn = max(0, e.TrimIn)
		h.TrimOut = max(0, e.TrimOut)
		h.Skip = e.Skip
		if e.Cut == "short" || e.Cut == "full" {
			h.Cut = e.Cut
		}
	}
	s.reindexLocked()
	return persist.SaveHighlights(s.root, s.items)
}

func clampRunes(s string, n int) string {
	if runes := []rune(s); len(runes) > n {
		return string(runes[:n])
	}
	return s
}

func (d *Dashboard) highlightsStore() *highlightStore {
	if d.library == nil {
		return nil
	}
	return d.library.highlights
}

type highlightResponse struct {
	ID            string  `json:"id"`
	ReplayID      int64   `json:"replay_id"`
	Type          string  `json:"type"`
	Second        int64   `json:"second"`
	ActorPlayerID int64   `json:"actor_player_id,omitempty"`
	Title         string  `json:"title"`
	TrimIn        float64 `json:"trim_in"`
	TrimOut       float64 `json:"trim_out"`
	Skip          bool    `json:"skip"`
	Cut           string  `json:"cut,omitempty"`
}

// highlightsResponse is the reel in order; a highlight whose replay is not in the library now is left out
// but kept, as the folder may come back.
func (d *Dashboard) highlightsResponse() []highlightResponse {
	out := []highlightResponse{}
	items := d.highlightsStore().list()
	if len(items) == 0 {
		return out
	}
	byChecksum := map[string]*library.Replay{}
	for _, r := range d.library.lib.View().Replays() {
		byChecksum[hex.EncodeToString(r.Checksum[:])] = r
	}
	for _, h := range items {
		r, ok := byChecksum[h.Checksum]
		if !ok {
			continue
		}
		item := highlightResponse{ID: h.ID, ReplayID: r.ID, Type: h.Type, Second: h.Second, Title: h.Title, TrimIn: h.TrimIn, TrimOut: h.TrimOut, Skip: h.Skip, Cut: h.Cut}
		if h.Actor >= 0 && h.Actor < len(r.Players) {
			item.ActorPlayerID = library.PlayerID(r.ID, uint8(h.Actor))
		}
		out = append(out, item)
	}
	return out
}

func (d *Dashboard) writeHighlights(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"highlights": d.highlightsResponse()})
}

func (d *Dashboard) handlerHighlights(w http.ResponseWriter, _ *http.Request) {
	d.writeHighlights(w)
}

func wantsJSON(w http.ResponseWriter, r *http.Request) bool {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "want JSON", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

// handlerStarHighlight stars or unstars one event of a game. Only JSON, as a cross-site form cannot send it.
func (d *Dashboard) handlerStarHighlight(w http.ResponseWriter, r *http.Request) {
	if !wantsJSON(w, r) {
		return
	}
	var req struct {
		ReplayID      int64  `json:"replay_id"`
		Type          string `json:"type"`
		Second        int64  `json:"second"`
		ActorPlayerID int64  `json:"actor_player_id"`
		Starred       bool   `json:"starred"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxHighlightBodyBytes)).Decode(&req); err != nil || strings.TrimSpace(req.Type) == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	store := d.highlightsStore()
	replay, ok := d.library.lib.View().ByID(req.ReplayID)
	if store == nil || !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}
	actor := noActor
	for i := range replay.Players {
		if library.PlayerID(replay.ID, uint8(i)) == req.ActorPlayerID {
			actor = i
		}
	}
	if err := store.star(replay, req.Type, req.Second, actor, req.Starred); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	d.writeHighlights(w)
}

// handlerEditHighlights saves the reel's order and each clip's title and trims.
func (d *Dashboard) handlerEditHighlights(w http.ResponseWriter, r *http.Request) {
	if !wantsJSON(w, r) {
		return
	}
	var req struct {
		Highlights []highlightEdit `json:"highlights"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxHighlightBodyBytes)).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	store := d.highlightsStore()
	if store == nil {
		http.Error(w, "no library", http.StatusNotFound)
		return
	}
	if err := store.edit(req.Highlights); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	d.writeHighlights(w)
}
