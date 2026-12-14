package moments

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/parser"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

// TestHoldLurkersMine runs the engine over ladder games with Lurkers and writes every Lurker ambush the
// detector finds, whatever it killed. Dev-only research.
//
//	LURKER_MINE_HARVEST=../screpharvest/harvest LURKER_MINE_OUT=/tmp/lurk.jsonl LURKER_MINE_MAX=1000 \
//	SKILL_BWDATA=... go test ./internal/engine/moments -run TestHoldLurkersMine -timeout 0
func TestHoldLurkersMine(t *testing.T) {
	harvest, out, bwdata := os.Getenv("LURKER_MINE_HARVEST"), os.Getenv("LURKER_MINE_OUT"), os.Getenv("SKILL_BWDATA")
	if harvest == "" || out == "" || bwdata == "" {
		t.Skip("set LURKER_MINE_HARVEST, LURKER_MINE_OUT and SKILL_BWDATA")
	}
	maxGames := 0
	fmt.Sscan(os.Getenv("LURKER_MINE_MAX"), &maxGames)
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	var hash [32]byte
	if _, err := hex.Decode(hash[:], []byte(data.FilesHash())); err != nil {
		t.Fatal(err)
	}
	if err := iofacade.AllowDir(filepath.Dir(procorpus.DefaultDigestsPath())); err != nil {
		t.Fatal(err)
	}
	cache, err := digestcache.Open(procorpus.DefaultDigestsPath(), func(digestcache.Key) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	digests := cachedDigests{cache, hash}
	type job struct {
		path string
		row  json.RawMessage
	}
	var only map[string]bool
	if list := os.Getenv("LURKER_MINE_ONLY"); list != "" {
		b, err := os.ReadFile(list)
		if err != nil {
			t.Fatal(err)
		}
		only = map[string]bool{}
		for _, l := range strings.Fields(string(b)) {
			only[l] = true
		}
	}
	var jobs []job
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
				MatchID  string `json:"matchId"`
				File     string `json:"file"`
				Matchup  string `json:"matchup"`
				Duration int    `json:"duration"`
			}
			if json.Unmarshal(s.Bytes(), &row) != nil || seen[row.MatchID] || row.File == "" || row.Duration < 8 {
				continue
			}
			if only != nil && !only[filepath.Join(dir, row.File)] {
				continue
			}
			if !strings.Contains(row.Matchup, "Z") || row.Matchup == "ZvZ" {
				continue
			}
			seen[row.MatchID] = true
			jobs = append(jobs, job{filepath.Join(dir, row.File), append(json.RawMessage{}, s.Bytes()...)})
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
	old := holdLurkersMinValue
	holdLurkersMinValue = 0
	defer func() { holdLurkersMinValue = old }()
	var mu sync.Mutex
	ch := make(chan job)
	var wg sync.WaitGroup
	games, found := 0, 0
	for range runtime.NumCPU() {
		wg.Go(func() {
			for j := range ch {
				b, err := os.ReadFile(j.path)
				if err != nil {
					continue
				}
				if cached, ok := digests.get(b); !ok || !producedLurkers(cached) {
					continue
				}
				evs, meta, ok := mineLurkerHolds(j.path, b, data)
				mu.Lock()
				if ok {
					games++
				}
				for _, e := range evs {
					found++
					line, _ := json.Marshal(map[string]any{"path": j.path, "row": j.row, "meta": meta, "event": e, "holder": meta.Holders[e.Second]})
					w.Write(append(line, '\n'))
				}
				mu.Unlock()
			}
		})
	}
	for _, j := range jobs {
		mu.Lock()
		done := maxGames > 0 && games >= maxGames
		mu.Unlock()
		if done {
			break
		}
		ch <- j
	}
	close(ch)
	wg.Wait()
	t.Logf("%d Lurker games mined, %d ambushes", games, found)
}

func producedLurkers(d *engine.Digest) bool {
	for _, pr := range d.Productions {
		if pr.Type == lurker && pr.Complete != engine.NoFrame {
			return true
		}
	}
	return false
}

type lurkerMineMeta struct {
	Duration int             `json:"duration"`
	Map      string          `json:"map"`
	Names    map[int8]string `json:"names"`
	Races    map[int8]string `json:"races"`
	Won      map[int8]bool   `json:"won"`
	Holds    int             `json:"holds"`
	Holders  map[int]int8    `json:"-"`
}

func mineLurkerHolds(path string, b []byte, data *engine.Data) ([]Event, lurkerMineMeta, bool) {
	var meta lurkerMineMeta
	d, err := engine.Pass(context.Background(), b, data)
	if err != nil {
		return nil, meta, false
	}
	replay := parser.CreateReplayFromFileInfo(path, filepath.Base(path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(path, replay, parser.Options{})
	if err != nil {
		return nil, meta, false
	}
	rec, err := compact.FromReplayData(parsed, compact.FileMeta{Path: path, Size: int64(len(b))})
	if err != nil {
		return nil, meta, false
	}
	meta = lurkerMineMeta{Duration: second(d.LastFrame), Map: library.Strings.Name(rec.Map), Names: map[int8]string{}, Races: map[int8]string{}, Won: map[int8]bool{}, Holds: len(d.LurkerHolds)}
	var players []Player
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
		meta.Names[slot] = p.Name
		meta.Races[slot] = race.String()
		meta.Won[slot] = p.TeamOutcome() == models.OutcomeWon
		players = append(players, Player{Slot: slot, Race: race, Human: true})
	}
	g := newGame(d, LayoutBases(rec.Layout), players)
	evs := g.holdLurkers()
	meta.Holders = map[int]int8{}
	for _, e := range evs {
		if e.Base != NoBase {
			meta.Holders[e.Second] = g.heldBy(e.Base, e.Second)
		} else {
			meta.Holders[e.Second] = -2
		}
	}
	return evs, meta, true
}
