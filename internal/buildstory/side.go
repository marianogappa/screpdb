package buildstory

import (
	"math"
	"slices"
	"sort"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	// framesPerSecond and rounding to the nearest second are how the model's games were measured.
	framesPerSecond = 23.81
	// mistakeSeconds: cancelled sooner than that, it was never meant.
	mistakeSeconds = 20
	killed         = 1
	// purchaseLead keeps what started together with an item from counting as bought before it.
	purchaseLead  = .5
	stillBuilding = math.MaxInt
)

type production struct {
	start, done int
	kind        uint16
	x, y        int32
	mistake     bool
}

type economy struct{ second, minerals, gas, mined, workers int }

type death struct {
	second int
	kind   uint16
	mine   bool
	// byEnemy says an opponent killed one of this player's, and fight that either side killed the other's.
	byEnemy, fight bool
	x, y           int32
}

type sighting struct {
	second int
	kind   uint16
}

type point struct{ x, y int32 }

type Side struct {
	made      []production
	economy   []economy
	deaths    []death
	sightings []sighting
	// enemyGas is when opponents took geysers nearer this player's start than their own.
	enemyGas    []int
	home, away  *point
	race, rival byte
	money       bool
	until       int
}

func second(frame int32) int {
	if frame < 0 {
		return -1
	}
	return int(float64(frame)/framesPerSecond + .5)
}

func round(v float64) int { return int(math.RoundToEven(v)) }

// NewSide reads a player's game from the digest. race and rival are race initials; rival is 0 when the
// player faced more than one opponent.
func NewSide(d *engine.Digest, slot int8, enemies []int8, race, rival byte, money bool) *Side {
	s := &Side{race: race, rival: rival, money: money, until: second(d.TrustedUntil())}
	enemy := func(owner int8) bool { return slices.Contains(enemies, owner) }
	for _, u := range d.Initial {
		if !isBase(u.Type) {
			continue
		}
		if u.Owner == slot {
			s.home = &point{u.X, u.Y}
		} else if len(enemies) == 1 && enemy(u.Owner) {
			s.away = &point{u.X, u.Y}
		}
	}
	for _, p := range d.Productions {
		if enemy(p.Owner) && isGas(p.Type) && s.nearHome(p.X, p.Y) {
			s.enemyGas = append(s.enemyGas, second(p.Start))
		}
		if p.Owner != slot {
			continue
		}
		m := production{start: second(p.Start), done: second(p.Complete), kind: p.Type, x: p.X, y: p.Y}
		cancel := second(p.Cancel)
		m.mistake = cancel >= 0 && cancel-m.start < mistakeSeconds
		s.made = append(s.made, m)
	}
	const sampleSeconds = 3
	last := -sampleSeconds
	for _, e := range d.Economy {
		if at := second(e.Frame); e.Owner == slot && at >= last+sampleSeconds {
			last = at
			s.economy = append(s.economy, economy{at, int(e.Minerals), int(e.Gas), int(e.GatheredMinerals), int(e.Workers)})
		}
	}
	for _, x := range d.Deaths {
		if x.Reason != killed || x.Owner != slot && !enemy(x.Owner) {
			continue
		}
		s.deaths = append(s.deaths, death{
			second: second(x.Frame), kind: x.Type, mine: x.Owner == slot, x: x.X, y: x.Y,
			byEnemy: x.Owner == slot && enemy(x.KillerOwner),
			fight:   x.KillerOwner >= 0 && x.KillerOwner != x.Owner,
		})
	}
	for _, v := range d.Sightings {
		if v.Viewer == slot {
			s.sightings = append(s.sightings, sighting{second(v.Frame), v.Type})
		}
	}
	return s
}

func (s *Side) nearHome(x, y int32) bool {
	const teamGasPixels = 400
	if s.away == nil {
		return s.home != nil && s.home.distance(x, y) < teamGasPixels
	}
	return s.home.distance(x, y) < .5*s.away.distance(x, y)
}

func (p *point) distance(x, y int32) float64 {
	if p == nil {
		return 1e9
	}
	return math.Hypot(float64(p.x-x), float64(p.y-y))
}

func nameOf(t uint16) string {
	if t >= firstResearch {
		return researches[t-firstResearch].name
	}
	if u := repcmd.UnitByID(t); u != nil {
		return u.Name
	}
	return ""
}

func (s *Side) placed(t uint16, n int) (int, bool) {
	for _, p := range s.made {
		if p.kind == t && !p.mistake && p.start >= 0 {
			if n--; n <= 0 {
				return p.start, true
			}
		}
	}
	return 0, false
}

func (s *Side) finished(t uint16) int {
	first := stillBuilding
	for _, p := range s.made {
		if p.kind == t && !p.mistake && p.done > 0 {
			first = min(first, p.done)
		}
	}
	return first
}

// bases is how many town halls were started before an item: one more or one fewer makes it a different build.
func (s *Side) bases(before float64) int {
	n := 0
	for _, p := range s.made {
		if isBase(p.kind) && !p.mistake && p.start > 1 && float64(p.start) < before-purchaseLead {
			n++
		}
	}
	return n
}

func (s *Side) purchases(except uint16) map[uint16][]int {
	out := map[uint16][]int{}
	for _, p := range s.made {
		if !p.mistake && p.kind != except && !isBase(p.kind) {
			out[p.kind] = append(out[p.kind], p.start)
		}
	}
	return out
}

func (s *Side) minedBy(at float64) float64 {
	return s.interpolate(at, func(e economy) int { return e.mined })
}

func (s *Side) workersAt(at float64) float64 {
	return s.interpolate(at, func(e economy) int { return e.workers })
}

func (s *Side) interpolate(at float64, value func(economy) int) float64 {
	if len(s.economy) == 0 {
		return 0
	}
	i := sort.Search(len(s.economy), func(i int) bool { return float64(s.economy[i].second) >= at })
	if i == 0 {
		return float64(value(s.economy[0]))
	}
	if i == len(s.economy) {
		return float64(value(s.economy[i-1]))
	}
	a, b := s.economy[i-1], s.economy[i]
	return float64(value(a)) + float64(value(b)-value(a))*(at-float64(a.second))/float64(max(1, b.second-a.second))
}

func (s *Side) income(at float64) float64 {
	return math.Max(1.5, (s.minedBy(at+3)-s.minedBy(at-15))/18)
}
