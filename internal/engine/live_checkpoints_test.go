package engine

import (
	"testing"
	"time"
)

func TestLiveCheckpointsKeepTheirSpacingAndStopWhenUnwanted(t *testing.T) {
	wanted := true
	var got []int32
	l := &LiveCheckpoints{Every: time.Second, Wanted: func() bool { return wanted }, Emit: func(c Checkpoint) { got = append(got, c.Frame) }}
	if l.due(500 * time.Millisecond) {
		t.Fatal("a checkpoint before the first interval")
	}
	if !l.due(time.Second) {
		t.Fatal("no checkpoint after an interval")
	}
	l.add(Checkpoint{Frame: 24, Elapsed: time.Second}, 200*time.Millisecond)
	if l.due(2500 * time.Millisecond) {
		t.Fatal("a costly checkpoint must space the next one further")
	}
	if !l.due(3 * time.Second) {
		t.Fatal("no checkpoint once the cost is spread")
	}
	wanted = false
	if l.due(10 * time.Second) {
		t.Fatal("a checkpoint nobody wants")
	}
	if len(got) != 1 || got[0] != 24 {
		t.Fatalf("emitted %v", got)
	}
}
