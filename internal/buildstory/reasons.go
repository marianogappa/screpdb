package buildstory

import (
	"cmp"
	"math"
	"slices"
)

type Count struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Event struct {
	Kind   string  `json:"kind"`
	Word   string  `json:"word,omitempty"`
	Name   string  `json:"name,omitempty"`
	Second int     `json:"second"`
	Done   int     `json:"done"`
	End    int     `json:"end"`
	Size   int     `json:"size,omitempty"`
	Gas    int     `json:"gas,omitempty"`
	Units  []Count `json:"units,omitempty"`
}

type Why struct {
	Kind   string  `json:"kind"`
	Unit   string  `json:"unit,omitempty"`
	Word   string  `json:"word,omitempty"`
	Events []Event `json:"events"`
}

const (
	enoughShare = .4
	// ruinousWorkers lost explain any delay, whatever they cost.
	ruinousWorkers   = 8
	minLosses        = 3
	workerLossWindow = 150
	armyLossWindow   = 60
	burstSeconds     = 30
	answerSeconds    = 45
	// purchasesKnownUntil is as late as progamers' purchases were measured: past it anything would look extra.
	purchasesKnownUntil = 480
	// economyKnownUntil is as late as minerals and gas are compared with progamers'.
	economyKnownUntil = 388
)

type item struct {
	kind          uint16
	due           float64
	placed, since float64
	mid           float64
	ref           *reference
	income        float64
}

func (i item) late() float64 { return i.placed - i.due }

func spanned(kind string, from, to float64, e Event) *Why {
	e.Kind, e.Second, e.Done, e.End = kind, round(from), round(to), round(to)
	return &Why{Kind: kind, Events: []Event{e}}
}

type tally struct {
	keys    []string
	seconds map[string]float64
}

func (t *tally) add(key string, n float64) {
	if _, ok := t.seconds[key]; !ok {
		t.keys = append(t.keys, key)
	}
	t.seconds[key] += n
}

func (t *tally) most() (string, float64) {
	best, n := "", 0.
	for _, k := range t.keys {
		if t.seconds[k] > n {
			best, n = k, t.seconds[k]
		}
	}
	return best, n
}

func (s *Side) missing(i item) *tally {
	out := &tally{seconds: map[string]float64{}}
	cost := learned().cost(i.kind)
	ready := 0
	for _, n := range needsOf(i.kind) {
		if at := s.finished(n); at == stillBuilding {
			ready = 0
			break
		} else {
			ready = max(ready, at)
		}
	}
	var makersDone []int
	var taken [][2]int
	if maker, ok := makers[i.kind]; ok {
		for _, p := range s.made {
			if p.mistake || p.done <= 0 {
				continue
			}
			if p.kind == maker {
				makersDone = append(makersDone, p.done)
			}
			if makers[p.kind] == maker {
				taken = append(taken, [2]int{p.start, p.done})
			}
		}
	}
	for _, e := range s.economy {
		if float64(e.second) < i.due || float64(e.second) >= i.placed {
			continue
		}
		what := "ready"
		switch {
		case e.second < ready:
			what = "building"
		case len(makersDone) > 0 && allTaken(makersDone, taken, e.second):
			what = "busy"
		case e.gas < cost.gas-4:
			what = "gas"
		case e.minerals < cost.minerals-8:
			what = "minerals"
		}
		out.add(what, math.Min(3, i.placed-float64(e.second)))
	}
	return out
}

func allTaken(done []int, taken [][2]int, at int) bool {
	free := 0
	for _, d := range done {
		if d <= at {
			free++
		}
	}
	for _, t := range taken {
		if t[0] <= at && at < t[1] {
			free--
		}
	}
	return free <= 0
}

// toll is how many seconds of income losses to the opponent cost: what died, plus the mining dead workers no
// longer did.
func (s *Side) toll(i item, income float64, workers bool) float64 {
	cost := 0.
	for _, d := range s.losses(i.due-lossWindow(workers), i.placed, workers) {
		c := learned().cost(d.kind)
		cost += float64(c.minerals + c.gas)
		if workers {
			cost += .75 * math.Min(90, i.placed-float64(d.second))
		}
	}
	return cost / income
}

func lossWindow(workers bool) float64 {
	if workers {
		return workerLossWindow
	}
	return armyLossWindow
}

func (s *Side) losses(after, before float64, workers bool) []death {
	var out []death
	for _, d := range s.deaths {
		if d.byEnemy && d.kind != spiderMine && float64(d.second) > after && float64(d.second) < before &&
			isWorker(d.kind) == workers && (workers || !IsBuilding(d.kind)) {
			out = append(out, d)
		}
	}
	return out
}

func (s *Side) lostWorkers(due, before float64) *Why {
	lost := s.losses(due-workerLossWindow, before, true)
	if len(lost) == 0 {
		return nil
	}
	var out []Event
	last := 0
	for _, d := range lost {
		if len(out) == 0 || d.second-last > burstSeconds {
			out = append(out, Event{Kind: "lost", Second: d.second, Done: d.second, End: d.second, Units: []Count{{Name: nameOf(d.kind)}}})
		}
		last = d.second
		out[len(out)-1].Units[0].Count++
	}
	return &Why{Kind: "lost", Unit: nameOf(lost[0].kind), Events: out}
}

func (s *Side) lostArmy(due, before float64) *Why {
	lost := s.losses(due-armyLossWindow, before, false)
	if len(lost) == 0 {
		return nil
	}
	var out []Event
	var all []Count
	last := 0
	for _, d := range lost {
		if len(out) == 0 || d.second-last > burstSeconds {
			out = append(out, Event{Kind: "lost", Second: d.second, Done: d.second, End: d.second})
		}
		last = d.second
		e := &out[len(out)-1]
		e.Units = counted(e.Units, nameOf(d.kind))
		all = counted(all, nameOf(d.kind))
	}
	for i := range out {
		byCount(out[i].Units)
		out[i].Units = out[i].Units[:min(2, len(out[i].Units))]
	}
	byCount(all)
	return &Why{Kind: "lost", Unit: all[0].Name, Events: out}
}

func counted(units []Count, name string) []Count {
	if i := slices.IndexFunc(units, func(u Count) bool { return u.Name == name }); i >= 0 {
		units[i].Count++
		return units
	}
	return append(units, Count{name, 1})
}

func byCount(units []Count) {
	slices.SortStableFunc(units, func(a, b Count) int { return b.Count - a.Count })
}

func (s *Side) waiting(i item) *Why {
	const chain, promptly = 4, 10
	var out []Event
	kind, until := i.kind, i.placed
	for range chain {
		blocker, ready, before := uint16(0), 0, 0
		for _, n := range needsOf(kind) {
			at := s.finished(n)
			if at == stillBuilding {
				continue
			}
			if float64(at) > i.due && (at > ready || at == ready && n > blocker) {
				blocker, ready = n, at
			}
		}
		if ready == 0 {
			break
		}
		for _, n := range needsOf(blocker) {
			if at := s.finished(n); at != stillBuilding {
				before = max(before, at)
			}
		}
		end := round(math.Min(float64(ready), until))
		out = append(out, Event{Kind: "building", Name: nameOf(blocker), Second: round(math.Max(i.due, float64(before))), Done: end, End: end})
		start, ok := s.earliest(blocker)
		if float64(before) <= i.due || !ok || start-before > promptly {
			break
		}
		kind = blocker
	}
	if len(out) == 0 {
		return nil
	}
	why := &Why{Kind: "building", Unit: out[len(out)-1].Name, Events: out}
	slices.SortStableFunc(why.Events, func(a, b Event) int { return cmp.Compare(a.Second, b.Second) })
	return why
}

func (s *Side) earliest(t uint16) (int, bool) {
	first, ok := 0, false
	for _, p := range s.made {
		if p.kind == t && !p.mistake && (!ok || p.start < first) {
			first, ok = p.start, true
		}
	}
	return first, ok
}

// waits is waiting for a building, unless that building itself was placed after heavy losses.
func (s *Side) waits(i item) *Why {
	const heavyArmyLoss, zergIncome, otherIncome = 400, 9, 13
	why := s.waiting(i)
	if why == nil {
		return nil
	}
	start, ok := int(i.placed), false
	for _, p := range s.made {
		if nameOf(p.kind) == why.Events[0].Name && !p.mistake && (!ok || p.start < start) {
			start, ok = p.start, true
		}
	}
	before := float64(start)
	dead := len(s.losses(i.due-90, before, true))
	income := float64(otherIncome)
	if s.race == 'Z' {
		income = zergIncome
	}
	if dead >= ruinousWorkers || dead >= minLosses && s.toll(i, income, true) >= enoughShare*i.late() {
		return s.lostWorkers(i.due, before)
	}
	worth := 0
	for _, d := range s.losses(i.due-armyLossWindow, before, false) {
		c := learned().cost(d.kind)
		worth += c.minerals + c.gas
	}
	if worth >= heavyArmyLoss && float64(worth)/income >= enoughShare*i.late() {
		return s.lostArmy(i.due, before)
	}
	return why
}

func (w *Why) end() float64 { return float64(w.Events[len(w.Events)-1].End) }

func (s *Side) gasStolen(due float64) (float64, bool) {
	for _, at := range s.enemyGas {
		if float64(at) < due {
			return float64(slices.Min(s.enemyGas)), true
		}
	}
	return 0, false
}

func (s *Side) atHome(i item) (fights, mine int, first, last int) {
	for _, d := range s.deaths {
		if float64(d.second) < i.due-25 || float64(d.second) >= i.placed || !d.fight || d.kind == spiderMine || d.kind == egg ||
			s.home.distance(d.x, d.y) >= .6*s.away.distance(d.x, d.y) {
			continue
		}
		if fights == 0 {
			first = d.second
		}
		last = d.second
		fights++
		if d.mine {
			mine++
		}
	}
	return fights, mine, first, last
}

// surplus is what the player bought beyond what progamers have by the time the item started, keeping the
// latest of each kind since the item's delay began. A building with its own place on the chart is early or
// late there, never an extra.
type surplus struct {
	kinds []uint16
	made  map[uint16][]production
}

func (x *surplus) cost(t uint16) int { return len(x.made[t]) * learned().cost(t).morph }

func (x *surplus) total() int {
	n := 0
	for _, t := range x.kinds {
		n += x.cost(t)
	}
	return n
}

func (s *Side) surplus(i item, onChart *chart) *surplus {
	by := &surplus{made: map[uint16][]production{}}
	for _, p := range s.made {
		if p.mistake || p.start <= 1 || p.start > purchasesKnownUntil || float64(p.start) >= i.placed-purchaseLead || p.kind == i.kind || isBase(p.kind) || onChart.has(p) {
			continue
		}
		if _, ok := by.made[p.kind]; !ok {
			by.kinds = append(by.kinds, p.kind)
		}
		by.made[p.kind] = append(by.made[p.kind], p)
	}
	by.kinds = slices.DeleteFunc(by.kinds, func(t uint16) bool {
		made := by.made[t]
		over := float64(len(made)) - i.ref.madeBy(t, math.Min(purchasesKnownUntil, math.Max(i.mid, i.placed)))
		if over < .5 || isWorker(t) || isSupply(t) {
			return true
		}
		slices.SortStableFunc(made, func(a, b production) int { return a.start - b.start })
		made = slices.DeleteFunc(made[len(made)-max(1, round(over)):], func(p production) bool { return float64(p.start) < i.since })
		by.made[t] = made
		return len(made) == 0
	})
	return by
}

func (x *surplus) why() *Why {
	kinds := slices.Clone(x.kinds)
	if slices.Contains(kinds, sporeColony) || slices.Contains(kinds, sunkenCol) {
		kinds = slices.DeleteFunc(kinds, func(t uint16) bool { return t == creepColony })
	}
	slices.SortStableFunc(kinds, func(a, b uint16) int { return x.cost(b) - x.cost(a) })
	var out []Event
	for _, t := range kinds[:min(2, len(kinds))] {
		out = append(out, bursts(x.made[t])...)
	}
	slices.SortStableFunc(out, func(a, b Event) int { return cmp.Compare(a.Second, b.Second) })
	return &Why{Kind: "extra", Unit: nameOf(kinds[0]), Events: out}
}

func bursts(made []production) []Event {
	var out []Event
	last := 0
	for _, p := range made {
		if len(out) == 0 || p.start-last > burstSeconds {
			out = append(out, Event{Kind: "extra", Second: p.start, Units: []Count{{Name: nameOf(p.kind)}}})
		}
		last = p.start
		e := &out[len(out)-1]
		e.Done = max(e.Done, p.done, p.start)
		e.End = e.Done
		e.Units[0].Count++
	}
	return out
}

func (s *Side) answer(made []production, kind uint16) *Why {
	matchup := string([]byte{s.race, 'v', s.rival})
	for _, pair := range learned().Sightings {
		if pair.matchup != matchup || pair.made != nameOf(kind) {
			continue
		}
		at := slices.IndexFunc(s.sightings, func(v sighting) bool { return nameOf(v.kind) == pair.saw })
		if at < 0 {
			continue
		}
		seen := s.sightings[at].second
		answered := slices.DeleteFunc(slices.Clone(made), func(p production) bool { return p.start <= seen || p.start > seen+answerSeconds })
		if len(answered) == 0 {
			continue
		}
		saw := Event{Kind: "saw", Word: pair.word, Second: seen, Done: seen, End: seen, Units: []Count{{pair.saw, 1}}}
		return &Why{Kind: "saw", Unit: pair.saw, Word: pair.word, Events: append([]Event{saw}, bursts(answered)...)}
	}
	return nil
}

func (s *Side) unspent(i item) *Why {
	cost := learned().cost(i.kind)
	var top, first *economy
	for k := range s.economy {
		e := &s.economy[k]
		if float64(e.second) < i.due || float64(e.second) >= i.placed || e.minerals < cost.minerals-8 || e.gas < cost.gas-4 {
			continue
		}
		if first == nil {
			first = e
		}
		if top == nil || e.minerals > top.minerals {
			top = e
		}
	}
	if top == nil {
		return nil
	}
	e := Event{Size: top.minerals}
	if cost.gas > 0 {
		e.Gas = top.gas
	}
	return spanned("minerals", float64(first.second), i.placed, e)
}

func (s *Side) mostMinerals(i item) int {
	most := 0
	for _, e := range s.economy {
		if float64(e.second) >= i.due && float64(e.second) < i.placed {
			most = max(most, e.minerals)
		}
	}
	return most
}

// why compares the player with progamers of the same build: facts of this game first, then what they bought
// instead, then what they left unspent or did not mine.
func (s *Side) why(i item, onChart *chart) *Why {
	const readyAnyway, sittingMoney, costsLittle = 2, 8, .35
	cost := learned().cost(i.kind)
	missing := s.missing(i)
	missing.seconds["ready"] = math.Max(0, missing.seconds["ready"]-readyAnyway)
	what, seconds := missing.most()
	if what == "" {
		return nil
	}
	span := func(kind string, e Event) *Why { return spanned(kind, i.due, i.placed, e) }
	if (what == "gas" || what == "minerals") && cost.gas > 0 || isGas(i.kind) {
		if at, ok := s.gasStolen(i.due); ok {
			return spanned("steal", at, i.placed, Event{Size: round(seconds)})
		}
	}
	if what != "building" {
		if why := s.setback(i, i.income); why != nil {
			return why
		}
	}
	switch what {
	case "building":
		return s.waits(i)
	case "gas":
		return span("gasShort", Event{Size: round(seconds)})
	case "busy":
		maker := nameOf(makers[i.kind])
		why := span("busy", Event{Name: maker, Size: round(seconds)})
		why.Unit = maker
		return why
	}
	extra := s.surplus(i, onChart)
	spent := float64(extra.total())
	bank := s.mostMinerals(i)
	ready := missing.seconds["ready"]
	if what == "ready" && (len(extra.kinds) == 0 || spent < math.Max(100, float64(cost.minerals)) || bank >= cost.minerals+150) {
		if fights, mine, first, last := s.atHome(i); mine >= 2 || fights >= 4 {
			return spanned("attacked", float64(first), float64(max(last, first+3)), Event{Size: fights})
		}
		return s.unspent(i)
	}
	at := min(curvePoints-1, int(i.due/curveSeconds))
	mined := i.ref.Mined
	behind := (mined[at]-s.minedBy(i.due))/i.income +
		math.Max(0, (mined[min(curvePoints-1, int(i.placed/curveSeconds))]-mined[at]-(s.minedBy(i.placed)-s.minedBy(i.due)))/i.income)
	if what != "ready" && behind >= spent/i.income && behind >= costsLittle*seconds {
		if len(s.losses(i.due-workerLossWindow, i.placed, true)) >= 2 {
			return s.lostWorkers(i.due, i.placed)
		}
		if fewer := i.ref.Workers[at] - s.workersAt(i.due); fewer >= 1.5 {
			return span("workers", Event{Size: round(fewer)})
		}
		return span("mined", Event{Size: round(behind)})
	}
	if what != "ready" && ready >= sittingMoney && ready > spent/i.income && bank >= cost.minerals {
		return s.unspent(i)
	}
	if len(extra.kinds) > 0 && spent/i.income >= costsLittle*math.Min(seconds, i.late()) {
		top := slices.MaxFunc(extra.kinds, func(a, b uint16) int { return extra.cost(a) - extra.cost(b) })
		if why := s.answer(extra.made[top], top); why != nil {
			return why
		}
		return extra.why()
	}
	if ready >= sittingMoney {
		return s.unspent(i)
	}
	return nil
}

func (s *Side) setback(i item, income float64) *Why {
	if n := len(s.losses(i.due-workerLossWindow, i.placed, true)); n >= ruinousWorkers || n >= minLosses && s.toll(i, income, true) >= enoughShare*i.late() {
		return s.lostWorkers(i.due, i.placed)
	}
	if n := len(s.losses(i.due-armyLossWindow, i.placed, false)); n >= minLosses && s.toll(i, income, false) >= enoughShare*i.late() {
		return s.lostArmy(i.due, i.placed)
	}
	return nil
}

// whyLater explains an item too late for its economy to be compared, by what is known to the end of the game
// and is big enough.
func (s *Side) whyLater(i item, onChart *chart) *Why {
	if why := s.waits(i); why != nil && (why.Kind == "lost" || why.end()-i.due >= enoughShare*i.late()) {
		return why
	}
	workers := s.toll(i, i.income, true) >= s.toll(i, i.income, false)
	n := len(s.losses(i.due-lossWindow(workers), i.placed, workers))
	if n >= minLosses && (workers && n >= ruinousWorkers || s.toll(i, i.income, workers) >= enoughShare*i.late()) {
		if workers {
			return s.lostWorkers(i.due, i.placed)
		}
		return s.lostArmy(i.due, i.placed)
	}
	if extra := s.surplus(i, onChart); len(extra.kinds) > 0 && float64(extra.total())/i.income >= enoughShare*i.late() {
		return extra.why()
	}
	return nil
}

// whyFromFacts explains a late item without progamer games to compare with, so it never says what was extra.
func (s *Side) whyFromFacts(i item) *Why {
	cost := learned().cost(i.kind)
	if cost.gas > 0 || isGas(i.kind) {
		if at, ok := s.gasStolen(i.due); ok {
			return spanned("steal", at, i.placed, Event{Size: round(i.late())})
		}
	}
	if why := s.waits(i); why != nil && (why.Kind == "lost" || why.end()-i.due >= enoughShare*i.late()) {
		return why
	}
	if why := s.worstSetback(i); why != nil {
		return why
	}
	missing := s.missing(i)
	switch what, seconds := missing.most(); {
	case what == "gas":
		return spanned("gasShort", i.due, i.placed, Event{Size: round(seconds)})
	case what == "ready" && !s.money:
		return spanned("minerals", i.due, i.placed, Event{Size: s.mostMinerals(i)})
	}
	return nil
}

func (s *Side) worstSetback(i item) *Why {
	income := s.income(i.due)
	workers := s.toll(i, income, true) >= s.toll(i, income, false)
	if len(s.losses(i.due-lossWindow(workers), i.placed, workers)) < minLosses || s.toll(i, income, workers) < enoughShare*i.late() {
		return nil
	}
	if workers {
		return s.lostWorkers(i.due, i.placed)
	}
	return s.lostArmy(i.due, i.placed)
}
