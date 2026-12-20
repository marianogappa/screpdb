package markers

import (
	"encoding/json"
	"testing"

	"github.com/marianogappa/screpdb/internal/cmdenrich"
	"github.com/marianogappa/screpdb/internal/models"
)

func TestZergPlanCountsHatcheriesUntilTheTechStarts(t *testing.T) {
	type at struct {
		subject string
		second  int
	}
	for _, c := range []struct {
		name, matchup, want string
		facts               []at
		hatcheries          []int
	}{
		{"a third Hatchery during Lair counts", "TvZ", "3 Hatch Muta", []at{{subjLair, 172}, {subjSpire, 237}, {subjMutalisk, 317}}, []int{100, 215}},
		{"a third Hatchery after the Spire does not", "TvZ", "2 Hatch Muta", []at{{subjLair, 172}, {subjSpire, 237}, {subjMutalisk, 317}}, []int{100, 245}},
		{"a Spire for Scourge before Hydras is a Hydra build", "PvZ", "5 Hatch Hydra", []at{{subjLair, 285}, {subjSpire, 351}, {subjHydraliskDen, 423}, {subjHydralisk, 450}}, []int{101, 252, 328, 388}},
		{"against Protoss Mutas before Hydras are a Muta build", "PvZ", "3 Hatch Muta", []at{{subjLair, 217}, {subjSpire, 285}, {subjMutalisk, 400}, {subjHydralisk, 450}}, []int{119, 170, 330}},
		{"against Protoss Hydras before late Mutas are a Hydra build", "PvZ", "4 Hatch Hydra", []at{{subjLair, 217}, {subjSpire, 285}, {subjHydraliskDen, 300}, {subjHydralisk, 350}, {subjMutalisk, 420}}, []int{119, 170, 330}},
		{"against Terran Mutas name the plan even after Hydras", "TvZ", "3 Hatch Muta", []at{{subjLair, 217}, {subjSpire, 285}, {subjHydraliskDen, 300}, {subjHydralisk, 350}, {subjMutalisk, 420}}, []int{119, 170}},
		{"a third before Lair is 3 Hatch", "TvZ", "3 Hatch Muta", []at{{subjLair, 210}, {subjSpire, 300}, {subjMutalisk, 390}}, []int{100, 160}},
		{"a Spire without Mutas names no plan", "ZvZ", "", []at{{subjLair, 134}, {subjSpire, 204}}, nil},
		{"against Protoss Mutas well after a three Hatchery Spire, made Scourge first, are a Muta build", "PvZ", "3 Hatch Muta", []at{{subjLair, 217}, {subjSpire, 285}, {subjMutalisk, 393}}, []int{119, 170, 330}},
		{"against Protoss two Hatcheries is a Muta build", "PvZ", "2 Hatch Muta", []at{{subjLair, 190}, {subjSpire, 270}, {subjMutalisk, 350}}, []int{119}},
		{"Hydras count at the Den", "PvZ", "3 Hatch Hydra", []at{{subjHydraliskDen, 230}, {subjHydralisk, 300}}, []int{119, 170, 320, 340}},
		{"a Hatchery between Den and Hydras drops the number", "PvZ", "Hydra", []at{{subjHydraliskDen, 230}, {subjHydralisk, 300}}, []int{119, 170, 260}},
		{"Lurkers count at Lair", "TvZ", "3 Hatch Lurker", []at{{subjLair, 180}, {subjHydraliskDen, 230}, {models.TechLurkerAspect, 285}, {subjHydralisk, 290}, {subjLurker, 360}}, []int{100, 150, 200}},
		{"Lurkers long after the Hydras", "PvZ", "2 Hatch Hydra", []at{{subjLair, 180}, {subjHydraliskDen, 230}, {subjHydralisk, 290}, {models.TechLurkerAspect, 500}, {subjLurker, 600}}, []int{100}},
		{"a Den with nothing from it", "PvZ", "", []at{{subjHydraliskDen, 230}}, []int{119}},
		{"no tech", "PvZ", "", nil, []int{119}},
	} {
		var p ZergPlan
		for _, f := range c.facts {
			kind := cmdenrich.KindMakeBuilding
			switch f.subject {
			case subjMutalisk, subjHydralisk, subjLurker:
				kind = cmdenrich.KindMakeUnit
			case models.TechLurkerAspect:
				kind = cmdenrich.KindTech
			}
			p.Observe(cmdenrich.EnrichedCommand{Kind: kind, Subject: f.subject, Second: f.second})
			p.Observe(cmdenrich.EnrichedCommand{Kind: kind, Subject: f.subject, Second: f.second + 200})
		}
		if got := p.Name(c.matchup, c.hatcheries); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPlanNamesTheOpenerAndItsTag(t *testing.T) {
	label := func(p json.RawMessage) string { l, _ := DecodePayloadLabel(p); return l }
	old := json.RawMessage(`{"expert_actuals":[{"second":62,"found":true}]}`)
	for key, want := range map[string]string{
		"bo_9_pool_speed": "9 Pool into 3 Hatch Hydra", "bo_9_pool_then_hatch": "9 Pool into 3 Hatch Hydra", "bo_9_pool": "9 Pool into 3 Hatch Hydra",
		"bo_9_overpool": "Overpool into 3 Hatch Hydra", "bo_12_hatch": "12 Hatch into 3 Hatch Hydra",
		"bo_gate_core_expand": "", "nhatch_hydra": "",
	} {
		got := ByFeatureKey(key).WithPlan(old, "3 Hatch Hydra")
		if label(got) != want || len(DecodeExpertActuals(got)) != 1 {
			t.Errorf("%s: %s", key, got)
		}
	}
	early := ByFeatureKey("bo_early_hatch").WithPlan(nil, "2 Hatch Muta")
	if label(early) != "Early Hatch into 2 Hatch Muta" || DecodeExpertActuals(early) == nil {
		t.Errorf("without a payload: %s", early)
	}
	for key, want := range map[string]string{
		"bo_3_hatch_before_pool": "3 Hatch before Pool into Muta", "bo_4_hatch_before_pool": "4 Hatch before Pool into 5 Hatch Muta",
	} {
		plan := map[string]string{"bo_3_hatch_before_pool": "3 Hatch Muta", "bo_4_hatch_before_pool": "5 Hatch Muta"}[key]
		if got := label(ByFeatureKey(key).WithPlan(old, plan)); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
	if got := ByFeatureKey("bo_12_hatch").WithPlan(old, ""); string(got) != string(old) {
		t.Errorf("no plan changed the payload: %s", got)
	}
	tag := json.RawMessage(`{"label":"5 Hatch Hydra"}`)
	if got := label(ByFeatureKey("nhatch_hydra").WithPlanCount(tag, "3 Hatch Hydra")); got != "3 Hatch Hydra" {
		t.Errorf("same tech: %q", got)
	}
	if got := label(ByFeatureKey("nhatch_hydra").WithPlanCount(tag, "3 Hatch Spire")); got != "5 Hatch Hydra" {
		t.Errorf("other tech: %q", got)
	}
}
