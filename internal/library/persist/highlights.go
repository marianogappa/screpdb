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

const HighlightsFileName = "highlights.json"

// Highlight is a game event the user starred for a highlight reel. Like Star it is keyed by the replay's
// checksum, so it survives renames, and keeps the path so the loader still reads the file past the cap.
// The event is found again by its type, second and actor slot.
type Highlight struct {
	ID       string  `json:"id"`
	Checksum string  `json:"checksum"`
	Path     string  `json:"path"`
	Type     string  `json:"type"`
	Second   int64   `json:"second"`
	Actor    int     `json:"actor"`
	Title    string  `json:"title,omitempty"`
	TrimIn   float64 `json:"trim_in,omitempty"`
	TrimOut  float64 `json:"trim_out,omitempty"`
	Skip     bool    `json:"skip,omitempty"`
	// Cut is the cut a video plays: "short" or "full"; empty for one saved before videos had cuts.
	Cut       string    `json:"cut,omitempty"`
	Order     int       `json:"order"`
	StarredAt time.Time `json:"starred_at"`
}

type highlightsFile struct {
	Highlights []Highlight `json:"highlights"`
}

func HighlightsPath(root string) string { return filepath.Join(root, HighlightsFileName) }

// LoadHighlights reads highlights.json under root. A missing or malformed file yields none.
func LoadHighlights(root string) ([]Highlight, error) {
	raw, err := iofacade.ReadFile(HighlightsPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("persist: read highlights: %w", err)
	}
	var f highlightsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, nil
	}
	return f.Highlights, nil
}

func SaveHighlights(root string, highlights []Highlight) error {
	if highlights == nil {
		highlights = []Highlight{}
	}
	raw, err := json.MarshalIndent(highlightsFile{Highlights: highlights}, "", "  ")
	if err != nil {
		return fmt.Errorf("persist: encode highlights: %w", err)
	}
	return writeFileAtomic(HighlightsPath(root), raw)
}
