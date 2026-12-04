// Command vision-spike measures, for Carrier PvT and hydra bust ZvP games, when the defender first had the
// threat in vision, when they first clicked it, and when they reacted. Dev-only research tooling.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"context"
	"slices"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"

	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/repparser"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/scripts/procorpus"
	"github.com/marianogappa/screpsim"
)

const (
	goliath      = 3
	scv          = 7
	hydra        = 38
	carrier      = 72
	corsair      = 60
	overlord     = 42
	legSpeed     = 34
	eightMinutes = 11429
	interceptor  = 73
	armory       = 123
	hydraDen     = 135
	lair         = 132
	nexus        = 154
	cannon       = 162
	forge        = 166
	stargate     = 167
	fleetBeacon  = 169
	fps          = 23.81
	visTickEvery = 8
)

type game struct {
	path        string
	mmr, oppMMR int
	mmrByRace   map[string]int
}

type prod struct {
	Type      uint16
	Unit      uint32
	Start     int32
	X, Y      int32
	Cancelled bool
}

type candidate struct {
	Scenario   string           `json:"scenario"`
	Path       string           `json:"path"`
	MinMMR     int              `json:"min_mmr"`
	Threat     int8             `json:"threat_slot"`
	Defender   int8             `json:"defender_slot"`
	Transition int32            `json:"transition_frame"`
	EndFrame   int32            `json:"end_frame"`
	Loser      int8             `json:"loser_slot"`
	LoserFrame int32            `json:"loser_frame"`
	DefProd    []prod           `json:"defender_prod"`
	ThreatProd []prod           `json:"threat_prod"`
	FirstVis   map[string]int32 `json:"first_vis,omitempty"`
	FirstClick map[string]int32 `json:"first_click,omitempty"`
	VisErr     string           `json:"vis_err,omitempty"`
	UnitVis    map[uint32]int32 `json:"unit_vis,omitempty"`
	UnitClick  map[uint32]int32 `json:"unit_click,omitempty"`
	DefSupply  [][3]int32       `json:"defender_supply,omitempty"`
	DefDeaths  [][3]int32       `json:"defender_deaths,omitempty"`
	ThreatUpg  [][3]int32       `json:"threat_upgrades,omitempty"`
	MMR        map[string]int   `json:"mmr,omitempty"`
	Followup   *followup        `json:"followup,omitempty"`
}

type followup struct {
	Sighting        int32   `json:"sighting"`
	FirstGoliath    int32   `json:"first_goliath_after"`
	GoliathsBefore  int     `json:"goliaths_60s_before"`
	Charge          int32   `json:"charge"`
	AttackingAtSeen bool    `json:"attacking_at_sighting"`
	SupplyDiff      float64 `json:"supply_diff_at_sighting"`
	ProtossBases    int     `json:"protoss_bases_at_sighting"`
	TerranBases     int     `json:"terran_bases_at_sighting"`
	ChargeTrace     []int32 `json:"charge_trace,omitempty"`
}

func sec(f int32) float64 { return float64(f) / fps }

func main() {
	harvest := flag.String("harvest", "", "screpharvest dirs, comma separated")
	bwdata := flag.String("bwdata", "", "extracted StarCraft data dir")
	perScenario := flag.Int("n", 50, "games per scenario for the vision pass")
	out := flag.String("out", "vision.jsonl", "output jsonl")
	workers := flag.Int("workers", 6, "parallel vision passes")
	only := flag.String("only", "", "run only this scenario")
	flag.Parse()

	data, err := engine.LoadData(*bwdata)
	if err != nil {
		log.Fatal(err)
	}
	games := readGames(strings.Split(*harvest, ","))
	log.Printf("%d games", len(games))

	hits := prescreenAll(games, *workers)
	byScenario := map[string][]game{}
	for i, sc := range hits {
		if sc != "" && (*only == "" || sc == *only) {
			byScenario[sc] = append(byScenario[sc], games[i])
		}
	}
	rng := rand.New(rand.NewSource(7))
	var sample []game
	var sampleScenario []string
	for sc, gs := range byScenario {
		log.Printf("prescreen %s: %d games", sc, len(gs))
		rng.Shuffle(len(gs), func(i, j int) { gs[i], gs[j] = gs[j], gs[i] })
		for _, g := range gs[:min(len(gs), *perScenario)] {
			sample = append(sample, g)
			sampleScenario = append(sampleScenario, sc)
		}
	}

	results := make([][]candidate, len(sample))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = runGame(sample[i], sampleScenario[i], data)
			}
		}()
	}
	for i := range sample {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	n := 0
	for _, cs := range results {
		for _, c := range cs {
			if err := enc.Encode(c); err != nil {
				log.Fatal(err)
			}
			n++
		}
	}
	log.Printf("wrote %d confirmed candidates from %d engine runs to %s", n, len(sample), *out)
}

func runGame(g game, scenario string, data *engine.Data) []candidate {
	b, err := os.ReadFile(g.path)
	if err != nil {
		return nil
	}
	dg, err := engine.Pass(context.Background(), b, data)
	if err != nil {
		log.Printf("%s: %v", g.path, err)
		return nil
	}
	var out []candidate
	for _, c := range classify(dg) {
		if c.Scenario != scenario {
			continue
		}
		c.Path, c.MinMMR, c.MMR = g.path, min(g.mmr, g.oppMMR), g.mmrByRace
		visionPass(&c, b, data)
		if c.Scenario == "carrier_pvt" {
			c.Followup = carrierFollowup(&c, dg)
		}
		out = append(out, c)
	}
	return out
}

func prescreenAll(games []game, workers int) []string {
	hits := make([]string, len(games))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				hits[i] = prescreen(games[i].path)
			}
		}()
	}
	for i := range games {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return hits
}

func prescreen(path string) string {
	r, err := repparser.ParseFileSections(path, true, false)
	if err != nil || r.Commands == nil || len(r.Header.Players) != 2 {
		return ""
	}
	race := map[byte]string{}
	for _, p := range r.Header.Players {
		if p.Race != nil {
			race[p.ID] = p.Race.Name
		}
	}
	var fleetBeacons, carriers, hydras, stargates, corsairs int
	den := -1
	for _, c := range r.Commands.Cmds {
		b := c.BaseCmd()
		var unitID uint16
		switch c := c.(type) {
		case *repcmd.BuildCmd:
			if c.Unit != nil {
				unitID = c.Unit.ID
			}
		case *repcmd.TrainCmd:
			if c.Unit != nil {
				unitID = c.Unit.ID
			}
		default:
			continue
		}
		switch {
		case unitID == fleetBeacon && race[b.PlayerID] == "Protoss":
			fleetBeacons++
		case unitID == carrier && race[b.PlayerID] == "Protoss":
			carriers++
		case unitID == stargate && race[b.PlayerID] == "Protoss" && int(b.Frame) < eightMinutes:
			stargates++
		case unitID == corsair && race[b.PlayerID] == "Protoss":
			corsairs++
		case unitID == hydraDen && race[b.PlayerID] == "Zerg" && den < 0:
			den = int(b.Frame)
		case unitID == hydra && race[b.PlayerID] == "Zerg" && int(b.Frame) < 11429:
			hydras++
		}
	}
	var races []string
	for _, v := range race {
		races = append(races, v)
	}
	slices.Sort(races)
	mu := strings.Join(races, "")
	switch {
	case mu == "ProtossTerran" && fleetBeacons > 0 && carriers >= 2:
		return "carrier_pvt"
	case mu == "ProtossZerg" && stargates >= 2 && corsairs >= 4:
		return "double_stargate_zvp"
	case mu == "ProtossZerg" && den >= 0 && den <= 7857 && hydras >= 3:
		return "hydra_bust_zvp"
	}
	return ""
}

func readGames(dirs []string) []game {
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
			if row.MMR <= 0 || row.OppMMR <= 0 || row.Duration < 300 {
				continue
			}
			out = append(out, game{path: filepath.Join(dir, row.File), mmr: row.MMR, oppMMR: row.OppMMR, mmrByRace: map[string]int{row.Race: row.MMR, row.OppRace: row.OppMMR}})
		}
		f.Close()
	}
	return out
}

func prodsOf(dg *engine.Digest, owner int8) []prod {
	var ps []prod
	for _, p := range dg.Productions {
		if p.Owner == owner && p.Type != scv {
			ps = append(ps, prod{Type: p.Type, Unit: p.Unit, Start: p.Start, X: p.X, Y: p.Y, Cancelled: p.Cancel != engine.NoFrame})
		}
	}
	return ps
}

func firstStart(ps []prod, t uint16) int32 {
	for _, p := range ps {
		if p.Type == t && !p.Cancelled {
			return p.Start
		}
	}
	return -1
}

func countBy(ps []prod, t uint16, before int32) int {
	n := 0
	for _, p := range ps {
		if p.Type == t && !p.Cancelled && p.Start <= before {
			n++
		}
	}
	return n
}

func classify(dg *engine.Digest) []candidate {
	if len(dg.Players) != 2 {
		return nil
	}
	loser, loserFrame := int8(-1), int32(-1)
	for _, o := range dg.Outcomes {
		if o.Kind != engine.OutcomeWon {
			loser, loserFrame = o.Owner, o.Frame
			break
		}
	}
	var out []candidate
	for i, a := range dg.Players {
		d := dg.Players[1-i]
		ap, dp := prodsOf(dg, a.Slot), prodsOf(dg, d.Slot)
		base := candidate{Threat: a.Slot, Defender: d.Slot, EndFrame: dg.EndFrame, Loser: loser, LoserFrame: loserFrame, DefProd: dp, ThreatProd: ap}
		switch {
		case openbw.Race(a.Race) == openbw.RaceProtoss && openbw.Race(d.Race) == openbw.RaceTerran:
			fb := firstStart(ap, fleetBeacon)
			if fb < 0 || countBy(ap, carrier, dg.EndFrame) < 2 {
				continue
			}
			base.Scenario, base.Transition = "carrier_pvt", fb
			out = append(out, base)
		case openbw.Race(a.Race) == openbw.RaceZerg && openbw.Race(d.Race) == openbw.RaceProtoss:
			den := firstStart(ap, hydraDen)
			l := firstStart(ap, lair)
			eightMin := int32(11429)
			if den < 0 || den > int32(7857) || (l >= 0 && l < den) || countBy(ap, hydra, eightMin) < 6 {
				continue
			}
			base.Scenario, base.Transition = "hydra_bust_zvp", den
			out = append(out, base)
		case openbw.Race(a.Race) == openbw.RaceProtoss && openbw.Race(d.Race) == openbw.RaceZerg:
			var gates []prod
			for _, p := range ap {
				if p.Type == stargate && !p.Cancelled {
					gates = append(gates, p)
				}
			}
			if len(gates) < 2 || gates[1].Start > eightMinutes || countBy(ap, corsair, dg.EndFrame) < 4 {
				continue
			}
			base.Scenario, base.Transition = "double_stargate_zvp", gates[1].Start
			for _, e := range dg.Economy {
				if e.Owner == d.Slot {
					base.DefSupply = append(base.DefSupply, [3]int32{e.Frame, e.SupplyUsed, e.SupplyMax})
				}
			}
			for _, x := range dg.Deaths {
				if x.Owner == d.Slot && x.Type == overlord {
					base.DefDeaths = append(base.DefDeaths, [3]int32{x.Frame, int32(x.Type), int32(x.KillerType)})
				}
			}
			for _, r := range dg.Research {
				if r.Owner == a.Slot && r.Upgrade && r.Cancel == engine.NoFrame {
					base.ThreatUpg = append(base.ThreatUpg, [3]int32{int32(r.ID), r.Start, r.Complete})
				}
			}
			out = append(out, base)
		}
	}
	return out
}

func threatTypes(scenario string) map[uint16]string {
	if scenario == "carrier_pvt" {
		return map[uint16]string{stargate: "stargate", fleetBeacon: "fleet_beacon", carrier: "carrier", interceptor: "interceptor"}
	}
	if scenario == "double_stargate_zvp" {
		return map[uint16]string{stargate: "stargate", corsair: "corsair"}
	}
	return map[uint16]string{hydraDen: "hydra_den", hydra: "hydralisk"}
}

func visionPass(c *candidate, b []byte, data *engine.Data) {
	g, err := screpsim.Open(b, screpsim.Options{Engine: openbw.Options{
		Data:      data,
		Kinds:     openbw.KindCommandResult | openbw.KindTick,
		TickEvery: visTickEvery,
		Engine:    &openbw.EngineOptions{},
	}})
	if err != nil {
		c.VisErr = err.Error()
		return
	}
	types := threatTypes(c.Scenario)
	c.FirstVis, c.FirstClick = map[string]int32{}, map[string]int32{}
	c.UnitVis, c.UnitClick = map[uint32]int32{}, map[uint32]int32{}
	e := g.Engine()
	raw := e.Engine()
	bit := int32(1) << c.Defender
	visibleLastTick := map[openbw.UnitID]bool{}
	visibleNow := map[openbw.UnitID]bool{}
	for ev := range g.Events() {
		switch ev := ev.(type) {
		case *openbw.Tick:
			for u := range e.Units() {
				name, ok := types[uint16(u.Type)]
				if !ok || u.Owner != c.Threat || u.Dying {
					continue
				}
				_, typeDone := c.FirstVis[name]
				_, unitDone := c.UnitVis[uint32(u.ID)]
				perUnit := u.Type == stargate
				if typeDone && (!perUnit || unitDone) {
					continue
				}
				bu := raw.UnitByID(bwgame.NewUnitID(uint(u.ID.Index()), u.ID.Generation()))
				if bu == nil || bu.Sprite == nil || bu.StatusFlags&bwgame.UnitStatusFlagLoaded != 0 || bu.Sprite.Flags&bwgame.SpriteFlagHidden != 0 || bu.Sprite.VisibilityFlags == -1 {
					continue
				}
				if bu.Sprite.VisibilityFlags&bit == 0 {
					continue
				}
				visibleNow[u.ID] = true
				if visibleLastTick[u.ID] {
					if !typeDone {
						c.FirstVis[name] = ev.Frame - visTickEvery
					}
					if perUnit && !unitDone {
						c.UnitVis[uint32(u.ID)] = ev.Frame - visTickEvery
					}
				}
			}
			visibleLastTick, visibleNow = visibleNow, visibleLastTick
			clear(visibleNow)
		case *screpsim.CommandResult:
			if ev.Owner != c.Defender {
				continue
			}
			for _, id := range ev.Selection {
				u, ok := e.Unit(id)
				if !ok || u.Owner != c.Threat {
					continue
				}
				name := types[uint16(u.Type)]
				if name == "" {
					name = "other_enemy"
				}
				if _, done := c.FirstClick[name]; !done {
					c.FirstClick[name] = ev.Frame
				}
				if _, done := c.UnitClick[uint32(id)]; !done && u.Type == stargate {
					c.UnitClick[uint32(id)] = ev.Frame
				}
			}
		}
	}
	if err := g.Err(); err != nil {
		c.VisErr = err.Error()
	}
}

const (
	commandCenter = 106
	chargeRadius  = 800
)

var terranCombat = map[uint16]bool{0: true, 1: true, 2: true, 3: true, 5: true, 30: true, 8: true, 9: true, 12: true, 58: true}

type townHall struct {
	owner      int8
	x, y       int32
	born, died int32
}

func townHalls(dg *engine.Digest) []townHall {
	died := map[uint32]int32{}
	for _, d := range dg.Deaths {
		died[d.Unit] = d.Frame
	}
	var hs []townHall
	add := func(unit uint32, owner int8, x, y, born int32) {
		h := townHall{owner: owner, x: x, y: y, born: born, died: 1 << 30}
		if f, ok := died[unit]; ok {
			h.died = f
		}
		hs = append(hs, h)
	}
	for _, u := range dg.Initial {
		if u.Type == nexus || u.Type == commandCenter {
			add(u.Unit, u.Owner, u.X, u.Y, 0)
		}
	}
	for _, p := range dg.Productions {
		if (p.Type == nexus || p.Type == commandCenter) && p.Cancel == engine.NoFrame && p.Complete != engine.NoFrame {
			add(p.Unit, p.Owner, p.X, p.Y, p.Complete)
		}
	}
	return hs
}

func alive(hs []townHall, owner int8, f int32) []townHall {
	var out []townHall
	for _, h := range hs {
		if h.owner == owner && h.born <= f && f < h.died {
			out = append(out, h)
		}
	}
	return out
}

func attackingShare(dg *engine.Digest, snap engine.ArmySnapshot, terran int8, protossBases []townHall) (int, int) {
	total, near := 0, 0
	for _, u := range snap.Units {
		if u.Owner != terran || !terranCombat[u.Type] {
			continue
		}
		total++
		x, y := u.X*engine.ArmyCellPixels, u.Y*engine.ArmyCellPixels
		for _, h := range protossBases {
			dx, dy := float64(x-h.x), float64(y-h.y)
			if dx*dx+dy*dy <= chargeRadius*chargeRadius {
				near++
				break
			}
		}
	}
	return near, total
}

func isCharge(near, total int) bool { return near >= 6 && near*2 >= total }

func carrierFollowup(c *candidate, dg *engine.Digest) *followup {
	seen := int32(-1)
	for _, f := range c.FirstVis {
		if seen < 0 || f < seen {
			seen = f
		}
	}
	if seen < 0 {
		return nil
	}
	fu := &followup{Sighting: seen, FirstGoliath: -1, Charge: -1}
	for _, p := range c.DefProd {
		if p.Type != goliath || p.Cancelled {
			continue
		}
		if p.Start >= seen && (fu.FirstGoliath < 0 || p.Start < fu.FirstGoliath) {
			fu.FirstGoliath = p.Start
		}
		if p.Start < seen && seen-p.Start <= 1429 {
			fu.GoliathsBefore++
		}
	}
	hs := townHalls(dg)
	fu.ProtossBases = len(alive(hs, c.Threat, seen))
	fu.TerranBases = len(alive(hs, c.Defender, seen))
	var tSup, pSup int32
	for _, e := range dg.Economy {
		if e.Frame > seen {
			break
		}
		switch e.Owner {
		case c.Defender:
			tSup = e.SupplyUsed
		case c.Threat:
			pSup = e.SupplyUsed
		}
	}
	fu.SupplyDiff = float64(tSup-pSup) / 2
	for _, snap := range dg.Army {
		if snap.Frame < seen-engine.ArmyEveryFrames {
			continue
		}
		near, total := attackingShare(dg, snap, c.Defender, alive(hs, c.Threat, snap.Frame))
		if snap.Frame <= seen {
			fu.AttackingAtSeen = isCharge(near, total)
			continue
		}
		if len(fu.ChargeTrace) < 60 {
			fu.ChargeTrace = append(fu.ChargeTrace, int32(near*1000+total))
		}
		if fu.Charge < 0 && isCharge(near, total) {
			fu.Charge = snap.Frame
		}
	}
	return fu
}
