package moments

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/compact"
	"github.com/marianogappa/screpdb/internal/parser"
)

// minedPlayKinds are the events worth reviewing as plays; recalls only count when they bring a large army.
var minedPlayKinds = map[string]bool{
	InsightWorkerStolen: true, InsightMutaFlock: true, InsightScourgedCorsairs: true, InsightScourgedVessels: true,
	InsightIrradiates: true, InsightBroodlings: true, InsightMineBlast: true, InsightMutaFaceoff: true,
	InsightMaelstrom: true, InsightEraser: true, InsightDefilersIrradiate: true, InsightUndetectedCloak: true, InsightHoldLurkers: true,
	InsightElevator: true, "recall": true, "cliff_drop": true, "ht_drop": true, "reaver_drop": true, "dt_drop": true, "lurker_drop": true,
	"nydus_attack": true, "drop": true, "razed_base": true, "zergling_runby": true,
}

// TestPlaysMine reads cached engine digests of harvested games and writes every candidate play the detectors
// find, one JSON line each, to pick examples for review. Dev-only research.
//
//	PLAYS_MINE_HARVEST=../screpharvest/harvest,../screpharvest/tiers PLAYS_MINE_DIGESTS=/copy/of/engine_digests.bin \
//	PLAYS_MINE_OUT=/tmp/plays.jsonl SKILL_BWDATA=... go test ./internal/engine/moments -run TestPlaysMine -timeout 0
func TestPlaysMine(t *testing.T) {
	harvest, out, bwdata, cachePath := os.Getenv("PLAYS_MINE_HARVEST"), os.Getenv("PLAYS_MINE_OUT"), os.Getenv("SKILL_BWDATA"), os.Getenv("PLAYS_MINE_DIGESTS")
	if harvest == "" || out == "" || bwdata == "" || cachePath == "" {
		t.Skip("set PLAYS_MINE_HARVEST, PLAYS_MINE_DIGESTS, PLAYS_MINE_OUT and SKILL_BWDATA")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	var hash [32]byte
	if _, err := hex.Decode(hash[:], []byte(data.FilesHash())); err != nil {
		t.Fatal(err)
	}
	if err := iofacade.AllowDir(filepath.Dir(cachePath)); err != nil {
		t.Fatal(err)
	}
	cache, err := digestcache.Open(cachePath, func(digestcache.Key) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	digests := cachedDigests{cache, hash}
	var paths []string
	seen := map[string]bool{}
	for _, dir := range strings.Split(harvest, ",") {
		rf, err := os.Open(filepath.Join(dir, "replays.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		s := bufio.NewScanner(rf)
		s.Buffer(make([]byte, 1<<20), 1<<20)
		for s.Scan() {
			var row struct {
				MatchID string `json:"matchId"`
				File    string `json:"file"`
			}
			if json.Unmarshal(s.Bytes(), &row) != nil || row.File == "" || seen[row.MatchID] {
				continue
			}
			seen[row.MatchID] = true
			paths = append(paths, filepath.Join(dir, row.File))
		}
		rf.Close()
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	var mu sync.Mutex
	ch := make(chan string)
	var wg sync.WaitGroup
	games, found := 0, 0
	for range runtime.NumCPU() {
		wg.Go(func() {
			for path := range ch {
				lines, ok := minePlays(digests, path)
				mu.Lock()
				if ok {
					games++
				}
				for _, l := range lines {
					found++
					b, _ := json.Marshal(l)
					w.Write(append(b, '\n'))
				}
				mu.Unlock()
			}
		})
	}
	for _, p := range paths {
		ch <- p
	}
	close(ch)
	wg.Wait()
	t.Logf("%d games mined, %d plays", games, found)
}

type minedPlay struct {
	Path     string  `json:"path"`
	Map      string  `json:"map"`
	Duration int     `json:"duration"`
	Actor    string  `json:"actor"`
	Target   string  `json:"target"`
	Matchup  string  `json:"matchup"`
	Event    Event   `json:"event"`
	Engine   int32   `json:"engine_version"`
	Humans   int     `json:"humans"`
	Score    float64 `json:"-"`
}

// mineGame is a harvested game's cached digest, bases, players, names (by slot), races, map and whether it read.
func mineGame(digests cachedDigests, path string) (*engine.Digest, []Base, []Player, map[int8]string, map[int8]string, string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, nil, nil, nil, "", false
	}
	d, ok := digests.get(b)
	if !ok {
		return nil, nil, nil, nil, nil, "", false
	}
	replay := parser.CreateReplayFromFileInfo(path, filepath.Base(path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(path, replay, parser.Options{})
	if err != nil {
		return nil, nil, nil, nil, nil, "", false
	}
	rec, err := compact.FromReplayData(parsed, compact.FileMeta{Path: path, Size: int64(len(b))})
	if err != nil || rec.Layout == nil {
		return nil, nil, nil, nil, nil, "", false
	}
	var players []Player
	names, races := map[int8]string{}, map[int8]string{}
	for _, p := range rec.Players {
		if !p.IsHuman() || p.IsObserver() {
			continue
		}
		race := openbw.RaceRandom
		switch p.Race {
		case library.RaceZerg:
			race = openbw.RaceZerg
		case library.RaceProtoss:
			race = openbw.RaceProtoss
		case library.RaceTerran:
			race = openbw.RaceTerran
		}
		slot := int8(p.Slot)
		names[slot], races[slot] = p.Name, race.String()[:1]
		players = append(players, Player{Slot: slot, Race: race, Human: true, Team: int(p.Team)})
	}
	bases := LayoutBases(rec.Layout)
	return d, bases, players, names, races, library.Strings.Name(rec.Map), true
}

func minePlays(digests cachedDigests, path string) ([]minedPlay, bool) {
	d, bases, players, names, races, mapName, ok := mineGame(digests, path)
	if !ok {
		return nil, false
	}
	events := append(Detect(d, bases, players), DetectInsights(d, bases, players).Events...)
	var out []minedPlay
	for _, e := range events {
		if !minedPlayKinds[e.Type] {
			continue
		}
		out = append(out, minedPlay{Path: path, Map: mapName, Duration: second(d.LastFrame), Actor: names[e.Actor], Target: names[e.Target],
			Matchup: races[e.Actor] + "v" + races[e.Target], Event: e, Engine: d.EngineVersion, Humans: len(players)})
	}
	return out, true
}
