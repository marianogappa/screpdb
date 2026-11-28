// Command production-styles classifies each built-in pro's late-game production style from the screpharvest
// ladder corpus and writes internal/propack/data/production_styles.json.
//
//	go run ./scripts/production-styles -harvest ~/screpharvest/harvest,~/screpharvest/harvest-2026-11-long
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/repparser"
	"github.com/marianogappa/screpdb/internal/prodstyle"
	"github.com/marianogappa/screpdb/internal/propack"
)

const (
	// minGames is how many eligible games a style needs before it is published.
	minGames = 8
	// fallbackSeconds lets a pro with too few 18-minute games be read from 14-minute ones, when both agree.
	fallbackSeconds = 14 * 60
)

type harvestRow struct {
	MatchID     string `json:"matchId"`
	File        string `json:"file"`
	AuroraID    int64  `json:"auroraId"`
	Toon        string `json:"toon"`
	Race        string `json:"race"`
	OppAuroraID int64  `json:"oppAuroraId"`
	OppToon     string `json:"oppToon"`
	OppRace     string `json:"oppRace"`
}

type side struct {
	proID, match, toon, race, path string
}

type game struct {
	proID, match string
	prodstyle.Game
}

func main() {
	harvests := flag.String("harvest", "", "comma-separated screpharvest output dirs")
	out := flag.String("out", "internal/propack/data/production_styles.json", "file to write")
	flag.Parse()

	pack, err := propack.Load()
	must(err)
	proByAurora := map[int64]*propack.Pro{}
	for i := range pack.Pros {
		for _, a := range pack.Pros[i].AuroraIDs {
			proByAurora[a] = &pack.Pros[i]
		}
	}
	sides := loadSides(strings.Split(*harvests, ","), proByAurora)
	fmt.Fprintln(os.Stderr, "pro sides:", len(sides))
	games := analyzeAll(sides)
	fmt.Fprintln(os.Stderr, "games analyzed:", len(games))

	byPro := map[string][]game{}
	for _, g := range games {
		byPro[g.proID] = append(byPro[g.proID], g)
	}
	file := propack.ProductionStylesFile{
		Source: "late-game production habits in each pro's main race, from the screpharvest ladder corpus (scripts/production-styles)",
		Pros:   map[string]map[string]propack.ProductionStyle{},
	}
	for i := range pack.Pros {
		pro := &pack.Pros[i]
		if style, ok := classify(byPro[pro.ID]); ok {
			file.Pros[pro.ID] = map[string]propack.ProductionStyle{pro.MainRace: style}
			fmt.Fprintf(os.Stderr, "%-12s %-8s %-18s %3.0f%% of %d games\n", pro.Label, pro.MainRace, style.Style, 100*style.Share, style.Games)
		}
	}
	b, err := json.MarshalIndent(file, "", "  ")
	must(err)
	must(os.WriteFile(*out, append(b, '\n'), 0o644))
}

// classify publishes a style only when it is read from enough games and both halves of them agree.
func classify(all []game) (propack.ProductionStyle, bool) {
	sort.Slice(all, func(i, j int) bool { return all[i].match < all[j].match })
	for _, minSeconds := range []int{prodstyle.MinSeconds, fallbackSeconds} {
		var eligible []prodstyle.Game
		for _, g := range all {
			if g.EligibleAt(minSeconds) {
				e := g.Game
				e.Eligible = true
				eligible = append(eligible, e)
			}
		}
		if len(eligible) < minGames {
			continue
		}
		style := prodstyle.Classify(eligible)
		var even, odd []prodstyle.Game
		same := 0
		for i, g := range eligible {
			if i%2 == 0 {
				even = append(even, g)
			} else {
				odd = append(odd, g)
			}
			if g.Style() == style {
				same++
			}
		}
		if prodstyle.Classify(even) != style || prodstyle.Classify(odd) != style {
			return propack.ProductionStyle{}, false
		}
		return propack.ProductionStyle{Style: style.String(), Share: round2(float64(same) / float64(len(eligible))), Games: len(eligible)}, true
	}
	return propack.ProductionStyle{}, false
}

func round2(v float64) float64 { return float64(int(v*100+0.5)) / 100 }

func loadSides(dirs []string, proByAurora map[int64]*propack.Pro) []side {
	seen := map[string]bool{}
	var out []side
	for _, dir := range dirs {
		f, err := os.Open(filepath.Join(dir, "replays.jsonl"))
		must(err)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
		for sc.Scan() {
			var r harvestRow
			if json.Unmarshal(sc.Bytes(), &r) != nil {
				continue
			}
			for _, s := range []struct {
				aurora     int64
				toon, race string
			}{{r.AuroraID, r.Toon, r.Race}, {r.OppAuroraID, r.OppToon, r.OppRace}} {
				pro := proByAurora[s.aurora]
				if pro == nil || s.toon == "" || s.race == "" || s.race[0] != pro.MainRace[0] {
					continue
				}
				key := r.MatchID + "|" + s.toon
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, side{proID: pro.ID, match: r.MatchID, toon: s.toon, race: s.race[:1], path: filepath.Join(dir, r.File)})
			}
		}
		f.Close()
	}
	return out
}

func analyzeAll(sides []side) []game {
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		out []game
	)
	jobs := make(chan side)
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for s := range jobs {
				if g, ok := analyze(s); ok {
					mu.Lock()
					out = append(out, g)
					mu.Unlock()
				}
			}
		}()
	}
	for _, s := range sides {
		jobs <- s
	}
	close(jobs)
	wg.Wait()
	return out
}

func analyze(s side) (g game, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	r, err := repparser.ParseFileConfig(s.path, repparser.Config{Commands: true})
	if err != nil || r.Commands == nil {
		return game{}, false
	}
	humans := 0
	for _, p := range r.Header.Players {
		if !p.Observer && p.Type != nil && p.Type.Name == "Human" {
			humans++
		}
	}
	if humans != 2 {
		return game{}, false
	}
	for _, p := range r.Header.Players {
		if p.Name != s.toon {
			continue
		}
		var cmds []repcmd.Cmd
		for _, c := range r.Commands.Cmds {
			if b := c.BaseCmd(); b != nil && b.PlayerID == p.ID {
				cmds = append(cmds, c)
			}
		}
		return game{proID: s.proID, match: s.match, Game: prodstyle.Analyze(cmds, s.race, int32(r.Header.Frames))}, true
	}
	return game{}, false
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
