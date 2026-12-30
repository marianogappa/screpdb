package engine

import (
	"io"
	"log"
	"slices"
	"sort"

	"github.com/icza/screp/repparser"
)

const (
	apmWindowSeconds = 30
	// apmLeastSeconds keeps the first commands of a game from reading as hundreds of actions a minute.
	apmLeastSeconds = 5
)

// Actions are the frames of each player's commands, in order, by slot. They are the commands a game's APM counts.
type Actions map[int8][]int32

// ActionsOf reads the commands of a replay file.
func ActionsOf(replay []byte) (Actions, error) {
	parsed, err := repparser.ParseConfig(replay, repparser.Config{Commands: true, Logger: log.New(io.Discard, "", 0)})
	if err != nil {
		return nil, err
	}
	out := Actions{}
	if parsed.Commands == nil {
		return out, nil
	}
	slotOf := slotsByPlayerID(parsed)
	for _, c := range parsed.Commands.Cmds {
		base := c.BaseCmd()
		if slot, ok := slotOf[base.PlayerID]; ok {
			out[slot] = append(out[slot], int32(base.Frame))
		}
	}
	for _, frames := range out {
		slices.Sort(frames)
	}
	return out, nil
}

// APMAt is a player's actions per minute over the seconds that lead to second.
func (a Actions) APMAt(slot int8, second int) int {
	window := min(max(second, apmLeastSeconds), apmWindowSeconds)
	frames := a[slot]
	upTo := func(frame int32) int {
		return sort.Search(len(frames), func(i int) bool { return frames[i] >= frame })
	}
	to := FrameAt(second + 1)
	return (upTo(to) - upTo(to-FrameAt(window))) * 60 / window
}
