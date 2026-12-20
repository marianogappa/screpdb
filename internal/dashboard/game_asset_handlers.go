package dashboard

import (
	"errors"
	"image/color"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/marianogappa/scmapanalyzer/lib/scmapanalyzer"
	"github.com/marianogappa/screpdb/internal/appdata"
	dashboarddb "github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"golang.org/x/sync/singleflight"
)

var gameAssetFlight singleflight.Group

// gameAssetIconRenderVersion segments on-disk icon cache and must match the `v` query param
// the dashboard frontend appends to unit/building icon URLs. Bump when scmapanalyzer (or our
// icon mapping) changes so browsers and disk cache pick up new PNGs.
const gameAssetIconRenderVersion = "6"

// gameAssetMapRenderVersion segments the on-disk map cache under
// game-assets/maps/v<N>/. Bump when the map render changes (scmapanalyzer or
// our options); pruneGameAssetCache reclaims stale dirs on the next launch.
// Bump GAME_ASSET_MAP_RENDER_VERSION in frontend/src/lib/gameAssets.js with it,
// so browsers refetch map crops.
const gameAssetMapRenderVersion = "2"

func (d *Dashboard) gameAssetsCacheDir() (string, error) {
	// The game-asset cache lives under the single app-data root (issue #237) so
	// it is covered by the one grantable, Low-writable directory on Windows.
	// appdata.Dir registers the root with the facade and creates it.
	dir, err := appdata.Path("game-assets")
	if err != nil {
		return "", err
	}
	if err := iofacade.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func (d *Dashboard) writeGameAssetCacheFile(absPath string, data []byte) error {
	if err := iofacade.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}
	tmp := absPath + ".tmp"
	if err := iofacade.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return iofacade.Rename(tmp, absPath)
}

func (d *Dashboard) handlerGameAssetUnit(w http.ResponseWriter, r *http.Request) {
	d.serveGameAssetIcon(w, r)
}

func (d *Dashboard) handlerGameAssetBuilding(w http.ResponseWriter, r *http.Request) {
	d.serveGameAssetIcon(w, r)
}

// handlerGameAssetUpgrade serves an upgrade's or tech's command-card icon. The icons are embedded and small,
// so they skip the disk cache the unit sprites use.
func (d *Dashboard) handlerGameAssetUpgrade(w http.ResponseWriter, r *http.Request) {
	serveEmbeddedIcon(w, r, scmapanalyzer.UpgradeImagePNG)
}

func (d *Dashboard) handlerGameAssetResource(w http.ResponseWriter, r *http.Request) {
	serveEmbeddedIcon(w, r, func(name string) ([]byte, error) {
		return scmapanalyzer.ResourceImagePNG(scmapanalyzer.Resource(name))
	})
}

func serveEmbeddedIcon(w http.ResponseWriter, r *http.Request, icon func(name string) ([]byte, error)) {
	pngBytes, err := icon(strings.TrimSpace(r.URL.Query().Get("name")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(pngBytes)
}

func (d *Dashboard) serveGameAssetIcon(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	cacheKey, scmapQuery, ok := resolveGameAssetIconQuery(name)
	if !ok {
		http.NotFound(w, r)
		return
	}
	cacheRoot, err := d.gameAssetsCacheDir()
	if err != nil {
		log.Printf("game asset icon cache dir: %v", err)
		http.Error(w, "cache unavailable", http.StatusInternalServerError)
		return
	}
	opts, suffix, ok := gameAssetIconOptions(r)
	if !ok {
		http.Error(w, "bad color or variant", http.StatusBadRequest)
		return
	}
	cacheKey += suffix
	cachePath := filepath.Join(cacheRoot, "icons", gameAssetIconRenderVersion, cacheKey+".png")

	if data, readErr := iofacade.ReadFile(cachePath); readErr == nil && len(data) > 0 {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = w.Write(data)
		return
	}

	v, err, _ := gameAssetFlight.Do("icon:"+gameAssetIconRenderVersion+":"+cacheKey, func() (any, error) {
		if data, readErr := iofacade.ReadFile(cachePath); readErr == nil && len(data) > 0 {
			return data, nil
		}
		pngBytes, genErr := scmapanalyzer.UnitOrBuildingImagePNGWithOptions(scmapQuery, opts)
		if genErr != nil {
			return nil, genErr
		}
		if writeErr := d.writeGameAssetCacheFile(cachePath, pngBytes); writeErr != nil {
			return nil, writeErr
		}
		return pngBytes, nil
	})
	if err != nil {
		log.Printf("game asset icon %q: %v", cacheKey, err)
		http.NotFound(w, r)
		return
	}
	pngBytes := v.([]byte)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(pngBytes)
}

// gameAssetIconOptions reads the optional player color (six hex digits: the team-color areas of the
// sprite take it, as in the game), variant (burrowed) and shadow=1 for the unit's shadow instead. The suffix keeps each tint in its own cache file.
func gameAssetIconOptions(r *http.Request) (scmapanalyzer.UnitImageOptions, string, bool) {
	var opts scmapanalyzer.UnitImageOptions
	suffix := ""
	if raw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("color"))); raw != "" {
		rgb, err := strconv.ParseUint(raw, 16, 32)
		if err != nil || len(raw) != 6 {
			return opts, "", false
		}
		opts.TeamColor = color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
		suffix += "_" + raw
	}
	if r.URL.Query().Get("shadow") == "1" {
		opts.Shadow = true
		suffix += "_shadow"
	}
	switch v := strings.TrimSpace(r.URL.Query().Get("variant")); v {
	case "":
	case string(scmapanalyzer.UnitVariantBurrowed):
		opts.Variant = scmapanalyzer.UnitVariantBurrowed
		suffix += "_" + v
	default:
		return opts, "", false
	}
	return opts, suffix, true
}

func (d *Dashboard) handlerGameAssetMap(w http.ResponseWriter, r *http.Request) {
	rawID := strings.TrimSpace(r.URL.Query().Get("replay_id"))
	replayID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || replayID <= 0 {
		http.Error(w, "replay_id is required", http.StatusBadRequest)
		return
	}

	summary, err := d.dbStore.GetReplaySummary(r.Context(), replayID)
	if err != nil {
		if errors.Is(err, dashboarddb.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		log.Printf("game asset map summary: %v", err)
		http.Error(w, "failed to load replay", http.StatusInternalServerError)
		return
	}
	replayPath := strings.TrimSpace(summary.FilePath)
	if replayPath == "" {
		http.NotFound(w, r)
		return
	}

	cacheRoot, err := d.gameAssetsCacheDir()
	if err != nil {
		log.Printf("game asset map cache dir: %v", err)
		http.Error(w, "cache unavailable", http.StatusInternalServerError)
		return
	}
	cacheKey := scmapanalyzer.NormalizeMapKey(summary.MapName)
	if cacheKey == "" {
		cacheKey = "unknown-map"
	}
	cachePath := filepath.Join(cacheRoot, "maps", "v"+gameAssetMapRenderVersion, cacheKey+".jpg")

	if data, readErr := iofacade.ReadFile(cachePath); readErr == nil && len(data) > 0 {
		writeGameAssetMapResponse(w, data)
		return
	}

	v, err, _ := gameAssetFlight.Do("map:"+gameAssetMapRenderVersion+":"+cacheKey, func() (any, error) {
		if data, readErr := iofacade.ReadFile(cachePath); readErr == nil && len(data) > 0 {
			return data, nil
		}
		jpegBytes, genErr := scmapanalyzer.MapImageJPEGFromReplayFile(replayPath, scmapanalyzer.MapImageOptions{})
		if genErr != nil {
			return nil, genErr
		}
		if writeErr := d.writeGameAssetCacheFile(cachePath, jpegBytes); writeErr != nil {
			return nil, writeErr
		}
		return jpegBytes, nil
	})
	if err != nil {
		log.Printf("game asset map replay_id=%d: %v", replayID, err)
		http.Error(w, "map render failed", http.StatusInternalServerError)
		return
	}
	writeGameAssetMapResponse(w, v.([]byte))
}

func writeGameAssetMapResponse(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "image/jpeg")
	// Do not let browsers disk-cache: replay_id URL is stable while map bytes can change (reingest, file swap).
	w.Header().Set("Cache-Control", "no-store, no-cache, max-age=0, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_, _ = w.Write(data)
}
