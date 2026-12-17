// Package buildstory says when each item of a player's opening was due, given what else they had made, and what
// held it up when it came late.
package buildstory

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sync"
)

const (
	gridSeconds  = 5
	curveSeconds = 3
	curvePoints  = 131
	madeSeconds  = 20
	// minReferenceGames is the fewest progamer games of a build that say what it normally has by a given time.
	minReferenceGames = 15
)

// learnedUnit is one kind of purchase that moves a step: its cost in seconds, and how many progamers
// normally have of it every gridSeconds.
type learnedUnit struct {
	Type    uint16
	Seconds float64
	Usual   []float64
}

func (u *learnedUnit) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&u.Type, &u.Seconds, &u.Usual})
}

// stepRange is the progamer range of one step. With a Mode, purchases beyond the usual ones move it; mode
// "extra" ignores having fewer than usual.
type stepRange struct {
	Type  uint16        `json:"type"`
	Nth   int           `json:"nth"`
	Mid   float64       `json:"mid"`
	Low   float64       `json:"lo"`
	High  float64       `json:"hi"`
	Mode  string        `json:"mode"`
	Shift float64       `json:"shift"`
	Units []learnedUnit `json:"units"`
	// Ref is the second the reference games below placed this step at.
	Ref float64 `json:"ref"`
	reference
}

// reference is how progamers on time stood: minerals mined and workers every curveSeconds, and how many of
// each thing they had made.
type reference struct {
	Mined   []float64 `json:"mined"`
	Workers []float64 `json:"workers"`
	Made    struct {
		From   int                  `json:"from"`
		Counts map[uint16][]float64 `json:"counts"`
	} `json:"made"`
}

type unitCost struct {
	name          string
	minerals, gas int
	// morph is the price without what it morphed from.
	morph int
}

func (u *unitCost) UnmarshalJSON(b []byte) error {
	var supply int
	return json.Unmarshal(b, &[]any{&u.name, &u.minerals, &u.gas, &supply, &u.morph})
}

type sightingPair struct{ matchup, saw, made, word string }

func (p *sightingPair) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&p.matchup, &p.saw, &p.made, &p.word})
}

// model is learned from progamer games the engine has played through. Keys join build, matchup, step or unit
// type, and how many bases came before.
type model struct {
	Steps  map[string]stepRange `json:"steps"`
	Known  []string             `json:"known"`
	Later  map[string]stepRange `json:"later"`
	Builds map[string]reference `json:"builds"`
	// Follows names the opening step whose move an item after the opening shares.
	Follows map[string]string   `json:"follows"`
	Units   map[uint16]unitCost `json:"units"`
	// Sightings are the pairs that made progamers buy more than usual across thousands of games.
	Sightings []sightingPair `json:"sightings"`
	known     map[string]bool
	types     map[string]uint16
}

//go:embed data/pro_model.json
var modelJSON []byte

var learned = sync.OnceValue(func() *model {
	m := &model{known: map[string]bool{}, types: map[string]uint16{}}
	if err := json.Unmarshal(modelJSON, m); err != nil {
		panic(fmt.Sprintf("buildstory: embedded model: %v", err))
	}
	for _, k := range m.Known {
		m.known[k] = true
	}
	for id, u := range m.Units {
		m.types[u.name] = id
	}
	for i, r := range researches {
		id := firstResearch + uint16(i)
		m.types[r.name] = id
		m.Units[id] = unitCost{name: r.name, minerals: r.minerals, gas: r.gas, morph: r.minerals}
	}
	return m
})

func (m *model) cost(t uint16) unitCost { return m.Units[t] }

// due is when the step was due given what the player had made by then, and how many of each kind of purchase
// they were over or under the usual. Each purchase before the step is due moves it, which can bring more
// purchases before it.
func (r *stepRange) due(made map[uint16][]int, placed float64) (float64, []float64) {
	if r.Mode == "" {
		return r.Mid, nil
	}
	const maxEarlier, maxLater = 60, 150
	over := make([]float64, len(r.Units))
	due := r.Mid + r.Shift
	for range 8 {
		cut := math.Min(due, placed)
		next := r.Mid + r.Shift
		for i := range r.Units {
			u := &r.Units[i]
			over[i] = float64(countBefore(made[u.Type], cut)) - u.usualAt(math.Min(cut, r.Mid))
			if r.Mode == "extra" {
				over[i] = math.Max(0, over[i])
			}
			next += over[i] * u.Seconds
		}
		next = math.Max(r.Mid-maxEarlier, math.Min(r.Mid+maxLater, next))
		if math.Abs(next-due) < .5 {
			return next, over
		}
		due = next
	}
	return due, over
}

func (u *learnedUnit) usualAt(second float64) float64 {
	return u.Usual[min(int(second/gridSeconds), len(u.Usual)-1)]
}

func countBefore(starts []int, cut float64) int {
	n := 0
	for _, s := range starts {
		if float64(s) < cut {
			n++
		}
	}
	return n
}

func (r *reference) income(mid float64) float64 {
	i := min(curvePoints-2, int((mid+3)/curveSeconds))
	return math.Max(1.5, (r.Mined[i]-r.Mined[max(0, i-6)])/18)
}

func (r *reference) madeBy(t uint16, second float64) float64 {
	counts := r.Made.Counts[t]
	if len(counts) == 0 {
		return 0
	}
	at := math.Max(0, math.Min(float64(len(counts)-1), (second-float64(r.Made.From))/madeSeconds))
	i := int(at)
	if i == len(counts)-1 {
		return counts[i]
	}
	return counts[i] + (counts[i+1]-counts[i])*(at-float64(i))
}
