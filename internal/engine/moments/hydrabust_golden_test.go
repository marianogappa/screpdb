package moments

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
)

// hydraBustGoldens are the owner's verdicts from watching each replay in testdata/hydra_bust. They are the
// ground truth the Hydra bust rules must keep: a rule change that breaks one needs a new review, not a new golden.
var hydraBustGoldens = []struct {
	file string
	bust bool
	// from and to bound the arrival second; atPeak is the fewest Hydralisks the face off may show.
	from, to, atPeak int
	results          []string
	// notResults are results the owner ruled out; maybe says missing the bust is also fine.
	notResults  []string
	maybe       bool
	darkTemplar string
}{
	{file: "hb01_a_typical_ZvP_7m01.rep", bust: true, from: 6*60 + 31, to: 7*60 + 1},
	{file: "hb02_a_typical_ZvP_6m51.rep", bust: true, from: 6*60 + 1, to: 6*60 + 51},
	{file: "hb03_a_typical_ZvP_6m41.rep", bust: true, from: 5*60 + 41, to: 6*60 + 41},
	{file: "hb04_b_lairlate_ZvP_8m51.rep", bust: true, from: 7*60 + 51, to: 8*60 + 51},
	{file: "hb05_b_lairlate_ZvP_10m11.rep", bust: true, from: 8*60 + 51, to: 10*60 + 11},
	{file: "hb06_b_lairlate_ZvP_9m21.rep", bust: true, from: 8*60 + 51, to: 9*60 + 21},
	{file: "hb07_b_lairlate_ZvP_9m21.rep", bust: true, from: 8*60 + 51, to: 9*60 + 21},
	{file: "hb08_c_earliest_ZvP_5m01.rep", bust: true, from: 4*60 + 21, to: 5*60 + 1},
	{file: "hb09_c_earliest_ZvP_5m21.rep", bust: true, from: 4*60 + 41, to: 5*60 + 21},
	{file: "hb10_d_missed_nexus_ZvP_9m51.rep", bust: true, from: 9*60 + 11, to: 9*60 + 51},
	{file: "hb11_d_missed_nexus_ZvP_9m01.rep"},
	{file: "hb12_d_missed_nexus_ZvP_7m51.rep", bust: true, from: 7*60 + 11, to: 7*60 + 51},
	{file: "hb13_e_mixed_ZvP_9m21.rep"},
	{file: "hb14_e_mixed_ZvP_6m31.rep"},
	{file: "hb15_f_inmain_ZvP_9m21.rep", bust: true, from: 5*60 + 31, to: 6*60 + 1, atPeak: 8, darkTemplar: CloakNoDetection},
	{file: "hb16_f_inmain_ZvP_8m01.rep"},
	{file: "hb17_g_latest_ZvP_10m01.rep", bust: true, from: 8*60 + 21, to: 8*60 + 51},
	{file: "hb18_g_latest_ZvP_10m51.rep"},
	{file: "hb19_second_wave_finishes_ZvP.rep", bust: true, from: 7*60 + 31, to: 7*60 + 51, results: []string{HydraBustBusted, HydraBustTradedWell}},
	{file: "hb20_six_hydras_at_choke_ZvP.rep", bust: true, from: 5*60 + 51, to: 6*60 + 21},
	{file: "hb21_forge_kill_ZvP_9m31.rep", bust: true, from: 9*60 + 11, to: 9*60 + 41, results: []string{HydraBustTradedPoorly}},
	{file: "hb22_lurker_contain_not_bust_ZvP.rep"},
	{file: "hb23_repeated_failed_attempts_ZvP_6m11.rep", bust: true, from: 5*60 + 51, to: 6*60 + 41, results: []string{HydraBustHeld, HydraBustTradedPoorly}},
	{file: "hb25_zergling_suicide_first_ZvP_9m01.rep", bust: true, from: 8*60 + 51, to: 9*60 + 11, results: []string{HydraBustTradedPoorly}},
	{file: "hb26_forge_kill_no_commit_ZvP.rep", bust: true, maybe: true, from: 7*60 + 31, to: 8*60 + 41, notResults: []string{HydraBustTradedPoorly, HydraBustBusted}},
	{file: "hb31_held_ZvP_6m11.rep", bust: true, from: 6*60 + 1, to: 6*60 + 21, results: []string{HydraBustHeld}},
	{file: "hb32_held_ZvP_7m21.rep", bust: true, from: 7*60 + 11, to: 7*60 + 31, results: []string{HydraBustHeld}},
}

func TestHydraBustGoldens(t *testing.T) {
	bwdata := os.Getenv("OPENBW_DATA")
	if bwdata == "" {
		t.Skip("OPENBW_DATA is not set")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range hydraBustGoldens {
		t.Run(g.file, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join("testdata", "hydra_bust", g.file)
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			rec, err := libraryReplay(path, b)
			if err != nil {
				t.Fatal(err)
			}
			d, err := engine.Pass(context.Background(), b, data)
			if err != nil {
				t.Fatal(err)
			}
			_, players := basesAndPlayers(rec)
			bases := LayoutBases(rec.Layout)
			var bust *Event
			for _, e := range DetectInsights(d, bases, players).Events {
				if e.Type == InsightHydraBust {
					bust = &e
					break
				}
			}
			if !g.bust {
				if bust != nil {
					t.Fatalf("not a Hydra bust, detected one at %s", clk(bust.Second))
				}
				return
			}
			if bust == nil {
				if !g.maybe {
					t.Fatal("Hydra bust not detected")
				}
				return
			}
			if bust.Second < g.from || bust.Second > g.to {
				t.Errorf("arrival %s, want %s to %s", clk(bust.Second), clk(g.from), clk(g.to))
			}
			if peak := bust.Hydra.AtPeak.Zerg[hydralisk]; peak < g.atPeak {
				t.Errorf("face off at %s shows %d Hydralisks, want at least %d", clk(bust.Hydra.Peak), peak, g.atPeak)
			}
			if len(g.results) > 0 && !contains(g.results, bust.Result) {
				t.Errorf("result %s, want one of %v", bust.Result, g.results)
			}
			if contains(g.notResults, bust.Result) {
				t.Errorf("result %s, which the owner ruled out", bust.Result)
			}
			if g.darkTemplar != "" && (bust.Hydra.DarkTemplar == nil || bust.Hydra.DarkTemplar.Detection != g.darkTemplar) {
				t.Errorf("Dark Templar ending %+v, want detection %q", bust.Hydra.DarkTemplar, g.darkTemplar)
			}
		})
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
