package markers

import (
	"slices"
	"testing"
)

func TestEveryRungRefinesARealOpenerAndStandsNextToIt(t *testing.T) {
	seen := map[string]bool{}
	for i := range Markers() {
		m := &Markers()[i]
		if seen[m.FeatureKey] {
			t.Errorf("%s is registered twice", m.FeatureKey)
		}
		seen[m.FeatureKey] = true
		if m.Refines == "" {
			if m.Family() != m.FeatureKey {
				t.Errorf("%s: family %s", m.FeatureKey, m.Family())
			}
			continue
		}
		of := ByFeatureKey(m.Refines)
		if of == nil || of.Rule == nil || !seen[m.Refines] {
			t.Fatalf("%s refines %q, which is not a broad opener before it", m.FeatureKey, m.Refines)
		}
		if m.isRung() == (m.Rule != nil) || m.Race != of.Race || m.Tier != of.Tier || m.Family() != of.FeatureKey {
			t.Errorf("%s does not inherit from %s", m.FeatureKey, m.Refines)
		}
		if !slices.Contains(FamilyKeys(m.Refines), m.FeatureKey) {
			t.Errorf("filtering by %s misses %s", m.Refines, m.FeatureKey)
		}
		if m.isRung() && len(m.Expert) != len(of.Expert) {
			t.Errorf("%s has %d steps, %s has %d", m.FeatureKey, len(m.Expert), m.Refines, len(of.Expert))
		}
	}
	if len(openerRungs()) == 0 {
		t.Fatal("no rungs")
	}
}
