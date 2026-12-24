package engine

import (
	"image"
	"slices"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
)

func trackUnit(st *bwgame.State, owner int32, index uint, t *bwgame.UnitTypeT, x, y int32) *bwgame.Unit {
	u := &bwgame.Unit{}
	u.Owner = owner
	u.Index = index
	u.UnitType = t
	u.Position.X, u.Position.Y = x, y
	u.Sprite = &bwgame.Sprite{}
	u.Sprite.Position.X, u.Sprite.Position.Y = x, y
	st.PlayerUnits[owner].PushBack(u)
	return u
}

func TestTrackSample(t *testing.T) {
	st := &bwgame.State{}
	mutalisk := &bwgame.UnitTypeT{ID: bwgame.UnitTypesZergMutalisk}
	mutaSprite := &bwgame.SpriteTypeT{SelectionCircle: 2, SelectionCircleVpos: 14}
	mutaSprite.Image.ID = 22
	mutalisk.Hitpoints.RawValue = 120 << 8
	zealot := &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossZealot, HasShield: true, ShieldPoints: 60}
	zealot.Hitpoints.RawValue = 100 << 8
	queen := &bwgame.UnitTypeT{ID: bwgame.UnitTypesZergQueen, Flags: bwgame.UnitTypeTFlagHasEnergy}
	hatchery := &bwgame.UnitTypeT{ID: bwgame.UnitTypesZergHatchery, Flags: bwgame.UnitTypeTFlagBuilding}
	hatchery.GroundWeapon.ID, hatchery.AirWeapon.ID = bwgame.WeaponTypesNone, bwgame.WeaponTypesNone
	hatchery.PlacementSize.X, hatchery.PlacementSize.Y = 128, 96
	turret := &bwgame.UnitTypeT{ID: bwgame.UnitTypesTerranSiegeTankTankModeTurret, Flags: bwgame.UnitTypeTFlagTurret}
	mineral := &bwgame.UnitTypeT{ID: bwgame.UnitTypesResourceMineralField, Flags: bwgame.UnitTypeTFlagResource}
	mineral.PlacementSize.X, mineral.PlacementSize.Y = 64, 32

	muta := trackUnit(st, 0, 4, mutalisk, 100, 100)
	muta.Sprite.SpriteType = mutaSprite
	muta.Hp.RawValue = 61<<8 + 1
	muta.ShieldPoints.RawValue = 100 << 8
	muta.KillCount = 3
	zea := trackUnit(st, 1, 5, zealot, 120, 100)
	zea.Hp.RawValue = 80 << 8
	zea.ShieldPoints.RawValue = 30 << 8
	q := trackUnit(st, 0, 6, queen, 140, 100)
	q.Energy.RawValue = 75 << 8
	trackUnit(st, 0, 7, hatchery, 2000, 2000)
	tur := trackUnit(st, 1, 8, turret, 110, 110)
	tur.Subunit = zea
	trackUnit(st, 1, 12, hatchery, 300, 300)
	hiddenUnit := trackUnit(st, 0, 9, mutalisk, 100, 100)
	hiddenUnit.Sprite.Flags = bwgame.SpriteFlagHidden
	trackUnit(st, 11, 10, mineral, 64, 64)

	view := image.Rect(0, 0, 640, 480)
	units := map[*bwgame.Sprite]*bwgame.Unit{}
	spriteUnits(st, view, units)
	if units[muta.Sprite] != muta || units[tur.Sprite] != zea || len(units) != 7 {
		t.Fatalf("sprite units: %d, turret maps to %v", len(units), units[tur.Sprite])
	}

	limits := map[uint16]TypeLimits{}
	tr := trackSample(st, 16, view, limits, func(*bwgame.Unit) int32 { return 0 })
	if tr.Frame != 16 || len(tr.Dots) != 6 {
		t.Fatalf("frame %d, dots %d", tr.Frame, len(tr.Dots))
	}
	if d := tr.Dots[2]; d != (Dot{TX: 61, TY: 61, W: 4, H: 3, Owner: 0}) {
		t.Fatalf("hatchery dot: %+v", d)
	}
	if d := tr.Dots[5]; d != (Dot{TX: 2, TY: 2, W: 2, H: 1, Owner: neutralSlot}) {
		t.Fatalf("mineral dot: %+v", d)
	}
	if len(tr.Stats) != 5 {
		t.Fatalf("stats: %+v", tr.Stats)
	}
	if s := tr.Stats[0]; s != (UnitStat{Unit: 5, Type: uint16(bwgame.UnitTypesZergMutalisk), Owner: 0, HP: 62, Kills: 3}) {
		t.Fatalf("mutalisk stat ignores leftover shields and rounds hit points up: %+v", s)
	}
	if s := tr.Stats[2]; s.HP != 80 || s.Shields != 30 {
		t.Fatalf("zealot stat: %+v", s)
	}
	if s := tr.Stats[1]; s.Energy != 75 || s.MaxEnergy != 200 {
		t.Fatalf("queen stat: %+v", s)
	}
	if limits[uint16(bwgame.UnitTypesProtossZealot)] != (TypeLimits{HP: 100, Shields: 60}) || limits[uint16(bwgame.UnitTypesZergMutalisk)] != (TypeLimits{HP: 120, Circle: 2, CircleY: 14, MainImage: 22}) {
		t.Fatalf("limits: %+v", limits)
	}

	if !limits[uint16(bwgame.UnitTypesZergHatchery)].NoKills || limits[uint16(bwgame.UnitTypesZergMutalisk)].NoKills {
		t.Fatalf("a Hatchery shows no kills, a Mutalisk does: %+v", limits)
	}

	st.UpgradeLevels[0][bwgame.UpgradeTypesGameteMeiosis] = 1
	if got := maxEnergy(st, q); got != 250 {
		t.Fatalf("upgraded queen energy: %d", got)
	}
	hero := &bwgame.Unit{UnitType: &bwgame.UnitTypeT{Flags: bwgame.UnitTypeTFlagHero}}
	if got := maxEnergy(st, hero); got != 250 {
		t.Fatalf("hero energy: %d", got)
	}
	if clampU16(-5) != 0 || clampU16(70000) != 0xffff {
		t.Fatal("clampU16")
	}
}

func TestFogChanges(t *testing.T) {
	st := &bwgame.State{}
	st.Game = &bwgame.GameState{}
	st.Game.MapTileWidth, st.Game.MapTileHeight = 3, 2
	st.Tiles = make([]bwgame.Tile, 6)
	for i := range st.Tiles {
		st.Tiles[i].Visible, st.Tiles[i].Explored = 0xff, 0xff
	}
	st.Tiles[1].Visible, st.Tiles[1].Explored = ^uint8(0b01), ^uint8(0b11)
	st.Tiles[4].Explored = ^uint8(0b10)

	changed, seen := fogChanges(st, nil)
	want := []FogTile{{Index: 1, Visible: 0b01, Explored: 0b11}, {Index: 4, Explored: 0b10}}
	if !slices.Equal(changed, want) {
		t.Fatalf("first sample lists every tile seen: %+v, want %+v", changed, want)
	}
	st.Tiles[1].Visible = 0xff
	changed, _ = fogChanges(st, seen)
	if want := []FogTile{{Index: 1, Explored: 0b11}}; !slices.Equal(changed, want) {
		t.Fatalf("later samples list only what changed: %+v, want %+v", changed, want)
	}
}

func TestTrackSampleCargo(t *testing.T) {
	st := &bwgame.State{UnitsContainer: bwgame.NewObjectContainer[bwgame.Unit, *bwgame.Unit](16, 16)}
	alive := &bwgame.OrderTypeT{ID: bwgame.OrdersNothing}
	dying := &bwgame.OrderTypeT{ID: bwgame.OrdersDie}
	shuttleType := &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossShuttle}
	zealotType := &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossZealot, HasShield: true, ShieldPoints: 60}
	zealotType.Hitpoints.RawValue = 100 << 8
	load := func(index uint, gen uint32, order *bwgame.OrderTypeT, state int32) bwgame.UnitID {
		u := st.UnitsContainer.Get(index-1, false)
		u.UnitType, u.UnitIDGeneration, u.OrderType, u.OrderState = zealotType, gen, order, state
		u.Hp.RawValue, u.ShieldPoints.RawValue = 40<<8, 20<<8
		u.Sprite = &bwgame.Sprite{SpriteType: &bwgame.SpriteTypeT{HealthBarSize: 22}}
		return bwgame.NewUnitID(index, gen)
	}
	shuttle := trackUnit(st, 0, 2, shuttleType, 100, 100)
	shuttle.LoadedUnits[0] = load(5, 3, alive, 0)
	shuttle.LoadedUnits[1] = bwgame.NewUnitID(5, 4)
	shuttle.LoadedUnits[3] = load(6, 1, dying, 1)
	limits := map[uint16]TypeLimits{}
	tr := trackSample(st, 0, image.Rect(0, 0, 640, 480), limits, func(*bwgame.Unit) int32 { return 0 })
	want := []Cargo{{Transport: 3, Type: uint16(bwgame.UnitTypesProtossZealot), HP: 40, Shields: 20}}
	if !slices.Equal(tr.Cargo, want) {
		t.Fatalf("cargo %+v, want %+v (a stale generation or a dead unit is gone)", tr.Cargo, want)
	}
	if l := limits[uint16(bwgame.UnitTypesProtossZealot)]; l.HP != 100 || l.Shields != 60 || l.HealthBar != 22 {
		t.Fatalf("a carried unit's limits are noted: %+v", l)
	}
}

func TestClipKillsCreditTheReaverForItsScarabsAndSkipOwnUnits(t *testing.T) {
	reaver := &bwgame.Unit{Owner: 1}
	reaver.Index = 7
	scarab := &bwgame.Unit{Owner: 1, ConnectedUnit: reaver}
	scarab.UnitType = &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossScarab}
	drone := &bwgame.Unit{Owner: 0}
	drone.Index = 20
	own := &bwgame.Unit{Owner: 1}
	own.Index = 21
	var k clipKills
	k.note(drone, bwgame.KillContext{Killer: scarab})
	k.counting = true
	k.note(drone, bwgame.KillContext{Killer: scarab})
	k.note(drone, bwgame.KillContext{Killer: scarab})
	k.note(own, bwgame.KillContext{Killer: scarab})
	if got := k.of(reaver); got != 2 {
		t.Fatalf("kills %d", got)
	}
}
