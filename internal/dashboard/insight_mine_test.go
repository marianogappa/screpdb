package dashboard

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/icza/screp/repparser"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
	"github.com/marianogappa/screpdb/internal/enginepass"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/compact"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/parser"
	"github.com/marianogappa/screpdb/internal/skill"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

// TestInsightMine measures every player insight with the dashboard's own rules on ladder games whose MMR is
// known, reading engine digests from the shared research cache (scripts/corpus-warm), so insights can be
// checked against MMR the way the Skill tab's metrics were. One JSON line per rated side.
//
//	INSIGHT_MINE_HARVEST=../screpharvest/tiers,../screpharvest/harvest,../screpharvest/harvest-2026-10 \
//	INSIGHT_MINE_OUT=/tmp/insights.jsonl SKILL_BWDATA=... go test ./internal/dashboard -run TestInsightMine -timeout 0
func TestInsightMine(t *testing.T) {
	harvest, out, bwdata := os.Getenv("INSIGHT_MINE_HARVEST"), os.Getenv("INSIGHT_MINE_OUT"), os.Getenv("SKILL_BWDATA")
	if harvest == "" || out == "" || bwdata == "" {
		t.Skip("set INSIGHT_MINE_HARVEST, INSIGHT_MINE_OUT and SKILL_BWDATA")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("INSIGHT_MINE_DIGESTS")
	if path == "" {
		path = procorpus.DefaultDigestsPath()
	}
	digests, err := procorpus.OpenDigests(path, data)
	if err != nil {
		t.Fatal(err)
	}
	defer digests.Close()
	model, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()

	rows := harvestRows(t, strings.Split(harvest, ","))
	var mu sync.Mutex
	ch := make(chan harvestRow)
	var wg sync.WaitGroup
	written := 0
	for range runtime.NumCPU() {
		wg.Go(func() {
			for row := range ch {
				lines := mineInsightGame(model, digests, row)
				mu.Lock()
				for _, l := range lines {
					b, _ := json.Marshal(l)
					w.Write(append(b, '\n'))
					written++
				}
				mu.Unlock()
			}
		})
	}
	for _, r := range rows {
		ch <- r
	}
	close(ch)
	wg.Wait()
	t.Logf("%d games, %d sides", len(rows), written)
}

type harvestRow struct {
	procorpus.HarvestRow
	path string
}

func harvestRows(t *testing.T, dirs []string) []harvestRow {
	seen := map[string]bool{}
	var out []harvestRow
	for _, dir := range dirs {
		f, err := os.Open(filepath.Join(dir, "replays.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		s := bufio.NewScanner(f)
		s.Buffer(make([]byte, 1<<20), 1<<20)
		for s.Scan() {
			var row struct {
				procorpus.HarvestRow
				File string `json:"file"`
			}
			if json.Unmarshal(s.Bytes(), &row) != nil || seen[row.MatchID] || row.File == "" || row.MMR <= 0 || row.OppMMR <= 0 {
				continue
			}
			seen[row.MatchID] = true
			out = append(out, harvestRow{row.HarvestRow, filepath.Join(dir, row.File)})
		}
		f.Close()
	}
	return out
}

type minedSide struct {
	Match    string             `json:"match"`
	MMR      int                `json:"mmr"`
	OppMMR   int                `json:"opp_mmr"`
	Race     string             `json:"race"`
	OppRace  string             `json:"opp_race"`
	Won      *bool              `json:"won,omitempty"`
	Duration int                `json:"duration"`
	Map      string             `json:"map"`
	Combined *float64           `json:"combined,omitempty"`
	Values   map[string]float64 `json:"values"`
	// Rules is each tiered insight rule's position on the tier axis (1 = Intermediate bar, 2 = Advanced bar).
	Rules     map[string]float64 `json:"rules"`
	Engine    map[string]float64 `json:"engine"`
	OppOpener string             `json:"opp_opener,omitempty"`
	Player    int64              `json:"player"`
	MapKind   string             `json:"map_kind"`
	// Series are per-minute values at the end of each minute the player was in the game.
	Series map[string][]float64 `json:"series"`
	Opener string               `json:"opener,omitempty"`
	// Features are first-start seconds (t_), buildings alive (n<min>_) and army value shares (c<min>_).
	Features map[string]float64 `json:"features"`
}

// harvestedSide is the ordinal of the harvested account: by name, else by race; -1 when a mirror leaves it unknown.
func harvestedSide(rec *library.Replay, humans []int, row harvestRow) int {
	for i, ord := range humans {
		other := humans[1-i]
		switch name := rec.Players[ord].Name; {
		case row.Toon != "" && strings.EqualFold(name, row.Toon):
			return ord
		case row.OppToon != "" && strings.EqualFold(name, row.OppToon):
			return other
		}
	}
	if row.Race == row.OppRace {
		return -1
	}
	for _, ord := range humans {
		if skillRace(rec.Players[ord].Race) == row.Race {
			return ord
		}
	}
	return -1
}

func mineInsightGame(model *skill.Model, digests *procorpus.Digests, row harvestRow) []minedSide {
	b, err := os.ReadFile(row.path)
	if err != nil || !digests.Has(b) {
		return nil
	}
	d, _, err := digests.Pass(b)
	if err != nil {
		return nil
	}
	replay := parser.CreateReplayFromFileInfo(row.path, filepath.Base(row.path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(row.path, replay, parser.Options{})
	if err != nil {
		return nil
	}
	rec, err := compact.FromReplayData(parsed, compact.FileMeta{Path: row.path, Size: int64(len(b))})
	if err != nil {
		return nil
	}
	rec.EngineData = enginepass.Summarize(d, moments.LayoutBases(rec.Layout), rec.MapKind == library.MapKindMoney)
	rated := rateGame(model, rec)
	habits := recallHabits(row.path, rec)
	var humans []int
	for i := range rec.Players {
		if p := &rec.Players[i]; p.IsHuman() && !p.IsObserver() {
			humans = append(humans, i)
		}
	}
	if len(humans) != 2 {
		return nil
	}
	harvested := harvestedSide(rec, humans, row)
	if harvested < 0 {
		return nil
	}
	var out []minedSide
	for _, ord := range humans {
		p := &rec.Players[ord]
		rp, ok := rated.players[ord]
		if !ok {
			continue
		}
		opp := humans[0]
		if opp == ord {
			opp = humans[1]
		}
		mmr, oppMMR, player := row.MMR, row.OppMMR, row.AuroraID
		if ord != harvested {
			mmr, oppMMR, player = row.OppMMR, row.MMR, row.OppAuroraID
		}
		s := minedSide{Match: row.MatchID, MMR: mmr, OppMMR: oppMMR, Race: rp.race, OppRace: skillRace(rec.Players[opp].Race),
			Duration: int(rec.Duration), Map: library.Strings.Name(rec.Map), Values: rp.values, Rules: map[string]float64{}, Engine: map[string]float64{},
			Opener: openerOf(rec, ord), OppOpener: openerOf(rec, opp), Player: player, MapKind: rec.MapKind.String(),
			Series: minuteSeries(d, int8(p.Slot)), Features: variantFeatures(d, int8(p.Slot))}
		switch p.PlayerOutcome() {
		case models.OutcomeWon:
			won := true
			s.Won = &won
		case models.OutcomeLost:
			won := false
			s.Won = &won
		}
		if rp.result.Combined != nil {
			c := rp.result.Combined.Position
			s.Combined = &c
		}
		if h, ok := habits[p.ReplayPlayerID]; ok {
			s.Values["army_groups"] = float64(h.ArmyGroups)
		}
		for i := range rec.EngineData.Players {
			e := &rec.EngineData.Players[i]
			if e.Slot != p.Slot {
				continue
			}
			s.Engine["seconds"] = float64(e.Seconds)
			s.Engine["float_seconds"] = float64(e.FloatSeconds)
			if e.MutaArrivalKnown {
				s.Engine["turrets_at_muta"] = float64(e.TurretsAtMutaArrival)
				s.Engine["workers_lost_to_mutas"] = float64(e.WorkersLostToMutas)
				if e.TurretLeadOnMutas != library.NoTurretLead {
					s.Engine["turret_lead_on_mutas"] = float64(e.TurretLeadOnMutas)
				}
			}
		}
		out = append(out, s)
	}
	return out
}

// TestOpenerMine records every harvest game's openers and result per side with the fast pass only, keyed by
// account, to test whether a player's weak spot against one opener holds up in their other games.
func TestOpenerMine(t *testing.T) {
	harvest, out := os.Getenv("INSIGHT_MINE_HARVEST"), os.Getenv("OPENER_MINE_OUT")
	if harvest == "" || out == "" {
		t.Skip("set INSIGHT_MINE_HARVEST and OPENER_MINE_OUT")
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	var rows []harvestRow
	seen := map[string]bool{}
	for _, dir := range strings.Split(harvest, ",") {
		in, err := os.Open(filepath.Join(dir, "replays.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		s := bufio.NewScanner(in)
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
			rows = append(rows, harvestRow{row.HarvestRow, filepath.Join(dir, row.File)})
		}
		in.Close()
	}
	var mu sync.Mutex
	ch := make(chan harvestRow)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for row := range ch {
				rec, err := fastRecord(row.path)
				if err != nil {
					continue
				}
				var humans []int
				for i := range rec.Players {
					if p := &rec.Players[i]; p.IsHuman() && !p.IsObserver() {
						humans = append(humans, i)
					}
				}
				if len(humans) != 2 {
					continue
				}
				me := harvestedSide(rec, humans, row)
				if me < 0 {
					continue
				}
				opp := humans[0]
				if opp == me {
					opp = humans[1]
				}
				outcome := rec.Players[me].PlayerOutcome()
				if outcome != models.OutcomeWon && outcome != models.OutcomeLost {
					continue
				}
				line := map[string]any{"match": row.MatchID, "player": row.AuroraID, "ts": row.Timestamp, "mmr": row.MMR, "opp_mmr": row.OppMMR,
					"matchup": skillRace(rec.Players[me].Race) + "v" + skillRace(rec.Players[opp].Race), "won": outcome == models.OutcomeWon,
					"opener": openerOf(rec, me), "opp_opener": openerOf(rec, opp), "duration": int(rec.Duration)}
				b, _ := json.Marshal(line)
				mu.Lock()
				w.Write(append(b, '\n'))
				mu.Unlock()
			}
		})
	}
	for _, r := range rows {
		ch <- r
	}
	close(ch)
	wg.Wait()
}

func fastRecord(path string) (*library.Replay, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	replay := parser.CreateReplayFromFileInfo(path, filepath.Base(path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(path, replay, parser.Options{})
	if err != nil {
		return nil, err
	}
	return compact.FromReplayData(parsed, compact.FileMeta{Path: path, Size: int64(len(b))})
}

var unitKeys = map[uint16]string{
	0: "marine", 1: "ghost", 2: "vulture", 3: "goliath", 5: "tank", 30: "tank", 8: "wraith", 9: "vessel", 11: "dropship", 12: "bc", 32: "firebat", 34: "medic", 58: "valkyrie",
	37: "zergling", 38: "hydra", 39: "ultra", 43: "muta", 44: "guardian", 45: "queen", 46: "defiler", 47: "scourge", 62: "devourer", 103: "lurker",
	60: "corsair", 61: "dt", 63: "darchon", 65: "zealot", 66: "dragoon", 67: "ht", 68: "archon", 69: "shuttle", 70: "scout", 71: "arbiter", 72: "carrier", 83: "reaver", 84: "observer",
}

var buildingKeys = map[uint16]string{
	106: "townhall", 154: "townhall", 131: "townhall", 110: "gas", 149: "gas", 157: "gas",
	111: "barracks", 112: "academy", 113: "factory", 114: "starport", 116: "science_facility", 120: "machine_shop", 122: "ebay", 123: "armory", 125: "bunker", 124: "turret",
	132: "lair", 133: "hive", 134: "nydus", 135: "hydra_den", 136: "defiler_mound", 138: "queens_nest", 139: "evo", 140: "ultra_cavern", 141: "spire", 142: "pool", 146: "sunken", 144: "spore",
	155: "robo", 159: "observatory", 160: "gateway", 162: "cannon", 163: "citadel", 164: "core", 165: "archives", 166: "forge", 167: "stargate", 169: "fleet_beacon", 170: "tribunal", 171: "support_bay",
}

var researchKeys = map[[2]int]string{
	{0, 3}: "spider_mines", {0, 5}: "siege", {0, 0}: "stim", {0, 32}: "lurker_aspect", {0, 19}: "storm",
	{1, 17}: "vulture_speed", {1, 27}: "ling_speed", {1, 33}: "goon_range", {1, 34}: "zealot_speed",
}

var countedBuildings = []string{"townhall", "barracks", "factory", "starport", "gateway", "robo", "stargate", "gas"}

// variantFeatures describe how a player played a game, for segmenting games into variants: when each building,
// tech unit and research first started (the nth for town halls, gas and production), how many of each production
// building were alive at 5, 8 and 12 minutes, and the army's value share per unit type at 8 and 12 minutes.
func variantFeatures(d *engine.Digest, slot int8) map[string]float64 {
	const minute = 24 * 60
	out := map[string]float64{}
	nth := map[string]int{}
	type entry struct {
		typ   uint16
		frame int32
	}
	history := map[uint32][]entry{}
	for _, in := range d.Initial {
		if in.Owner == slot {
			history[in.Unit] = append(history[in.Unit], entry{in.Type, 0})
		}
	}
	for _, pr := range d.Productions {
		if pr.Owner != slot || pr.Cancel != engine.NoFrame {
			continue
		}
		key := unitKeys[pr.Type]
		if key == "" {
			key = buildingKeys[pr.Type]
		}
		if key != "" {
			nth[key]++
			n := nth[key]
			name := "t_" + key
			if n > 1 {
				name = fmt.Sprintf("t%d_%s", n, key)
			}
			if _, seen := out[name]; !seen && n <= 3 {
				out[name] = float64(pr.Start) / 24
			}
		}
		if pr.Complete != engine.NoFrame {
			history[pr.Unit] = append(history[pr.Unit], entry{pr.Type, pr.Complete})
		}
	}
	for _, r := range d.Research {
		if r.Owner != slot || r.Cancel != engine.NoFrame {
			continue
		}
		kind := 0
		if r.Upgrade {
			kind = 1
		}
		if key := researchKeys[[2]int{kind, int(r.ID)}]; key != "" {
			if _, seen := out["r_"+key]; !seen {
				out["r_"+key] = float64(r.Start) / 24
			}
		}
	}
	died := map[uint32]int32{}
	for _, de := range d.Deaths {
		if de.Owner == slot {
			died[de.Unit] = de.Frame
		}
	}
	typeAt := func(h []entry, at int32) (uint16, bool) {
		var t uint16
		ok := false
		for _, e := range h {
			if e.frame <= at {
				t, ok = e.typ, true
			}
		}
		return t, ok
	}
	for _, m := range []int32{5, 8, 12} {
		at := m * minute
		if d.EndFrame < at {
			continue
		}
		counts := map[string]float64{}
		army := map[string]float64{}
		total := 0.0
		for id, h := range history {
			if f, dead := died[id]; dead && f <= at {
				continue
			}
			t, ok := typeAt(h, at)
			if !ok {
				continue
			}
			if t == 132 || t == 133 {
				counts["townhall"]++
			}
			if k := buildingKeys[t]; k != "" {
				counts[k]++
			}
			if k := unitKeys[t]; k != "" {
				v := float64(engine.CostOf(t).Value())
				army[k] += v
				total += v
			}
		}
		for _, k := range countedBuildings {
			out[fmt.Sprintf("n%d_%s", m, k)] = counts[k]
		}
		if m == 5 {
			continue
		}
		out[fmt.Sprintf("army%d", m)] = total
		for k, v := range army {
			if total > 0 {
				out[fmt.Sprintf("c%d_%s", m, k)] = v / total
			}
		}
	}
	return out
}

// folderSide is one human player's game from any replay folder: no MMR, every game format.
type folderSide struct {
	File     string               `json:"file"`
	Name     string               `json:"name"`
	Race     string               `json:"race"`
	OppRaces string               `json:"opp_races"`
	Format   string               `json:"format"`
	Map      string               `json:"map"`
	MapKind  string               `json:"map_kind"`
	Date     string               `json:"date"`
	Duration int                  `json:"duration"`
	Won      *bool                `json:"won,omitempty"`
	Combined *float64             `json:"combined,omitempty"`
	Values   map[string]float64   `json:"values"`
	Series   map[string][]float64 `json:"series"`
	Features map[string]float64   `json:"features"`
}

// TestFolderMine writes a folderSide per rated human player for every replay under FOLDER_MINE_DIRS, running the
// engine for games missing from the digest cache.
func TestFolderMine(t *testing.T) {
	dirs, out, bwdata := os.Getenv("FOLDER_MINE_DIRS"), os.Getenv("FOLDER_MINE_OUT"), os.Getenv("SKILL_BWDATA")
	if dirs == "" || out == "" || bwdata == "" {
		t.Skip("set FOLDER_MINE_DIRS, FOLDER_MINE_OUT and SKILL_BWDATA")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	digests, err := procorpus.OpenDigests(os.Getenv("INSIGHT_MINE_DIGESTS"), data)
	if err != nil {
		t.Fatal(err)
	}
	defer digests.Close()
	model, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, dir := range strings.Split(dirs, ",") {
		filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.EqualFold(filepath.Ext(p), ".rep") {
				paths = append(paths, p)
			}
			return nil
		})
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
	written := 0
	for range runtime.NumCPU() {
		wg.Go(func() {
			for p := range ch {
				lines := mineFolderGame(model, digests, p)
				mu.Lock()
				for _, l := range lines {
					b, _ := json.Marshal(l)
					w.Write(append(b, '\n'))
					written++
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
	t.Logf("%d files, %d sides", len(paths), written)
}

func mineFolderGame(model *skill.Model, digests *procorpus.Digests, path string) []folderSide {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	replay := parser.CreateReplayFromFileInfo(path, filepath.Base(path), int64(len(b)), "")
	parsed, err := parser.ParseReplayWithOptions(path, replay, parser.Options{})
	if err != nil {
		return nil
	}
	rec, err := compact.FromReplayData(parsed, compact.FileMeta{Path: path, Size: int64(len(b))})
	if err != nil || rec.MapKind == library.MapKindUseMapSettings || int(rec.Duration) < skill.MinGameSeconds {
		return nil
	}
	d, _, err := digests.Pass(b)
	if err != nil || d == nil {
		return nil
	}
	rec.EngineData = enginepass.Summarize(d, moments.LayoutBases(rec.Layout), rec.MapKind == library.MapKindMoney)
	rated := rateGame(model, rec)
	format := gameFormat(rec)
	var out []folderSide
	for ord := range rec.Players {
		p := &rec.Players[ord]
		rp, ok := rated.players[ord]
		if !ok || !p.IsHuman() || p.IsObserver() {
			continue
		}
		var opp []string
		for i := range rec.Players {
			if q := &rec.Players[i]; !q.IsObserver() && q.Team != p.Team {
				opp = append(opp, skillRace(q.Race))
			}
		}
		sort.Strings(opp)
		s := folderSide{File: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), Name: p.Name, Race: rp.race, OppRaces: strings.Join(opp, ""),
			Format: format, Map: library.Strings.Name(rec.Map), MapKind: rec.MapKind.String(), Date: rec.Date.UTC().Format(time.RFC3339),
			Duration: int(rec.Duration), Values: rp.values, Series: minuteSeries(d, int8(p.Slot)), Features: variantFeatures(d, int8(p.Slot))}
		switch p.PlayerOutcome() {
		case models.OutcomeWon:
			won := true
			s.Won = &won
		case models.OutcomeLost:
			won := false
			s.Won = &won
		}
		if rp.result.Combined != nil {
			c := rp.result.Combined.Position
			s.Combined = &c
		}
		out = append(out, s)
	}
	return out
}

func recallHabits(path string, rec *library.Replay) map[byte]skill.RecallHabits {
	rep, err := repparser.ParseFileConfig(path, repparser.Config{Commands: true})
	if err != nil || rep.Commands == nil {
		return nil
	}
	return skill.RecallHabitsOf(rep.Commands.Cmds, int32(rep.Header.Frames))
}

func openerOf(r *library.Replay, player int) string {
	for _, m := range r.Markers {
		name := library.Features.Name(m.Feature)
		if int(m.Player) == player && strings.HasPrefix(name, "bo_") && !catchAllOpener(name) {
			return name
		}
	}
	return ""
}

func catchAllOpener(key string) bool {
	return strings.HasSuffix(key, "_other") || strings.Contains(key, "fuzzy") || strings.Contains(key, "unresolved")
}
