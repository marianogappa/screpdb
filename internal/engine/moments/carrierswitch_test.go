package moments

import (
	"testing"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

var terranVsProtoss = []Player{{Slot: 0, Race: openbw.RaceTerran, Human: true}, {Slot: 1, Race: openbw.RaceProtoss, Human: true}}

type carrierGame struct {
	carriers         int
	sightings        []engine.Sighting
	terranSupplyLead int32
	terranSupply     int32
	goliathsBefore   int
}

func scouted() carrierGame {
	return carrierGame{
		carriers:       2,
		terranSupply:   100,
		goliathsBefore: 2,
		sightings: []engine.Sighting{
			{Frame: f(700), Viewer: 0, Unit: 203, Type: ut(bwgame.UnitTypesProtossCarrier)},
			{Frame: f(450), Viewer: 0, Unit: 201, Type: ut(bwgame.UnitTypesProtossStargate)},
			{Frame: f(300), Viewer: 1, Unit: 301, Type: ut(bwgame.UnitTypesTerranGoliath)},
		},
	}
}

func (c carrierGame) digest() *engine.Digest {
	d := &engine.Digest{
		EngineVersion: engine.EngineVersion,
		LastFrame:     f(900),
		Players:       []engine.Player{{Slot: 0}, {Slot: 1}},
		Initial: []engine.InitialUnit{
			{Unit: 1, Type: ut(bwgame.UnitTypesTerranCommandCenter), Owner: 0, X: 300, Y: 300},
			{Unit: 2, Type: ut(bwgame.UnitTypesProtossNexus), Owner: 1, X: 3700, Y: 3700},
		},
		Drift:     engine.Drift{DesyncFrame: engine.NoFrame, ErrorFrame: engine.NoFrame},
		Sightings: c.sightings,
	}
	add := func(owner int8, unit uint32, t bwgame.UnitTypes, sec int) {
		d.Productions = append(d.Productions, engine.Production{Owner: owner, Type: ut(t), Unit: unit, X: 3600, Y: 3600, Start: f(sec - 60), Complete: f(sec), Cancel: engine.NoFrame})
	}
	add(1, 201, bwgame.UnitTypesProtossStargate, 400)
	add(1, 202, bwgame.UnitTypesProtossFleetBeacon, 560)
	for i := 0; i < c.carriers; i++ {
		add(1, 203+uint32(i), bwgame.UnitTypesProtossCarrier, 660+40*i)
	}
	for i := 0; i < c.goliathsBefore; i++ {
		add(0, 300+uint32(i), bwgame.UnitTypesTerranGoliath, 580)
	}
	for i := 0; i < 8; i++ {
		add(0, 320+uint32(i), bwgame.UnitTypesTerranGoliath, 710+10*i)
	}
	d.Economy = []engine.EconomySample{
		{Frame: f(650), Owner: 0, SupplyUsed: 2 * (c.terranSupply + c.terranSupplyLead)},
		{Frame: f(650), Owner: 1, SupplyUsed: 2 * c.terranSupply},
	}
	army := func(sec int, x, y int32) engine.ArmySnapshot {
		s := engine.ArmySnapshot{Frame: f(sec)}
		for i := 0; i < 8; i++ {
			s.Units = append(s.Units, engine.ArmyUnit{Owner: 0, Type: ut(bwgame.UnitTypesTerranGoliath), X: x / engine.ArmyCellPixels, Y: y / engine.ArmyCellPixels, ID: uint32(400 + i)})
		}
		return s
	}
	d.Army = []engine.ArmySnapshot{army(750, 400, 400), army(800, 3500, 3500)}
	return d
}

func carrierEvents(t *testing.T, c carrierGame) (sw *Event, spotted *Event) {
	t.Helper()
	evs := Detect(c.digest(), testBases, terranVsProtoss)
	if got := ofType(evs, "carrier_switch"); len(got) == 1 {
		sw = &got[0]
	}
	if got := ofType(evs, "carrier_spotted"); len(got) == 1 {
		spotted = &got[0]
	}
	return sw, spotted
}

func TestCarrierSwitchIsTheFleetBeaconAndTheSightingIsTheTerrans(t *testing.T) {
	sw, spotted := carrierEvents(t, scouted())
	if sw == nil || sw.Actor != 1 || sw.Target != 0 || sw.Second != 500 {
		t.Fatalf("the switch is the Protoss starting the Fleet Beacon: %+v", sw)
	}
	if spotted == nil || spotted.Actor != 0 || spotted.Target != 1 || spotted.Second != 700 {
		t.Fatalf("the sighting is the Terran seeing the first Carrier: %+v", spotted)
	}
	r := sw.Carrier
	if r == nil || r.Beacon != 500 || r.BeaconDone != 560 || len(r.Carriers) != 2 || r.Carriers[0] != (Build{600, 660}) || r.Seen != 700 || !r.SeenCarrier || r.CarriersOutBy(r.Seen) != 2 {
		t.Fatalf("unseen for 200 seconds, two Carriers out by then: %+v", r)
	}
	if r.GoliathsAtBeacon != 0 || len(r.GoliathsMade) != 10 || r.GoliathsAtSeen != 2 || r.Goliath != 780 || len(r.Goliaths) != 8 || r.Charge != 800 || r.Decided || r.NearMaxed {
		t.Fatalf("two Goliaths at the sighting, the tenth at 780, the army at the Protoss main at 800: %+v", r)
	}
	if r.AtBeacon != (Army{0, 0}) || r.AtSeen != (Army{2, 2}) || r.AtCharge != (Army{10, 2}) {
		t.Fatalf("the face off at each moment: %+v %+v %+v", r.AtBeacon, r.AtSeen, r.AtCharge)
	}
}

func TestCarrierSwitchStargateBeforeTheBeaconIsNotSeeingIt(t *testing.T) {
	g := scouted()
	g.sightings = g.sightings[1:]
	sw, spotted := carrierEvents(t, g)
	if sw == nil || sw.Carrier.Seen != NotYet || spotted != nil {
		t.Fatalf("a Stargate does not give away Carriers: %+v %+v", sw, spotted)
	}
}

func TestCarrierSwitchGoliathsAlreadyOut(t *testing.T) {
	g := scouted()
	g.goliathsBefore = 12
	sw, _ := carrierEvents(t, g)
	if r := sw.Carrier; r.GoliathsAtSeen != 12 || r.Goliath != r.Seen || len(r.Goliaths) != 0 {
		t.Fatalf("twelve Goliaths at the sighting need no more: %+v", r)
	}
}

func TestCarrierSwitchNearMaxed(t *testing.T) {
	g := scouted()
	g.terranSupply = carrierNearMaxed
	sw, _ := carrierEvents(t, g)
	if !sw.Carrier.NearMaxed {
		t.Fatalf("a Terran at 180 supply has no room for ten Goliaths: %+v", sw.Carrier)
	}
}

func TestCarrierSwitchNeedsTwoCarriers(t *testing.T) {
	g := scouted()
	g.carriers = 1
	if sw, spotted := carrierEvents(t, g); sw != nil || spotted != nil {
		t.Fatalf("one Carrier is not a switch: %+v %+v", sw, spotted)
	}
}

func TestCarrierSwitchFarAheadIsDecided(t *testing.T) {
	g := scouted()
	g.terranSupplyLead = decidedSupplyLead
	if sw, _ := carrierEvents(t, g); !sw.Carrier.Decided {
		t.Fatalf("a Terran 40 supply ahead was winning anyway: %+v", sw.Carrier)
	}
}

func TestCarrierSwitchNeedsSightingData(t *testing.T) {
	d := scouted().digest()
	d.EngineVersion = 15
	if got := ofType(Detect(d, testBases, terranVsProtoss), "carrier_switch"); len(got) != 0 {
		t.Fatalf("older digests have no sightings: %+v", got)
	}
}
