package dashboard

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/skill"
)

func row(key string, second int64, p [5]int) db.MilestoneRow {
	return db.MilestoneRow{Key: key, Reached: true, Second: second, Pro: &milestones.Range{P: p}}
}

func TestFirstLatePicksTheEarliestLateMilestone(t *testing.T) {
	rows := []db.MilestoneRow{
		row("Medic", 521, [5]int{300, 320, 340, 360, 400}),
		row("Engineering Bay", 346, [5]int{240, 250, 260, 270, 300}),
		row("Academy", 200, [5]int{180, 190, 200, 210, 230}),
	}
	late, ok := firstLate(rows)
	if !ok || late.Key != "Engineering Bay" {
		t.Fatalf("got %q %v, want Engineering Bay", late.Key, ok)
	}
}

func TestFirstLateSkipsBuildsReorderedAroundAnEarlyMilestone(t *testing.T) {
	rows := []db.MilestoneRow{
		row("Lair", 149, [5]int{140, 157, 183, 186, 205}),
		row("Scourge", 519, [5]int{302, 329, 368, 418, 520}),
	}
	if late, ok := firstLate(rows); ok {
		t.Fatalf("got %q, want nothing to explain after an early Lair", late.Key)
	}
}

func TestFirstLateIgnoresTimingsJustPastTheRange(t *testing.T) {
	rows := []db.MilestoneRow{row("Tank Siege Mode", 503, [5]int{400, 409, 456, 499, 540})}
	if late, ok := firstLate(rows); ok {
		t.Fatalf("got %q, want 4s past the range left alone", late.Key)
	}
}

func TestRushBeforeTreatsTheOpponentsProxyAsAimedAtThePlayer(t *testing.T) {
	events := []workflowGameEvent{{Type: "proxy_factory", Second: 209, Actor: &workflowGameEventPlayer{PlayerID: 2}}}
	if _, rushed, ok := rushBefore(events, 1, 300); !ok || !rushed {
		t.Fatalf("got ok=%v rushed=%v, want the proxy to count against player 1", ok, rushed)
	}
	if _, rushed, ok := rushBefore(events, 2, 300); !ok || rushed {
		t.Fatalf("got ok=%v rushed=%v, want player 2 as the rusher", ok, rushed)
	}
	if _, _, ok := rushBefore(events, 1, 200); ok {
		t.Fatal("a proxy after the late milestone explains nothing")
	}
}

func TestPlannedRushIsTheRushTheBuildOrderIs(t *testing.T) {
	markers := []workflowMarkerPlayer{
		{PlayerID: 1, FeatureKey: "bo_bunker_rush"},
		{PlayerID: 2, FeatureKey: "bo_2_gate", Modifiers: []string{"proxy"}},
		{PlayerID: 3, FeatureKey: "bo_t_fact_expand_1"},
	}
	for _, tc := range []struct {
		player int64
		event  string
		want   bool
	}{{1, "bunker_rush", true}, {2, "proxy_gate", true}, {3, "bunker_rush", false}, {3, "proxy_rax", false}} {
		if got := plannedRush(markers, tc.player, tc.event); got != tc.want {
			t.Errorf("player %d %s: got %v, want %v", tc.player, tc.event, got, tc.want)
		}
	}
}

func TestDropMinorLateGasKeepsLateGasThatExplainsHalfTheDelay(t *testing.T) {
	reasons := func() []milestones.Reason {
		return []milestones.Reason{{Kind: milestones.ReasonGasLate, Seconds: 26}, {Kind: milestones.ReasonSupply, Seconds: 10}}
	}
	if got := dropMinorLateGas(reasons(), 262); len(got) != 1 || got[0].Kind != milestones.ReasonSupply {
		t.Fatalf("Spire 262s late: want only supply, got %+v", got)
	}
	if got := dropMinorLateGas(reasons(), 52); len(got) != 2 {
		t.Fatalf("Spire 52s late: want late gas kept, got %+v", got)
	}
}

func TestGasStealTellsTheLateGasItCaused(t *testing.T) {
	steal := workflowGameEvent{Type: milestones.EventGasSteal, Second: 95, Actor: &workflowGameEventPlayer{PlayerID: 2}, Target: &workflowGameEventPlayer{PlayerID: 1}, AttackUnitTypes: []string{"Assimilator"}}
	if _, ok := gasStealBefore([]workflowGameEvent{steal}, 2, 300); ok {
		t.Fatal("the stealer's own milestones are not delayed by their steal")
	}
	e, ok := gasStealBefore([]workflowGameEvent{steal}, 1, 300)
	if !ok {
		t.Fatal("want the steal of the player's gas")
	}
	gasAfterSteal := []milestones.Reason{{Kind: milestones.ReasonGasLate, Seconds: 20, Events: []milestones.Event{{Unit: "Refinery", Second: 160}}}}
	got := dropMinorLateGas(milestones.GasSteal(gasAfterSteal, gasStealUnit(e), int(e.Second)), 120)
	if len(got) != 1 || got[0].Rush != milestones.EventGasSteal || got[0].Seconds != 20 || !got[0].Events[0].Opponent {
		t.Fatalf("a steal before the Refinery: want a gas steal reason kept despite its small share, got %+v", got)
	}
	gasBeforeSteal := []milestones.Reason{{Kind: milestones.ReasonGasLate, Seconds: 20, Events: []milestones.Event{{Unit: "Refinery", Second: 80}}}}
	if got := milestones.GasSteal(gasBeforeSteal, "Assimilator", 95); got[0].Kind != milestones.ReasonGasLate {
		t.Fatalf("gas taken before the steal: want late gas unchanged, got %+v", got)
	}
}

func TestOnScheduleNeedsTwoInTimeMilestonesAfterTheEvent(t *testing.T) {
	p := [5]int{200, 220, 240, 260, 280}
	if onSchedule([]db.MilestoneRow{row("a", 250, p)}, 150) {
		t.Fatal("one milestone says too little")
	}
	if !onSchedule([]db.MilestoneRow{row("a", 250, p), row("b", 270, p)}, 150) {
		t.Fatal("two milestones in time after the event")
	}
	if onSchedule([]db.MilestoneRow{row("a", 250, p), row("b", 270, p), row("c", 300, p)}, 150) {
		t.Fatal("a late milestone after the event")
	}
	if onSchedule([]db.MilestoneRow{row("a", 140, p), row("b", 270, p)}, 150) {
		t.Fatal("a milestone before the event does not count")
	}
}

func TestSlowedByNamesTheLateMilestoneTheEventCaused(t *testing.T) {
	rows := []db.MilestoneRow{{Key: "lair", Kind: "building", Subject: "Lair"}}
	drift := &workflowMilestoneDrift{Key: "lair", Reasons: []workflowMilestoneReason{{Kind: milestones.ReasonRush, Rush: "bunker_rush"}}}
	if got := slowedBy(drift, rows, "bunker_rush"); got == nil || got.Subject != "Lair" {
		t.Fatalf("want Lair, got %+v", got)
	}
	if got := slowedBy(drift, rows, "gas_steal"); got != nil {
		t.Fatalf("another event's delay: want none, got %+v", got)
	}
}

func TestBeginnerIsOnlyAGameRatedBeginner(t *testing.T) {
	rated := func(tier int) *workflowPlayerSkill {
		return &workflowPlayerSkill{Combined: &skill.Placement{Tier: tier}}
	}
	detail := &workflowGameDetail{Players: []workflowGamePlayer{
		{PlayerID: 1, Skill: rated(skill.TierBeginner)},
		{PlayerID: 2, Skill: rated(skill.TierIntermediate)},
		{PlayerID: 3},
	}}
	if !beginner(detail, 1) || beginner(detail, 2) || beginner(detail, 3) {
		t.Fatal("want only the player rated Beginner")
	}
}
