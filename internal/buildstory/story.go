package buildstory

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	lateSeconds = 5
	// leastMargin widens ranges tighter than rounding to whole seconds allows.
	leastMargin  = 2
	movedSeconds = 3
	// A range wider than this mixes builds that only share a name, so the ladder's range for the build stands instead.
	maxSpreadSeconds = 60
	matchSeconds     = 1.5
	// untimedMap's fast income gives it openers and timings of its own.
	untimedMap = "Odyssey"
)

type Item struct {
	Key, Subject string
	Research     bool
	Second       int
	Lag          int
	Pro, Usual   *Range
}

type Range struct{ Low, Mid, High int }

// Build is a detected build order. Family is the build whose progamer games its model was learned from, and
// OwnSteps says its opening steps came with ranges of their own.
type Build struct {
	Feature, Family string
	OwnSteps        bool
	Steps           []Item
}

type Moved struct {
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Seconds int    `json:"seconds"`
}

// Timing replaces or explains one item's range. Low, Mid and High are 0 when the fixed range stands, moved by
// Shift. NoRange says nothing fits this game, such as a base more than progamers have by then.
type Timing struct {
	Start   int     `json:"start,omitempty"`
	Low     int     `json:"low,omitempty"`
	Mid     int     `json:"mid,omitempty"`
	High    int     `json:"high,omitempty"`
	NoRange bool    `json:"no_range,omitempty"`
	Shift   int     `json:"shift,omitempty"`
	Moved   []Moved `json:"moved,omitempty"`
	// Why is the reason against progamers' timings, and UsualWhy against the player's own.
	Why      *Why `json:"why,omitempty"`
	UsualWhy *Why `json:"usual_why,omitempty"`
}

func (t *Timing) empty() bool {
	return t.Mid == 0 && !t.NoRange && t.Shift == 0 && t.Why == nil && t.UsualWhy == nil
}

type Story struct {
	Steps, Later map[string]*Timing
}

type chart struct {
	kinds map[uint16]bool
	items []production
}

func (c *chart) has(p production) bool {
	return c.kinds[p.kind] || slices.ContainsFunc(c.items, func(i production) bool {
		return i.kind == p.kind && math.Abs(float64(i.start-p.start)) <= matchSeconds
	})
}

func ordinal(key string) int {
	if len(key) > 4 && key[3] == ' ' {
		if n, err := strconv.Atoi(key[:1]); err == nil {
			return n
		}
	}
	return 1
}

type teller struct {
	*Side
	matchup string
	chart   chart
	moves   map[string]move
}

type move struct {
	bases int
	by    float64
}

// Tell times and explains the player's builds and the items after their opening. matchup is empty in games
// progamer timings say nothing about.
func (s *Side) Tell(mapName, matchup string, builds []Build, later []Item) map[string]Story {
	if strings.Contains(mapName, untimedMap) {
		matchup = ""
	}
	t := &teller{Side: s, matchup: matchup, chart: chart{kinds: map[uint16]bool{}}}
	types := learned().types
	for _, i := range later {
		if kind := types[i.Subject]; !i.Research && IsBuilding(kind) {
			t.chart.kinds[kind] = true
		}
	}
	for _, b := range builds {
		for _, i := range b.Steps {
			kind, ok := types[i.Subject]
			if !ok {
				continue
			}
			start, ok := s.placed(kind, ordinal(i.Key))
			if !ok {
				start = i.Second
			}
			t.chart.items = append(t.chart.items, production{kind: kind, start: start})
		}
	}
	out := map[string]Story{}
	for _, b := range builds {
		t.moves = map[string]move{}
		story := Story{Steps: map[string]*Timing{}, Later: map[string]*Timing{}}
		keep := func(into map[string]*Timing, i Item, timing *Timing) {
			if i.Second+i.Lag >= s.until {
				return
			}
			kind, ok := types[i.Subject]
			if !ok {
				return
			}
			timing.UsualWhy = t.lateFor(i, kind, i.Usual)
			if !timing.empty() {
				into[i.Key] = timing
			}
		}
		for _, i := range b.Steps {
			keep(story.Steps, i, t.step(b, i))
		}
		for _, i := range later {
			keep(story.Later, i, t.later(b.Family, i))
		}
		out[b.Feature] = story
	}
	return out
}

func (t *teller) lateFor(i Item, kind uint16, by *Range) *Why {
	if by == nil || i.Second-by.High < lateSeconds {
		return nil
	}
	return t.whyFromFacts(item{kind: kind, due: float64(by.Mid + i.Lag), placed: float64(i.Second + i.Lag)})
}

func (t *teller) step(b Build, i Item) *Timing {
	m := learned()
	key := strings.Join([]string{b.Family, t.matchup, i.Key}, "|")
	kind := m.types[i.Subject]
	if t.matchup == "" {
		return &Timing{}
	}
	if b.OwnSteps || !m.known[key] {
		return &Timing{Why: t.lateFor(i, kind, i.Pro)}
	}
	start, ok := t.placed(kind, ordinal(i.Key))
	if !ok {
		start = i.Second
	}
	placed := float64(start)
	bases := t.bases(placed)
	r, ok := m.Steps[key+"|"+strconv.Itoa(bases)]
	if !ok {
		return &Timing{NoRange: true}
	}
	if r.tooWide() {
		return &Timing{Why: t.lateFor(i, kind, i.Pro)}
	}
	made := t.purchases(kind)
	due, over := r.due(made, placed)
	t.moves[i.Key] = move{bases, due - r.Mid}
	out := &Timing{Start: start}
	out.setRange(&r, due)
	if math.Abs(due-r.Mid) >= movedSeconds {
		out.Moved = r.moved(made, over, math.Min(due, math.Min(placed, r.Mid)))
	}
	if start-out.High >= lateSeconds {
		since := due
		if r.Mode == "" {
			since -= armyLossWindow
		}
		out.Why = t.why(item{kind: kind, due: due, placed: placed, since: since, mid: r.Mid, ref: &r.reference, income: r.income(r.Ref)}, &t.chart)
	}
	return out
}

func (r *stepRange) tooWide() bool {
	return math.Max(r.High, leastMargin)-math.Min(r.Low, -leastMargin) > maxSpreadSeconds
}

func (t *Timing) setRange(r *stepRange, due float64) {
	t.Low, t.Mid, t.High = round(due+math.Min(r.Low, -leastMargin)), round(due), round(due+math.Max(r.High, leastMargin))
}

// moved lists what moved the range. Workers and supply keep coming while an item waits, so only those bought
// by the usual time count as a choice.
func (r *stepRange) moved(made map[uint16][]int, over []float64, cut float64) []Moved {
	var out []Moved
	for k, u := range r.Units {
		n := over[k]
		if isWorker(u.Type) {
			continue
		}
		if isSupply(u.Type) {
			n = float64(countBefore(made[u.Type], cut)) - u.usualAt(cut)
		}
		if round(n) != 0 && math.Abs(n*u.Seconds) >= movedSeconds {
			out = append(out, Moved{nameOf(u.Type), round(n), round(n * u.Seconds)})
		}
	}
	slices.SortStableFunc(out, func(a, b Moved) int { return abs(b.Seconds) - abs(a.Seconds) })
	return out
}

func abs(n int) int { return max(n, -n) }

func (t *teller) later(build string, i Item) *Timing {
	m := learned()
	kind, ok := m.types[i.Subject]
	if t.matchup == "" || i.Pro == nil || !ok {
		return &Timing{}
	}
	if kind == scourge && (t.matchup == "ZvZ" || t.matchup == "ZvT") {
		return &Timing{NoRange: true}
	}
	ref, hasRef := m.Builds[build+"|"+t.matchup]
	explain := func(due, mid, placed float64) *Why {
		it := item{kind: kind, due: due, placed: placed, since: due - armyLossWindow, mid: mid, ref: &ref, income: ref.income(mid)}
		if placed <= economyKnownUntil {
			return t.why(it, &t.chart)
		}
		return t.whyLater(it, &t.chart)
	}
	if own, due, mid, ok := t.zergTech(build, kind, i); ok {
		if !own.NoRange && own.Start-own.High >= lateSeconds && hasRef {
			own.Why = explain(due, mid, float64(own.Start))
		}
		return own
	}
	out := &Timing{}
	by := 0.
	for step, mv := range t.moves {
		if m.Follows[strings.Join([]string{build, t.matchup, strconv.Itoa(mv.bases), strconv.Itoa(int(kind))}, "|")] == step && math.Abs(mv.by) >= movedSeconds {
			by = mv.by
		}
	}
	out.Shift = round(by)
	due, placed := float64(i.Pro.Mid)+by, float64(i.Second)
	if placed < float64(i.Pro.High)+by+lateSeconds {
		return out
	}
	if hasRef {
		out.Why = explain(due, due, placed)
		return out
	}
	it := item{kind: kind, due: due, placed: placed}
	if why := t.waits(it); why != nil && why.end()-due >= enoughShare*it.late() {
		out.Why = why
	}
	return out
}

// zergTech times a Zerg's Lair and Spire per build, and their Mutalisk from their own Spire: in mirror matches
// above all, when they come depends on how the game went.
func (t *teller) zergTech(build string, kind uint16, i Item) (out *Timing, due, mid float64, ok bool) {
	if t.race != 'Z' || kind != lair && kind != spire && kind != mutalisk {
		return nil, 0, 0, false
	}
	start, placed := t.placed(kind, 1)
	if kind == mutalisk {
		const larvaeSpent = 10
		if !placed {
			start = i.Second
		}
		ready := t.finished(spire)
		if ready == stillBuilding {
			return &Timing{NoRange: true}, 0, 0, true
		}
		return &Timing{Start: start, Low: ready, Mid: ready + 1, High: ready + larvaeSpent}, float64(ready + 1), float64(ready + 1), true
	}
	if !placed {
		return nil, 0, 0, false
	}
	r, found := learned().Later[strings.Join([]string{build, t.matchup, strconv.Itoa(int(kind)), strconv.Itoa(t.bases(float64(start)))}, "|")]
	if !found || r.tooWide() {
		return nil, 0, 0, false
	}
	due, _ = r.due(t.purchases(kind), float64(start))
	out = &Timing{Start: start}
	out.setRange(&r, due)
	return out, due, r.Mid, true
}
