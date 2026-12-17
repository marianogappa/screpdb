package dashboard

import (
	"math"
	"sort"

	"github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

const buildOrderUsualMinGames = 3

// openingTimes is when one game's opening steps were placed, by step key.
type openingTimes map[string]int64

// usualOpenings lists the player's other games with the same build order, at any supply: their 18 Nexus games alone
// could never show that an 18 Nexus is late for them.
func (d *Dashboard) usualOpenings(bo *markers.Marker, playerKey string, replayID int64) []openingTimes {
	var out []openingTimes
	for _, key := range markers.FamilyKeys(bo.Family()) {
		if history, err := d.dbStore.ListPlayerBuildOrderPayloads(d.ctx, playerKey, key, replayID); err == nil {
			out = append(out, openingTimesOf(markers.ByFeatureKey(key), history, replayID)...)
		}
	}
	return out
}

func openingTimesOf(bo *markers.Marker, history []db.PlayerBuildOrderPayload, replayID int64) []openingTimes {
	var out []openingTimes
	for _, game := range history {
		if game.ReplayID == replayID {
			continue
		}
		times := openingTimes{}
		for i, a := range markers.DecodeExpertActuals([]byte(game.Payload)) {
			if i < len(bo.Expert) && a.Found {
				times[bo.Expert[i].Key] = int64(a.Second)
			}
		}
		out = append(out, times)
	}
	return out
}

// applyUsualTimings sets each step's median second, and the middle half of its spread, over the given games.
func applyUsualTimings(events []workflowMarkerEvent, games []openingTimes) {
	seconds := make([][]int64, len(events))
	for _, game := range games {
		for idx, e := range events {
			if second, ok := game[e.Key]; ok && !e.NoExpert {
				seconds[idx] = append(seconds[idx], second)
			}
		}
	}
	for idx := range events {
		if len(seconds[idx]) < buildOrderUsualMinGames {
			continue
		}
		sorted := append([]int64(nil), seconds[idx]...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		events[idx].UsualSecond = quantileInt64(sorted, 0.5)
		events[idx].UsualLowSecond = quantileInt64(sorted, 0.25)
		events[idx].UsualHighSecond = quantileInt64(sorted, 0.75)
		events[idx].UsualGames = len(sorted)
	}
}

func quantileInt64(sorted []int64, q float64) int64 {
	pos := q * float64(len(sorted)-1)
	lo := int(pos)
	if lo+1 >= len(sorted) {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo] + int64(math.Round(frac*float64(sorted[lo+1]-sorted[lo])))
}
