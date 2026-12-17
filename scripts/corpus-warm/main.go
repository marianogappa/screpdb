// Command corpus-warm runs the engine once over every ladder game of the screpharvest corpora and stores the
// digests in the shared research cache (procorpus.DefaultDigestsPath), so skill-mine and the insight and
// matchup studies read digests instead of re-running the engine. Games are taken round-robin across 100-MMR
// bins, so a partly warmed cache already covers every level evenly. Interrupted runs resume.
//
//	go run ./scripts/corpus-warm \
//	  -harvest ../screpharvest/harvest,../screpharvest/harvest-2026-10,../screpharvest/tiers \
//	  -bwdata "$HOME/Library/Application Support/screpdb/bwdata"
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

type game struct {
	path string
	bin  int
}

func main() {
	harvestDirs := flag.String("harvest", "", "screpharvest harvest dirs, comma separated")
	bwdata := flag.String("bwdata", "", "extracted StarCraft data dir")
	digestsPath := flag.String("digests", procorpus.DefaultDigestsPath(), "engine digest cache")
	minDuration := flag.Int("min-duration", 180, "minimum game duration in seconds")
	workers := flag.Int("workers", max(1, runtime.NumCPU()-1), "parallel games")
	unrated := flag.Bool("unrated", false, "also take games where one or both MMRs are unknown")
	limit := flag.Int("limit", 0, "stop after this many games (0: all)")
	flag.Parse()

	data, err := engine.LoadData(*bwdata)
	if err != nil {
		log.Fatalf("game data: %v", err)
	}
	digests, err := procorpus.OpenDigests(*digestsPath, data)
	if err != nil {
		log.Fatalf("digests: %v", err)
	}
	defer digests.Close()

	games := roundRobin(readGames(strings.Split(*harvestDirs, ","), *minDuration, *unrated))
	if *limit > 0 {
		games = games[:min(len(games), *limit)]
	}
	log.Printf("%d games, %d digests cached", len(games), digests.Len())

	var ran, hits, failed atomic.Int64
	start := time.Now()
	ch := make(chan game)
	var wg sync.WaitGroup
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for g := range ch {
				b, err := os.ReadFile(g.path)
				if err != nil {
					failed.Add(1)
					continue
				}
				_, cached, err := digests.Readable(b)
				switch {
				case cached:
					hits.Add(1)
				case err != nil:
					failed.Add(1)
				}
				if n := ran.Add(1); n%200 == 0 {
					elapsed := time.Since(start)
					fresh := n - hits.Load()
					eta := time.Duration(0)
					if fresh > 0 {
						eta = elapsed / time.Duration(fresh) * time.Duration(int64(len(games))-n)
					}
					log.Printf("%d/%d (cached %d, failed %d) eta %s", n, len(games), hits.Load(), failed.Load(), eta.Round(time.Minute))
				}
			}
		}()
	}
	for _, g := range games {
		ch <- g
	}
	close(ch)
	wg.Wait()
	log.Printf("done: %d games, %d already cached, %d failed, %d digests in cache", ran.Load(), hits.Load(), failed.Load(), digests.Len())
}

func readGames(dirs []string, minDuration int, unrated bool) []game {
	seen := map[string]bool{}
	var out []game
	for _, dir := range dirs {
		f, err := os.Open(filepath.Join(dir, "replays.jsonl"))
		if err != nil {
			log.Fatal(err)
		}
		s := bufio.NewScanner(f)
		s.Buffer(make([]byte, 1<<20), 1<<20)
		for s.Scan() {
			var row struct {
				procorpus.HarvestRow
				File string `json:"file"`
			}
			if json.Unmarshal(s.Bytes(), &row) != nil || seen[row.MatchID] || row.File == "" {
				continue
			}
			seen[row.MatchID] = true
			if !unrated && (row.MMR <= 0 || row.OppMMR <= 0) || row.Duration < minDuration {
				continue
			}
			path := filepath.Join(dir, row.File)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			out = append(out, game{path: path, bin: lowerKnown(row.MMR, row.OppMMR) / 100})
		}
		f.Close()
	}
	return out
}

func lowerKnown(a, b int) int {
	if a <= 0 || b <= 0 {
		return max(a, b, 0)
	}
	return min(a, b)
}

func roundRobin(games []game) []game {
	rand.New(rand.NewSource(1)).Shuffle(len(games), func(i, j int) { games[i], games[j] = games[j], games[i] })
	byBin := map[int][]game{}
	for _, g := range games {
		byBin[g.bin] = append(byBin[g.bin], g)
	}
	bins := make([]int, 0, len(byBin))
	for b := range byBin {
		bins = append(bins, b)
	}
	sort.Ints(bins)
	out := make([]game, 0, len(games))
	for len(out) < len(games) {
		for _, b := range bins {
			if len(byBin[b]) > 0 {
				out = append(out, byBin[b][0])
				byBin[b] = byBin[b][1:]
			}
		}
	}
	return out
}
