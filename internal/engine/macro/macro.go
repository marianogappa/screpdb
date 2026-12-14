// Package macro scores each player's macro from an engine digest: supply and resource efficiency. It
// reads only the digest, so a change here needs no new engine passes.
package macro

import (
	"math"
	"slices"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	// A macro "second" is one 24-frame economy sample (1.008 s), the unit the skill norms were fitted on;
	// convert with engine.Second before showing one as game time.
	framesPerSecond = engine.EconomyEveryFrames
	// Openings are scripted and income is tiny before 2:00; including them would score build orders.
	steadyFromSecond = 120
	// A game cut short before 3:00 of trusted data says nothing about macro.
	minSeconds = 180
	// Past 60 workers a town hall standing idle is a choice, not a miss.
	workerTarget = 60
	maxSupply    = 400
	// Supply values are doubled: a free supply below 2 cannot make even one worker.
	oneSupply      = 2
	minBlockLength = 2
	larvaPerHatch  = 3
	secondsPerMin  = 60
	raceZerg       = 0

	workerPaceSecond   = 360
	workerTargetCount  = 40
	floatFromSecond    = 240
	floatBank          = 800
	floatMinSeconds    = 30
	floatFreeSupply    = 4
	nearlyMaxedSupply  = maxSupply - 4
	reportedBlockAtSec = 15
	unspentUntilSecond = 720
)

// Episode is a stretch of whole seconds, To exclusive.
type Episode struct{ From, To int }

var workerTypes = []uint16{uint16(bwgame.UnitTypesTerranSCV), uint16(bwgame.UnitTypesProtossProbe), uint16(bwgame.UnitTypesZergDrone)}

type Player struct {
	Slot    int8
	Race    uint8
	Seconds int

	SupplyBlockedSeconds int
	SupplyBlocks         int
	// BlocksPer100Supply and the other ratios are NaN when the game gives no basis for them.
	BlocksPer100Supply float64
	SpareSupply        float64

	SpendingQuotient float64
	IncomePerMinute  float64
	AverageUnspent   float64
	// UnspentPerIncome is the average bank in minutes of income from 2:00 to 12:00: banks pile up late, so
	// measured over a whole game it rated short games as better spending than long ones.
	UnspentPerIncome float64

	WorkerIdleShare     float64
	ProductionIdleShare float64

	// WorkersBy6Min counts workers that finished training by 6:00: the pace of worker production,
	// unaffected by losses. SecondsTo40Workers is when 40 were alive at once, NaN if never.
	WorkersBy6Min      int
	SecondsTo40Workers float64

	// Income is minerals plus gas gathered in each full minute; Workers is the workers alive at each minute.
	Income  []int
	Workers []int

	// SupplyBlocks lists blocks of 15 s or more; Floats lists 30 s or more with 800 resources banked
	// while both supply and a production facility stood free.
	LongSupplyBlocks []Episode
	Floats           []Episode
	FloatSeconds     int
}

func Compute(d *engine.Digest) []Player {
	ends := playerEnds(d)
	var out []Player
	for _, pl := range d.Players {
		end := ends[pl.Slot]
		samples := economyOf(d, pl.Slot, end)
		if len(samples) < minSeconds {
			continue
		}
		p := Player{Slot: pl.Slot, Race: pl.Race, Seconds: len(samples)}
		var timeline facilityTimeline
		if pl.Race == raceZerg {
			timeline = zergTimeline(d, pl.Slot, samples)
		} else {
			timeline = buildingTimeline(d, pl.Slot, len(samples))
		}
		scoreSupply(&p, samples, timeline)
		scoreResources(&p, samples)
		if pl.Race != raceZerg {
			timeline.productionIdle = productionIdle(timeline, p.IncomePerMinute)
		}
		scoreWorkers(&p, d, samples)
		p.Floats = floats(samples, timeline)
		for _, e := range p.Floats {
			p.FloatSeconds += e.To - e.From
		}
		p.WorkerIdleShare, p.ProductionIdleShare = timeline.workerIdle, timeline.productionIdle
		out = append(out, p)
	}
	return out
}

// playerEnds is each player's last trusted second: the earliest of the game end, the trusted-until
// frame of a desynced game, and the player leaving or being defeated.
func playerEnds(d *engine.Digest) map[int8]int {
	trusted := min(d.TrustedUntil(), d.LastFrame+1)
	ends := map[int8]int{}
	for _, p := range d.Players {
		ends[p.Slot] = int(trusted) / framesPerSecond
	}
	for _, o := range d.Outcomes {
		if o.Kind == engine.OutcomeWon {
			continue
		}
		if s, ok := ends[o.Owner]; ok {
			ends[o.Owner] = min(s, int(o.Frame)/framesPerSecond)
		}
	}
	return ends
}

func economyOf(d *engine.Digest, slot int8, endSecond int) []engine.EconomySample {
	var out []engine.EconomySample
	for _, s := range d.Economy {
		if s.Owner == slot && int(s.Frame)/framesPerSecond < endSecond {
			out = append(out, s)
		}
	}
	return out
}

// facilityTimeline says, per second, whether the player could have started production right then.
type facilityTimeline struct {
	productionFree []bool
	workerIdle     float64
	productionIdle float64
	// armyBusy and armyAlive are army production building-seconds from 2:00, over steadySeconds seconds.
	armyBusy, armyAlive, steadySeconds float64
	// busyByMinute and aliveByMinute are armyBusy and armyAlive up to the end of each minute.
	busyByMinute, aliveByMinute []float64
	// idleAt is the share of production idle each second, NaN while the player has none.
	idleAt []float64
}

// ProductionByMinute is a Terran or Protoss player's army production building-seconds from 2:00, busy and
// owned, up to the end of each minute of their game.
func ProductionByMinute(d *engine.Digest, slot int8) (busy, owned []float64) {
	end := playerEnds(d)[slot]
	t := buildingTimeline(d, slot, len(economyOf(d, slot, end)))
	return t.busyByMinute, t.aliveByMinute
}

// ProductionIdleSeries is the share of the player's production left idle each second: army production
// buildings for Terran and Protoss, waiting larva for Zerg. NaN while the player has nothing to produce from.
func ProductionIdleSeries(d *engine.Digest, slot int8) []float64 {
	end := playerEnds(d)[slot]
	samples := economyOf(d, slot, end)
	for _, pl := range d.Players {
		if pl.Slot == slot && pl.Race == raceZerg {
			return zergTimeline(d, slot, samples).idleAt
		}
	}
	return buildingTimeline(d, slot, len(samples)).idleAt
}

// incomePerBuilding is the income one Terran or Protoss production building turns into army when kept busy.
const incomePerBuilding = 500

// productionIdle is the share of production capacity left idle from 2:00, where the capacity is the
// buildings the player had or, when more, the ones their income could keep busy: a beginner keeping one
// Barracks busy all game is not producing like a pro who keeps ten busy.
func productionIdle(t facilityTimeline, incomePerMinute float64) float64 {
	capacity := max(t.armyAlive, incomePerMinute/incomePerBuilding*t.steadySeconds)
	if math.IsNaN(capacity) || capacity == 0 {
		return math.NaN()
	}
	return 1 - t.armyBusy/capacity
}

func scoreSupply(p *Player, samples []engine.EconomySample, t facilityTimeline) {
	run := 0
	peak := int32(0)
	end := 0
	closeRun := func() {
		if run >= minBlockLength {
			p.SupplyBlocks++
		}
		if run >= reportedBlockAtSec {
			p.LongSupplyBlocks = append(p.LongSupplyBlocks, Episode{end - run, end})
		}
		run = 0
	}
	var spare, spareSeconds float64
	for i, s := range samples {
		end = i
		peak = max(peak, s.SupplyUsed)
		blocked := s.SupplyMax < maxSupply && s.SupplyMax-s.SupplyUsed < oneSupply && t.productionFree[i]
		if blocked {
			p.SupplyBlockedSeconds++
			run++
		} else {
			closeRun()
		}
		if i >= steadyFromSecond && s.SupplyMax < maxSupply {
			spare += float64(s.SupplyMax-s.SupplyUsed) / 2
			spareSeconds++
		}
	}
	end = len(samples)
	closeRun()
	p.BlocksPer100Supply = math.NaN()
	if peakSupply := float64(peak) / 2; peakSupply >= 20 {
		p.BlocksPer100Supply = float64(p.SupplyBlocks) / (peakSupply / 100)
	}
	p.SpareSupply = math.NaN()
	if spareSeconds > 0 {
		p.SpareSupply = spare / spareSeconds
	}
}

// scoreResources ports StarCraft II's spending quotient: 35 × (0.00137 × income per minute − ln(average
// unspent)) + 240. The constants are SC2's; the pro ranges, not the formula, say what a BW value means.
func scoreResources(p *Player, samples []engine.EconomySample) {
	gathered := func(s engine.EconomySample) int { return int(s.GatheredMinerals + s.GatheredGas) }
	for m := 1; m*secondsPerMin < len(samples); m++ {
		p.Income = append(p.Income, gathered(samples[m*secondsPerMin])-gathered(samples[(m-1)*secondsPerMin]))
	}
	steady := samples[min(steadyFromSecond, len(samples)-1):]
	minutes := float64(len(steady)) / secondsPerMin
	var unspent float64
	for _, s := range steady {
		unspent += float64(s.Minerals + s.Gas)
	}
	p.AverageUnspent = unspent / float64(len(steady))
	p.IncomePerMinute = float64(gathered(steady[len(steady)-1])-gathered(steady[0])) / minutes
	p.SpendingQuotient = 35*(0.00137*p.IncomePerMinute-math.Log(max(p.AverageUnspent, 1))) + 240

	window := samples[:min(unspentUntilSecond, len(samples))]
	window = window[min(steadyFromSecond, len(window)-1):]
	income := float64(gathered(window[len(window)-1])-gathered(window[0])) / (float64(len(window)) / secondsPerMin)
	p.UnspentPerIncome = math.NaN()
	if income > 0 {
		unspent = 0
		for _, s := range window {
			unspent += float64(s.Minerals + s.Gas)
		}
		p.UnspentPerIncome = unspent / float64(len(window)) / income
	}
}

func scoreWorkers(p *Player, d *engine.Digest, samples []engine.EconomySample) {
	for _, pr := range d.Productions {
		if pr.Owner == p.Slot && slices.Contains(workerTypes, pr.Type) && pr.Complete != engine.NoFrame && second(pr.Complete) < workerPaceSecond {
			p.WorkersBy6Min++
		}
	}
	p.SecondsTo40Workers = math.NaN()
	for i, s := range samples {
		if i%secondsPerMin == 0 {
			p.Workers = append(p.Workers, int(s.Workers))
		}
		if math.IsNaN(p.SecondsTo40Workers) && s.Workers >= workerTargetCount {
			p.SecondsTo40Workers = float64(i)
		}
	}
	if len(samples) < workerPaceSecond {
		p.WorkersBy6Min = 0
	}
}

// floats finds money left unspent while it could have been spent: resources banked, supply free and a
// building or larva ready. A maxed army has nothing to spend on, so 200 supply does not count.
func floats(samples []engine.EconomySample, t facilityTimeline) []Episode {
	var out []Episode
	start := -1
	for i := range len(samples) + 1 {
		floating := i < len(samples) && i >= floatFromSecond &&
			samples[i].Minerals+samples[i].Gas >= floatBank &&
			samples[i].SupplyUsed < nearlyMaxedSupply &&
			samples[i].SupplyMax-samples[i].SupplyUsed >= floatFreeSupply &&
			t.productionFree[i]
		switch {
		case floating && start < 0:
			start = i
		case !floating && start >= 0:
			if i-start >= floatMinSeconds {
				out = append(out, Episode{start, i})
			}
			start = -1
		}
	}
	return out
}

var (
	townHalls = []uint16{
		uint16(bwgame.UnitTypesTerranCommandCenter), uint16(bwgame.UnitTypesProtossNexus),
	}
	armyProduction = []uint16{
		uint16(bwgame.UnitTypesTerranBarracks), uint16(bwgame.UnitTypesTerranFactory), uint16(bwgame.UnitTypesTerranStarport),
		uint16(bwgame.UnitTypesProtossGateway), uint16(bwgame.UnitTypesProtossRoboticsFacility), uint16(bwgame.UnitTypesProtossStargate),
	}
	hatcheries = []uint16{uint16(bwgame.UnitTypesZergHatchery)}
)

type interval struct{ from, to int }

type building struct {
	unit     uint32
	army     bool
	alive    interval
	busy     []interval
	idleSecs []bool
}

func second(frame int32) int { return int(frame) / framesPerSecond }

// buildingTimeline tracks every Terran or Protoss production building from completion to death and
// marks the seconds it trained, researched or built an add-on.
func buildingTimeline(d *engine.Digest, slot int8, seconds int) facilityTimeline {
	deaths := deathSeconds(d)
	byUnit := map[uint32]*building{}
	add := func(unit uint32, t uint16, from int) {
		army := slices.Contains(armyProduction, t)
		if !army && !slices.Contains(townHalls, t) {
			return
		}
		to := seconds
		if dead, ok := deaths[unit]; ok {
			to = min(to, dead)
		}
		byUnit[unit] = &building{unit: unit, army: army, alive: interval{from, to}}
	}
	for _, u := range d.Initial {
		if u.Owner == slot {
			add(u.Unit, u.Type, 0)
		}
	}
	for _, pr := range d.Productions {
		if pr.Owner == slot && pr.Complete != engine.NoFrame {
			add(pr.Unit, pr.Type, second(pr.Complete))
		}
	}
	busy := func(producer uint32, start, done, cancel int32) {
		b, ok := byUnit[producer]
		if !ok {
			return
		}
		end := seconds
		for _, f := range []int32{done, cancel} {
			if f != engine.NoFrame {
				end = min(end, second(f))
			}
		}
		b.busy = append(b.busy, interval{second(start), end})
	}
	workers := map[int]bool{}
	for _, pr := range d.Productions {
		if pr.Owner == slot {
			busy(pr.Producer, pr.Start, pr.Complete, pr.Cancel)
		}
	}
	for _, r := range d.Research {
		if r.Owner == slot {
			busy(r.Producer, r.Start, r.Complete, r.Cancel)
		}
	}
	samples := economyOf(d, slot, seconds)
	for i, s := range samples {
		workers[i] = s.Workers < workerTarget
	}

	t := facilityTimeline{productionFree: make([]bool, seconds), steadySeconds: float64(max(0, seconds-steadyFromSecond))}
	var hallIdle, hallSeconds float64
	t.idleAt = make([]float64, seconds)
	for i := range seconds {
		var alive, busyNow float64
		for _, b := range byUnit {
			if i < b.alive.from || i >= b.alive.to {
				continue
			}
			idle := !b.busyAt(i)
			if idle {
				t.productionFree[i] = true
			}
			switch {
			case b.army:
				alive++
				if !idle {
					busyNow++
				}
				if i >= steadyFromSecond {
					t.armyAlive++
					if !idle {
						t.armyBusy++
					}
				}
			case workers[i]:
				hallSeconds++
				if idle {
					hallIdle++
				}
			}
		}
		t.idleAt[i] = math.NaN()
		if alive > 0 {
			t.idleAt[i] = 1 - busyNow/alive
		}
		if (i+1)%secondsPerMin == 0 {
			t.busyByMinute = append(t.busyByMinute, t.armyBusy)
			t.aliveByMinute = append(t.aliveByMinute, t.armyAlive)
		}
	}
	t.workerIdle = share(hallIdle, hallSeconds)
	return t
}

func (b *building) busyAt(s int) bool {
	for _, iv := range b.busy {
		if s >= iv.from && s < iv.to {
			return true
		}
	}
	return false
}

// zergTimeline uses larva: production is free whenever a larva waits, and idle in proportion to the larva
// left waiting out of the 3 each hatchery holds. Counting only the seconds every hatchery sat full left
// almost every Zerg at zero, pros and beginners alike; the waiting share follows MMR as closely as idle
// buildings do for Terran.
func zergTimeline(d *engine.Digest, slot int8, samples []engine.EconomySample) facilityTimeline {
	deaths := deathSeconds(d)
	var halls []interval
	addHall := func(unit uint32, from int) {
		to := len(samples)
		if dead, ok := deaths[unit]; ok {
			to = min(to, dead)
		}
		halls = append(halls, interval{from, to})
	}
	for _, u := range d.Initial {
		if u.Owner == slot && slices.Contains(hatcheries, u.Type) {
			addHall(u.Unit, 0)
		}
	}
	for _, pr := range d.Productions {
		if pr.Owner == slot && slices.Contains(hatcheries, pr.Type) && pr.Complete != engine.NoFrame {
			addHall(pr.Unit, second(pr.Complete))
		}
	}
	t := facilityTimeline{productionFree: make([]bool, len(samples)), workerIdle: math.NaN(), idleAt: make([]float64, len(samples))}
	var waiting, counted float64
	for i, s := range samples {
		t.productionFree[i] = s.Larva > 0
		t.idleAt[i] = math.NaN()
		n := 0
		for _, h := range halls {
			if i >= h.from && i < h.to {
				n++
			}
		}
		if n == 0 {
			continue
		}
		counted++
		t.idleAt[i] = min(1, float64(s.Larva)/float64(larvaPerHatch*n))
		waiting += t.idleAt[i]
	}
	t.productionIdle = share(waiting, counted)
	return t
}

func deathSeconds(d *engine.Digest) map[uint32]int {
	out := map[uint32]int{}
	for _, x := range d.Deaths {
		if _, seen := out[x.Unit]; !seen {
			out[x.Unit] = second(x.Frame)
		}
	}
	return out
}

func share(part, whole float64) float64 {
	if whole == 0 {
		return math.NaN()
	}
	return part / whole
}
