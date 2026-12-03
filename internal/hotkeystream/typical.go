package hotkeystream

import (
	"math"
	"slices"
	"sort"
)

// A per-minute vote across many games can stitch together a layout no game ever had, so a card also shows
// one real game: the medoid of the player's games by layout. On 68 progamer profiles it is closer to the
// player's games than the aggregate in 66.

// TypicalGame is one real game's hotkeys, chosen as the most representative of a set of games.
type TypicalGame struct {
	Keys []KeySignature `json:"keys"`
	// Matches counts the games, this one included, whose layout is close to it.
	Matches int `json:"matches"`
	// Opponents names the opponent races this style is played against, when a player's two styles split by
	// matchup.
	Opponents []string `json:"opponents,omitempty"`
}

const (
	typicalBucketMinutes = 3
	typicalBuckets       = 5
	// typicalMatchSimilarity is the layout cosine above which two games count as the same layout. Two games
	// of the same progamer score 0.85 at the median.
	typicalMatchSimilarity = 0.8
	typicalMinPresses      = 2
	typicalLongGameSeconds = 18 * 60
	typicalMinLongGames    = 3
	// A second style needs enough games to be told apart from noise.
	typicalMinGamesForAlternate = 10
	typicalMinAlternateMatches  = 3
	// A style is labelled by matchup when these opponents make up typicalMatchupShare of its games and at most
	// typicalMatchupLeak of the other style's.
	typicalMatchupShare = 0.8
	typicalMatchupLeak  = 0.2
)

var opponentOrder = []string{"Zerg", "Terran", "Protoss"}

// gameLayout is what each key held in each early game phase, as press counts, and how many phases the game
// lasted. Later minutes are left out so a long game compares fairly with the many short ones.
type gameLayout struct {
	presses []float64
	phases  int
}

func typicalLayout(events []Event) gameLayout {
	v := make([]float64, 10*typicalBuckets*len(layoutCategories))
	current := map[byte]string{}
	for _, e := range events {
		if e.Group > 9 {
			continue
		}
		switch e.Type {
		case TypeAssignUnits:
			current[e.Group] = CategoryUnits
		case TypeAssignBuilding:
			current[e.Group] = CategoryOf(BuildingName(e.Building))
		default:
			cat := categoryIndex(current[e.Group])
			bucket := int(e.Sec) / 60 / typicalBucketMinutes
			if cat < 0 || bucket >= typicalBuckets {
				continue
			}
			v[(int(e.Group)*typicalBuckets+bucket)*len(layoutCategories)+cat]++
		}
	}
	phases := min(typicalBuckets, int(lastSecond(events))/60/typicalBucketMinutes+1)
	return gameLayout{presses: v, phases: phases}
}

func categoryIndex(cat string) int {
	for i, c := range layoutCategories {
		if c == cat {
			return i
		}
	}
	return -1
}

// similarity compares two games over the phases both lasted, so a short game is not unlike a long one just
// for having ended.
func similarity(a, b gameLayout) float64 {
	phases := min(a.phases, b.phases)
	var dot, na, nb float64
	for i := range a.presses {
		if (i/len(layoutCategories))%typicalBuckets >= phases {
			continue
		}
		dot += a.presses[i] * b.presses[i]
		na += a.presses[i] * a.presses[i]
		nb += b.presses[i] * b.presses[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

// TypicalGames picks the most representative game and, when fewer than half the games resemble it, the most
// representative of the rest as a second style, larger style first. opponents holds each game's opponent race
// ("" when unknown) and labels the styles when they split by matchup.
func TypicalGames(games [][]Event, opponents []string) (typical, alternate *TypicalGame) {
	if len(games) == 0 {
		return nil, nil
	}
	layouts := make([]gameLayout, len(games))
	for i, g := range games {
		layouts[i] = typicalLayout(g)
	}
	all := make([]int, len(games))
	for i := range all {
		all[i] = i
	}
	best, matched := medoid(games, layouts, all)
	if best < 0 {
		return nil, nil
	}
	typical = &TypicalGame{Keys: gameKeys(games[best]), Matches: len(matched)}
	if 2*len(matched) >= len(games) || len(games) < typicalMinGamesForAlternate {
		return typical, nil
	}
	rest := slices.DeleteFunc(slices.Clone(all), func(i int) bool { return slices.Contains(matched, i) })
	second, secondMatched := medoid(games, layouts, rest)
	if second < 0 || len(secondMatched) < typicalMinAlternateMatches {
		return typical, nil
	}
	alternate = &TypicalGame{Keys: gameKeys(games[second]), Matches: len(secondMatched)}
	if len(opponents) == len(games) {
		typical.Opponents, alternate.Opponents = matchupLabels(pick(opponents, matched), pick(opponents, secondMatched))
	}
	if alternate.Matches > typical.Matches {
		typical, alternate = alternate, typical
	}
	return typical, alternate
}

func pick(values []string, indexes []int) []string {
	out := make([]string, len(indexes))
	for i, idx := range indexes {
		out[i] = values[idx]
	}
	return out
}

// matchupLabels names each style's matchups when the two styles split by them: a style's label is its fewest
// opponent races covering typicalMatchupShare of its games, played in at most typicalMatchupLeak of the other.
func matchupLabels(a, b []string) ([]string, []string) {
	labelA, labelB := dominantOpponents(a), dominantOpponents(b)
	if labelA == nil || labelB == nil || share(b, labelA) > typicalMatchupLeak || share(a, labelB) > typicalMatchupLeak {
		return nil, nil
	}
	return labelA, labelB
}

func dominantOpponents(opponents []string) []string {
	counts := map[string]int{}
	for _, o := range opponents {
		counts[o]++
	}
	races := slices.Clone(opponentOrder)
	sort.SliceStable(races, func(i, j int) bool { return counts[races[i]] > counts[races[j]] })
	var label []string
	for _, race := range races[:len(races)-1] {
		if counts[race] == 0 {
			break
		}
		label = append(label, race)
		if share(opponents, label) >= typicalMatchupShare {
			return sortedRaces(label)
		}
	}
	return nil
}

func share(opponents, races []string) float64 {
	if len(opponents) == 0 {
		return 0
	}
	n := 0
	for _, o := range opponents {
		if slices.Contains(races, o) {
			n++
		}
	}
	return float64(n) / float64(len(opponents))
}

func sortedRaces(races []string) []string {
	return slices.DeleteFunc(slices.Clone(opponentOrder), func(r string) bool { return !slices.Contains(races, r) })
}

// medoid is the game among candidates most similar to the others, and the candidates close to it. The card
// covers the late game, but most ladder games end before minute 14, so only long games are eligible: those
// reaching typicalLongGameSeconds when enough do, else the longest quarter.
func medoid(games [][]Event, layouts []gameLayout, candidates []int) (int, []int) {
	if len(candidates) == 0 {
		return -1, nil
	}
	lengths := make([]int32, len(candidates))
	for i, c := range candidates {
		lengths[i] = lastSecond(games[c])
	}
	sorted := slices.Clone(lengths)
	slices.Sort(sorted)
	minLength := sorted[len(sorted)*3/4]
	if len(sorted) >= typicalMinLongGames && sorted[len(sorted)-typicalMinLongGames] >= typicalLongGameSeconds {
		minLength = typicalLongGameSeconds
	}

	best, bestScore := -1, -1.0
	for i, c := range candidates {
		if lengths[i] < minLength {
			continue
		}
		score := 0.0
		for _, o := range candidates {
			if o != c {
				score += similarity(layouts[c], layouts[o])
			}
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	var matched []int
	for _, o := range candidates {
		if o == best || similarity(layouts[best], layouts[o]) >= typicalMatchSimilarity {
			matched = append(matched, o)
		}
	}
	return best, matched
}

func lastSecond(events []Event) int32 {
	var last int32
	for _, e := range events {
		last = max(last, e.Sec)
	}
	return last
}

// gameKeys is one game's hotkeys as signature keys: each run is a stretch of minutes in which presses of the
// key selected the same content.
func gameKeys(events []Event) []KeySignature {
	current := map[int]string{}
	perMinute := map[int]map[int]map[string]int{}
	assigns := map[int]map[int]int{}
	uses := map[int]int{}
	countsByCat := map[int]map[string][]int{}
	unitCounts := map[int][]int{}
	for _, e := range events {
		if e.Group > 9 {
			continue
		}
		k, m := int(e.Group), int(e.Sec)/60
		switch e.Type {
		case TypeAssignUnits, TypeAssignBuilding:
			if e.Type == TypeAssignUnits {
				current[k] = unitCategory(e.Unit)
				if e.Count > 0 {
					unitCounts[k] = append(unitCounts[k], int(e.Count))
					if countsByCat[k] == nil {
						countsByCat[k] = map[string][]int{}
					}
					countsByCat[k][current[k]] = append(countsByCat[k][current[k]], int(e.Count))
				}
			} else {
				current[k] = CategoryOf(BuildingName(e.Building))
			}
			if m <= signatureMaxMinute {
				if assigns[k] == nil {
					assigns[k] = map[int]int{}
				}
				assigns[k][m]++
			}
		default:
			uses[k]++
			if current[k] == "" || m > signatureMaxMinute {
				continue
			}
			if perMinute[k] == nil {
				perMinute[k] = map[int]map[string]int{}
			}
			if perMinute[k][m] == nil {
				perMinute[k][m] = map[string]int{}
			}
			perMinute[k][m][current[k]]++
		}
	}

	var keys []KeySignature
	for _, k := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0} {
		if uses[k] < typicalMinPresses || len(perMinute[k]) == 0 {
			continue
		}
		var runs []KeyRun
		for m := 0; m <= signatureMaxMinute; m++ {
			counts := perMinute[k][m]
			if counts == nil {
				continue
			}
			best, bestN := "", 0
			for _, c := range sortedCategories(counts) {
				if counts[c] > bestN {
					best, bestN = c, counts[c]
				}
			}
			if n := len(runs); n > 0 && runs[n-1].Category == best {
				runs[n-1].EndMin = m
				continue
			}
			runs = append(runs, KeyRun{StartMin: m, EndMin: m, Category: best})
		}
		for i := range runs {
			cat := runs[i].Category
			runs[i].Category, runs[i].Unit = splitCategory(cat)
			if counts := countsByCat[k][cat]; runs[i].Unit != "" && len(counts) > 0 {
				runs[i].MedianCount = median(counts)
			}
		}
		ks := KeySignature{Key: k, Runs: runs, AssignRuns: assignSpans(assigns[k]), Uses: uses[k]}
		if counts := unitCounts[k]; len(counts) > 0 {
			ks.MedianCount = median(counts)
		}
		keys = append(keys, ks)
	}
	return keys
}

func sortedCategories(counts map[string]int) []string {
	out := make([]string, 0, len(counts))
	for c := range counts {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// assignSpans are the minutes a key was assigned, without the press counts the card only reads off aggregates.
func assignSpans(perMinute map[int]int) []KeyRun {
	runs := assignRunsFor(perMinute)
	for i := range runs {
		runs[i].Presses, runs[i].Share = 0, 0
	}
	return runs
}
