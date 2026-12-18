package milestones

import (
	"sort"
	"strings"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/models"
)

const (
	DriftStep    = 15
	driftBuckets = 49
	// A building counts as three supply lost: losing one sets a build back about as much as three workers.
	buildingLossSupply = 3
	// Resources per supply, to turn army made and economy lost into seconds of income.
	resourcesPerSupply = 60
	// A reason worth fewer seconds than this does not explain a late timing.
	MinReasonSeconds = 10
	// Reasons are read from the opening's end on: before it, the build order itself is being followed.
	reasonsFrom      = 120
	supplyCapDoubled = 400
)

const (
	ReasonArmy    = "army"
	ReasonLosses  = "losses"
	ReasonSupply  = "supply"
	ReasonUnspent = "unspent"
	ReasonWorkers = "workers"
	ReasonGas     = "gas"
	ReasonGasLate = "gas_late"
)

// DriftBaseline holds progamer percentiles every DriftStep seconds of game time: the 90th of what is bad to
// have much of, the 10th of what is bad to have little of. A player past them at a late milestone did
// something progamers on that line rarely do.
type DriftBaseline struct {
	N        int       `json:"n"`
	Army     []float64 `json:"army"`
	ArmyMid  []float64 `json:"army_mid"`
	Lost     []float64 `json:"lost"`
	Blocked  []float64 `json:"blocked"`
	Bank     []float64 `json:"bank"`
	Workers  []float64 `json:"workers"`
	Gathered []float64 `json:"gathered"`
	Gas      []float64 `json:"gas"`
	// FirstGas is the 75th percentile of when the first gas building was started.
	FirstGas int `json:"first_gas,omitempty"`
}

var armySupply = map[string]float64{
	"Zergling": 0.5, "Scourge": 0.5, "Hydralisk": 1, "Mutalisk": 2, "Lurker": 2, "Queen": 2, "Defiler": 2,
	"Ultralisk": 4, "Guardian": 2, "Devourer": 2, "Infested Terran": 1,
	"Marine": 1, "Firebat": 1, "Medic": 1, "Ghost": 1, "Vulture": 2, "Siege Tank (Tank Mode)": 2,
	"Siege Tank (Siege Mode)": 2, "Goliath": 2, "Wraith": 2, "Dropship": 2, "Science Vessel": 2, "Valkyrie": 3,
	"Battlecruiser": 6,
	"Zealot":        2, "Dragoon": 2, "High Templar": 2, "Dark Templar": 2, "Archon": 4, "Dark Archon": 4, "Reaver": 4,
	"Shuttle": 2, "Observer": 1, "Scout": 3, "Corsair": 2, "Carrier": 6, "Arbiter": 4,
}

func ArmySupply(unit string) float64 { return armySupply[unit] }

var supplyProviders = map[string]bool{"Pylon": true, "Supply Depot": true, "Overlord": true}

// lossSupply is what an attack cost the economy: a worker is one supply, a building buildingLossSupply. Army
// lost in a fight is left out: it is a trade, already counted as army made.
func lossSupply(unit string) float64 {
	switch {
	case models.IsWorker(unit):
		return 1
	case IsStructure(unit), supplyProviders[unit]:
		return buildingLossSupply
	}
	return 0
}

// Curves are a player's values at each DriftStep, read from an engine digest. Army, Lost and Blocked
// are running totals; Bank and Workers are the value at that moment.
type Curves struct {
	Army, Lost, Blocked, Bank, Workers, Gathered, Gas []float64
	Made                                              []Event
	Losses                                            []Event
	Blocks                                            [][2]int
	income                                            []float64
	// FirstGas is when the first gas building was started, or -1.
	FirstGas     int
	FirstGasUnit string
}

type Event struct {
	Unit   string `json:"unit"`
	Second int    `json:"second"`
	Killed bool   `json:"killed,omitempty"`
	// Opponent marks the opponent's unit or building, such as the Bunker of a rush.
	Opponent bool `json:"opponent,omitempty"`
}

func killed(reason uint8) bool {
	return reason == uint8(openbw.ReasonDamage) || reason == uint8(openbw.ReasonSpell)
}

func newCurve() []float64 { return make([]float64, driftBuckets) }

func runningTotal(v []float64) {
	for b := 1; b < len(v); b++ {
		v[b] += v[b-1]
	}
}

func span(spans [][2]int, sec int) [][2]int {
	if n := len(spans); n > 0 && sec-spans[n-1][1] <= 2 {
		spans[n-1][1] = sec
		return spans
	}
	return append(spans, [2]int{sec, sec})
}

func DigestCurves(dg *engine.Digest, slot int8) Curves {
	c := Curves{Army: newCurve(), Lost: newCurve(), Blocked: newCurve(), Bank: newCurve(),
		Workers: newCurve(), Gathered: newCurve(), Gas: newCurve(), income: newCurve(), FirstGas: -1}
	for _, pr := range dg.Productions {
		if pr.Owner != slot || pr.Cancel != engine.NoFrame {
			continue
		}
		unit := repcmd.UnitByID(pr.Type)
		sec := frameSecond(pr.Start)
		if unit != nil && gasBuildings[unit.Name] && (c.FirstGas < 0 || sec < c.FirstGas) {
			c.FirstGas, c.FirstGasUnit = sec, unit.Name
		}
		if unit == nil || sec/DriftStep >= driftBuckets || armySupply[unit.Name] == 0 {
			continue
		}
		c.Army[sec/DriftStep] += armySupply[unit.Name]
		if sec >= reasonsFrom {
			c.Made = append(c.Made, Event{Unit: unit.Name, Second: sec})
		}
	}
	runningTotal(c.Army)
	last := -1
	for _, s := range dg.Economy {
		if s.Owner != slot {
			continue
		}
		sec := frameSecond(s.Frame)
		b := sec / DriftStep
		if b >= driftBuckets {
			break
		}
		if sec != last && sec >= reasonsFrom {
			if s.SupplyUsed >= s.SupplyMax && s.SupplyMax < supplyCapDoubled {
				c.Blocked[b]++
				c.Blocks = span(c.Blocks, sec)
			}
		}
		last = sec
		c.Bank[b] = float64(s.Minerals + s.Gas)
		c.Workers[b] = float64(s.Workers)
		c.Gathered[b] = float64(s.GatheredMinerals + s.GatheredGas)
		c.Gas[b] = float64(s.GatheredGas)
	}
	runningTotal(c.Blocked)
	for _, d := range dg.Deaths {
		if d.Owner != slot || !killed(d.Reason) {
			continue
		}
		sec := frameSecond(d.Frame)
		unit := repcmd.UnitByID(d.Type)
		if unit == nil || sec/DriftStep >= driftBuckets {
			continue
		}
		if cost := lossSupply(unit.Name); cost > 0 {
			c.Losses = append(c.Losses, Event{Unit: unit.Name, Second: sec, Killed: true})
			c.Lost[sec/DriftStep] += cost
		}
	}
	runningTotal(c.Lost)
	return c
}

func percentile(v []float64, q int) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[min(len(s)-1, len(s)*q/10)]
}

func NewDriftBaseline(curves []Curves) DriftBaseline {
	out := DriftBaseline{N: len(curves)}
	pick := func(get func(Curves) []float64, q int) []float64 {
		res := newCurve()
		vals := make([]float64, len(curves))
		for b := range driftBuckets {
			for i, c := range curves {
				vals[i] = get(c)[b]
			}
			res[b] = percentile(vals, q)
		}
		return res
	}
	out.Army = pick(func(c Curves) []float64 { return c.Army }, 9)
	out.ArmyMid = pick(func(c Curves) []float64 { return c.Army }, 5)
	out.Lost = pick(func(c Curves) []float64 { return c.Lost }, 9)
	out.Blocked = pick(func(c Curves) []float64 { return c.Blocked }, 9)
	out.Bank = pick(func(c Curves) []float64 { return c.Bank }, 9)
	out.Workers = pick(func(c Curves) []float64 { return c.Workers }, 1)
	out.Gathered = pick(func(c Curves) []float64 { return c.Gathered }, 1)
	out.Gas = pick(func(c Curves) []float64 { return c.Gas }, 1)
	var firstGas []int
	for _, c := range curves {
		if c.FirstGas >= 0 {
			firstGas = append(firstGas, c.FirstGas)
		}
	}
	if len(firstGas) >= MinRangeGames {
		sort.Ints(firstGas)
		out.FirstGas = quantile(firstGas, .75)
	}
	return out
}

// Reason is one cause of a late timing, in seconds of delay it likely explains.
type Reason struct {
	Kind    string
	Rush    string
	Seconds int
	Events  []Event
	Spans   [][2]int
	// Series holds, per DriftStep up to the late timing, the player's value and the progamer one.
	Series [][3]float64
}

// incomeAt is resources gathered per second over the minute before second.
func (c Curves) incomeAt(b int) float64 {
	from := max(0, b-60/DriftStep)
	if b == from {
		return 1
	}
	return max(1, (c.Gathered[b]-c.Gathered[from])/float64((b-from)*DriftStep))
}

func series(mine, pro []float64, b int) [][3]float64 {
	out := make([][3]float64, 0, b+1)
	for i := reasonsFrom / DriftStep; i <= b; i++ {
		out = append(out, [3]float64{float64(i * DriftStep), mine[i], pro[i]})
	}
	return out
}

func before(events []Event, second int) []Event {
	var out []Event
	for _, e := range events {
		if e.Second < second {
			out = append(out, e)
		}
	}
	return out
}

func spansBefore(spans [][2]int, second int) [][2]int {
	var out [][2]int
	for _, s := range spans {
		if s[0] < second {
			out = append(out, [2]int{s[0], min(s[1], second)})
		}
	}
	return out
}

// Reasons are the causes of a late timing at second past what progamers on the line usually do, most
// seconds first.
func Reasons(base DriftBaseline, c Curves, second int) []Reason {
	b := min(second/DriftStep, driftBuckets-1)
	income := c.incomeAt(b)
	var out []Reason
	add := func(r Reason) {
		if r.Seconds >= MinReasonSeconds {
			out = append(out, r)
		}
	}
	if extra := c.Lost[b] - base.Lost[b]; extra > 0 {
		add(Reason{Kind: ReasonLosses, Seconds: int(extra * resourcesPerSupply / income), Events: before(c.Losses, second)})
	}
	if extra := c.Blocked[b] - base.Blocked[b]; extra > 0 {
		add(Reason{Kind: ReasonSupply, Seconds: int(extra), Spans: spansBefore(c.Blocks, second), Events: supplyLost(c.Losses, second)})
	}
	var unspent float64
	n := 0
	for i := reasonsFrom / DriftStep; i <= b; i++ {
		unspent += max(0, c.Bank[i]-base.Bank[i])
		n++
	}
	if n > 0 {
		add(Reason{Kind: ReasonUnspent, Seconds: int(unspent / float64(n) / income), Series: series(c.Bank, base.Bank, b)})
	}
	armySeconds := int(max(0, c.Army[b]-base.Army[b]) * resourcesPerSupply / income)
	workerSeconds := 0
	if c.Workers[b] < base.Workers[b] {
		workerSeconds = int(max(0, base.Gathered[b]-c.Gathered[b]) / income)
	}
	// Fewer workers alongside more army than the typical progamer is one choice, army over economy, so it
	// is told as army.
	if workerSeconds > 0 && base.ArmyMid != nil && c.Army[b] > base.ArmyMid[b] {
		armySeconds, workerSeconds = armySeconds+workerSeconds, 0
	}
	add(Reason{Kind: ReasonArmy, Seconds: armySeconds, Events: before(c.Made, second)})
	if workerSeconds > 0 {
		add(Reason{Kind: ReasonWorkers, Seconds: workerSeconds, Series: series(c.Workers, base.Workers, b)})
	}
	gasLate := c.gasLate(base, second)
	if gasLate > 0 {
		r := Reason{Kind: ReasonGasLate, Seconds: gasLate}
		if c.FirstGas >= 0 && c.FirstGas < second {
			r.Events = []Event{{Unit: c.FirstGasUnit, Second: c.FirstGas}}
		}
		add(r)
	}
	// Mining less gas follows from taking it late, so only an on-time gas building leaves it to explain.
	if short := base.Gas[b] - c.Gas[b]; gasLate == 0 && short > 0 && workerSeconds == 0 && c.Workers[b] >= base.Workers[b] {
		add(Reason{Kind: ReasonGas, Seconds: int(short / income), Series: series(c.Gas, base.Gas, b)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Seconds > out[j].Seconds })
	return out
}

var gasBuildings = map[string]bool{"Assimilator": true, "Extractor": true, "Refinery": true}

// gasLate is how many seconds after most progamers on the line the first gas building went down, counting
// up to second when it had not yet.
func (c Curves) gasLate(base DriftBaseline, second int) int {
	if base.FirstGas == 0 || base.FirstGas >= second {
		return 0
	}
	at := second
	if c.FirstGas >= 0 && c.FirstGas < second {
		at = c.FirstGas
	}
	return max(0, at-base.FirstGas)
}

func supplyLost(losses []Event, second int) []Event {
	var out []Event
	for _, e := range losses {
		if e.Second < second && supplyProviders[e.Unit] {
			out = append(out, e)
		}
	}
	return out
}

// DriftFor is the baseline of the most specific line with enough progamer games: branch, opener, matchup.
func DriftFor(matchup, line string) (DriftBaseline, bool) {
	byLine := Pro().Drift[matchup]
	opener, _, _ := strings.Cut(line, branchSep)
	for _, k := range []string{line, opener, ""} {
		if b, ok := byLine[k]; ok && b.N >= MinRangeGames {
			return b, true
		}
	}
	return DriftBaseline{}, false
}

func frameSecond(frame int32) int { return int(int64(frame) * 42 / 1000) }

const ReasonRush = "rush"

var rushCaused = map[string]bool{ReasonArmy: true, ReasonLosses: true, ReasonWorkers: true, ReasonGas: true, ReasonGasLate: true}

// rushUnits are the unit or building each rush game event is told with.
var rushUnits = map[string]string{
	"bunker_rush": "Bunker", "cannon_rush": "Photon Cannon", "zergling_rush": "Zergling",
	"proxy_gate": "Gateway", "proxy_rax": "Barracks", "proxy_factory": "Factory", "proxy_starport": "Starport",
}

// RushUnit is the unit or building a rush game event is told with.
func RushUnit(eventType string) string { return rushUnits[eventType] }

func IsRush(eventType string) bool {
	_, ok := rushUnits[eventType]
	return ok
}

// Rush folds the reasons a rush, made or faced, causes into one rush reason: army made for it, what it
// killed, and workers and gas mining lost to pulled workers.
// rushed is false for the player who rushed.
func Rush(reasons []Reason, eventType string, second int, rushed bool) []Reason {
	r := Reason{Kind: ReasonRush, Rush: eventType, Events: []Event{{Unit: rushUnits[eventType], Second: second, Opponent: rushed}}}
	var rest []Reason
	for _, x := range reasons {
		if rushCaused[x.Kind] {
			r.Seconds += x.Seconds
			if x.Kind == ReasonLosses {
				r.Events = append(r.Events, x.Events...)
			}
			continue
		}
		rest = append(rest, x)
	}
	if r.Seconds < MinReasonSeconds {
		return reasons
	}
	out := append([]Reason{r}, rest...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Seconds > out[j].Seconds })
	return out
}

const EventGasSteal = "gas_steal"

// GasSteal tells a late first gas as the opponent's steal of the main geyser when the steal came first,
// whatever its share of the delay: the player could not take that gas until they killed the steal.
func GasSteal(reasons []Reason, unit string, second int) []Reason {
	for i, r := range reasons {
		if r.Kind != ReasonGasLate || (len(r.Events) > 0 && r.Events[0].Second < second) {
			continue
		}
		reasons[i] = Reason{Kind: ReasonRush, Rush: EventGasSteal, Seconds: r.Seconds, Events: append([]Event{{Unit: unit, Second: second, Opponent: true}}, r.Events...)}
	}
	return reasons
}
