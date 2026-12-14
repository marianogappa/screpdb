package milestones

import (
	"math"
	"sort"
)

// NewReorders finds, among one line's progamer sides, each milestone pair taken in an order fewer than half
// of the sides that reached both took, and the later milestone's range over the sides that took it in
// that order. Keyed by the later milestone, then the earlier one.
func NewReorders(sides []map[string]int) map[string]map[string]Range {
	type pair struct{ before, after string }
	both := map[pair]int{}
	inOrder := map[pair][]int{}
	for _, side := range sides {
		for e, es := range side {
			for m, ms := range side {
				if e == m {
					continue
				}
				p := pair{e, m}
				both[p]++
				if es < ms {
					inOrder[p] = append(inOrder[p], ms)
				}
			}
		}
	}
	out := map[string]map[string]Range{}
	for p, n := range both {
		secs := inOrder[p]
		if len(secs) == 0 || 2*len(secs) >= n {
			continue
		}
		sort.Ints(secs)
		if out[p.after] == nil {
			out[p.after] = map[string]Range{}
		}
		out[p.after][p.before] = Range{
			N:     len(secs),
			Reach: math.Round(float64(len(secs))/float64(n)*100) / 100,
			P:     [5]int{quantile(secs, .1), quantile(secs, .25), quantile(secs, .5), quantile(secs, .75), quantile(secs, .9)},
		}
	}
	return out
}

func quantile(sorted []int, q float64) int {
	pos := q * float64(len(sorted)-1)
	lo := int(pos)
	if lo+1 >= len(sorted) {
		return sorted[lo]
	}
	return sorted[lo] + int(math.Round((pos-float64(lo))*float64(sorted[lo+1]-sorted[lo])))
}

// Reordered is the progamer range for key when the player took earlier milestones first in orders few
// progamers on the line take: the range over the progamers of the rarest of those orders, ok false when too
// few took it to show one. reordered is false when nothing the player took first is unusual, and the
// line's range stands.
func (p *ProRanges) Reordered(matchup, line, key string, seconds map[string]int) (r Range, reordered, ok bool) {
	at, reached := seconds[key]
	if !reached {
		return Range{}, false, false
	}
	for before, rng := range p.Reorders[matchup][line][key] {
		s, took := seconds[before]
		if !took || s >= at {
			continue
		}
		if !reordered || rng.N < r.N {
			r = rng
		}
		reordered = true
	}
	return r, reordered, reordered && usable(key, r)
}
