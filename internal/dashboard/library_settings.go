package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	dashboardservice "github.com/marianogappa/screpdb/internal/dashboard/service"
	"github.com/marianogappa/screpdb/internal/fileops"
)

// librarySettingsResponse is what the Replay library screen renders.
type librarySettingsResponse struct {
	ReplayDir         string `json:"replay_dir"`
	DetectedReplayDir string `json:"detected_replay_dir"`
}

func (d *Dashboard) librarySettings(_ context.Context) librarySettingsResponse {
	detected, err := fileops.ResolveDefaultReplayDir()
	if err != nil {
		detected = ""
	}
	return librarySettingsResponse{
		ReplayDir:         d.library.Folder(),
		DetectedReplayDir: detected,
	}
}

func (d *Dashboard) setReplayDir(ctx context.Context, dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return dashboardservice.WithStatus(http.StatusBadRequest, errors.New("a replay folder is required"))
	}
	if err := d.library.SetFolder(ctx, dir); err != nil {
		return dashboardservice.WithStatus(http.StatusBadRequest, err)
	}
	d.refreshYouKeysBestEffort(ctx)
	d.invalidateFingerprintCache()
	return nil
}

func (d *Dashboard) handlerLibraryRescan(w http.ResponseWriter, _ *http.Request) {
	d.library.Rescan()
	writeJSON(w, map[string]any{"ok": true})
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}
