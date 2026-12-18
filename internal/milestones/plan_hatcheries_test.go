package milestones

import (
	"slices"
	"testing"
)

func TestPlanHatcheriesReplaceTheBases(t *testing.T) {
	keys := func(defs []Milestone) []string {
		var out []string
		for _, m := range defs {
			out = append(out, m.Key)
		}
		return out
	}
	zvp := ByMatchup["ZvP"]
	if got := keys(ZergPlan{Name: "4 Hatch Hydra", Hatcheries: 4}.WithHatcheries(zvp)); !slices.Equal(got, []string{"hatchery:2", "hatchery:3", "hatchery:4", "Lair", "Hydralisk Den"}) {
		t.Errorf("Hydra plan: %v", got)
	}
	if got := keys(ZergPlan{Name: "2 Hatch Muta", Hatcheries: 2}.WithHatcheries(zvp)); !slices.Equal(got, []string{"hatchery:2", "Lair", "Mutalisk"}) {
		t.Errorf("Muta plan: %v", got)
	}
}

func TestPlanHatcheryRangeFallsBackToThePlan(t *testing.T) {
	p := ZergPlan{Name: "3 Hatch Muta", Hatcheries: 3, Opener: "bo_no_such_opener"}
	if _, ok := p.Range("ZvT", "hatchery:2"); !ok {
		t.Fatal("no range for the plan")
	}
	if _, ok := p.Range("ZvT", "hatchery:9"); ok {
		t.Fatal("a Hatchery the plan never counts has a range")
	}
}
