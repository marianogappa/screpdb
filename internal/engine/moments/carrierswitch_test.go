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
}

func scouted() carrierGame {
	return carrierGame{
		carriers: 2,
		sightings: []engine.Sighting{
			{Frame: f(700), Viewer: 0, Unit: 203, Type: ut(bwgame.UnitTypesProtossCarrier)},
			{Frame: f(560), Viewer: 0, Unit: 201, Type: ut(bwgame.UnitTypesProtossStargate)},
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
		d.Productions = append(d.Productions, engine.Production{Owner: owner, Type: ut(t), Unit: unit, X: 3600, Y: 3600, Start: f(sec), Complete: f(sec + 60), Cancel: engine.NoFrame})
	}
	add(1, 201, bwgame.UnitTypesProtossStargate, 400)
	add(1, 202, bwgame.UnitTypesProtossFleetBeacon, 500)
	for i := 0; i < c.carriers; i++ {
		add(1, 203+uint32(i), bwgame.UnitTypesProtossCarrier, 600+40*i)
	}
	add(0, 300, bwgame.UnitTypesTerranGoliath, 520)
	add(0, 301, bwgame.UnitTypesTerranGoliath, 610)
	d.Economy = []engine.EconomySample{
		{Frame: f(550), Owner: 0, SupplyUsed: 2 * (100 + c.terranSupplyLead)},
		{Frame: f(550), Owner: 1, SupplyUsed: 2 * 100},
	}
	army := func(sec int, x, y int32) engine.ArmySnapshot {
		s := engine.ArmySnapshot{Frame: f(sec)}
		for i := 0; i < 8; i++ {
			s.Units = append(s.Units, engine.ArmyUnit{Owner: 0, Type: ut(bwgame.UnitTypesTerranGoliath), X: x / engine.ArmyCellPixels, Y: y / engine.ArmyCellPixels, ID: uint32(400 + i)})
		}
		return s
	}
	d.Army = []engine.ArmySnapshot{army(600, 400, 400), army(650, 3500, 3500)}
	return d
}

func TestCarrierSwitchTimesTheTerranReactionFromTheFirstSighting(t *testing.T) {
	got := ofType(Detect(scouted().digest(), testBases, terranVsProtoss), "carrier_switch")
	if len(got) != 1 {
		t.Fatalf("want one Carrier switch: %+v", got)
	}
	e := got[0]
	if e.Actor != 1 || e.Target != 0 || e.Second != 500 {
		t.Fatalf("the switch is the Protoss Fleet Beacon, aimed at the Terran: %+v", e)
	}
	want := CarrierReaction{Beacon: 500, Seen: 560, Goliath: 610, Charge: 650}
	if e.Carrier == nil || *e.Carrier != want {
		t.Fatalf("seen at the Stargate, Goliath after that, then the army at the Protoss main: %+v", e.Carrier)
	}
}

func TestCarrierSwitchNeedsTwoCarriers(t *testing.T) {
	g := scouted()
	g.carriers = 1
	if got := CarrierSwitch(g.digest(), testBases, terranVsProtoss); got != nil {
		t.Fatalf("one Carrier is not a switch: %+v", got)
	}
}

func TestCarrierSwitchNeverSeen(t *testing.T) {
	g := scouted()
	g.sightings = g.sightings[2:]
	got := CarrierSwitch(g.digest(), testBases, terranVsProtoss)
	if got == nil || got.Seen != NotYet || got.Goliath != NotYet || got.Charge != NotYet {
		t.Fatalf("a Terran who never saw it has nothing to time: %+v", got)
	}
}

func TestCarrierSwitchFarAheadIsDecided(t *testing.T) {
	g := scouted()
	g.terranSupplyLead = decidedSupplyLead
	if got := CarrierSwitch(g.digest(), testBases, terranVsProtoss); got == nil || !got.Decided {
		t.Fatalf("a Terran 40 supply ahead was winning anyway: %+v", got)
	}
}

func TestCarrierSwitchNeedsSightingData(t *testing.T) {
	d := scouted().digest()
	d.EngineVersion = 14
	if got := CarrierSwitch(d, testBases, terranVsProtoss); got != nil {
		t.Fatalf("older digests have no sightings: %+v", got)
	}
}
