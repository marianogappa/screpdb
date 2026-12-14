package milestones

import "testing"

func flat(v float64) []float64 {
	out := newCurve()
	for i := range out {
		out[i] = v
	}
	return out
}

func curves(army, lost, workers float64) Curves {
	gathered := newCurve()
	for i := range gathered {
		gathered[i] = float64(i*DriftStep) * 10
	}
	return Curves{Army: flat(army), Lost: flat(lost), Blocked: flat(0), Bank: flat(100),
		Workers: flat(workers), Gathered: gathered, Gas: gathered}
}

func TestReasonsCompareWithProgamerPercentiles(t *testing.T) {
	var pros []Curves
	for i := range 20 {
		pros = append(pros, curves(float64(i), float64(i)/4, 20))
	}
	base := NewDriftBaseline(pros)
	if base.N != 20 || base.Army[10] != 18 || base.Lost[10] != 4.5 {
		t.Fatalf("baseline = %+v", base)
	}
	reasons := Reasons(base, curves(30, 1, 20), 300)
	if len(reasons) != 1 || reasons[0].Kind != ReasonArmy || reasons[0].Seconds != 72 {
		t.Errorf("30 army at 10 resources a second: %+v", reasons)
	}
	reasons = Reasons(base, curves(10, 10, 12), 9999)
	if len(reasons) != 1 || reasons[0].Kind != ReasonLosses {
		t.Errorf("10 lost after the last bucket: %+v", reasons)
	}
}

func TestLossSupplyCountsWorkersAndBuildings(t *testing.T) {
	for unit, want := range map[string]float64{"Drone": 1, "Hatchery": buildingLossSupply, "Overlord": buildingLossSupply, "Zergling": 0, "Larva": 0} {
		if got := lossSupply(unit); got != want {
			t.Errorf("lossSupply(%s) = %v, want %v", unit, got, want)
		}
	}
}

func TestRushFoldsWhatItCaused(t *testing.T) {
	reasons := []Reason{{Kind: ReasonWorkers, Seconds: 90}, {Kind: ReasonSupply, Seconds: 20}, {Kind: ReasonLosses, Seconds: 15, Events: []Event{{Unit: "Bunker", Second: 200, Killed: true}}}}
	got := Rush(reasons, "bunker_rush", 159, false)
	if len(got) != 2 || got[0].Kind != ReasonRush || got[0].Seconds != 105 || len(got[0].Events) != 2 || got[1].Kind != ReasonSupply {
		t.Errorf("Rush = %+v", got)
	}
	if got := Rush([]Reason{{Kind: ReasonSupply, Seconds: 20}}, "bunker_rush", 159, true); got[0].Kind != ReasonSupply {
		t.Errorf("a rush that cost nothing stays out: %+v", got)
	}
}

func TestGasLateCountsFromTheProgamerTopToTheFirstGasOrTheMilestone(t *testing.T) {
	base := DriftBaseline{FirstGas: 120}
	for _, tc := range []struct{ first, second, want int }{{214, 275, 94}, {100, 275, 0}, {-1, 275, 155}, {300, 275, 155}} {
		if got := (Curves{FirstGas: tc.first}).gasLate(base, tc.second); got != tc.want {
			t.Errorf("first gas %d, milestone %d: got %d, want %d", tc.first, tc.second, got, tc.want)
		}
	}
}
