package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/marianogappa/screpdb/internal/fileops"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/sbfacade"
)

// sbDownloadCooldown spaces out the replays a user downloads from ShieldBattery. Downloads are
// welcome there as long as nobody hammers their servers, so the gap holds for the whole process,
// whichever page or client asks.
const sbDownloadCooldown = 30 * time.Second

const (
	sbDownloadTimeout    = 90 * time.Second
	sbDownloadIngestWait = 20 * time.Second
	sbDownloadIngestPoll = 250 * time.Millisecond
)

const (
	sbDownloadIdle      = "idle"
	sbDownloadDone      = "done"
	sbDownloadIngesting = "ingesting"
	sbDownloadCooldownS = "cooldown"
	sbDownloadFailed    = "failed"
)

// Error codes the page turns into messages. Permanent ones disable the game's download for good.
const (
	sbDownloadErrNoReplay   = "no_replay"
	sbDownloadErrGone       = "gone"
	sbDownloadErrCorrupt    = "corrupt"
	sbDownloadErrBadGame    = "bad_game"
	sbDownloadErrNoFolder   = "no_folder"
	sbDownloadErrRateLimit  = "rate_limited"
	sbDownloadErrNetwork    = "network"
	sbDownloadErrWriteLocal = "write_failed"
	// sbDownloadErrFiltered is a replay the library holds but the global replay filter hides, so it has
	// no page. It is worked out on every read, so loosening the filter brings Open back.
	sbDownloadErrFiltered = "filtered"
	// sbDownloadErrTooShort is a game shorter than the global replay filter lets through. Its length is
	// known before downloading, so the replay is never fetched only to be hidden.
	sbDownloadErrTooShort = "too_short"
)

var sbFilenameUnsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

type sbDownloadStatus struct {
	State      string `json:"state"`
	ReplayID   int64  `json:"replay_id,omitempty"`
	Error      string `json:"error,omitempty"`
	Permanent  bool   `json:"permanent,omitempty"`
	CooldownMs int64  `json:"cooldown_ms"`
}

type sbDownloader struct {
	fetch    func(ctx context.Context, gameID string) (*sbfacade.Game, error)
	download func(ctx context.Context, url, sha256Hex string) ([]byte, error)
	place    func(folder, rel string, data []byte) error
	now      func() time.Time
	// ingestWait bounds how long a download response waits for the library to load the file.
	ingestWait time.Duration

	mu      sync.Mutex
	busy    bool
	readyAt time.Time
	failed  map[string]string
	// placed holds games written to disk that the library has not ingested yet.
	placed map[string]bool
}

func newSBDownloader() *sbDownloader {
	return &sbDownloader{
		fetch:      sbfacade.FetchGame,
		download:   sbfacade.DownloadReplay,
		place:      placeInReplayFolder,
		now:        time.Now,
		ingestWait: sbDownloadIngestWait,
		failed:     map[string]string{},
		placed:     map[string]bool{},
	}
}

func (s *sbDownloader) cooldownLocked(now time.Time) time.Duration {
	if s.busy {
		return sbDownloadCooldown
	}
	if wait := s.readyAt.Sub(now); wait > 0 {
		return wait
	}
	return 0
}

// status reports a game's download state without contacting ShieldBattery.
func (s *sbDownloader) status(gameID string, entry sbLibraryEntry) sbDownloadStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := sbDownloadStatus{State: sbDownloadIdle, CooldownMs: s.cooldownLocked(s.now()).Milliseconds()}
	switch {
	case entry.ID != 0 && entry.Visible:
		delete(s.placed, gameID)
		st.State, st.ReplayID = sbDownloadDone, entry.ID
	case entry.ID != 0:
		delete(s.placed, gameID)
		st.State, st.Error, st.Permanent = sbDownloadFailed, sbDownloadErrFiltered, true
	case s.failed[gameID] != "":
		st.State, st.Error, st.Permanent = sbDownloadFailed, s.failed[gameID], true
	case s.placed[gameID]:
		st.State = sbDownloadIngesting
	}
	return st
}

// reserve claims the one download slot, or reports how long until it frees up.
func (s *sbDownloader) reserve() (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if wait := s.cooldownLocked(s.now()); wait > 0 {
		return wait, false
	}
	s.busy = true
	return 0, true
}

func (s *sbDownloader) release(gameID, permanentErr string, placed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	s.readyAt = s.now().Add(sbDownloadCooldown)
	if permanentErr != "" {
		s.failed[gameID] = permanentErr
	}
	if placed {
		s.placed[gameID] = true
	}
}

// run fetches the game's record for a freshly signed replay link, downloads the replay and writes it
// into the replay folder. The record is the liveness check: it either hands out a link valid for a
// day or says the replay is not kept, so a separate HEAD request would only cost ShieldBattery one
// more hit per download.
func (s *sbDownloader) run(ctx context.Context, gameID, folder string, excludeShort bool) (errCode string, permanent bool) {
	game, err := s.fetch(ctx, gameID)
	if err != nil {
		return sbDownloadErrorCode(err)
	}
	if game.Canceled || game.ReplayURL == "" || game.ReplayHash == "" {
		return sbDownloadErrNoReplay, true
	}
	if sbGameTooShort(game.GameLength, excludeShort) {
		return sbDownloadErrTooShort, true
	}
	data, err := s.download(ctx, game.ReplayURL, game.ReplayHash)
	if err != nil {
		return sbDownloadErrorCode(err)
	}
	if err := s.place(folder, fileops.SBDownloadsDirName+"/"+sbDownloadFilename(game), data); err != nil {
		log.Printf("shieldbattery download: writing game %s: %v", gameID, err)
		return sbDownloadErrWriteLocal, false
	}
	return "", false
}

func sbDownloadErrorCode(err error) (string, bool) {
	switch {
	case errors.Is(err, sbfacade.ErrBadGameID):
		return sbDownloadErrBadGame, true
	case errors.Is(err, sbfacade.ErrNotFound):
		return sbDownloadErrGone, true
	case errors.Is(err, sbfacade.ErrInvalidReplay), errors.Is(err, sbfacade.ErrBadReplayURL):
		return sbDownloadErrCorrupt, true
	case errors.Is(err, sbfacade.ErrRateLimited):
		return sbDownloadErrRateLimit, false
	default:
		log.Printf("shieldbattery download: %v", err)
		return sbDownloadErrNetwork, false
	}
}

// sbGameTooShort says the global replay filter would hide a game of this length. An unknown length is
// not judged.
func sbGameTooShort(length time.Duration, excludeShort bool) bool {
	return excludeShort && length > 0 && length < library.ShortGameSeconds*time.Second
}

func (d *Dashboard) excludesShortGames() bool {
	return d.library != nil && d.library.lib.View().Filter().ExcludeShortGames
}

// sbDownloadFilename keeps ShieldBattery's own name for the file, as its website serves it, so a game
// downloaded from both places is recognisably the same file. The library orders downloads by the
// fresh modification time, not by name.
func sbDownloadFilename(game *sbfacade.Game) string {
	stem := strings.TrimSuffix(game.ReplayFilename, ".rep")
	stem = sbFilenameUnsafe.ReplaceAllString(stem, "_")
	for strings.Contains(stem, "..") {
		stem = strings.ReplaceAll(stem, "..", ".")
	}
	stem = strings.TrimLeft(stem, "._-")
	if stem == "" {
		stem = "SB-" + game.ID
	}
	return stem + ".rep"
}

// sbLibraryEntry is a ShieldBattery game's replay in the library. Visible says the global replay
// filter lets it through: game pages read the filtered view, so only a visible replay can be opened.
type sbLibraryEntry struct {
	ID      int64
	Visible bool
}

// sbReplayIDs maps each ShieldBattery game id in the library to its replay. The replay file is the
// whole mapping: it carries its game id, so a download survives restarts with nothing else stored.
func sbReplayIDs(view *library.View) map[string]sbLibraryEntry {
	ids := map[string]sbLibraryEntry{}
	if view == nil {
		return ids
	}
	for _, r := range view.Snapshot().Replays {
		if r.ShieldBattery != nil && r.ShieldBattery.GameID != "" {
			ids[r.ShieldBattery.GameID] = sbLibraryEntry{ID: r.ID, Visible: view.Contains(r.ID)}
		}
	}
	return ids
}

func (d *Dashboard) sbReplayID(gameID string) sbLibraryEntry {
	if d.library == nil {
		return sbLibraryEntry{}
	}
	return sbReplayIDs(d.library.lib.View())[gameID]
}

// annotateSBDownloads tells each recent game row whether it is already in the library or cannot be
// downloaded.
func (d *Dashboard) annotateSBDownloads(rows []sbRecentGame) {
	if d.library == nil || d.sbDownloads == nil {
		return
	}
	ids := sbReplayIDs(d.library.lib.View())
	excludeShort := d.excludesShortGames()
	for i := range rows {
		st := d.sbDownloads.status(rows[i].ID, ids[rows[i].ID])
		rows[i].ReplayID = st.ReplayID
		rows[i].DownloadError = st.Error
		if (st.State == sbDownloadIdle || st.Error == sbDownloadErrFiltered) && sbGameTooShort(time.Duration(rows[i].DurationSeconds)*time.Second, excludeShort) {
			rows[i].DownloadError = sbDownloadErrTooShort
		}
	}
}

func (d *Dashboard) handlerSBDownloadStatus(w http.ResponseWriter, r *http.Request) {
	gameID := mux.Vars(r)["gameID"]
	if d.library == nil || d.sbDownloads == nil {
		writeSBDownload(w, http.StatusServiceUnavailable, sbDownloadStatus{State: sbDownloadFailed, Error: sbDownloadErrNoFolder})
		return
	}
	writeSBDownload(w, http.StatusOK, d.sbDownloads.status(gameID, d.sbReplayID(gameID)))
}

// handlerSBDownload only accepts application/json because a cross-site page can POST a form to
// localhost without a CORS preflight, but not JSON.
func (d *Dashboard) handlerSBDownload(w http.ResponseWriter, r *http.Request) {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	gameID := mux.Vars(r)["gameID"]
	if d.library == nil || d.sbDownloads == nil {
		writeSBDownload(w, http.StatusServiceUnavailable, sbDownloadStatus{State: sbDownloadFailed, Error: sbDownloadErrNoFolder})
		return
	}
	s := d.sbDownloads
	if !sbfacade.ValidGameID(gameID) {
		st := s.status(gameID, sbLibraryEntry{})
		st.State, st.Error, st.Permanent = sbDownloadFailed, sbDownloadErrBadGame, true
		writeSBDownload(w, http.StatusBadRequest, st)
		return
	}
	if st := s.status(gameID, d.sbReplayID(gameID)); st.State != sbDownloadIdle {
		writeSBDownload(w, http.StatusOK, st)
		return
	}
	folder := d.library.Folder()
	if folder == "" || d.library.IsSampleSetActive() {
		writeSBDownload(w, http.StatusConflict, sbDownloadStatus{State: sbDownloadFailed, Error: sbDownloadErrNoFolder})
		return
	}
	if wait, ok := s.reserve(); !ok {
		writeSBDownload(w, http.StatusTooManyRequests, sbDownloadStatus{State: sbDownloadCooldownS, CooldownMs: wait.Milliseconds()})
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), sbDownloadTimeout)
	defer cancel()
	errCode, permanent := s.run(ctx, gameID, folder, d.excludesShortGames())
	permanentErr := ""
	if permanent {
		permanentErr = errCode
	}
	s.release(gameID, permanentErr, errCode == "")
	if errCode != "" {
		st := s.status(gameID, sbLibraryEntry{})
		st.State, st.Error, st.Permanent = sbDownloadFailed, errCode, permanent
		status := http.StatusBadGateway
		if permanent {
			status = http.StatusGone
		}
		writeSBDownload(w, status, st)
		return
	}
	d.library.Rescan()
	writeSBDownload(w, http.StatusOK, d.awaitSBIngest(r.Context(), gameID))
}

// awaitSBIngest holds the response until the watcher has loaded the new file, so the button can go
// straight to Open. A slow load leaves the game ingesting and the page polls the status.
func (d *Dashboard) awaitSBIngest(ctx context.Context, gameID string) sbDownloadStatus {
	deadline := time.Now().Add(d.sbDownloads.ingestWait)
	for {
		st := d.sbDownloads.status(gameID, d.sbReplayID(gameID))
		if st.State != sbDownloadIngesting || time.Now().After(deadline) {
			return st
		}
		select {
		case <-ctx.Done():
			return st
		case <-time.After(sbDownloadIngestPoll):
		}
	}
}

func writeSBDownload(w http.ResponseWriter, status int, st sbDownloadStatus) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(st)
}
