package moments

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

// TestMutaAntiAirMine prints the anti-air progamer Terrans had standing when the first Mutalisks reached them,
// over the cached ladder TvZs a progamer played as Terran. Dev-only research for the Mutalisk timing chart.
//
//	MUTA_MINE_HARVEST=../screpharvest/harvest,... SKILL_BWDATA=... go test ./internal/engine/moments -run TestMutaAntiAirMine -v
func TestMutaAntiAirMine(t *testing.T) {
	harvest, bwdata := os.Getenv("MUTA_MINE_HARVEST"), os.Getenv("SKILL_BWDATA")
	if harvest == "" || bwdata == "" {
		t.Skip("set MUTA_MINE_HARVEST and SKILL_BWDATA")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	var hash [32]byte
	hex.Decode(hash[:], []byte(data.FilesHash()))
	iofacade.AllowDir(filepath.Dir(procorpus.DefaultDigestsPath()))
	cache, err := digestcache.Open(procorpus.DefaultDigestsPath(), func(digestcache.Key) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	digests := cachedDigests{cache, hash}
	var paths []string
	seen := map[string]bool{}
	for _, dir := range strings.Split(harvest, ",") {
		iofacade.AllowDir(dir)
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
			if json.Unmarshal(s.Bytes(), &row) != nil || seen[row.MatchID] || row.File == "" || row.Race != "T" || row.OppRace != "Z" {
				continue
			}
			seen[row.MatchID] = true
			paths = append(paths, filepath.Join(dir, row.File))
		}
		rf.Close()
	}
	type sample struct{ turrets, goliaths, valkyries int }
	var mu sync.Mutex
	var out []sample
	ch := make(chan string)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for p := range ch {
				b, err := os.ReadFile(p)
				if err != nil {
					continue
				}
				d, ok := digests.get(b)
				if !ok {
					continue
				}
				rec, err := libraryReplay(p, b)
				if err != nil {
					continue
				}
				zerg, terran, ok := OneVsOneTvZ(d)
				if !ok {
					continue
				}
				w := DetectMutaWave(d, LayoutBases(rec.Layout), zerg, terran)
				if w == nil || w.Arrival == engine.NoFrame || w.Arrival <= 0 {
					continue
				}
				mu.Lock()
				out = append(out, sample{w.TurretsUp, w.GoliathsAtArrival, w.ValkyriesAtArrival})
				mu.Unlock()
			}
		})
	}
	for _, p := range paths {
		ch <- p
	}
	close(ch)
	wg.Wait()
	quartiles := func(f func(sample) int) [3]int {
		v := make([]int, len(out))
		for i, s := range out {
			v[i] = f(s)
		}
		sort.Ints(v)
		if len(v) == 0 {
			return [3]int{}
		}
		return [3]int{v[len(v)/4], v[len(v)/2], v[3*len(v)/4]}
	}
	withGoliaths := 0
	for _, s := range out {
		if s.goliaths > 0 {
			withGoliaths++
		}
	}
	t.Logf("%d progamer Terran TvZ rows, %d with Mutalisks arriving, %d with Goliaths out", len(paths), len(out), withGoliaths)
	t.Logf("Turrets p25/p50/p75 %v", quartiles(func(s sample) int { return s.turrets }))
	t.Logf("Goliaths %v Valkyries %v", quartiles(func(s sample) int { return s.goliaths }), quartiles(func(s sample) int { return s.valkyries }))
	t.Logf("anti-air (Turrets+Goliaths+Valkyries) %v", quartiles(func(s sample) int { return s.turrets + s.goliaths + s.valkyries }))
	all := out
	out = nil
	for _, s := range all {
		if s.goliaths > 0 {
			out = append(out, s)
		}
	}
	t.Logf("with Goliaths: Turrets %v Goliaths %v anti-air %v", quartiles(func(s sample) int { return s.turrets }), quartiles(func(s sample) int { return s.goliaths }), quartiles(func(s sample) int { return s.turrets + s.goliaths + s.valkyries }))
}
