package skill

import (
	"testing"

	"github.com/icza/screp/rep/repcmd"
)

func TestRecallHabitsCountArmyGroupsWithATenthOfTheRecalls(t *testing.T) {
	const marine = 0x00
	at := func(s int) int { return fromFrame + s*sec }
	var cmds []repcmd.Cmd
	for i := range 12 {
		cmds = append(cmds, recall(at(i*5), 1), order(at(i*5)+5))
	}
	for i := range 6 {
		cmds = append(cmds, recall(at(70+i*5), 2), recall(at(70+i*5)+3, 2), order(at(70+i*5)+10))
	}
	cmds = append(cmds,
		recall(at(110), 3), order(at(110)+5),
		recall(at(112), 4), train(at(112)+5, marine),
		recall(at(0)-sec, 5), order(at(0)-sec+5),
	)
	got := RecallHabitsOf(cmds, int32(at(180)))[1]
	if got.ArmyGroups != 2 {
		t.Fatalf("groups 1 and 2 carry the army, 3 is under a tenth, 4 trains, 5 is before 2:00: got %d", got.ArmyGroups)
	}
	if RecallHabitsOf(cmds, int32(at(30))) != nil {
		t.Fatal("under a minute past 2:00 measures nothing")
	}
}
