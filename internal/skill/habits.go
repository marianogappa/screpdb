package skill

import "github.com/icza/screp/rep/repcmd"

// RecallHabits describe how a player uses hotkeys, beyond how often: an insight can only give advice that fits
// what the player already does.
type RecallHabits struct {
	// ArmyGroups is how many groups carried at least a tenth of the army recalls.
	ArmyGroups int
}

const minGroupShare = 0.1

// RecallHabitsOf measures every player in cmds over a game of endFrame frames, keyed by replay player ID.
func RecallHabitsOf(cmds []repcmd.Cmd, endFrame int32) map[byte]RecallHabits {
	if endFrame-fromFrame < 60*1000/millisPerFrame {
		return nil
	}
	byPlayer := map[byte][]repcmd.Cmd{}
	for _, c := range cmds {
		id := c.BaseCmd().PlayerID
		byPlayer[id] = append(byPlayer[id], c)
	}
	out := map[byte]RecallHabits{}
	for id, own := range byPlayer {
		army := map[byte]float64{}
		var total float64
		for i := 0; i < len(own); i++ {
			h, ok := hotkeySelect(own[i])
			if !ok || int32(own[i].BaseCmd().Frame) < fromFrame {
				continue
			}
			last := own[i].BaseCmd().Frame
			j := i + 1
			for ; j < len(own); j++ {
				n, ok := hotkeySelect(own[j])
				if !ok || n.Group != h.Group || int32(own[j].BaseCmd().Frame-last) > doubleTapFrames {
					break
				}
				last = own[j].BaseCmd().Frame
			}
			if action, ok := actionBeforeReselecting(own[j:]); ok && armyAction(action) {
				army[h.Group]++
				total++
			}
			i = j - 1
		}
		var r RecallHabits
		for _, n := range army {
			if n/total >= minGroupShare {
				r.ArmyGroups++
			}
		}
		out[id] = r
	}
	return out
}
