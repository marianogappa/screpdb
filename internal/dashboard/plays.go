package dashboard

import (
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/gorilla/mux"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/engine/moments"
	"github.com/marianogappa/screpdb/internal/library"
)

// A play worth sharing, in this order of weight: a kind of play that is rare and takes skill to pull off, how
// much it swung the game (what it killed, workers and town halls above all), and that the player came out
// ahead. Generic fights, rushes and harass are left out: reviewers judged them not highlights. Every play is
// the player's own and comes from the engine, so it can be played back as a clip.
var playKinds = map[string]float64{
	"eraser": 9, "scourged_vessels": 9, "maelstrom": 8, "hold_lurkers": 8, "ht_drop": 8, "scourged_corsairs": 8,
	"broodlings": 8, "mine_blast": 8, "reaver_drop": 7, "nydus_attack": 7, "worker_stolen": 7, "muta_faceoff": 7,
	"irradiates": 8, "elevator": 6, "lurker_drop": 6, "recall": 6, "undetected_cloak": 6,
	"muta_flock": 6, "razed_base": 5, "dt_drop": 5, "cliff_drop": 5, "zergling_runby": 4, "drop": 4,
}

const (
	stormedMaelstromKind = 10
	chainedRecallKind    = 9
	// A recall is a play when it brings an army, not a few units to a corner.
	largeRecall = 12
)

// playsNeedingKills are plays only worth watching for what they kill; minKilled is how much, in resources,
// below which reviewers judged them not highlights.
var playsNeedingKills = map[string]int64{
	"maelstrom": 1, "eraser": 1, "undetected_cloak": 1, "ht_drop": 1, "reaver_drop": 1, "lurker_drop": 1, "drop": 1,
	"cliff_drop": 1, "razed_base": 1, "dt_drop": 500, "irradiates": 900, "recall": 1000, "zergling_runby": 500,
}

const (
	playsGamesScanned   = 120
	playsShown          = 40
	playsPerGame        = 2
	playsRepeatDiscount = 0.85
	playsScanWorkers    = 4
	playsCacheGames     = 4000
)

func playScore(e workflowGameEvent) float64 {
	base := playKinds[e.Type]
	switch {
	case e.Type == "maelstrom" && e.Result == moments.MaelstromStormed:
		base = stormedMaelstromKind
	case e.Type == "recall" && e.Chained:
		base = chainedRecallKind
	case e.Type == "recall" && e.UnitCount < largeRecall, e.Type == "worker_stolen" && e.Result == moments.WorkerStolenKilled:
		base = 0
	}
	if base == 0 || e.Engine == nil {
		return 0
	}
	o := e.Outcome
	if need, ok := playsNeedingKills[e.Type]; ok && (o == nil || o.Killed < need) {
		return 0
	}
	if o == nil {
		return base
	}
	if o.Killed <= o.Lost {
		return 0
	}
	swing := 1 + math.Log2(1+float64(o.Killed)/200) + math.Min(float64(o.Workers)*0.15, 2) + float64(o.Killed-o.Lost)/float64(o.Killed)*0.5
	if o.TownHall {
		swing += 1.5
	}
	return base * swing
}

type playGame struct {
	ReplayID        int64                `json:"replay_id"`
	ReplayDate      string               `json:"replay_date"`
	MapName         string               `json:"map_name"`
	MapWidthPixels  int64                `json:"map_width_pixels"`
	MapHeightPixels int64                `json:"map_height_pixels"`
	DurationSeconds int64                `json:"duration_seconds"`
	Players         []workflowGamePlayer `json:"players"`
}

type play struct {
	Game  *playGame         `json:"game"`
	Event workflowGameEvent `json:"event"`
	Score float64           `json:"score"`
}

type playsCache struct {
	mu    sync.Mutex
	games map[int64][]play
}

func (c *playsCache) get(id int64) ([]play, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.games[id]
	return p, ok
}

func (c *playsCache) put(id int64, p []play) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.games == nil || len(c.games) >= playsCacheGames {
		c.games = map[int64][]play{}
	}
	c.games[id] = p
}

// replayPlays are every player's plays in a game, best first. The game must already have its engine data:
// finding plays never starts an engine pass.
func (d *Dashboard) replayPlays(r *library.Replay) []play {
	if cached, ok := d.plays.get(r.ID); ok {
		return cached
	}
	var out []play
	defer func() { d.plays.put(r.ID, out) }()
	detail, err := d.buildWorkflowGameDetail(r.ID)
	if err != nil {
		return nil
	}
	game := &playGame{
		ReplayID: detail.ReplayID, ReplayDate: detail.ReplayDate, MapName: detail.MapName,
		MapWidthPixels: detail.MapWidthPixels, MapHeightPixels: detail.MapHeightPixels,
		DurationSeconds: detail.DurationSeconds, Players: detail.Players,
	}
	for _, e := range detail.GameEvents {
		if e.Actor == nil {
			continue
		}
		if s := playScore(e); s > 0 {
			out = append(out, play{Game: game, Event: e, Score: s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

// bestOf is at most n of plays (all of them for 0), already best first, made by the player with id actor, or by
// anyone for 0.
func bestOf(plays []play, actor int64, n int) []play {
	var out []play
	for _, p := range plays {
		if actor != 0 && p.Event.Actor.PlayerID != actor {
			continue
		}
		out = append(out, p)
		if len(out) == n {
			break
		}
	}
	return out
}

// scanPlays finds the plays of each of replays on a few workers; found[i] is replays[i]'s.
func (d *Dashboard) scanPlays(replays []*library.Replay) [][]play {
	found := make([][]play, len(replays))
	next := make(chan int)
	var wg sync.WaitGroup
	for range playsScanWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer crashreport.GuardNonFatal(nil)
			for i := range next {
				found[i] = d.replayPlays(replays[i])
			}
		}()
	}
	for i := range replays {
		next <- i
	}
	close(next)
	wg.Wait()
	return found
}

func engineReady(r *library.Replay) bool {
	return r.EngineData != nil && !r.EngineData.LowConfidence
}

func (d *Dashboard) playerPlays(playerKey string) []play {
	view := d.corpusView()
	if view == nil {
		return nil
	}
	var refs []library.PlayerRef
	for _, ref := range view.PlayerGames(playerKey) {
		if ref.Player().IsObserver() || !engineReady(ref.Replay) {
			continue
		}
		refs = append(refs, ref)
		if len(refs) == playsGamesScanned {
			break
		}
	}
	replays := make([]*library.Replay, len(refs))
	for i, ref := range refs {
		replays[i] = ref.Replay
	}
	var all []play
	for i, found := range d.scanPlays(replays) {
		all = append(all, bestOf(found, refs[i].ID(), playsPerGame)...)
	}
	return rankPlays(all, playsShown)
}

// rankPlays orders plays by score, each repeat of a kind of play worth a little less, so the list is not ten
// of the same, and keeps the best limit.
func rankPlays(all []play, limit int) []play {
	sort.SliceStable(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	seen := map[string]int{}
	for i := range all {
		all[i].Score *= math.Pow(playsRepeatDiscount, float64(seen[all[i].Event.Type]))
		seen[all[i].Event.Type]++
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	if len(all) > limit {
		all = all[:limit]
	}
	for i := range all {
		all[i].Score = math.Round(all[i].Score*10) / 10
	}
	return all
}

func (d *Dashboard) handlerPlayerPlays(w http.ResponseWriter, r *http.Request) {
	key := strings.ToLower(strings.TrimSpace(mux.Vars(r)["playerKey"]))
	plays := d.playerPlays(key)
	if plays == nil {
		plays = []play{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"plays": plays})
}
