package milestones

import (
	"slices"
	"strings"
	"testing"
)

func TestOpenerSubjectsHaveTimes(t *testing.T) {
	for matchup, byBO := range byOpener() {
		for bo, defs := range byBO {
			seen := map[string]bool{}
			for _, d := range defs {
				for _, s := range []string{d.Subject, d.Opp} {
					if s != "" && !IsBase(s) && BuildSeconds(s) == 0 {
						t.Errorf("%s %s: %q has no build or research time", matchup, bo, s)
					}
				}
				if d.Opp != "" && seen[d.Opp] {
					t.Errorf("%s %s: opponent's %q is paired twice", matchup, bo, d.Opp)
				}
				seen[d.Opp] = true
			}
		}
	}
}

func TestOpenerBaseKeys(t *testing.T) {
	m := openerMilestone(openerRow{Key: "base:3", Opp: "base:3"})
	if m.Key != Third || m.Kind != KindBase || m.Nth != 2 || m.Opp != Third {
		t.Fatalf("got %+v", m)
	}
	if m := openerMilestone(openerRow{Key: "Spider Mines", Opp: "Observer"}); m.Kind != KindResearch || m.Opp != "Observer" {
		t.Fatalf("got %+v", m)
	}
}

func TestOpenerBranchesHaveTheirOpener(t *testing.T) {
	for matchup, byBO := range byOpener() {
		for line := range byBO {
			opener, branch, ok := strings.Cut(line, branchSep)
			if !ok {
				continue
			}
			if _, ok := byBO[opener]; !ok {
				t.Errorf("%s %s: no milestones for opener %q to fall back on", matchup, line, opener)
			}
			if _, early := earlyBranches[opener][branch]; !early && !slices.Contains(branchBuildings[matchup[0]], branch) {
				t.Errorf("%s %s: %q is not a branch building or an early branch", matchup, line, branch)
			}
		}
	}
}

func TestWideRangesAreNotShown(t *testing.T) {
	tight := Range{N: 50, P: [5]int{100, 110, 130, 160, 200}}
	wide := Range{N: 50, P: [5]int{100, 110, 160, 190, 260}}
	if !usable("Spire", tight) || usable("Spire", wide) {
		t.Fatal("a building's range is shown only when its middle half is within a minute")
	}
	if !usable("Mutalisk", wide) {
		t.Fatal("a unit's range may span up to a minute and a half")
	}
}
