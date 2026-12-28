package moments

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/compact"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/parser"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

// TestHydraBustMine records, for every cached ladder ZvP, the Hydralisks the Zerg brought to the Protoss
// natural or main over time and what the Hydra bust detector made of it. Dev-only research.
//
//	HYDRA_MINE_HARVEST=../screpharvest/tiers,../screpharvest/harvest HYDRA_MINE_OUT=/tmp/hydra.jsonl \
//	SKILL_BWDATA=... go test ./internal/engine/moments -run TestHydraBustMine -timeout 0
func TestHydraBustMine(t *testing.T) {
	harvest, out, bwdata := os.Getenv("HYDRA_MINE_HARVEST"), os.Getenv("HYDRA_MINE_OUT"), os.Getenv("SKILL_BWDATA")
	if harvest == "" || out == "" || bwdata == "" {
		t.Skip("set HYDRA_MINE_HARVEST, HYDRA_MINE_OUT and SKILL_BWDATA")
	}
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
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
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
				procorpus.HarvestRow
				File string `json:"file"`
			}
			if json.Unmarshal(s.Bytes(), &row) != nil || seen[row.MatchID] || row.File == "" {
				continue
			}
			races := row.Race + row.OppRace
			if races != "ZP" && races != "PZ" && races != "ZergProtoss" && races != "ProtossZerg" {
				continue
			}
			seen[row.MatchID] = true
			paths = append(paths, filepath.Join(dir, row.File))
		}
		rf.Close()
	}
	var mu sync.Mutex
	ch := make(chan string)
	var wg sync.WaitGroup
	n := 0
	for range runtime.NumCPU() {
		wg.Go(func() {
			for p := range ch {
				if line, ok := mineHydraGame(digests, p); ok {
					b, _ := json.Marshal(line)
					mu.Lock()
					w.Write(append(b, '\n'))
					n++
					mu.Unlock()
				}
			}
		})
	}
	for _, p := range paths {
		ch <- p
	}
	close(ch)
	wg.Wait()
	t.Logf("%d ZvP rows, %d games mined", len(paths), n)
}

type hydraSample struct {
	Sec, Front, FrontFighters, Main, ProtFront, ZergHydras, ZergFighters, ZergHalls, ProtNexus int
	Lair                                                                                       bool
}

type hydraMined struct {
	Path          string        `json:"path"`
	Duration      int           `json:"duration"`
	Map           string        `json:"map"`
	DenStart      int           `json:"den_start"`
	FirstHydra    int           `json:"first_hydra"`
	LairStart     int           `json:"lair_start"`
	NatNexus      int           `json:"nat_nexus"`
	Samples       []hydraSample `json:"samples"`
	Detected      *Event        `json:"detected,omitempty"`
	ZergWon       *bool         `json:"zerg_won,omitempty"`
	NoNatural     bool          `json:"no_natural,omitempty"`
	MainChokes    int           `json:"main_chokes"`
	FirstExpo     int           `json:"first_expo"`
	FirstExpoKind string        `json:"first_expo_kind"`
	FirstExpoSec  int           `json:"first_expo_sec"`
	Natural       int           `json:"natural"`
	ExpoNatOf     int           `json:"expo_natural_of"`
	MainIdx       int           `json:"main"`
	NatChokeOut   int           `json:"nat_choke_out"`
}

// cachedDigests reads whatever engine version the research cache holds, rather than re-running the engine.
type cachedDigests struct {
	cache *digestcache.Cache
	hash  [32]byte
}

func (c cachedDigests) get(replay []byte) (*engine.Digest, bool) {
	sum := sha256.Sum256(replay)
	for v := int32(engine.EngineVersion); v >= engine.OldestReadableEngineVersion; v-- {
		e, ok, err := c.cache.Get(digestcache.Key{Checksum: sum, EngineVersion: v, DataHash: c.hash})
		if err != nil || !ok || e.Failed != "" {
			continue
		}
		d, err := engine.Decode(e.Digest)
		return d, err == nil
	}
	return nil, false
}

func hydraGameOf(digests cachedDigests, path string) (*game, int8, int8, *bool, string, bool) {
	fail := func() (*game, int8, int8, *bool, string, bool) { return nil, 0, 0, nil, "", false }
	b, err := os.ReadFile(path)
	if err != nil {
		return fail()
	}
	d, ok := digests.get(b)
	if !ok {
		return fail()
	}
	replay := parser.CreateReplayFromFileInfo(path, filepath.Base(path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(path, replay, parser.Options{})
	if err != nil {
		return fail()
	}
	rec, err := compact.FromReplayData(parsed, compact.FileMeta{Path: path, Size: int64(len(b))})
	if err != nil {
		return fail()
	}
	var players []Player
	var zerg, prot int8 = -1, -1
	var zergWon *bool
	for _, p := range rec.Players {
		if !p.IsHuman() || p.IsObserver() {
			continue
		}
		race := openbw.RaceRandom
		switch p.Race {
		case library.RaceZerg:
			race, zerg = openbw.RaceZerg, int8(p.Slot)
			if o := p.TeamOutcome(); o == models.OutcomeWon || o == models.OutcomeLost {
				won := o == models.OutcomeWon
				zergWon = &won
			}
		case library.RaceProtoss:
			race, prot = openbw.RaceProtoss, int8(p.Slot)
		}
		players = append(players, Player{Slot: int8(p.Slot), Race: race, Human: true})
	}
	if len(players) != 2 || zerg < 0 || prot < 0 {
		return fail()
	}
	g := newGame(d, LayoutBases(rec.Layout), players)
	return g, zerg, prot, zergWon, library.Strings.Name(rec.Map), true
}

func mineHydraGame(digests cachedDigests, path string) (hydraMined, bool) {
	g, zerg, prot, zergWon, mapName, ok := hydraGameOf(digests, path)
	if !ok {
		return hydraMined{}, false
	}
	d := g.d
	out := hydraMined{Path: path, Duration: second(d.LastFrame), Map: mapName, DenStart: -1, FirstHydra: -1, LairStart: -1, NatNexus: -1, ZergWon: zergWon}
	if ev := g.hydraBusts(); len(ev) > 0 {
		e := ev[0]
		e.Hydra = nil
		out.Detected = &e
	}
	main, ok := g.mains[prot]
	if !ok {
		return hydraMined{}, false
	}
	nat := g.naturalOfMain(main)
	out.MainChokes = len(g.bases[main].Chokes)
	out.Natural, out.MainIdx, out.FirstExpo, out.ExpoNatOf = nat, main, NoBase, NoBase
	for _, pr := range d.Productions {
		if pr.Owner == prot && pr.Type == ut(bwgame.UnitTypesProtossNexus) && pr.Cancel == engine.NoFrame {
			if b := g.baseOf(pr.X, pr.Y); b != NoBase && b != main {
				out.FirstExpo, out.FirstExpoKind, out.FirstExpoSec = b, string(g.bases[b].Kind), second(pr.Start)
				out.ExpoNatOf = g.mainsOf(b)[0]
				break
			}
		}
	}
	if nat == NoBase {
		out.NoNatural = true
		return out, true
	}
	nb, mb := g.bases[nat], g.bases[main]
	var chokes []Choke
	for _, c := range nb.Chokes {
		if c.To != main {
			chokes = append(chokes, c)
		}
	}
	out.NatChokeOut = len(chokes)
	front := func(x, y int32) bool {
		if inPolygon(nb.Polygon, x, y) || within(x, y, nb.X, nb.Y, bustNaturalReach) {
			return true
		}
		for _, c := range chokes {
			if within(x, y, c.X, c.Y, bustChokeReach) {
				return true
			}
		}
		return false
	}
	for _, pr := range d.Productions {
		if pr.Cancel != engine.NoFrame {
			continue
		}
		s := second(pr.Start)
		switch {
		case pr.Owner == zerg && pr.Type == hydraDen && out.DenStart < 0:
			out.DenStart = s
		case pr.Owner == zerg && pr.Type == hydralisk && pr.Complete != engine.NoFrame && (out.FirstHydra < 0 || second(pr.Complete) < out.FirstHydra):
			out.FirstHydra = second(pr.Complete)
		case pr.Owner == zerg && pr.Type == ut(bwgame.UnitTypesZergLair) && out.LairStart < 0:
			out.LairStart = s
		case pr.Owner == prot && pr.Type == ut(bwgame.UnitTypesProtossNexus) && within(pr.X, pr.Y, nb.X, nb.Y, 6*tile) && out.NatNexus < 0:
			out.NatNexus = s
		}
	}
	halls := map[uint16]bool{ut(bwgame.UnitTypesZergHatchery): true, ut(bwgame.UnitTypesZergLair): true, ut(bwgame.UnitTypesZergHive): true}
	nexus := map[uint16]bool{ut(bwgame.UnitTypesProtossNexus): true}
	for _, snap := range d.Army {
		sec := second(snap.Frame)
		if sec < 180 || sec > 960 || sec >= g.trusted {
			continue
		}
		s := hydraSample{Sec: sec}
		for _, u := range snap.Units {
			if !fighting(u.Type) {
				continue
			}
			x, y := armyCell(u)
			switch u.Owner {
			case zerg:
				s.ZergFighters++
				if u.Type == hydralisk {
					s.ZergHydras++
				}
				if front(x, y) {
					s.FrontFighters++
					if u.Type == hydralisk {
						s.Front++
					}
				} else if u.Type == hydralisk && inPolygon(mb.Polygon, x, y) {
					s.Main++
				}
			case prot:
				if front(x, y) {
					s.ProtFront++
				}
			}
		}
		s.ZergHalls = g.standing(zerg, halls, sec, 0, 0, 0) + 1
		s.ProtNexus = g.standing(prot, nexus, sec, 0, 0, 0) + 1
		s.Lair = out.LairStart >= 0 && out.LairStart <= sec
		if s.Front > 0 || s.Main > 0 {
			out.Samples = append(out.Samples, s)
		}
	}
	return out, true
}
