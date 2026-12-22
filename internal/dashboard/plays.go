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
	"github.com/marianogappa/screpdb/internal/library"
)

// A play worth sharing, in this order of weight: a kind of play that is rare and takes skill to pull off, how
// much it swung the game (what it killed, workers and town halls above all), and that the player came out
// ahead. Every play is the player's own and comes from the engine, so it can be played back as a clip.
var playKinds = map[string]float64{
	"eraser": 9, "maelstrom": 8, "hold_lurkers": 8, "defilers_irradiated": 7, "razed_base": 6, "elevator": 6,
	"nydus_attack": 6, "reaver_drop": 6, "ht_drop": 6, "lurker_drop": 6, "recall": 5, "dt_drop": 5,
	"undetected_cloak": 5, "vulture_runby": 5, "zergling_runby": 5, "cliff_drop": 5, "hydra_bust": 5,
	"undefended_air_harass": 4, "overlord_hunt": 4, "worker_kills": 4, "drop": 4, "traded_well": 4,
	"big_trade": 4, "attack": 3, "forge_snipe": 3, "cannon_rush": 3, "bunker_rush": 3, "zergling_rush": 3,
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
	if base == 0 || e.Engine == nil {
		return 0
	}
	o := e.Outcome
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

// gamePlays are the plays in a game of the player of ref, best first, at most playsPerGame. The game must already have
// its engine data: finding plays never starts an engine pass.
func (d *Dashboard) gamePlays(ref library.PlayerRef) []play {
	r := ref.Replay
	if cached, ok := d.plays.get(ref.ID()); ok {
		return cached
	}
	var out []play
	defer func() { d.plays.put(ref.ID(), out) }()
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
		if e.Actor == nil || e.Actor.PlayerID != ref.ID() {
			continue
		}
		if s := playScore(e); s > 0 {
			out = append(out, play{Game: game, Event: e, Score: s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > playsPerGame {
		out = out[:playsPerGame]
	}
	return out
}

func (d *Dashboard) playerPlays(playerKey string) []play {
	view := d.corpusView()
	if view == nil {
		return nil
	}
	var refs []library.PlayerRef
	for _, ref := range view.PlayerGames(playerKey) {
		ed := ref.Replay.EngineData
		if ref.Player().IsObserver() || ed == nil || ed.LowConfidence {
			continue
		}
		refs = append(refs, ref)
		if len(refs) == playsGamesScanned {
			break
		}
	}
	found := make([][]play, len(refs))
	next := make(chan int)
	var wg sync.WaitGroup
	for range playsScanWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer crashreport.GuardNonFatal(nil)
			for i := range next {
				found[i] = d.gamePlays(refs[i])
			}
		}()
	}
	for i := range refs {
		next <- i
	}
	close(next)
	wg.Wait()
	var all []play
	for _, p := range found {
		all = append(all, p...)
	}
	return rankPlays(all)
}

// rankPlays orders plays by score, each repeat of a kind of play worth a little less, so the list is not ten
// of the same.
func rankPlays(all []play) []play {
	sort.SliceStable(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	seen := map[string]int{}
	for i := range all {
		all[i].Score *= math.Pow(playsRepeatDiscount, float64(seen[all[i].Event.Type]))
		seen[all[i].Event.Type]++
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	if len(all) > playsShown {
		all = all[:playsShown]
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
