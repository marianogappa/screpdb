package dashboard

import (
	"encoding/json"
	"net/http"

	"github.com/marianogappa/screpdb/internal/library/load"
)

// engineRerun is the state of the user-requested rerun of games analysed by an older engine version.
type engineRerun struct {
	State    string `json:"state"`
	Outdated int    `json:"outdated"`
	Queued   int    `json:"queued"`
	Updating int    `json:"updating"`
	Checking bool   `json:"checking"`
}

type spicySettingsResponse struct {
	Engine            engineRerun `json:"engine"`
	MaxReplays        int         `json:"max_replays"`
	DefaultMaxReplays int         `json:"default_max_replays"`
	FolderReplays     int         `json:"folder_replays"`
}

func (d *Dashboard) spicySettings() spicySettingsResponse {
	resp := spicySettingsResponse{
		Engine:            d.engineRerunStatus(),
		MaxReplays:        load.DefaultMaxReplays,
		DefaultMaxReplays: load.DefaultMaxReplays,
	}
	if d.library != nil {
		resp.MaxReplays = d.library.MaxReplays()
		resp.FolderReplays = d.library.manager.FolderReplays()
	}
	return resp
}

func (d *Dashboard) handlerSpicySettings(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, d.spicySettings())
}

func (d *Dashboard) handlerEngineRerun(w http.ResponseWriter, _ *http.Request) {
	d.startEngineRerun()
	writeJSON(w, d.spicySettings())
}

func (d *Dashboard) handlerEngineRerunStop(w http.ResponseWriter, _ *http.Request) {
	d.stopEngineRerun()
	writeJSON(w, d.spicySettings())
}

func (d *Dashboard) handlerSetMaxReplays(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MaxReplays int `json:"max_replays"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MaxReplays == 0 || req.MaxReplays < -1 {
		http.Error(w, "max_replays must be a positive number, or -1 for every replay", http.StatusBadRequest)
		return
	}
	if d.library == nil {
		http.Error(w, "no replay library", http.StatusServiceUnavailable)
		return
	}
	if err := d.library.SetMaxReplays(req.MaxReplays); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, d.spicySettings())
}
