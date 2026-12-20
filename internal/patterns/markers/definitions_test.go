package markers

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/cmdenrich"
	"github.com/marianogappa/screpdb/internal/models"
)

// Each test builds a minimal stream exercising one BO's broad definition,
// then asserts both positive (should match) and a close-by negative case.

func findBO(t *testing.T, name string) Marker {
	t.Helper()
	for _, bo := range Markers() {
		if bo.Name == name {
			return bo
		}
	}
	t.Fatalf("BO %q not registered", name)
	return Marker{}
}

func TestBO_4Pool(t *testing.T) {
	bo := findBO(t, "4 Pool")
	// Positive: only pool, no drone/overlord morphs. Timing irrelevant —
	// the rule keys off exact morph counts, the Expert events compare
	// against golden timings separately.
	pos := factsBuilder().B(subjSpawningPool, 33).P(subjZergling, 85).list()
	if !bo.Matches(pos) {
		t.Fatalf("4 pool positive should match")
	}
	// Negative: drone before pool means count != 0.
	neg := factsBuilder().P(subjDrone, 10).B(subjSpawningPool, 33).list()
	if bo.Matches(neg) {
		t.Fatalf("4 pool should fail with any drone before pool")
	}
}

func TestBO_9Pool(t *testing.T) {
	bo := findBO(t, "9 Pool")
	// Positive: exactly 5 drone morphs before pool (4 starting + 5 = 9
	// supply at Pool placement), no Overlord morph yet.
	b := factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.B(subjSpawningPool, 73).list()
	if !bo.Matches(pos) {
		t.Fatalf("9 pool should match exactly 5 drones then pool")
	}
	// Negative: 5 drones + Overlord + Pool is the "9 Overpool" BO, not
	// plain 9 Pool. See TestBO_9Overpool.
	b = factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	withOvi := b.P(subjOverlord, 30).B(subjSpawningPool, 73).list()
	if bo.Matches(withOvi) {
		t.Fatalf("9 pool should NOT match when an Overlord precedes the Pool (that's 9 Overpool)")
	}
	// Negative: zero drones before pool.
	neg2 := factsBuilder().B(subjSpawningPool, 73).list()
	if bo.Matches(neg2) {
		t.Fatalf("9 pool should fail without drones before pool")
	}
	// Negative: 6 drones (would be 10 supply, not 9).
	b2 := factsBuilder()
	for i := 0; i < 6; i++ {
		b2.P(subjDrone, 5+i*3)
	}
	negCount := b2.B(subjSpawningPool, 73).list()
	if bo.Matches(negCount) {
		t.Fatalf("9 pool should fail with 6 drones (= 10 supply) before pool")
	}
	// Negative: Hatch built before Pool — that's a hatch-first BO.
	b3 := factsBuilder()
	for i := 0; i < 5; i++ {
		b3.P(subjDrone, 5+i*3)
	}
	neg3 := b3.B(subjHatchery, 70).B(subjSpawningPool, 95).list()
	if bo.Matches(neg3) {
		t.Fatalf("9 pool should fail when Hatchery precedes Pool")
	}
	// Negative: Evolution Chamber before Pool.
	b4 := factsBuilder()
	for i := 0; i < 5; i++ {
		b4.P(subjDrone, 5+i*3)
	}
	neg4 := b4.B(subjEvolutionChamber, 60).B(subjSpawningPool, 95).list()
	if bo.Matches(neg4) {
		t.Fatalf("9 pool should fail when Evolution Chamber precedes Pool")
	}
}

func TestBO_9Overpool(t *testing.T) {
	bo := findBO(t, "Overpool")
	// Positive: 5 drone morphs + 1 Overlord (the "over"), then Pool.
	b := factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.P(subjOverlord, 30).B(subjSpawningPool, 80).list()
	if !bo.Matches(pos) {
		t.Fatalf("9 overpool should match 5 drones + 1 overlord then pool")
	}
	// Negative: no Overlord — that's plain 9 Pool.
	b2 := factsBuilder()
	for i := 0; i < 5; i++ {
		b2.P(subjDrone, 5+i*3)
	}
	neg := b2.B(subjSpawningPool, 73).list()
	if bo.Matches(neg) {
		t.Fatalf("9 overpool should NOT match without an Overlord (that's 9 Pool)")
	}
}

func TestBO_12Pool(t *testing.T) {
	bo := findBO(t, "12 Pool")
	// Positive: 8 drone morphs + 1 Overlord before Pool.
	b := factsBuilder()
	for i := 0; i < 8; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.P(subjOverlord, 35).B(subjSpawningPool, 104).list()
	if !bo.Matches(pos) {
		t.Fatalf("12 pool should match 8 drones + 1 overlord then pool")
	}
	// Negative: 7 drones (= 11 supply, not 12).
	b3 := factsBuilder()
	for i := 0; i < 7; i++ {
		b3.P(subjDrone, 5+i*3)
	}
	neg2 := b3.P(subjOverlord, 35).B(subjSpawningPool, 104).list()
	if bo.Matches(neg2) {
		t.Fatalf("12 pool should fail with 7 drones (= 11 supply)")
	}
	// Negative: missing Overlord (cap-blocked at 9, can't reach 12).
	b4 := factsBuilder()
	for i := 0; i < 8; i++ {
		b4.P(subjDrone, 5+i*3)
	}
	neg3 := b4.B(subjSpawningPool, 104).list()
	if bo.Matches(neg3) {
		t.Fatalf("12 pool should fail without an Overlord before pool")
	}
}

func TestBO_9PoolIntoHatchery(t *testing.T) {
	bo := findBO(t, "9 Pool 9 Hatch")
	// Positive: exactly 5 drone morphs (= supply 9), pool, then hatch within
	// 60s of pool. The exact 5-Drone count is what separates this from the
	// 5–8/10–11 Pool rungs that share the "pool then fast hatch" topology.
	b := factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.B(subjSpawningPool, 73).B(subjHatchery, 118).list()
	if !bo.Matches(pos) {
		t.Fatalf("9 pool → hatch should match hatch@118 after pool@73")
	}
	// Negative: hatch built too late after pool.
	b = factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	neg := b.B(subjSpawningPool, 73).B(subjHatchery, 200).list()
	if bo.Matches(neg) {
		t.Fatalf("9 pool → hatch should fail hatch@200 after pool@73 (gap > 60)")
	}
	// Negative: 7-Pool topology (3 drones) that also takes a fast hatch must
	// NOT match here — it belongs to "7 Pool".
	b = factsBuilder()
	for i := 0; i < 3; i++ {
		b.P(subjDrone, 5+i*3)
	}
	neg2 := b.B(subjSpawningPool, 73).B(subjHatchery, 110).list()
	if bo.Matches(neg2) {
		t.Fatalf("9 pool → hatch should NOT match a 3-drone (7 Pool) stream")
	}
}

func TestBO_10Hatch(t *testing.T) {
	bo := findBO(t, "10 Hatch")
	// Positive: 6 drone morphs + 1 Overlord, then Hatch (no Pool yet).
	b := factsBuilder()
	for i := 0; i < 6; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.P(subjOverlord, 30).B(subjHatchery, 80).list()
	if !bo.Matches(pos) {
		t.Fatalf("10 hatch should match 6 drones + 1 overlord then hatch")
	}
	// Negative: Pool first.
	b2 := factsBuilder()
	for i := 0; i < 6; i++ {
		b2.P(subjDrone, 5+i*3)
	}
	neg := b2.P(subjOverlord, 30).B(subjSpawningPool, 60).B(subjHatchery, 80).list()
	if bo.Matches(neg) {
		t.Fatalf("10 hatch should fail when Pool precedes Hatch")
	}
}

func TestBO_11Hatch(t *testing.T) {
	bo := findBO(t, "11 Hatch")
	// Positive: 7 drone morphs + 1 Overlord, then Hatch.
	b := factsBuilder()
	for i := 0; i < 7; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.P(subjOverlord, 30).B(subjHatchery, 94).list()
	if !bo.Matches(pos) {
		t.Fatalf("11 hatch should match 7 drones + 1 overlord then hatch")
	}
	// Negative: 8 drones (= 12 supply, would be 12 Hatch).
	b2 := factsBuilder()
	for i := 0; i < 8; i++ {
		b2.P(subjDrone, 5+i*3)
	}
	neg := b2.P(subjOverlord, 30).B(subjHatchery, 98).list()
	if bo.Matches(neg) {
		t.Fatalf("11 hatch should fail with 8 drones (= 12 supply)")
	}
}

func TestBO_12Hatch(t *testing.T) {
	bo := findBO(t, "12 Hatch")
	// Positive: 8 drone morphs + 1 Overlord, then Hatch.
	b := factsBuilder()
	for i := 0; i < 8; i++ {
		b.P(subjDrone, 5+i*3)
	}
	pos := b.P(subjOverlord, 35).B(subjHatchery, 98).list()
	if !bo.Matches(pos) {
		t.Fatalf("12 hatch should match 8 drones + 1 overlord then hatch")
	}
	// Negative: pool first.
	b2 := factsBuilder()
	for i := 0; i < 8; i++ {
		b2.P(subjDrone, 5+i*3)
	}
	neg := b2.P(subjOverlord, 35).B(subjSpawningPool, 73).B(subjHatchery, 118).list()
	if bo.Matches(neg) {
		t.Fatalf("12 hatch should fail when pool precedes hatch")
	}
}

func TestBO_1GateCore(t *testing.T) {
	bo := findBO(t, "1 Gate Core")
	// Positive: 1 Gate, Cyber, no 2nd Gate or Nexus before Cyber.
	pos := factsBuilder().B(subjGateway, 86).B(subjAssimilator, 116).B(subjCyberneticsCore, 138).list()
	if !bo.Matches(pos) {
		t.Fatalf("1 Gate Core should match Gate@86, Assim@116, Cyber@138")
	}
	// Negative: 2nd Gate before Cyber → that's 2 Gate.
	neg := factsBuilder().B(subjGateway, 70).B(subjGateway, 90).B(subjCyberneticsCore, 138).list()
	if bo.Matches(neg) {
		t.Fatalf("1 Gate Core should fail when 2nd Gateway precedes Cyber Core")
	}
	// Negative: Nexus before Cyber → that's Nexus First.
	neg2 := factsBuilder().B(subjGateway, 86).B(subjNexus, 120).B(subjCyberneticsCore, 138).list()
	if bo.Matches(neg2) {
		t.Fatalf("1 Gate Core should fail when Nexus precedes Cyber Core")
	}
	// Negative: Cyber too late.
	neg3 := factsBuilder().B(subjGateway, 86).B(subjCyberneticsCore, 200).list()
	if bo.Matches(neg3) {
		t.Fatalf("1 Gate Core should fail when Cyber Core is built after 180s")
	}
}

func TestBO_NexusFirst(t *testing.T) {
	bo := findBO(t, "Nexus First")
	pos := factsBuilder().B(subjNexus, 145).B(subjGateway, 175).list()
	if !bo.Matches(pos) {
		t.Fatalf("Nexus first should match")
	}
	neg := factsBuilder().B(subjGateway, 80).B(subjNexus, 145).list()
	if bo.Matches(neg) {
		t.Fatalf("Nexus first should fail when Gateway precedes Nexus")
	}
	// Negative: Forge precedes Nexus — that's Forge Expand, not Nexus First.
	neg2 := factsBuilder().B(subjForge, 88).B(subjNexus, 145).list()
	if bo.Matches(neg2) {
		t.Fatalf("Nexus first should fail when Forge precedes Nexus")
	}
	// Negative: Nexus too late (>200s).
	neg3 := factsBuilder().B(subjNexus, 220).B(subjGateway, 240).list()
	if bo.Matches(neg3) {
		t.Fatalf("Nexus first should fail when Nexus is built after 200s")
	}
}

func TestBO_GateExpand(t *testing.T) {
	bo := findBO(t, "Gate Expand")
	// Positive: Gate before Forge & Nexus, Nexus by 200s, no 2nd Gate before Nexus.
	pos := factsBuilder().B(subjGateway, 88).B(subjNexus, 165).list()
	if !bo.Matches(pos) {
		t.Fatalf("Gate Expand should match Gate@88, Nexus@165")
	}
	// Negative: Forge before Gate — that's Forge Expand.
	neg := factsBuilder().B(subjForge, 86).B(subjGateway, 120).B(subjNexus, 152).list()
	if bo.Matches(neg) {
		t.Fatalf("Gate Expand should fail when Forge precedes Gateway")
	}
	// Negative: 2 Gates before Nexus — that's 2 Gate.
	neg2 := factsBuilder().B(subjGateway, 70).B(subjGateway, 86).B(subjNexus, 165).list()
	if bo.Matches(neg2) {
		t.Fatalf("Gate Expand should fail when 2nd Gateway precedes Nexus")
	}
}

func TestBO_ForgeExpa(t *testing.T) {
	nexusFirst := findBO(t, "FFE (Nexus first)")
	cannonFirst := findBO(t, "FFE (Cannon first)")
	pos := factsBuilder().B(subjForge, 86).B(subjNexus, 152).B(subjGateway, 200).list()
	if !nexusFirst.Matches(pos) || cannonFirst.Matches(pos) {
		t.Fatalf("Forge@86, Nexus@152, Gate@200 with no Cannon should be Forge Nexus Cannon only")
	}
	cannon := factsBuilder().B(subjForge, 86).B(subjPhotonCannon, 130).B(subjNexus, 160).B(subjGateway, 200).list()
	if !cannonFirst.Matches(cannon) || nexusFirst.Matches(cannon) {
		t.Fatalf("a Cannon before the Nexus should be Forge Cannon Nexus only")
	}
	// Negative: Gate before Nexus.
	neg := factsBuilder().B(subjForge, 88).B(subjGateway, 120).B(subjNexus, 150).list()
	if nexusFirst.Matches(neg) || cannonFirst.Matches(neg) {
		t.Fatalf("Forge expa should fail when Gate precedes Nexus")
	}
	// Negative: Forge after Gate.
	neg2 := factsBuilder().B(subjGateway, 80).B(subjForge, 100).B(subjNexus, 150).list()
	if nexusFirst.Matches(neg2) || cannonFirst.Matches(neg2) {
		t.Fatalf("Forge expa should fail when Gateway precedes Forge")
	}
}

func TestBO_NexusFirstSplitsOnTheSecondBuilding(t *testing.T) {
	gate := findBO(t, "Nexus First")
	forge := findBO(t, "Nexus Forge")
	gateNext := factsBuilder().B(subjNexus, 105).B(subjGateway, 126).B(subjForge, 200).list()
	if !gate.Matches(gateNext) || forge.Matches(gateNext) {
		t.Fatalf("a Gateway after the Nexus should be Nexus First only")
	}
	forgeNext := factsBuilder().B(subjNexus, 105).B(subjForge, 119).B(subjGateway, 160).list()
	if !forge.Matches(forgeNext) || gate.Matches(forgeNext) {
		t.Fatalf("a Forge after the Nexus should be Nexus Forge only")
	}
}

func TestBO_1GateCoreNamedByFollowUp(t *testing.T) {
	core := func() *factsB {
		return factsBuilder().B(subjGateway, 73).B(subjAssimilator, 93).B(subjCyberneticsCore, 116)
	}
	cases := []struct {
		name  string
		facts []cmdenrich.EnrichedCommand
	}{
		{"Gate Core Expand", core().B(subjNexus, 212).B(subjRoboticsFacility, 260).list()},
		{"1 Gate Robo", core().B(subjRoboticsFacility, 220).B(subjNexus, 300).list()},
		{"1 Gate Citadel", core().B(subjCitadelOfAdun, 180).list()},
		{"Gate Core Gate", core().B(subjGateway, 190).B(subjNexus, 260).list()},
		{"1 Gate Stargate", core().B(subjStargate, 170).list()},
		{"1 Gate Core", core().B(subjForge, 170).list()},
		{"1 Gate Core", core().list()},
	}
	all := []string{"Gate Core Expand", "1 Gate Robo", "1 Gate Citadel", "1 Gate Stargate", "Gate Core Gate", "1 Gate Core"}
	for _, tc := range cases {
		for _, name := range all {
			if got := findBO(t, name).Matches(tc.facts); got != (name == tc.name) {
				t.Errorf("%s case: %q Matches=%v", tc.name, name, got)
			}
		}
	}
}

func TestBO_2Gate(t *testing.T) {
	bo := findBO(t, "2 Gate")
	pos := factsBuilder().B(subjGateway, 70).B(subjGateway, 86).list()
	if !bo.Matches(pos) {
		t.Fatalf("2 gate should match two gateways before 180s")
	}
	// Negative: 2nd gate after Nexus.
	neg := factsBuilder().B(subjGateway, 70).B(subjNexus, 100).B(subjGateway, 110).list()
	if bo.Matches(neg) {
		t.Fatalf("2 gate should fail if Nexus precedes the 2nd gate")
	}
	// Negative: 2nd gate after Cyber.
	neg2 := factsBuilder().B(subjGateway, 70).B(subjCyberneticsCore, 100).B(subjGateway, 110).list()
	if bo.Matches(neg2) {
		t.Fatalf("2 gate should fail if Cyber Core precedes the 2nd gate")
	}
	// Negative: 2nd gate after Forge.
	neg3 := factsBuilder().B(subjGateway, 70).B(subjForge, 100).B(subjGateway, 110).list()
	if bo.Matches(neg3) {
		t.Fatalf("2 gate should fail if Forge precedes the 2nd gate")
	}
	// Negative: only one gate.
	neg4 := factsBuilder().B(subjGateway, 70).list()
	if bo.Matches(neg4) {
		t.Fatalf("2 gate should fail with a single Gateway")
	}
}

// ---------------------------------------------------------------------------
// Terran openers
// ---------------------------------------------------------------------------

// marines adds n Marine produces starting at `from`, 10s apart.
func produceN(b *factsB, unit string, n, from int) *factsB {
	for i := 0; i < n; i++ {
		b.P(unit, from+i*10)
	}
	return b
}

// terranOpeners returns the names of every Terran opener that matches.
func terranOpeners(facts []cmdenrich.EnrichedCommand) []string {
	var out []string
	for _, m := range Markers() {
		if m.Race == RaceTerran && m.Kind == KindInitialBuildOrder && m.Matches(facts) {
			out = append(out, m.Name)
		}
	}
	return out
}

func TestBO_Terran_NamedByBuildingSequence(t *testing.T) {
	base := func() *factsB { return factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84) }
	cases := []struct {
		name  string
		facts []cmdenrich.EnrichedCommand
		want  string
	}{
		{"one Factory, no CC", base().B(subjRefinery, 97).B(subjFactory, 148).list(), "1 Fact"},
		{"two Factories, no CC", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjFactory, 200).list(), "2 Fact"},
		{"Factory then CC", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjCommandCenter, 211).list(), "1 Fact Expand"},
		{"two Factories then CC", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjFactory, 200).B(subjCommandCenter, 321).list(), "2 Fact Expand"},
		{"Starport before CC", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjStarport, 230).P(subjWraith, 290).B(subjCommandCenter, 400).list(), "1-1-1"},
		{"Starport with Dropship", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjStarport, 230).P(subjDropship, 290).list(), "1-1-1"},
		{"Starport that makes no air", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjStarport, 230).list(), "1 Fact"},
		{"Starport that makes no air, then CC", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjStarport, 230).B(subjCommandCenter, 400).list(), "1 Fact Expand"},
		{"Factory CC Starport", base().B(subjRefinery, 97).B(subjFactory, 148).B(subjCommandCenter, 211).B(subjStarport, 250).list(), "1 Fact Expand"},
		{"Rax CC Factory", base().B(subjCommandCenter, 166).B(subjRefinery, 170).B(subjFactory, 216).list(), "1 Rax FE Fact"},
		{"1 Rax FE Academy", base().B(subjCommandCenter, 166).B(subjRefinery, 170).B(subjAcademy, 230).list(), "1 Rax FE Academy"},
		{"1 Rax FE Rax", base().B(subjCommandCenter, 166).B(subjBarracks, 200).B(subjAcademy, 260).list(), "1 Rax FE Rax"},
		{"Rax CC alone", base().B(subjCommandCenter, 166).list(), "1 Rax FE"},
		{"2 Rax", base().B(subjBarracks, 110).B(subjAcademy, 200).list(), "2 Rax"},
	}
	for _, c := range cases {
		got := terranOpeners(c.facts)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: want only %q, got %v", c.name, c.want, got)
		}
	}
}

func TestBO_Terran_CompositionIsAMarkerBesideTheOpener(t *testing.T) {
	b := factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84).B(subjFactory, 148).B(subjFactory, 200).B(subjCommandCenter, 321)
	produceN(b, subjVulture, 6, 220)
	produceN(b, subjSiegeTank, 2, 300)
	mech := b.list()
	if got := terranOpeners(mech); len(got) != 1 || got[0] != "2 Fact Expand" {
		t.Fatalf("want only 2 Fact Expand, got %v", got)
	}
	if !findBO(t, "Mech").Matches(mech) || findBO(t, "Tankless Mech").Matches(mech) {
		t.Fatalf("Tanks make it Mech, not Tankless Mech")
	}
	tb := factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84).B(subjFactory, 148).B(subjCommandCenter, 211)
	produceN(tb, subjVulture, 8, 220)
	if !findBO(t, "Tankless Mech").Matches(tb.list()) {
		t.Fatalf("Vultures with no Tank should be Tankless Mech")
	}
	g := factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84).B(subjCommandCenter, 150).B(subjFactory, 200)
	produceN(g, subjVulture, 2, 210)
	produceN(g, subjGoliath, 8, 260)
	if !findBO(t, "Goliath").Matches(g.list()) || findBO(t, "Tankless Mech").Matches(g.list()) {
		t.Fatalf("goliath-dominant, no tanks, should be Goliath only")
	}
	bio := factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84).B(subjCommandCenter, 166).B(subjAcademy, 230)
	produceN(bio, subjMarine, 10, 200)
	if !findBO(t, "Bio").Matches(bio.list()) {
		t.Fatalf("mass Marine should be Bio")
	}
}

func TestBO_Terran_Wraith_Goliath_111(t *testing.T) {
	// Two Starports as a quick cluster + 5 Wraiths → 2 Starport Wraith.
	w := factsBuilder().B(subjSupplyDepot, 30).B(subjBarracks, 80).B(subjFactory, 150).
		B(subjStarport, 200).B(subjStarport, 260)
	produceN(w, subjWraith, 5, 300)
	if !findBO(t, "2 Port Wraith").Matches(w.list()) {
		t.Fatalf("2 Starports + 5 Wraiths should be 2 Starport Wraith")
	}
	w2 := factsBuilder().B(subjSupplyDepot, 30).B(subjBarracks, 80).B(subjFactory, 150).
		B(subjFactory, 180).B(subjStarport, 220).B(subjStarport, 260)
	produceN(w2, subjWraith, 5, 320)
	if findBO(t, "2 Port Wraith").Matches(w2.list()) {
		t.Fatalf("Starports after a 2nd Factory are a late transition, not 2 Port Wraith")
	}
	w3 := factsBuilder().B(subjSupplyDepot, 30).B(subjBarracks, 80).B(subjBarracks, 120).B(subjFactory, 150).
		B(subjStarport, 220).B(subjStarport, 260).B(subjStarport, 280)
	produceN(w3, subjWraith, 5, 320)
	if findBO(t, "3 Port Wraith").Matches(w3.list()) {
		t.Fatalf("Starports after a 2nd Barracks are a late transition, not 3 Port Wraith")
	}
	v := factsBuilder().B(subjSupplyDepot, 30).B(subjBarracks, 80).B(subjFactory, 150).
		B(subjStarport, 250).B(subjStarport, 260)
	produceN(v, subjValkyrie, 2, 320)
	if !findBO(t, "2 Port Valkyrie").Matches(v.list()) {
		t.Fatalf("2 Starports + 2 Valkyries should be 2 Starport Valkyrie")
	}
}

func TestBO_CCFirst(t *testing.T) {
	bo := findBO(t, "CC First")
	pos := factsBuilder().
		B(subjSupplyDepot, 62).B(subjCommandCenter, 145).B(subjBarracks, 165).list()
	if !bo.Matches(pos) {
		t.Fatalf("CC First should match Depot, CC, Rax sequence")
	}
	// Negative: Rax before CC.
	neg := factsBuilder().
		B(subjSupplyDepot, 62).B(subjBarracks, 88).B(subjCommandCenter, 180).list()
	if bo.Matches(neg) {
		t.Fatalf("CC First should fail when Barracks precedes CC")
	}
	// Negative: CC built too late (>200s).
	neg2 := factsBuilder().B(subjSupplyDepot, 62).B(subjCommandCenter, 220).list()
	if bo.Matches(neg2) {
		t.Fatalf("CC First should fail when CC is built after 200s")
	}
}

func TestBO_BBS(t *testing.T) {
	bo := findBO(t, "BBS")
	// Positive: 2 Barracks before any Depot (e.g. SST_JumJaJungJi).
	pos := factsBuilder().B(subjBarracks, 58).B(subjBarracks, 79).B(subjSupplyDepot, 100).list()
	if !bo.Matches(pos) {
		t.Fatalf("BBS should match 2 Barracks before Depot")
	}
	// Negative: Depot before 2nd Barracks.
	neg := factsBuilder().B(subjBarracks, 60).B(subjSupplyDepot, 80).B(subjBarracks, 100).list()
	if bo.Matches(neg) {
		t.Fatalf("BBS should fail when Depot precedes 2nd Barracks")
	}
	// Negative: 1st Barracks too late.
	neg2 := factsBuilder().B(subjBarracks, 110).B(subjBarracks, 130).list()
	if bo.Matches(neg2) {
		t.Fatalf("BBS should fail when 1st Barracks built after 100s")
	}
	// Negative: only one Barracks.
	neg3 := factsBuilder().B(subjBarracks, 60).list()
	if bo.Matches(neg3) {
		t.Fatalf("BBS should fail with a single Barracks")
	}
}

// ---------------------------------------------------------------------------
// New ladder rungs / openers / residuals
// ---------------------------------------------------------------------------

// zergPool builds a stream of n drone morphs then a Pool.
func zergPoolStream(drones, poolSec int) []cmdenrich.EnrichedCommand {
	b := factsBuilder()
	for i := 0; i < drones; i++ {
		b.P(subjDrone, 5+i*3)
	}
	return b.B(subjSpawningPool, poolSec).list()
}

func TestBO_PoolLadder_5to11(t *testing.T) {
	// supply → expected BO name. Supply = 4 + drone morphs before Pool.
	cases := map[int]string{5: "5 Pool", 6: "6 Pool", 7: "7 Pool", 8: "8 Pool", 10: "10 Pool", 11: "11 Pool"}
	for supply, name := range cases {
		bo := findBO(t, name)
		drones := supply - 4
		if !bo.Matches(zergPoolStream(drones, 50+drones*6)) {
			t.Fatalf("%s should match exactly %d drones before Pool", name, drones)
		}
		// One extra drone is the next rung up, not this one.
		if bo.Matches(zergPoolStream(drones+1, 50+drones*6)) {
			t.Fatalf("%s should NOT match with %d drones", name, drones+1)
		}
		// A Hatchery before the Pool makes it hatch-first, not a pool BO.
		hatchFirst := factsBuilder()
		for i := 0; i < drones; i++ {
			hatchFirst.P(subjDrone, 5+i*3)
		}
		neg := hatchFirst.B(subjHatchery, 40).B(subjSpawningPool, 80).list()
		if bo.Matches(neg) {
			t.Fatalf("%s should fail when a Hatchery precedes the Pool", name)
		}
	}
}

func TestBO_EarlyHatchIsAnyHatcheryBeforeNineSupply(t *testing.T) {
	bo := findBO(t, "Early Hatch")
	for drones := 0; drones <= 5; drones++ {
		hatchFirst, poolFirst := factsBuilder(), factsBuilder()
		for i := 0; i < drones; i++ {
			hatchFirst.P(subjDrone, 5+i*3)
			poolFirst.P(subjDrone, 5+i*3)
		}
		if got, want := bo.Matches(hatchFirst.B(subjHatchery, 50+drones*8).list()), drones < 5; got != want {
			t.Errorf("Hatchery at %d supply: matches %v, want %v", drones+4, got, want)
		}
		if bo.Matches(poolFirst.B(subjSpawningPool, 40).B(subjHatchery, 80).list()) {
			t.Errorf("%d Drones then Pool should not be hatch first", drones)
		}
	}
	if bo.Matches(factsBuilder().P(subjDrone, 5).list()) {
		t.Error("no Hatchery at all should not match")
	}
}

func TestBO_9PoolIsNamedByWhatFollowedThePool(t *testing.T) {
	names := []string{"9 Pool", "9 Pool into Speed", "9 Pool into Hatch", "9 Pool 9 Hatch"}
	for _, c := range []struct {
		want       string
		gas, hatch int
		speed      bool
	}{
		{"9 Pool", 0, 0, false},
		{"9 Pool", 74, 0, false},
		{"9 Pool into Speed", 74, 0, true},
		{"9 Pool into Speed", 74, 175, true},
		{"9 Pool into Hatch", 0, 132, false},
		{"9 Pool into Hatch", 160, 132, true},
		{"9 Pool 9 Hatch", 0, 110, false},
		{"9 Pool 9 Hatch", 74, 110, true},
	} {
		b := factsBuilder()
		for i := 0; i < 5; i++ {
			b.P(subjDrone, 5+i*3)
		}
		b.B(subjSpawningPool, 62)
		for _, second := range []int{74, 110, 132, 160, 175} {
			if second == c.gas {
				b.B(subjExtractor, second)
			}
			if second == c.hatch {
				b.B(subjHatchery, second)
			}
		}
		facts := b.list()
		if c.speed {
			facts = append(facts, cmdenrich.EnrichedCommand{Kind: cmdenrich.KindUpgrade, Subject: models.UpgradeMetabolicBoostZerglingSpeed, Second: 178})
		}
		for _, name := range names {
			if got := findBO(t, name).Matches(facts); got != (name == c.want) {
				t.Errorf("gas %d, Hatchery %d: %s matches %v, want only %s", c.gas, c.hatch, name, got, c.want)
			}
		}
	}
}

func TestBO_ProtossNoExpa(t *testing.T) {
	gate := findBO(t, "1 Gate (no expa)")
	// Positive: lone Gateway, no fast Cyber, no expansion.
	if !gate.Matches(factsBuilder().B(subjPylon, 48).B(subjGateway, 90).list()) {
		t.Fatalf("1 Gate (no expa) should match a lone Gateway with no expand/cyber")
	}
	// Negative: expands (Nexus) — that's Gate Expand.
	if gate.Matches(factsBuilder().B(subjGateway, 90).B(subjNexus, 180).list()) {
		t.Fatalf("1 Gate (no expa) should fail when the player expands")
	}
	fc := findBO(t, "Forge Cannon (no expa)")
	// Positive: Forge + Cannon, no expansion.
	if !fc.Matches(factsBuilder().B(subjForge, 90).B(subjPhotonCannon, 130).list()) {
		t.Fatalf("Forge Cannon (no expa) should match Forge + Cannon with no expand")
	}
	// Negative: Forge then Nexus is FFE, not this.
	if fc.Matches(factsBuilder().B(subjForge, 90).B(subjPhotonCannon, 130).B(subjNexus, 200).list()) {
		t.Fatalf("Forge Cannon (no expa) should fail when the player expands (FFE)")
	}
}

func TestBO_BunkerRush(t *testing.T) {
	bo := findBO(t, "Bunker Rush")
	// Positive: Rax → TWO early Bunkers (the commitment). A single bunker is a
	// poke/wall, so the rush needs the 2nd. (The spatial gate that requires the
	// bunkers be forward is the marker's RequireWorldstateEvent, tested separately.)
	pos := factsBuilder().B(subjBarracks, 55).B(subjSupplyDepot, 90).B(subjBunker, 130).B(subjBunker, 165).list()
	if !bo.Matches(pos) {
		t.Fatalf("Bunker Rush should match Rax → two early Bunkers")
	}
	// Positive: still a rush when it expands / teches into mech after the bunkers.
	posExpand := factsBuilder().B(subjBarracks, 55).B(subjBunker, 130).B(subjBunker, 165).B(subjFactory, 200).B(subjCommandCenter, 235).list()
	if !bo.Matches(posExpand) {
		t.Fatalf("Bunker Rush should still match when it expands/teches after two bunkers")
	}
	// Negative: a single early Bunker is a poke/wall, not a rush.
	negOne := factsBuilder().B(subjBarracks, 55).B(subjBunker, 130).list()
	if bo.Matches(negOne) {
		t.Fatalf("a single early Bunker must not be Bunker Rush")
	}
	// Negative: the 2nd Bunker is after 240s (not an early commitment).
	negLate := factsBuilder().B(subjBarracks, 55).B(subjBunker, 130).B(subjBunker, 250).list()
	if bo.Matches(negLate) {
		t.Fatalf("Bunker Rush should fail when the 2nd Bunker is after 240s")
	}
	// Negative: 2 Rax before the bunkers — that's BBS.
	neg2 := factsBuilder().B(subjBarracks, 55).B(subjBarracks, 80).B(subjBunker, 130).B(subjBunker, 165).list()
	if bo.Matches(neg2) {
		t.Fatalf("Bunker Rush should fail with 2 Barracks before the Bunker (that's BBS)")
	}
}

func TestBO_GateExpand_NonPvZ(t *testing.T) {
	bo := findBO(t, "Gate Expand")
	// Positive: Gateway → Nexus → Cyber (the PvT/PvP 1-Gate expand).
	pos := factsBuilder().B(subjGateway, 80).B(subjNexus, 160).B(subjCyberneticsCore, 185).list()
	if !bo.Matches(pos) {
		t.Fatalf("Gate Expand should match Gateway → Nexus → Cyber")
	}
	// Negative: Cyber before Nexus — that's 1 Gate Core, not an expand.
	neg := factsBuilder().B(subjGateway, 80).B(subjCyberneticsCore, 130).B(subjNexus, 180).list()
	if bo.Matches(neg) {
		t.Fatalf("Gate Expand should fail when Cyber precedes Nexus")
	}
}

func TestBO_ForgeExpand_Loosened(t *testing.T) {
	bo := findBO(t, "FFE (Nexus first)")
	// Positive: slower FFE — Forge@130 (was rejected by the old <100 bound),
	// Nexus@240 (was rejected by the old <200 bound).
	pos := factsBuilder().B(subjForge, 130).B(subjNexus, 240).B(subjGateway, 260).list()
	if !bo.Matches(pos) {
		t.Fatalf("Forge Expand should match a slow FFE (Forge@130, Nexus@240)")
	}
}

func TestComposition_GoliathNeedsAMechArmy(t *testing.T) {
	b := factsBuilder().B(subjSupplyDepot, 54).B(subjBarracks, 84).B(subjCommandCenter, 166).B(subjFactory, 250)
	produceN(b, subjMarine, 20, 200)
	produceN(b, subjGoliath, 4, 400)
	if findBO(t, "Goliath").Matches(b.list()) {
		t.Fatalf("a bio army with a few Goliaths is Bio, not Goliath")
	}
}

func TestComposition_MatchupDefaultIsUnlabeled(t *testing.T) {
	admits := func(name, matchup, format string) bool {
		return MatchupAdmits(findBO(t, name).Matchup, matchup, format)
	}
	for _, c := range []struct {
		name, matchup, format string
		want                  bool
	}{
		{"Mech", "PvT", "1v1", false},
		{"Mech", "TvT", "1v1", false},
		{"Mech", "TvZ", "1v1", true},
		{"Mech", "PTvTZ", "2v2", true},
		{"Bio", "TvZ", "1v1", false},
		{"Bio", "PvT", "1v1", true},
		{"Bio", "TvT", "1v1", true},
		{"Tankless Mech", "TvT", "1v1", true},
		{"Goliath", "TvZ", "1v1", true},
	} {
		if got := admits(c.name, c.matchup, c.format); got != c.want {
			t.Errorf("%s in %s: admitted=%v, want %v", c.name, c.matchup, got, c.want)
		}
	}
}

func TestBO_UnnamedOpenersStayUnmatched(t *testing.T) {
	openers := func(race Race, facts []cmdenrich.EnrichedCommand) []string {
		var out []string
		for _, m := range Markers() {
			if m.Race == race && m.Kind == KindInitialBuildOrder && m.Matches(facts) {
				out = append(out, m.Name)
			}
		}
		return out
	}
	if got := openers(RaceZerg, zergPoolStream(10, 150)); len(got) != 0 {
		t.Errorf("a supply 14 Pool has no exact rung and should stay unmatched, got %v", got)
	}
	if got := openers(RaceProtoss, factsBuilder().B(subjGateway, 70).B(subjForge, 120).list()); len(got) != 0 {
		t.Errorf("Gateway then Forge has no name and should stay unmatched, got %v", got)
	}
	if got := openers(RaceTerran, factsBuilder().B(subjSupplyDepot, 60).B(subjBarracks, 88).B(subjRefinery, 120).B(subjAcademy, 160).list()); len(got) != 0 {
		t.Errorf("Rax Academy on one base has no name and should stay unmatched, got %v", got)
	}
}

func TestMarker_OpenerUnresolved(t *testing.T) {
	m := findBO(t, "Opener unresolved")
	// Positive: no defining building ever placed (only workers/supply).
	if !m.Matches(factsBuilder().P(subjDrone, 10).P(subjDrone, 20).list()) {
		t.Fatalf("Opener unresolved should match when no defining building is placed")
	}
	// Negative: a Pool (Zerg defining building) was placed.
	if m.Matches(factsBuilder().B(subjSpawningPool, 40).list()) {
		t.Fatalf("Opener unresolved should NOT match once a Pool is placed")
	}
	// Negative: a Gateway (Protoss defining building) was placed.
	if m.Matches(factsBuilder().B(subjGateway, 70).list()) {
		t.Fatalf("Opener unresolved should NOT match once a Gateway is placed")
	}
}

// ---------------------------------------------------------------------------
// 10+ Scouts (Money-map signature)
// ---------------------------------------------------------------------------

func TestMarker_TenPlusScouts_PositiveAtTenth(t *testing.T) {
	m := findBO(t, "10+ Scouts")
	b := factsBuilder()
	for i := 0; i < 10; i++ {
		b.P("Scout", 600+i*5)
	}
	if !m.Matches(b.list()) {
		t.Fatalf("10+ Scouts should match exactly 10 scouts produced")
	}
}

func TestMarker_TenPlusScouts_NegativeAtNine(t *testing.T) {
	m := findBO(t, "10+ Scouts")
	b := factsBuilder()
	for i := 0; i < 9; i++ {
		b.P("Scout", 600+i*5)
	}
	if m.Matches(b.list()) {
		t.Fatalf("10+ Scouts should NOT match with only 9 scouts")
	}
}

// ---------------------------------------------------------------------------
// Double Stargate (PvZ signature)
// ---------------------------------------------------------------------------

func TestMarker_DoubleStargate_PositiveTwoGatesSixSairs(t *testing.T) {
	m := findBO(t, "Double Stargate")
	b := factsBuilder()
	b.B(subjStargate, 300).B(subjStargate, 360)
	produceN(b, subjCorsair, 6, 380)
	if !m.Matches(b.list()) {
		t.Fatalf("2 Stargates + 6 Corsairs should match Double Stargate")
	}
}

func TestMarker_DoubleStargate_NegativeOneStargate(t *testing.T) {
	m := findBO(t, "Double Stargate")
	b := factsBuilder()
	b.B(subjStargate, 300)
	produceN(b, subjCorsair, 8, 380)
	if m.Matches(b.list()) {
		t.Fatalf("a single Stargate should NOT match Double Stargate")
	}
}

func TestMarker_DoubleStargate_NegativeFewCorsairs(t *testing.T) {
	m := findBO(t, "Double Stargate")
	b := factsBuilder()
	b.B(subjStargate, 300).B(subjStargate, 360)
	produceN(b, subjCorsair, 5, 380)
	if m.Matches(b.list()) {
		t.Fatalf("only 5 Corsairs should NOT match Double Stargate")
	}
}

func TestResolveExpert_ComputesDeltasAndTolerance(t *testing.T) {
	bo := findBO(t, "9 Pool")
	// Probe actuals derive from the marker's own targets so the test survives
	// re-measurement: Pool one second past the late edge (out of band),
	// First Zerglings exactly at the early edge (in band).
	pool, ling := bo.Expert[0], bo.Expert[1]
	poolActual := pool.TargetSecond + pool.Tolerance.LateSeconds + 1
	lingActual := ling.TargetSecond - ling.Tolerance.EarlySeconds
	b := factsBuilder()
	for i := 0; i < 5; i++ {
		b.P(subjDrone, 5+i*3)
	}
	s := b.B(subjSpawningPool, poolActual).P(subjZergling, lingActual).list()
	res := bo.ResolveExpert(s)
	if len(res) != 2 {
		t.Fatalf("expected 2 resolutions, got %d", len(res))
	}
	if !res[0].Found || res[0].ActualSecond != poolActual ||
		res[0].DeltaSeconds != pool.Tolerance.LateSeconds+1 || res[0].WithinTolerance {
		t.Fatalf("pool resolution wrong: %+v", res[0])
	}
	if !res[1].Found || res[1].ActualSecond != lingActual ||
		res[1].DeltaSeconds != -ling.Tolerance.EarlySeconds || !res[1].WithinTolerance {
		t.Fatalf("zergling resolution wrong: %+v", res[1])
	}
}

func TestRegistry_ByPatternName_CaseInsensitive(t *testing.T) {
	bo := ByPatternName("build order: 9 pool")
	if bo == nil || bo.Name != "9 Pool" {
		t.Fatalf("expected 9 Pool, got %+v", bo)
	}
	if ByPatternName("not a real BO") != nil {
		t.Fatalf("expected nil for unknown pattern")
	}
}

func TestIsInitialBuildOrderPatternName(t *testing.T) {
	if !IsInitialBuildOrderPatternName("Build Order: 4 Pool") {
		t.Fatalf("expected true for canonical name")
	}
	if IsInitialBuildOrderPatternName("Quick factory") {
		t.Fatalf("expected false for non-BO pattern")
	}
}

// TestExpertToleranceFloor enforces the MEASUREMENT.md rule that no baked
// tolerance degenerates below 2s per side — a p10 == median milestone must
// still leave a visible band.
func TestExpertToleranceFloor(t *testing.T) {
	for _, m := range Markers() {
		for _, ev := range m.Expert {
			if ev.Tolerance.EarlySeconds < 2 || ev.Tolerance.LateSeconds < 2 {
				t.Errorf("%s/%s tolerance below the 2s floor: %+v", m.FeatureKey, ev.Key, ev.Tolerance)
			}
		}
	}
}

// TestMechExpertFamilySplits pins the structure of the corpus-measured mech
// timings without pinning the numbers (which move on re-measurement):
// expand-first delays gas and Factory by a distinct margin, the expansion CC
// grows with the pre-expansion Factory count, and the one-base mech's tank
// lands earlier than the expanding family's.
func TestMechExpertFamilySplits(t *testing.T) {
	target := func(fkey, key string) int {
		m := ByFeatureKey(fkey)
		if m == nil {
			t.Fatalf("marker %q not found", fkey)
		}
		for _, ev := range m.Expert {
			if ev.Key == key {
				return ev.TargetSecond
			}
		}
		t.Fatalf("%s has no expert milestone %q", fkey, key)
		return 0
	}
	if gap := target("bo_t_rax_cc_fact", "Refinery") - target("bo_t_fact_expand_1", "Refinery"); gap < 30 {
		t.Errorf("expand-first Refinery should trail fact-first by a family split, gap=%d", gap)
	}
	if gap := target("bo_t_rax_cc_fact", "1st Factory") - target("bo_t_fact_expand_1", "1st Factory"); gap < 30 {
		t.Errorf("expand-first 1st Factory should trail fact-first by a family split, gap=%d", gap)
	}
	if target("bo_t_fact_expand_2", "Command Center") <= target("bo_t_fact_expand_1", "Command Center") {
		t.Errorf("expansion CC must move later with more pre-expansion Factories")
	}
}

// TestZergPoolBOMeasuredOverride ensures the measured-rung override path of
// zergPoolBO is wired: 10 Pool carries its own corpus-measured events while an
// unmeasured rung (11 Pool) keeps the derived First Zerglings second.
func TestZergPoolBOMeasuredOverride(t *testing.T) {
	ten := ByFeatureKey("bo_10_pool")
	if ten == nil || len(ten.Expert) != 2 {
		t.Fatalf("10 Pool should carry 2 expert events, got %+v", ten)
	}
	if ten.Expert[1].TargetSecond == secAfter(ten.Expert[0].TargetSecond, models.BuildTimeSpawningPool) {
		t.Errorf("10 Pool First Zerglings should be measured directly, not derived from the Pool")
	}
	eleven := ByFeatureKey("bo_11_pool")
	if eleven.Expert[1].TargetSecond != secAfter(eleven.Expert[0].TargetSecond, models.BuildTimeSpawningPool) {
		t.Errorf("unmeasured 11 Pool should keep the derived First Zerglings second")
	}
}

func TestBO_111NeedsStarportBeforeCC(t *testing.T) {
	bo := findBO(t, "1-1-1")
	oneBase := factsBuilder().B(subjBarracks, 84).B(subjFactory, 148).B(subjStarport, 230).P(subjWraith, 290).P(subjVulture, 300).P(subjMarine, 310).B(subjCommandCenter, 400).list()
	if !bo.Matches(oneBase) {
		t.Fatalf("Starport before the CC should be 1-1-1")
	}
	factExpand := factsBuilder().B(subjBarracks, 84).B(subjFactory, 148).B(subjCommandCenter, 211).B(subjStarport, 250).P(subjWraith, 310).P(subjVulture, 300).P(subjMarine, 310).list()
	if bo.Matches(factExpand) {
		t.Fatalf("a CC before the Starport is a Factory expand, not 1-1-1")
	}
}

func TestBO_GasFirstPoolNamedBySupplyAtEachPlacement(t *testing.T) {
	stream := func(dronesBeforeGas, dronesBetween int) []cmdenrich.EnrichedCommand {
		b := factsBuilder()
		sec := 5
		for i := 0; i < dronesBeforeGas; i++ {
			b.P(subjDrone, sec)
			sec += 8
		}
		b.B(subjExtractor, sec)
		for i := 0; i < dronesBetween; i++ {
			sec += 4
			b.P(subjDrone, sec)
		}
		return b.B(subjSpawningPool, sec+3).list()
	}
	cases := []struct {
		dronesBeforeGas, dronesBetween int
		want                           string
	}{
		{5, 0, "9 Gas 8 Pool"},
		{5, 1, "9 Gas 9 Pool"},
		{5, 2, "9 Gas 10 Pool"},
		{5, 3, "9 Gas 11 Pool"},
		{6, 0, "10 Gas 9 Pool"},
	}
	for _, c := range cases {
		facts := stream(c.dronesBeforeGas, c.dronesBetween)
		var got []string
		for _, m := range Markers() {
			if m.Race == RaceZerg && m.Kind == KindInitialBuildOrder && m.Matches(facts) {
				got = append(got, m.Name)
			}
		}
		if len(got) != 1 || got[0] != c.want {
			t.Fatalf("%d drones, Extractor, %d drones, Pool: got %v, want [%s]", c.dronesBeforeGas, c.dronesBetween, got, c.want)
		}
	}
}

func TestBO_PoolRungIgnoresGasFirstPool(t *testing.T) {
	b := factsBuilder()
	for i := 0; i < 6; i++ {
		b.P(subjDrone, 5+i*8)
	}
	facts := b.B(subjExtractor, 60).B(subjSpawningPool, 75).list()
	if findBO(t, "10 Pool").Matches(facts) {
		t.Fatalf("a Pool after an Extractor is a gas-first opener, not 10 Pool")
	}
}

func TestBO_DroneMorphedWhileTheBuilderWalksCountsTowardSupply(t *testing.T) {
	stream := func(lastDroneAfterPoolFrames int32) []cmdenrich.EnrichedCommand {
		var facts []cmdenrich.EnrichedCommand
		for i := int32(0); i < 7; i++ {
			facts = append(facts, cmdenrich.EnrichedCommand{Kind: cmdenrich.KindMakeUnit, Subject: subjDrone, Frame: 24 + i*300, Second: int(1 + i*300/24)})
		}
		facts = append(facts, cmdenrich.EnrichedCommand{Kind: cmdenrich.KindMakeUnit, Subject: subjOverlord, Frame: 1300, Second: 54})
		poolFrame := int32(2080)
		facts = append(facts, cmdenrich.EnrichedCommand{Kind: cmdenrich.KindMakeBuilding, Subject: subjSpawningPool, Frame: poolFrame, Second: int(poolFrame / 24)})
		late := poolFrame + lastDroneAfterPoolFrames
		return append(facts, cmdenrich.EnrichedCommand{Kind: cmdenrich.KindMakeUnit, Subject: subjDrone, Frame: late, Second: int(late / 24)})
	}
	if !findBO(t, "12 Pool").Matches(stream(17)) {
		t.Fatalf("a Drone ordered while the builder walks to the Pool spot is part of the Pool's supply")
	}
	if !findBO(t, "11 Pool").Matches(stream(120)) {
		t.Fatalf("a Drone ordered seconds after the Pool is placed does not count toward it")
	}
}

func TestBO_3HatchBeforePool(t *testing.T) {
	three, thirteen := findBO(t, "3 Hatch before Pool"), findBO(t, "13 Hatch")
	opening := func(rest func(b *factsB) *factsB) []cmdenrich.EnrichedCommand {
		b := factsBuilder()
		for i := 0; i < 9; i++ {
			b.P(subjDrone, 5+i*5)
		}
		return rest(b.P(subjOverlord, 50).B(subjHatchery, 108)).list()
	}
	threeFirst := opening(func(b *factsB) *factsB { return b.B(subjHatchery, 143).B(subjSpawningPool, 185) })
	if !three.Matches(threeFirst) || thirteen.Matches(threeFirst) {
		t.Fatalf("two more Hatcheries before the Pool is 3 Hatch before Pool, not 13 Hatch")
	}
	replaced := opening(func(b *factsB) *factsB { return b.B(subjHatchery, 112).B(subjSpawningPool, 125) })
	if three.Matches(replaced) || !thirteen.Matches(replaced) {
		t.Fatalf("a Hatchery ordered again right away is the same Hatchery")
	}
	four := findBO(t, "4 Hatch before Pool")
	fourFirst := opening(func(b *factsB) *factsB { return b.B(subjHatchery, 143).B(subjHatchery, 166).B(subjSpawningPool, 185) })
	if !four.Matches(fourFirst) || three.Matches(fourFirst) || thirteen.Matches(fourFirst) {
		t.Fatalf("three more Hatcheries before the Pool is 4 Hatch before Pool")
	}
	if four.Matches(threeFirst) {
		t.Fatalf("two more Hatcheries before the Pool is not 4 Hatch before Pool")
	}
	poolFirst := opening(func(b *factsB) *factsB { return b.B(subjSpawningPool, 125).B(subjHatchery, 143) })
	if three.Matches(poolFirst) || !thirteen.Matches(poolFirst) {
		t.Fatalf("a third Hatchery after the Pool is 13 Hatch")
	}
}

// TestExpertByMatchupKeepsMilestones guards the stored actuals: they are indexed by Expert position, so a
// matchup's template must name the same milestones in the same order.
func TestExpertByMatchupKeepsMilestones(t *testing.T) {
	for _, m := range Markers() {
		for matchup, expert := range m.ExpertByMatchup {
			if len(expert) != len(m.Expert) {
				t.Fatalf("%s %s: %d milestones, Expert has %d", m.FeatureKey, matchup, len(expert), len(m.Expert))
			}
			for i := range expert {
				if expert[i].Key != m.Expert[i].Key || expert[i].Match != m.Expert[i].Match {
					t.Errorf("%s %s milestone %d is %q, Expert's is %q", m.FeatureKey, matchup, i, expert[i].Key, m.Expert[i].Key)
				}
			}
		}
	}
}

func TestTwoPortWraithTvTRunsLaterThanTvZ(t *testing.T) {
	m := ByFeatureKey("bo_t_2starport_wraith")
	tvz, tvt := m.ExpertFor("TvZ"), m.ExpertFor("TvT")
	if tvt[0].TargetSecond-tvz[0].TargetSecond < 30 {
		t.Errorf("TvT 2 Port Wraith Starport should trail TvZ's, got TvZ %d TvT %d", tvz[0].TargetSecond, tvt[0].TargetSecond)
	}
}
