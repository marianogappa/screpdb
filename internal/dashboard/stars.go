package dashboard

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/persist"
)

const (
	starNoteMaxRunes = 30
	starredFilterKey = "starred"
)

type starStore struct {
	root string

	mu    sync.RWMutex
	stars map[string]persist.Star
	paths map[string]struct{}
	// unread is set when the stars file could not be read, so nothing is taken for unstarred.
	unread bool
}

func newStarStore(root string) *starStore {
	stars, err := persist.LoadStars(root)
	if err != nil {
		stars = map[string]persist.Star{}
	}
	s := &starStore{root: root, stars: stars, unread: err != nil}
	s.reindexPathsLocked()
	return s
}

func (s *starStore) reindexPathsLocked() {
	s.paths = make(map[string]struct{}, len(s.stars))
	for _, star := range s.stars {
		if star.Path != "" {
			s.paths[filepath.Clean(star.Path)] = struct{}{}
		}
	}
}

// hasPath tells the loader to read a starred file even past the newest-replays cap.
func (s *starStore) hasPath(path string) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.paths[filepath.Clean(path)]
	return ok
}

func (s *starStore) get(sum [32]byte) (persist.Star, bool) {
	if s == nil {
		return persist.Star{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	star, ok := s.stars[hex.EncodeToString(sum[:])]
	return star, ok
}

// keeps reports whether a game's engine data stays although the game left the library.
func (s *starStore) keeps(sum [32]byte) bool {
	if s == nil {
		return false
	}
	_, starred := s.get(sum)
	return starred || s.unread
}

func (s *starStore) count() int {
	if s == nil {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.stars)
}

func (s *starStore) set(r *library.Replay, starred bool, note string) (persist.Star, error) {
	key := hex.EncodeToString(r.Checksum[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	if !starred {
		delete(s.stars, key)
	} else {
		star, ok := s.stars[key]
		if !ok {
			star.StarredAt = time.Now().UTC()
		}
		if len(r.Paths) > 0 {
			star.Path = r.Paths[0].Path
		}
		star.Note = note
		s.stars[key] = star
	}
	s.reindexPathsLocked()
	if err := persist.SaveStars(s.root, s.stars); err != nil {
		return persist.Star{}, err
	}
	return s.stars[key], nil
}

func (d *Dashboard) starsStore() *starStore {
	if d.library == nil {
		return nil
	}
	return d.library.stars
}

// starredReplayIDs resolves the stored checksums to the replay ids in the current view.
func (d *Dashboard) starredReplayIDs() map[int64]struct{} {
	out := map[int64]struct{}{}
	stars := d.starsStore()
	if stars == nil || stars.count() == 0 {
		return out
	}
	for _, r := range d.library.lib.View().Replays() {
		if _, ok := stars.get(r.Checksum); ok {
			out[r.ID] = struct{}{}
		}
	}
	return out
}

func (d *Dashboard) starOf(replayID int64) (persist.Star, bool) {
	stars := d.starsStore()
	if stars == nil {
		return persist.Star{}, false
	}
	r, ok := d.library.lib.View().ByID(replayID)
	if !ok {
		return persist.Star{}, false
	}
	return stars.get(r.Checksum)
}

type starResponse struct {
	ReplayID int64  `json:"replay_id"`
	Starred  bool   `json:"starred"`
	Note     string `json:"note"`
}

func (d *Dashboard) handlerSetStar(w http.ResponseWriter, r *http.Request) {
	replayID, err := strconv.ParseInt(mux.Vars(r)["replayID"], 10, 64)
	if err != nil {
		http.Error(w, "invalid replay id", http.StatusBadRequest)
		return
	}
	var req struct {
		Starred bool   `json:"starred"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	stars := d.starsStore()
	replay, ok := d.library.lib.View().ByID(replayID)
	if stars == nil || !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}
	note := strings.TrimSpace(req.Note)
	if runes := []rune(note); len(runes) > starNoteMaxRunes {
		note = string(runes[:starNoteMaxRunes])
	}
	star, err := stars.set(replay, req.Starred, note)
	if err != nil {
		http.Error(w, "failed to save star", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(starResponse{ReplayID: replayID, Starred: req.Starred, Note: star.Note})
}
