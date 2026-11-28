package dashboard

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

// chaosReadPaths is every read-only API path the frontend polls, with the
// {replayID}/{playerKey} placeholders left for the driver to substitute.
var chaosReadPaths = []string{
	"/api/health",
	"/api/games?limit=25&offset=0",
	"/api/games?limit=25&offset=0&featuring=bo_z_9pool",
	"/api/games?limit=10&offset=5&matchups=tvz&map_kinds=regular",
	"/api/games?limit=10&offset=0&durations=short&durations=long",
	"/api/games/{replayID}",
	"/api/games/{replayID}/hotkeys",
	"/api/custom/debug/map-layout/{replayID}",
	"/api/players?limit=50",
	"/api/players?limit=50&sort=average_apm&dir=desc&only_five_plus=true",
	"/api/players?limit=50&last_played=1m",
	"/api/players/{playerKey}",
	"/api/players/{playerKey}/last-games",
	"/api/players/{playerKey}/chat-summary",
	"/api/players/{playerKey}/hotkey-signature",
	"/api/players/{playerKey}/insights/apm-histogram",
	"/api/players/{playerKey}/insight?type=apm",
	"/api/players/{playerKey}/insight?type=unit-production-cadence",
	"/api/players/{playerKey}/insight?type=viewport-switch-rate",
	"/api/players/insights/apm-histogram",
	"/api/players/insights/unit-production-cadence",
	"/api/players/insights/viewport-multitasking",
	"/api/player-colors",
	"/api/screp-colors",
	"/api/custom/global-replay-filter",
	"/api/custom/library/settings",
	"/api/custom/gaming-session",
	"/api/custom/markers/definitions",
	"/api/custom/feature-flags",
	"/api/custom/bnet/status",
	"/api/custom/hotkeys/map",
}

// chaosHostilePaths are the shapes a browser (or a stale bookmark, or a fuzzer)
// can send that historically index into slices: out-of-range paging, negative
// and non-numeric numbers, oversized limits and ids outside the 48-bit space.
var chaosHostilePaths = []string{
	"/api/games?limit=0&offset=0",
	"/api/games?limit=-1&offset=-1",
	"/api/games?limit=100000&offset=100000",
	"/api/games?limit=abc&offset=abc",
	"/api/games?limit=25&offset=999999999",
	"/api/games/0",
	"/api/games/-1",
	"/api/games/notanumber",
	"/api/games/99999999999999999999",
	"/api/games/9223372036854775807",
	"/api/games/9223372036854775807/hotkeys",
	"/api/custom/debug/map-layout/-5",
	"/api/players?limit=0",
	"/api/players?limit=-3&offset=-3",
	"/api/players?limit=100000&offset=100000",
	"/api/players?sort=;drop&dir=sideways",
	"/api/players/%00",
	"/api/players/" + "aaaaaaaaaa" + "/last-games",
	"/api/players//insight?type=",
	"/api/players/soma/insight?type=nonsense",
	"/api/custom/gaming-session?limit=-1",
	"/api/custom/hotkeys/map?replay_id=-1&player_id=-1",
	"/api/custom/hotkeys/map?replay_id=11&player_id=99999",
	"/api/custom/game-assets/unit?name=",
	"/api/custom/game-assets/building?name=%FF",
	"/api/custom/game-assets/map?name=../../etc/passwd",
	"/api/custom/pros/../../etc/passwd/photo",
	"/api/custom/bnet/country-codes?player_keys=",
}

var chaosFilterBodies = []string{
	`{"game_types":["melee","one_on_one"],"exclude_short_games":true,"exclude_computers":true,"map_kinds":["regular","money"]}`,
	`{"game_types":[],"exclude_short_games":false,"exclude_computers":false,"map_kinds":[]}`,
	`{"game_types":["free_for_all"],"exclude_short_games":true,"exclude_computers":false,"map_kinds":["money"]}`,
	`{"game_types":["top_vs_bottom","melee"],"exclude_short_games":false,"exclude_computers":true,"map_kinds":["regular"]}`,
}

// chaosDuration keeps the churn long enough to interleave without dominating a
// plain `go test ./...`.
func chaosDuration() time.Duration {
	if testing.Short() {
		return 500 * time.Millisecond
	}
	return 4 * time.Second
}

// chaosFixture builds a record from a small checksum/path space so the
// committer really does hit duplicate checksums, id collisions and path steals.
func chaosFixture(rng *rand.Rand) *library.Replay {
	n := rng.Intn(48)
	opts := []librarytest.Option{
		librarytest.WithRawChecksum(sha256.Sum256([]byte(fmt.Sprintf("dash-chaos-%d", n)))),
		librarytest.WithPath(fmt.Sprintf("/dashchaos/%d.rep", rng.Intn(48)), time.Unix(int64(rng.Intn(500)), 0)),
		librarytest.WithDuration(rng.Intn(2000)),
		librarytest.WithMatchup("TvZ"),
		librarytest.WithPlayer(fmt.Sprintf("chaos%d", rng.Intn(6)), librarytest.Race(library.RaceTerran), librarytest.Winner()),
		librarytest.WithPlayer(fmt.Sprintf("chaos%d", rng.Intn(6)), librarytest.Race(library.RaceZerg), librarytest.Team(2)),
		librarytest.WithProd(0, rng.Intn(600), library.ProdTrain, "Terran Marine"),
		librarytest.WithProd(1, rng.Intn(600), library.ProdUnitMorph, "Zerg Zergling"),
		librarytest.WithMarker("bo_z_9pool", 1, rng.Intn(300), ""),
		librarytest.WithEvent("attack", rng.Intn(600), 0, 1),
		librarytest.WithChat(0, rng.Intn(600), "gg"),
	}
	switch rng.Intn(6) {
	case 0:
		opts = append(opts, librarytest.WithMapKind(library.MapKindMoney))
	case 1:
		opts = append(opts, librarytest.WithMapKind(library.MapKindUseMapSettings))
	case 2:
		opts = append(opts, librarytest.WithFlags(library.FlagIsOneOnOne))
	case 3:
		opts = append(opts, librarytest.WithID(11))
	}
	return librarytest.Replay(opts...)
}

// TestChaosDashboardUnderConcurrentCorpusChurn drives every read endpoint from
// many goroutines while the corpus is reset, staged, promoted, added to and
// filtered underneath them. A panic in any handler is a bug even though the
// recovery middleware contains it, so the test fails on any 500. Run with -race.
func TestChaosDashboardUnderConcurrentCorpusChurn(t *testing.T) {
	d := newTestDashboard(t)
	router := d.setupRouter()
	lib := d.library.lib

	replayIDs := listTestGames(t, router)
	if len(replayIDs) == 0 {
		t.Fatal("no games in the test corpus")
	}
	playerKeys := []string{"soma", "chaos0", "chaos1", "chaos2", "nobody", "", "%2F", "a/b"}

	var gen atomic.Uint64
	gen.Store(1)

	var failures sync.Map // path -> body
	record := func(path string, rec *httptest.ResponseRecorder) {
		if rec.Code == http.StatusInternalServerError {
			failures.LoadOrStore(path, rec.Body.String())
		}
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	run := func(n int, fn func(rng *rand.Rand)) {
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(seed int64) {
				defer wg.Done()
				rng := rand.New(rand.NewSource(seed))
				for {
					select {
					case <-stop:
						return
					default:
					}
					fn(rng)
				}
			}(time.Now().UnixNano() + int64(i))
		}
	}

	// Readers.
	run(12, func(rng *rand.Rand) {
		path := chaosReadPaths[rng.Intn(len(chaosReadPaths))]
		path = strings.ReplaceAll(path, "{replayID}", itoa64(replayIDs[rng.Intn(len(replayIDs))]))
		path = strings.ReplaceAll(path, "{playerKey}", playerKeys[rng.Intn(len(playerKeys))])
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		record(path, rec)
	})
	// Reads for ids that the churn is busy inventing and destroying.
	run(4, func(rng *rand.Rand) {
		for _, path := range []string{
			"/api/games/" + itoa64(int64(rng.Intn(1<<20))),
			"/api/games/11",
			"/api/games/11/hotkeys",
			"/api/custom/debug/map-layout/11",
		} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			record(path, rec)
		}
	})
	// Hostile inputs, which is where index-out-of-range lives.
	run(4, func(rng *rand.Rand) {
		path := chaosHostilePaths[rng.Intn(len(chaosHostilePaths))]
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		record(path, rec)
	})
	// Feature flags flip under the readers that branch on them.
	run(1, func(rng *rand.Rand) {
		flag := []string{"gaming_session", "hotkey_intel", "nonexistent_flag"}[rng.Intn(3)]
		body := fmt.Sprintf(`{"key":%q,"enabled":%v}`, flag, rng.Intn(2) == 0)
		rec := performDashboardRequest(router, http.MethodPost, "/api/custom/feature-flags", []byte(body))
		record("POST /api/custom/feature-flags", rec)
	})
	// Rescan racing the churn.
	run(1, func(rng *rand.Rand) {
		rec := performDashboardRequest(router, http.MethodPost, "/api/custom/library/rescan", nil)
		record("POST /api/custom/library/rescan", rec)
		time.Sleep(5 * time.Millisecond)
	})
	// Filter churn through the real endpoint.
	run(2, func(rng *rand.Rand) {
		body := chaosFilterBodies[rng.Intn(len(chaosFilterBodies))]
		rec := performDashboardRequest(router, http.MethodPut, "/api/custom/global-replay-filter", []byte(body))
		record("PUT /api/custom/global-replay-filter", rec)
	})
	// Corpus churn.
	run(3, func(rng *rand.Rand) {
		lib.Add(gen.Load(), chaosFixture(rng), chaosFixture(rng))
	})
	run(1, func(rng *rand.Rand) {
		lib.Remove(gen.Load(), fmt.Sprintf("/dashchaos/%d.rep", rng.Intn(48)))
	})
	run(1, func(rng *rand.Rand) {
		lib.Alias(gen.Load(), library.FileRef{
			Path:    fmt.Sprintf("/dashchaos/alias-%d.rep", rng.Intn(48)),
			ModTime: time.Unix(int64(rng.Intn(500)), 0),
		}, sha256.Sum256([]byte(fmt.Sprintf("dash-chaos-%d", rng.Intn(48)))))
	})
	run(1, func(rng *rand.Rand) {
		next := gen.Add(1)
		lib.Stage(next)
		for i := 0; i < 6; i++ {
			lib.Add(next, chaosFixture(rng))
		}
		lib.Promote(next)
		time.Sleep(2 * time.Millisecond)
	})
	run(1, func(rng *rand.Rand) {
		time.Sleep(8 * time.Millisecond)
		lib.Reset(gen.Load())
		lib.Add(gen.Load(), chaosFixture(rng))
		lib.Flush()
	})
	run(1, func(rng *rand.Rand) {
		lib.SetProgress(library.ProgressState{
			Generation: gen.Load(), Phase: library.PhaseBackfill,
			Total: rng.Intn(200), Loaded: rng.Intn(200),
		})
		time.Sleep(time.Millisecond)
	})

	time.Sleep(chaosDuration())
	close(stop)
	wg.Wait()

	count := 0
	failures.Range(func(k, v any) bool {
		count++
		t.Errorf("500 from %s: %s", k, v)
		return count < 20
	})
}
