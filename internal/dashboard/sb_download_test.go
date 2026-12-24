package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/sbfacade"
)

const testSBGameID = "01a25ade-c338-71e7-a982-db47c905d0a8"

type fakeSBServer struct {
	mu        sync.Mutex
	game      *sbfacade.Game
	fetchErr  error
	dlErr     error
	fetches   int
	downloads int
	placed    map[string][]byte
}

func (f *fakeSBServer) install(s *sbDownloader) {
	f.placed = map[string][]byte{}
	s.fetch = func(_ context.Context, gameID string) (*sbfacade.Game, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.fetches++
		if f.fetchErr != nil {
			return nil, f.fetchErr
		}
		g := *f.game
		g.ID = gameID
		return &g, nil
	}
	s.download = func(context.Context, string, string) ([]byte, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.downloads++
		if f.dlErr != nil {
			return nil, f.dlErr
		}
		return []byte("replay"), nil
	}
	s.place = func(folder, rel string, data []byte) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.placed[rel] = data
		return nil
	}
	s.ingestWait = 0
}

func keptGame() *sbfacade.Game {
	return &sbfacade.Game{
		ReplayURL:      "https://cdn.shieldbattery.net/replays/x.rep",
		ReplayHash:     strings.Repeat("a", 64),
		ReplayFilename: "SB-1v1-Marigold_0.86-1796820878.rep",
	}
}

func sbDownloadRequest(t *testing.T, d *Dashboard, method, gameID string) (int, sbDownloadStatus) {
	t.Helper()
	req := httptest.NewRequest(method, "/api/custom/sb/games/"+gameID+"/download", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"gameID": gameID})
	rec := httptest.NewRecorder()
	if method == http.MethodPost {
		d.handlerSBDownload(rec, req)
	} else {
		d.handlerSBDownloadStatus(rec, req)
	}
	var st sbDownloadStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return rec.Code, st
}

func TestSBDownloadCooldownHoldsAcrossGamesAndClients(t *testing.T) {
	d := newTestDashboard(t)
	clock := time.Now()
	fake := &fakeSBServer{game: keptGame()}
	fake.install(d.sbDownloads)
	d.sbDownloads.now = func() time.Time { return clock }

	code, st := sbDownloadRequest(t, d, http.MethodPost, testSBGameID)
	if code != http.StatusOK || st.State != sbDownloadIngesting || st.CooldownMs != sbDownloadCooldown.Milliseconds() {
		t.Fatalf("first download: %d %+v", code, st)
	}
	if data := fake.placed["ShieldBatteryReplays/SB-1v1-Marigold_0.86-1796820878.rep"]; string(data) != "replay" {
		t.Fatalf("placed %v, want the file under ShieldBatteryReplays with ShieldBattery's name", fake.placed)
	}

	code, st = sbDownloadRequest(t, d, http.MethodPost, "01a25ad4-24b1-7298-8069-04de94d10220")
	if code != http.StatusTooManyRequests || st.State != sbDownloadCooldownS || st.CooldownMs <= 0 {
		t.Fatalf("second download inside the cooldown: %d %+v", code, st)
	}
	if fake.fetches != 1 {
		t.Fatalf("ShieldBattery asked %d times, want once", fake.fetches)
	}

	code, st = sbDownloadRequest(t, d, http.MethodPost, testSBGameID)
	if code != http.StatusOK || st.State != sbDownloadIngesting {
		t.Fatalf("asking again for a placed game: %d %+v", code, st)
	}

	clock = clock.Add(sbDownloadCooldown)
	if code, st = sbDownloadRequest(t, d, http.MethodPost, "01a25ad4-24b1-7298-8069-04de94d10220"); code != http.StatusOK {
		t.Fatalf("download after the cooldown: %d %+v", code, st)
	}
}

func TestSBDownloadFailures(t *testing.T) {
	d := newTestDashboard(t)
	clock := time.Now()
	fake := &fakeSBServer{game: keptGame()}
	fake.install(d.sbDownloads)
	d.sbDownloads.now = func() time.Time { return clock }

	fake.fetchErr = sbfacade.ErrRateLimited
	code, st := sbDownloadRequest(t, d, http.MethodPost, testSBGameID)
	if code != http.StatusBadGateway || st.Error != sbDownloadErrRateLimit || st.Permanent || st.CooldownMs <= 0 {
		t.Fatalf("rate limited: %d %+v", code, st)
	}
	if _, st = sbDownloadRequest(t, d, http.MethodGet, testSBGameID); st.State != sbDownloadIdle {
		t.Fatalf("a retryable failure stuck: %+v", st)
	}

	clock = clock.Add(sbDownloadCooldown)
	fake.fetchErr = nil
	fake.dlErr = sbfacade.ErrInvalidReplay
	code, st = sbDownloadRequest(t, d, http.MethodPost, testSBGameID)
	if code != http.StatusGone || st.Error != sbDownloadErrCorrupt || !st.Permanent {
		t.Fatalf("corrupt: %d %+v", code, st)
	}
	clock = clock.Add(sbDownloadCooldown)
	if code, st = sbDownloadRequest(t, d, http.MethodPost, testSBGameID); code != http.StatusOK || st.State != sbDownloadFailed || !st.Permanent {
		t.Fatalf("a permanent failure was retried: %d %+v", code, st)
	}
	if fake.downloads != 1 {
		t.Fatalf("downloaded %d times, want once", fake.downloads)
	}

	detail := []sbRecentGame{{ID: testSBGameID}, {ID: "short", DurationSeconds: 40}, {ID: "long", DurationSeconds: 600}, {ID: "unknown"}}
	d.annotateSBDownloads(detail)
	if detail[0].DownloadError != sbDownloadErrCorrupt {
		t.Fatalf("row %+v, want the permanent error", detail[0])
	}
	if detail[1].DownloadError != sbDownloadErrTooShort || detail[2].DownloadError != "" || detail[3].DownloadError != "" {
		t.Fatalf("rows %+v, want only the 40 second game too short under the default filter", detail[1:])
	}
}

func TestSBDownloadRejectsMalformedIDsWithoutACooldown(t *testing.T) {
	d := newTestDashboard(t)
	fake := &fakeSBServer{game: keptGame()}
	fake.install(d.sbDownloads)
	code, st := sbDownloadRequest(t, d, http.MethodPost, "not-a-game")
	if code != http.StatusBadRequest || st.Error != sbDownloadErrBadGame || st.CooldownMs != 0 || fake.fetches != 0 {
		t.Fatalf("%d %+v after %d fetches", code, st, fake.fetches)
	}
}

func TestSBDownloadRejectsFormPosts(t *testing.T) {
	d := newTestDashboard(t)
	req := httptest.NewRequest(http.MethodPost, "/api/custom/sb/games/x/download", strings.NewReader("a=b"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	d.handlerSBDownload(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestSBDownloadWithoutLibrary(t *testing.T) {
	d := &Dashboard{}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		if code, st := sbDownloadRequest(t, d, method, testSBGameID); code != http.StatusServiceUnavailable || st.Error != sbDownloadErrNoFolder {
			t.Errorf("%s: %d %+v", method, code, st)
		}
	}
}

func TestSBDownloadRun(t *testing.T) {
	for name, tc := range map[string]struct {
		game      *sbfacade.Game
		fetchErr  error
		dlErr     error
		want      string
		permanent bool
	}{
		"kept":       {game: keptGame()},
		"no replay":  {game: &sbfacade.Game{}, want: sbDownloadErrNoReplay, permanent: true},
		"canceled":   {game: &sbfacade.Game{Canceled: true, ReplayURL: "u", ReplayHash: "h"}, want: sbDownloadErrNoReplay, permanent: true},
		"not found":  {fetchErr: sbfacade.ErrNotFound, want: sbDownloadErrGone, permanent: true},
		"bad id":     {fetchErr: sbfacade.ErrBadGameID, want: sbDownloadErrBadGame, permanent: true},
		"link gone":  {game: keptGame(), dlErr: sbfacade.ErrNotFound, want: sbDownloadErrGone, permanent: true},
		"bad url":    {game: keptGame(), dlErr: sbfacade.ErrBadReplayURL, want: sbDownloadErrCorrupt, permanent: true},
		"throttled":  {game: keptGame(), dlErr: sbfacade.ErrRateLimited, want: sbDownloadErrRateLimit},
		"server 503": {game: keptGame(), dlErr: errors.New("sbfacade: 503"), want: sbDownloadErrNetwork},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSBDownloader()
			fake := &fakeSBServer{game: tc.game, fetchErr: tc.fetchErr, dlErr: tc.dlErr}
			fake.install(s)
			got, permanent := s.run(context.Background(), testSBGameID, "/replays", false)
			if got != tc.want || permanent != tc.permanent {
				t.Fatalf("run = %q %v, want %q %v", got, permanent, tc.want, tc.permanent)
			}
		})
	}

	short := keptGame()
	short.GameLength = 40 * time.Second
	s := newSBDownloader()
	fake := &fakeSBServer{game: short}
	fake.install(s)
	if got, permanent := s.run(context.Background(), testSBGameID, "/replays", true); got != sbDownloadErrTooShort || !permanent || fake.downloads != 0 {
		t.Fatalf("too short = %q %v after %d downloads", got, permanent, fake.downloads)
	}
	if got, _ := s.run(context.Background(), testSBGameID, "/replays", false); got != "" {
		t.Fatalf("short game with the filter off = %q", got)
	}

	s = newSBDownloader()
	(&fakeSBServer{game: keptGame()}).install(s)
	s.place = func(string, string, []byte) error { return errors.New("disk full") }
	if got, permanent := s.run(context.Background(), testSBGameID, "/replays", false); got != sbDownloadErrWriteLocal || permanent {
		t.Fatalf("write failure = %q %v", got, permanent)
	}
}

func TestSBDownloadFilename(t *testing.T) {
	for in, want := range map[string]string{
		"SB-1v1-Marigold_0.86-1796820878.rep": "SB-1v1-Marigold_0.86-1796820878.rep",
		"SB-1v1-투혼 1.3-1.rep":                 "SB-1v1-_1.3-1.rep",
		"../../evil.rep":                      "evil.rep",
		"a..b.rep":                            "a.b.rep",
		"":                                    "SB-" + testSBGameID + ".rep",
		"한글.rep":                              "SB-" + testSBGameID + ".rep",
	} {
		if got := sbDownloadFilename(&sbfacade.Game{ID: testSBGameID, ReplayFilename: in}); got != want {
			t.Errorf("sbDownloadFilename(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSBReplayIDsMapsGamesInTheLibrary(t *testing.T) {
	lib := library.New(library.Options{CoalesceRecords: 1, CoalesceDelay: time.Millisecond})
	t.Cleanup(lib.Close)
	if err := lib.SetFilter(library.DefaultFilterConfig()); err != nil {
		t.Fatal(err)
	}
	lib.Reset(1)
	sb := librarytest.Replay(librarytest.WithPlayer("Bisu"), librarytest.WithPlayer("Flash"), librarytest.WithDuration(600))
	sb.ShieldBattery = &models.ShieldBatteryGame{GameID: testSBGameID}
	short := librarytest.Replay(librarytest.WithPlayer("Soulkey"), librarytest.WithPlayer("Jaedong"), librarytest.WithDuration(40))
	short.ShieldBattery = &models.ShieldBatteryGame{GameID: "short"}
	lib.Add(1, sb, short, librarytest.Replay(librarytest.WithPlayer("Jaedong"), librarytest.WithPlayer("Stork")))
	lib.Flush()
	ids := sbReplayIDs(lib.View())
	want, _ := lib.Snapshot().ByChecksum(sb.Checksum)
	hidden, _ := lib.Snapshot().ByChecksum(short.Checksum)
	if len(ids) != 2 || ids[testSBGameID] != (sbLibraryEntry{ID: want.ID, Visible: true}) || ids["short"] != (sbLibraryEntry{ID: hidden.ID}) {
		t.Fatalf("ids %v, want the long game visible and the short one hidden by the filter", ids)
	}
	if ids := sbReplayIDs(nil); len(ids) != 0 {
		t.Fatalf("nil view: %v", ids)
	}

	s := newSBDownloader()
	if st := s.status("short", ids["short"]); st.State != sbDownloadFailed || st.Error != sbDownloadErrFiltered || st.ReplayID != 0 {
		t.Fatalf("hidden game status %+v, want filtered and no replay to open", st)
	}
	if st := s.status(testSBGameID, ids[testSBGameID]); st.State != sbDownloadDone || st.ReplayID != want.ID {
		t.Fatalf("visible game status %+v", st)
	}
}

func TestPlaceInReplayFolderCreatesTheDownloadsFolderAndNeverOverwrites(t *testing.T) {
	folder := allowedTempDir(t)
	rel := "ShieldBatteryReplays/SB-1v1-x.rep"
	if err := placeInReplayFolder(folder, rel, []byte("one")); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(folder, "ShieldBatteryReplays", "SB-1v1-x.rep")
	before, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(before.ModTime()) > time.Minute {
		t.Fatalf("mtime %v is not fresh", before.ModTime())
	}
	if err := placeInReplayFolder(folder, rel, []byte("two")); err == nil {
		t.Fatal("overwrote an existing download")
	}
	if data, _ := os.ReadFile(dest); string(data) != "one" {
		t.Fatalf("content %q", data)
	}
}
