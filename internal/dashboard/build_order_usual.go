package dashboard

import (
	"math"
	"sort"

	"github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

const buildOrderUsualMinGames = 3

// applyUsualTimings sets each step's median second, and the middle half of its spread, over the player's
// other games with the same build order.
func applyUsualTimings(events []workflowMarkerEvent, history []db.PlayerBuildOrderPayload, replayID int64) {
	seconds := make([][]int64, len(events))
	for _, game := range history {
		if game.ReplayID == replayID {
			continue
		}
		actuals := markers.DecodeExpertActuals([]byte(game.Payload))
		for idx, e := range events {
			if slot := e.expertSlot - 1; slot >= 0 && slot < len(actuals) && actuals[slot].Found {
				seconds[idx] = append(seconds[idx], int64(actuals[slot].Second))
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
