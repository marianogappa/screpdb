// pro-milestones measures internal/milestones over the aurora-ID-labelled progamer corpus and writes the
// progamer ranges the Build Orders tab compares milestones against. It loads the corpus with the
// production loader and measures with milestones.Measure, so pros are timed exactly as players are.
// Leave out harvests picked by game length or theme, such as harvest-2026-11-long: they skew every range.
// harvest-pvp-early-gate holds only PvP Gate Expands with an early Gateway, to give that line enough games.
//
// Usage:
//
//	go run ./scripts/pro-milestones \
//	  -harvest ~/Code/go/src/github.com/marianogappa/screpharvest/harvest,~/Code/go/src/github.com/marianogappa/screpharvest/harvest-2026-10,~/Code/go/src/github.com/marianogappa/screpharvest/harvest-pvp-early-gate \
//	  -corpus  ~/Code/go/src/github.com/marianogappa/scfingerprint/corpus \
//	  -workdir /tmp/pro-milestones \
//	  -out internal/milestones/data/pro_ranges.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marianogappa/screpdb/internal/appdata"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/load"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

func main() {
	harvestDirs := flag.String("harvest", "", "screpharvest harvest dirs, comma separated")
	corpusDir := flag.String("corpus", "", "scfingerprint corpus dir")
	workdir := flag.String("workdir", "", "scratch dir for staged reps")
	doStage := flag.Bool("stage", true, "copy pro .rep files into <workdir>/staged")
	out := flag.String("out", "internal/milestones/data/pro_ranges.json", "output file")
	dump := flag.String("dump", "", "also write each pro side's milestones, with the opponent's paired timing, as JSON lines")
	bwdata := flag.String("bwdata", "", "extracted StarCraft data dir, for the engine pass behind the drift baselines")
	digestsPath := flag.String("digests", procorpus.DefaultDigestsPath(), "engine digest cache, shared with the other corpus scripts")
	flag.Parse()
	if *harvestDirs == "" || *corpusDir == "" || *workdir == "" {
		flag.Usage()
		os.Exit(2)
	}
	registry, err := procorpus.LoadRegistry(*corpusDir)
	if err != nil {
		log.Fatal(err)
	}
	stagedDir := filepath.Join(*workdir, "staged")
	if err := os.MkdirAll(stagedDir, 0o755); err != nil {
		log.Fatal(err)
	}
	var sides []procorpus.ProSide
	seen := map[string]bool{}
	for _, dir := range strings.Split(*harvestDirs, ",") {
		dirSides, err := procorpus.LabelCorpus(dir, registry, 240)
		if err != nil {
			log.Fatal(err)
		}
		dirSides = slices.DeleteFunc(dirSides, func(s procorpus.ProSide) bool {
			key := s.MatchID + ":" + strconv.FormatInt(s.AuroraID, 10)
			defer func() { seen[key] = true }()
			return seen[key]
		})
		sides = append(sides, dirSides...)
		if *doStage {
			staged, missing := procorpus.Stage(dir, stagedDir, procorpus.GroupByMatch(dirSides))
			log.Printf("%s: staged %d replay files (%d not on disk)", dir, staged, missing)
		}
	}
	byMatch := procorpus.GroupByMatch(sides)
	snapshot, closeLib := loadCorpus(stagedDir)
	defer closeLib()

	byID := map[int64]*library.Replay{}
	var replays []procorpus.Replay1v1
	for _, r := range snapshot.Replays {
		byID[r.ID] = r
		if library.Strings.Name(r.TeamFormat) != "1v1" {
			continue
		}
		row := procorpus.Replay1v1{ID: r.ID, FileName: r.FileName(), Matchup: library.Strings.Name(r.Matchup)}
		for i := range r.Players {
			p := &r.Players[i]
			if p.IsObserver() || !p.IsHuman() {
				continue
			}
			row.Players = append(row.Players, procorpus.PlayerRow{ID: r.PlayerID(uint8(i)), Name: p.Name, Race: p.Race.String()})
		}
		replays = append(replays, row)
	}
	joined, tallies := procorpus.Join(replays, byMatch)
	log.Printf("joined %d/%d player-games (%s)", len(joined), len(sides), tallies)
	var digests map[int64]*engine.Digest
	if *bwdata != "" {
		digests = engineDigests(*bwdata, *digestsPath, stagedDir, joined, byID)
	}

	type cell struct{ matchup, key, variant string }
	seconds := map[cell][]int{}
	sidesByMatchup := map[string]int{}
	type openerCell struct{ matchup, opener, key string }
	openerSeconds := map[openerCell][]int{}
	sidesByOpener := map[[2]string]int{}
	var dumpRows []dumpRow
	driftCurves := map[[2]string][]milestones.Curves{}
	lineSides := map[[2]string][]map[string]int{}
	result := milestones.ProRanges{Matchups: map[string]map[string]map[string]milestones.Range{}, OpenerGames: map[string]map[string]int{}}
	for _, jp := range joined {
		replayID, ordinal := library.SplitPlayerID(jp.PlayerID)
		r := byID[replayID]
		if r == nil || r.Duration < 300 {
			continue
		}
		matchup, opp, ok := milestones.Matchup(r, ordinal)
		if !ok {
			continue
		}
		sidesByMatchup[matchup]++
		if opener := milestones.Opener(r, ordinal); opener != "" {
			if result.OpenerGames[matchup] == nil {
				result.OpenerGames[matchup] = map[string]int{}
			}
			result.OpenerGames[matchup][opener]++
		}
		bases, oppBases := milestones.ExpansionSeconds(r, ordinal), milestones.ExpansionSeconds(r, opp)
		if dg := digests[replayID]; dg != nil && dg.Confidence() != engine.ConfidenceLow {
			byslot := engineExpansions(dg, r)
			bases, oppBases = byslot[int8(r.Players[ordinal].Slot)], byslot[int8(r.Players[opp].Slot)]
		}
		firsts := milestones.SeenFirsts(r, ordinal, digests[replayID])
		measured := milestones.MeasureSeen(r, ordinal, milestones.ByMatchup[matchup], bases, firsts)
		if dg := digests[replayID]; dg != nil && dg.Confidence() != engine.ConfidenceLow {
			c := milestones.DigestCurves(dg, int8(r.Players[ordinal].Slot))
			line := milestones.Line(r, ordinal, matchup)
			keys := []string{""}
			if line != "" {
				opener, _, _ := strings.Cut(line, "@")
				keys = append(keys, opener)
				if line != opener {
					keys = append(keys, line)
				}
			}
			for _, k := range keys {
				driftCurves[[2]string{matchup, k}] = append(driftCurves[[2]string{matchup, k}], c)
			}
		}
		if opener := milestones.Line(r, ordinal, matchup); opener != "" {
			sidesByOpener[[2]string{matchup, opener}]++
			side := map[string]int{}
			for key, t := range milestones.MeasureSeen(r, ordinal, milestones.ForOpener(matchup, opener), bases, firsts) {
				if t.Reached {
					c := openerCell{matchup, opener, key}
					openerSeconds[c] = append(openerSeconds[c], t.Second)
					side[key] = t.Second
				}
			}
			lineSides[[2]string{matchup, opener}] = append(lineSides[[2]string{matchup, opener}], side)
		}
		if *dump != "" {
			dumpRows = append(dumpRows, newDumpRow(r, ordinal, opp, matchup, measured, bases, oppBases, firsts))
		}
		side := map[string]int{}
		for key, t := range measured {
			if t.Reached {
				side[key] = t.Second
			}
		}
		lineSides[[2]string{matchup, ""}] = append(lineSides[[2]string{matchup, ""}], side)
		for key, t := range measured {
			if !t.Reached {
				continue
			}
			seconds[cell{matchup, key, milestones.VariantPooled}] = append(seconds[cell{matchup, key, milestones.VariantPooled}], t.Second)
			if t.Variant != "" {
				seconds[cell{matchup, key, t.Variant}] = append(seconds[cell{matchup, key, t.Variant}], t.Second)
			}
		}
	}
	for c, secs := range seconds {
		sort.Ints(secs)
		byKey := result.Matchups[c.matchup]
		if byKey == nil {
			byKey = map[string]map[string]milestones.Range{}
			result.Matchups[c.matchup] = byKey
		}
		if byKey[c.key] == nil {
			byKey[c.key] = map[string]milestones.Range{}
		}
		byKey[c.key][c.variant] = proRange(secs, sidesByMatchup[c.matchup])
	}
	result.Openers = map[string]map[string]map[string]milestones.Range{}
	for c, secs := range openerSeconds {
		sort.Ints(secs)
		if result.Openers[c.matchup] == nil {
			result.Openers[c.matchup] = map[string]map[string]milestones.Range{}
		}
		if result.Openers[c.matchup][c.opener] == nil {
			result.Openers[c.matchup][c.opener] = map[string]milestones.Range{}
		}
		result.Openers[c.matchup][c.opener][c.key] = proRange(secs, sidesByOpener[[2]string{c.matchup, c.opener}])
	}
	for _, n := range sidesByMatchup {
		result.Games += n
	}
	if len(driftCurves) > 0 {
		result.Drift = map[string]map[string]milestones.DriftBaseline{}
		for k, curves := range driftCurves {
			if len(curves) < milestones.MinRangeGames {
				continue
			}
			if result.Drift[k[0]] == nil {
				result.Drift[k[0]] = map[string]milestones.DriftBaseline{}
			}
			result.Drift[k[0]][k[1]] = milestones.NewDriftBaseline(curves)
		}
	}
	result.Reorders = map[string]map[string]map[string]map[string]milestones.Range{}
	for k, sides := range lineSides {
		reorders := milestones.NewReorders(sides)
		if len(reorders) == 0 {
			continue
		}
		if result.Reorders[k[0]] == nil {
			result.Reorders[k[0]] = map[string]map[string]map[string]milestones.Range{}
		}
		result.Reorders[k[0]][k[1]] = reorders
	}
	b, err := json.MarshalIndent(result, "", " ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s (%d pro sides)", *out, result.Games)
	if *dump != "" {
		writeDump(*dump, dumpRows)
	}
}

type dumpMilestone struct {
	Second     int    `json:"s"`
	Variant    string `json:"v,omitempty"`
	OppSecond  int    `json:"o,omitempty"`
	OppReached bool   `json:"or,omitempty"`
}

type dumpRow struct {
	File       string                   `json:"file"`
	Player     string                   `json:"player"`
	Opponent   string                   `json:"opponent"`
	Matchup    string                   `json:"matchup"`
	Duration   int                      `json:"duration"`
	Milestones map[string]dumpMilestone `json:"m"`
	OppReached map[string]int           `json:"opp"`
	BuildOrder []string                 `json:"bo"`
	Firsts     map[string]int           `json:"firsts"`
	Bases      []int                    `json:"bases"`
	OppBO      []string                 `json:"opp_bo"`
	OppFirsts  map[string]int           `json:"opp_firsts"`
	OppBases   []int                    `json:"opp_bases"`
	Line       string                   `json:"line,omitempty"`
	LineM      map[string]int           `json:"line_m,omitempty"`
}

func buildOrders(r *library.Replay, ordinal uint8) []string {
	var out []string
	for i := range r.Markers {
		m := &r.Markers[i]
		if m.Player != ordinal {
			continue
		}
		marker := markers.ByFeatureKey(library.Features.Name(m.Feature))
		if marker == nil || marker.Kind != markers.KindInitialBuildOrder {
			continue
		}
		label := marker.Name
		if resolved, ok := markers.DecodePayloadLabel(m.Payload); ok {
			label = resolved
		}
		out = append(out, marker.FeatureKey+"|"+label)
	}
	return out
}

func newDumpRow(r *library.Replay, ordinal, opp uint8, matchup string, measured map[string]milestones.Timing, bases, oppBases []int, firsts map[string]int) dumpRow {
	row := dumpRow{
		File: r.FileName(), Player: r.Players[ordinal].Name, Opponent: r.Players[opp].Name, Matchup: matchup,
		Duration: int(r.Duration), Milestones: map[string]dumpMilestone{}, OppReached: map[string]int{},
		BuildOrder: buildOrders(r, ordinal), Firsts: firsts, Bases: bases,
		OppBO: buildOrders(r, opp), OppFirsts: milestones.FirstSeconds(r, opp), OppBases: oppBases,
	}
	if line := milestones.Line(r, ordinal, matchup); line != "" {
		row.Line, row.LineM = line, map[string]int{}
		for key, t := range milestones.MeasureSeen(r, ordinal, milestones.ForOpener(matchup, line), bases, firsts) {
			if t.Reached {
				row.LineM[key] = t.Second
			}
		}
	}
	for _, m := range milestones.ByMatchup[matchup] {
		if sec, ok := milestones.OpponentTimingBases(r, opp, m, oppBases); ok {
			row.OppReached[m.Key] = sec
		}
		t := measured[m.Key]
		if !t.Reached {
			continue
		}
		dm := dumpMilestone{Second: t.Second, Variant: t.Variant}
		if sec, ok := row.OppReached[m.Key]; ok {
			dm.OppSecond, dm.OppReached = sec, true
		}
		row.Milestones[m.Key] = dm
	}
	return row
}

func writeDump(path string, rows []dumpRow) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("wrote %s (%d sides)", path, len(rows))
}

// engineExpansions is when each slot took each expansion by the engine, which sees the town halls the
// command stream's affordability filter wrongly drops, as the dashboard times them.
func engineExpansions(dg *engine.Digest, r *library.Replay) map[int8][]int {
	var players []moments.Player
	for _, p := range r.Players {
		players = append(players, moments.Player{Slot: int8(p.Slot), Human: p.IsHuman() && !p.IsObserver()})
	}
	return moments.Expansions(dg, moments.LayoutBases(r.Layout), players)
}

// engineDigests runs, or reads from the shared cache, the engine pass of every joined replay.
func engineDigests(bwdata, path, stagedDir string, joined []procorpus.JoinedPlayer, byID map[int64]*library.Replay) map[int64]*engine.Digest {
	data, err := engine.LoadData(bwdata)
	if err != nil {
		log.Fatalf("game data: %v", err)
	}
	cache, err := procorpus.OpenDigests(path, data)
	if err != nil {
		log.Fatalf("digests: %v", err)
	}
	defer cache.Close()
	files := map[int64]string{}
	for _, jp := range joined {
		if byID[jp.ReplayID] != nil {
			files[jp.ReplayID] = jp.FileName
		}
	}
	var (
		mu                   sync.Mutex
		out                  = map[int64]*engine.Digest{}
		done, cached, failed atomic.Int64
		wg                   sync.WaitGroup
	)
	work := make(chan int64)
	start := time.Now()
	for range max(1, runtime.NumCPU()-1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range work {
				b, err := iofacade.ReadFile(filepath.Join(stagedDir, files[id]))
				var dg *engine.Digest
				hit := false
				if err == nil {
					dg, hit, err = cache.Readable(b)
				}
				if hit {
					cached.Add(1)
				}
				if err != nil || dg == nil {
					failed.Add(1)
				} else {
					mu.Lock()
					out[id] = dg
					mu.Unlock()
				}
				if n := done.Add(1); n%200 == 0 {
					log.Printf("engine %d/%d (cached %d, failed %d) %s", n, len(files), cached.Load(), failed.Load(), time.Since(start).Round(time.Second))
				}
			}
		}()
	}
	for id := range files {
		work <- id
	}
	close(work)
	wg.Wait()
	log.Printf("engine done: %d replays, %d cached, %d failed, %d digests in cache", len(files), cached.Load(), failed.Load(), cache.Len())
	return out
}

func proRange(sorted []int, sides int) milestones.Range {
	return milestones.Range{
		N:     len(sorted),
		Reach: math.Round(float64(len(sorted))/float64(sides)*100) / 100,
		P:     [5]int{quantile(sorted, .1), quantile(sorted, .25), quantile(sorted, .5), quantile(sorted, .75), quantile(sorted, .9)},
	}
}

func quantile(sorted []int, q float64) int {
	pos := q * float64(len(sorted)-1)
	lo := int(pos)
	if lo+1 >= len(sorted) {
		return sorted[lo]
	}
	return sorted[lo] + int(math.Round((pos-float64(lo))*float64(sorted[lo+1]-sorted[lo])))
}

func loadCorpus(stagedDir string) (*library.Snapshot, func()) {
	if _, err := appdata.Dir(); err != nil {
		log.Fatal(err)
	}
	if err := iofacade.AllowDir(stagedDir); err != nil {
		log.Fatal(err)
	}
	lib := library.New(library.Options{})
	loader := load.New(lib, load.Options{Folder: stagedDir, Generation: 1, MaxReplays: -1})
	start := time.Now()
	if err := loader.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
	snapshot := lib.Snapshot()
	log.Printf("loaded %d replays in %s", snapshot.Len(), time.Since(start).Round(time.Second))
	return snapshot, lib.Close
}
