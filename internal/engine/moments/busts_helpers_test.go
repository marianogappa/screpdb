package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

func square(x, y, half int32) [][2]int32 {
	return [][2]int32{{x - half, y - half}, {x + half, y - half}, {x + half, y + half}, {x - half, y + half}}
}

func bustBases() []Base {
	return []Base{
		{Kind: BaseStart, X: 500, Y: 500, Polygon: square(500, 500, 200), Chokes: []Choke{{X: 700, Y: 500, To: 1}, {X: 500, Y: 900, To: 2}}},
		{Kind: BaseNatural, X: 1200, Y: 500, Polygon: square(1200, 500, 150), Chokes: []Choke{{X: 1000, Y: 500, To: 0}, {X: 1500, Y: 500, To: 3}}},
		{Kind: BaseNatural, X: 3000, Y: 3000},
		{Kind: BaseExpansion, X: 2500, Y: 500},
	}
}

func TestNaturalOfMain(t *testing.T) {
	g := &game{bases: bustBases()}
	if got := g.naturalOfMain(0); got != 1 {
		t.Fatalf("the nearest natural: %d", got)
	}
	g = &game{bases: []Base{{Kind: BaseStart}, {Kind: BaseExpansion, X: 10}}}
	if got := g.naturalOfMain(0); got != NoBase {
		t.Fatalf("no natural at all: %d", got)
	}
}

func TestBustFront(t *testing.T) {
	g := &game{bases: bustBases()}
	at := g.bustFront(0, 1)
	for _, c := range []struct {
		name string
		x, y int32
		want bool
	}{
		{"in the main", 500, 500, true},
		{"in the natural", 1200, 500, true},
		{"near the natural beyond its polygon", 1200, 500 + bustNaturalReach - 1, true},
		{"by the natural's way out", 1500, 500 + bustChokeReach - 1, true},
		{"by the main's other way out", 500, 900 + bustChokeReach - 1, true},
		{"far away", 2500, 2500, false},
	} {
		if got := at(c.x, c.y); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestTookBase(t *testing.T) {
	nexus := ut(bwgame.UnitTypesProtossNexus)
	g := &game{bases: bustBases(), d: &engine.Digest{Productions: []engine.Production{
		{Owner: 1, Type: nexus, X: 1200, Y: 500, Start: f(100), Cancel: engine.NoFrame},
		{Owner: 2, Type: nexus, X: 1200, Y: 500, Start: f(100), Cancel: f(120)},
		{Owner: 3, Type: ut(bwgame.UnitTypesProtossPylon), X: 1200, Y: 500, Start: f(100), Cancel: engine.NoFrame},
	}}}
	if !g.tookBase(1, 1, 200) {
		t.Error("a Nexus started there in time")
	}
	if g.tookBase(1, 1, 100) {
		t.Error("only before the second")
	}
	if g.tookBase(1, 0, 200) {
		t.Error("another base")
	}
	if g.tookBase(2, 1, 200) {
		t.Error("a cancelled Nexus")
	}
	if g.tookBase(3, 1, 200) {
		t.Error("not a town hall")
	}
}

func TestDeathsWhereMadeAndCountOf(t *testing.T) {
	hydra := ut(bwgame.UnitTypesZergHydralisk)
	probe := ut(bwgame.UnitTypesProtossProbe)
	g := &game{deaths: []engine.Death{
		{Frame: f(300), Owner: 2, KillerOwner: 1, Type: probe, X: 10, Y: 10},
		{Frame: f(310), Owner: 1, KillerOwner: 2, Type: hydra, X: 10, Y: 10},
		{Frame: f(320), Owner: 1, KillerOwner: 3, Type: hydra, X: 10, Y: 10},
		{Frame: f(330), Owner: 2, KillerOwner: 1, Type: probe, X: 5000, Y: 5000},
		{Frame: f(900), Owner: 2, KillerOwner: 1, Type: probe, X: 10, Y: 10},
	}, d: &engine.Digest{Productions: []engine.Production{
		{Owner: 1, Type: hydra, Complete: f(200)},
		{Owner: 1, Type: hydra, Complete: f(400)},
		{Owner: 1, Type: hydra, Complete: engine.NoFrame},
		{Owner: 2, Type: hydra, Complete: f(100)},
	}}}
	near := func(x, y int32) bool { return x < 100 && y < 100 }
	ds := g.deathsWhere(1, 2, near, 250, 600)
	if len(ds) != 2 {
		t.Fatalf("only the two players' deaths, there and then: %d", len(ds))
	}
	if countOf(ds, 2, probe) != 1 || countOf(ds, 1, hydra) != 1 || countOf(ds, 1, probe) != 0 {
		t.Errorf("counts by owner and type: %+v", ds)
	}
	if got := g.made(1, hydra, 300); got != 1 {
		t.Errorf("finished by 5:00: %d", got)
	}
	if got := g.made(1, hydra, 1000); got != 2 {
		t.Errorf("unfinished ones do not count: %d", got)
	}
}

func TestForgeKillValue(t *testing.T) {
	weapons := uint8(bwgame.UpgradeTypesProtossGroundWeapons)
	c := forgeUpgradeCosts[weapons]
	if got := (ForgeKill{Upgrade: weapons, Level: 1}).value(); got != c[0].Value() {
		t.Errorf("+1: %d", got)
	}
	if got := (ForgeKill{Upgrade: weapons, Level: 3}).value(); got != c[0].Value()+2*c[1].Value() {
		t.Errorf("+3 adds two steps: %d", got)
	}
}

func TestContainsID(t *testing.T) {
	if !containsID([]uint32{3, 7}, 7) || containsID([]uint32{3, 7}, 4) || containsID(nil, 1) {
		t.Error("containsID")
	}
}

func hydraBustWithLaterDrop(dropAt int) *engine.Digest {
	d := &engine.Digest{
		LastFrame: f(1200),
		Players:   []engine.Player{{Slot: 0}, {Slot: 1}},
		Initial: []engine.InitialUnit{
			{Unit: 1, Type: ut(bwgame.UnitTypesZergHatchery), Owner: 0, X: 3000, Y: 3000},
			{Unit: 2, Type: ut(bwgame.UnitTypesProtossNexus), Owner: 1, X: 500, Y: 500},
		},
		Productions: []engine.Production{{Owner: 1, Type: ut(bwgame.UnitTypesProtossNexus), X: 1200, Y: 500, Start: f(120), Complete: f(200), Cancel: engine.NoFrame}},
		Drift:       engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
	}
	for sec := 300; sec <= 900; sec += 30 {
		d.Army = append(d.Army, army(sec, 0, bwgame.UnitTypesZergHydralisk, 10, 1200, 500))
	}
	for i := range 5 {
		addDeath(d, 310+i, 1, bwgame.UnitTypesProtossProbe, 1200, 500, 0, bwgame.UnitTypesZergHydralisk)
	}
	addDeath(d, 316, 0, bwgame.UnitTypesZergHydralisk, 1200, 500, 1, bwgame.UnitTypesProtossPhotonCannon)
	d.Unloads = []engine.Unload{{Frame: f(dropAt), TransportType: ut(bwgame.UnitTypesZergOverlord), Owner: 0, X: 500, Y: 500, Cargo: []uint16{hydralisk, hydralisk}}}
	for i := range 10 {
		addDeath(d, dropAt+5+i, 1, bwgame.UnitTypesProtossProbe, 500, 500, 0, bwgame.UnitTypesZergHydralisk)
	}
	return d
}

func TestHydraBustEndsAtALaterHydraliskDrop(t *testing.T) {
	g := newGame(hydraBustWithLaterDrop(700), bustBases(), zvp)
	got := g.hydraBusts()
	if len(got) != 1 {
		t.Fatalf("the walk in to the natural is a bust: %+v", got)
	}
	e := got[0]
	if e.Second+e.Seconds >= 700 || e.Outcome.Workers != 5 || e.Result == HydraBustBusted {
		t.Fatalf("Hydralisks camping the natural must not stretch the bust into a later drop on the main: %+v", e)
	}
}

func TestHydraliskDropIsNotABust(t *testing.T) {
	d := hydraBustWithLaterDrop(700)
	d.Unloads[0].Frame, d.Unloads[0].X, d.Unloads[0].Y = f(290), 1200, 500
	if got := newGame(d, bustBases(), zvp).hydraBusts(); len(got) != 0 {
		t.Fatalf("Hydralisks unloaded at the natural are a drop: %+v", got)
	}
}

func TestHydraBustCountsEveryWave(t *testing.T) {
	d := hydraBustWithLaterDrop(700)
	d.EngineVersion = 8
	for i := range d.Army {
		for j := range d.Army[i].Units {
			d.Army[i].Units[j].ID = uint32(100*i + j)
		}
	}
	addDeath(d, 335, 1, bwgame.UnitTypesProtossProbe, 1200, 500, 0, bwgame.UnitTypesZergHydralisk)
	got := newGame(d, bustBases(), zvp).hydraBusts()
	if len(got) != 1 || got[0].Count != 20 {
		t.Fatalf("a first wave of 10 and a second of 10 before the last death: %+v", got)
	}
}
