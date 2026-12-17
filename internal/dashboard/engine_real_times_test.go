package dashboard

import "testing"

func TestRealTimesDate(t *testing.T) {
	made := func() *realTimes {
		return &realTimes{until: 600, made: []madeThing{
			{subject: "Spawning Pool", start: 125, done: 176},
			{subject: "Gateway", start: 80, done: 120},
			{subject: "Gateway", start: 81, done: 121},
		}}
	}
	for _, c := range []struct {
		name                          string
		subject                       string
		ordered                       int64
		reached                       bool
		second, placed, done, repeats int64
	}{
		{"the walk is kept apart from the order", "Gateway", 79, true, 79, 80, 120, 1},
		{"two orders never share a building", "Gateway", 79, true, 79, 81, 121, 2},
		{"a click that came to nothing gives way to the real one", "Spawning Pool", 80, true, 125, 125, 176, 1},
		{"a click nothing ever came of is dropped", "Forge", 80, false, 0, 0, 0, 1},
		{"nothing is redated once the engine may have strayed", "Forge", 590, true, 590, 0, 0, 1},
	} {
		r := made()
		var reached bool
		var second, placed, done int64
		for range c.repeats {
			reached, second, placed, done = r.date(true, c.subject, c.ordered)
		}
		if reached != c.reached || second != c.second || placed != c.placed || done != c.done {
			t.Errorf("%s: got %v %d %d %d", c.name, reached, second, placed, done)
		}
	}
	if reached, second, _, _ := (*realTimes)(nil).date(true, "Forge", 80); !reached || second != 80 {
		t.Error("without the engine the orders stand")
	}
}
