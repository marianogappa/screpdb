package persist

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/sbfacade"
)

const sbArchiveFile = "archive.json"

type sbArchiveFileShape struct {
	Games map[uint32]map[string]sbfacade.RecentGame `json:"games"`
}

// SBArchive keeps every game a fetched ShieldBattery profile listed, at
// <root>/shieldbattery/archive.json, keyed by user id then game id. A profile
// only lists its latest games, so this is the only record of older ones and is
// never pruned.
type SBArchive struct {
	root   string
	mu     sync.Mutex
	loaded *sbArchiveFileShape
}

func NewSBArchive(root string) *SBArchive {
	return &SBArchive{root: root}
}

func (s *SBArchive) path() string {
	return filepath.Join(s.root, SBGamesDirName, sbArchiveFile)
}

// Merge records the games, replacing older copies of the same game.
func (s *SBArchive) Merge(userID uint32, games []sbfacade.RecentGame) error {
	if len(games) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.fileLocked()
	if err != nil {
		return err
	}
	byID := file.Games[userID]
	if byID == nil {
		byID = map[string]sbfacade.RecentGame{}
		file.Games[userID] = byID
	}
	for _, g := range games {
		if g.ID != "" {
			byID[g.ID] = g
		}
	}
	return writeJSONAtomically(s.path(), file)
}

// List returns the user's archived games, newest first.
func (s *SBArchive) List(userID uint32) ([]sbfacade.RecentGame, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.fileLocked()
	if err != nil {
		return nil, err
	}
	games := make([]sbfacade.RecentGame, 0, len(file.Games[userID]))
	for _, g := range file.Games[userID] {
		games = append(games, g)
	}
	sort.Slice(games, func(i, j int) bool {
		if !games[i].StartTime.Equal(games[j].StartTime) {
			return games[i].StartTime.After(games[j].StartTime)
		}
		return games[i].ID < games[j].ID
	})
	return games, nil
}

func (s *SBArchive) fileLocked() (*sbArchiveFileShape, error) {
	if s.loaded != nil {
		return s.loaded, nil
	}
	file := &sbArchiveFileShape{Games: map[uint32]map[string]sbfacade.RecentGame{}}
	raw, err := iofacade.ReadFile(s.path())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		var parsed sbArchiveFileShape
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, err
		}
		if parsed.Games != nil {
			file = &parsed
		}
	}
	s.loaded = file
	return file, nil
}
