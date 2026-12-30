package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/icza/screp/repparser"
)

func TestAPMAtCountsTheLastHalfMinute(t *testing.T) {
	var frames []int32
	for s := 0; s < 60; s++ {
		frames = append(frames, FrameAt(s), FrameAt(s)+1)
	}
	a := Actions{3: frames}
	for second, want := range map[int]int{0: 24, 10: 120, 45: 120, 59: 120, 74: 60, 95: 0} {
		if got := a.APMAt(3, second); got != want {
			t.Errorf("at %ds: %d, want %d", second, got, want)
		}
	}
	if got := a.APMAt(4, 45); got != 0 {
		t.Errorf("a player with no commands has %d APM", got)
	}
}

func TestActionsOfCountsTheCommandsOfTheGameAPM(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "testdata", "replays", "SomaJyJ.rep"))
	if err != nil {
		t.Fatal(err)
	}
	actions, err := ActionsOf(b)
	if err != nil {
		t.Fatal(err)
	}
	r, err := repparser.ParseConfig(b, repparser.Config{Commands: true})
	if err != nil {
		t.Fatal(err)
	}
	r.Compute()
	for _, p := range r.Header.Players {
		if got, want := len(actions[int8(p.SlotID)]), int(r.Computed.PIDPlayerDescs[p.ID].CmdCount); got != want || want == 0 {
			t.Errorf("%s: %d actions, want %d", p.Name, got, want)
		}
	}
	if _, err := ActionsOf([]byte("not a replay")); err == nil {
		t.Error("read a file that is no replay")
	}
}
