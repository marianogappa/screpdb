package persist

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/marianogappa/screpdb/internal/iofacade"
)

const StarsFileName = "stars.json"

// Star is a game the user marked. It is keyed by the replay's checksum so it
// survives renames, and keeps the path so the loader can still read the file
// once it falls past the newest-replays cap.
type Star struct {
	Path      string    `json:"path"`
	Note      string    `json:"note,omitempty"`
	StarredAt time.Time `json:"starred_at"`
}

type starsFile struct {
	Stars map[string]Star `json:"stars"`
}

func StarsPath(root string) string { return filepath.Join(root, StarsFileName) }

// LoadStars reads stars.json under root, keyed by hex checksum. A missing or
// malformed file yields an empty set: losing a star is better than failing
// startup over one.
func LoadStars(root string) (map[string]Star, error) {
	raw, err := iofacade.ReadFile(StarsPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]Star{}, nil
	}
	if err != nil {
		return map[string]Star{}, fmt.Errorf("persist: read stars: %w", err)
	}
	var f starsFile
	if err := json.Unmarshal(raw, &f); err != nil || f.Stars == nil {
		return map[string]Star{}, nil
	}
	return f.Stars, nil
}

func SaveStars(root string, stars map[string]Star) error {
	raw, err := json.MarshalIndent(starsFile{Stars: stars}, "", "  ")
	if err != nil {
		return fmt.Errorf("persist: encode stars: %w", err)
	}
	return writeFileAtomic(StarsPath(root), raw)
}
