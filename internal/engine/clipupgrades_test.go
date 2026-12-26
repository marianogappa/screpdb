package engine

import (
	"slices"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
)

func TestUpgradeChanges(t *testing.T) {
	st := &bwgame.State{}
	st.UpgradeLevels[1][bwgame.UpgradeTypesProtossGroundWeapons] = 1
	st.TechResearched[2][bwgame.TechTypesStimPacks] = true
	var steps []UpgradeStep
	was := upgradeChanges(st, 0, playerUpgrades{}, &steps)
	was = upgradeChanges(st, 1, was, &steps)
	st.UpgradeLevels[1][bwgame.UpgradeTypesProtossGroundWeapons] = 2
	st.TechResearched[1][bwgame.TechTypesPsionicStorm] = true
	upgradeChanges(st, 30, was, &steps)
	want := []UpgradeStep{
		{Frame: 0, Owner: 1, ID: uint8(bwgame.UpgradeTypesProtossGroundWeapons), Level: 1},
		{Frame: 0, Owner: 2, Tech: true, ID: uint8(bwgame.TechTypesStimPacks), Level: 1},
		{Frame: 30, Owner: 1, ID: uint8(bwgame.UpgradeTypesProtossGroundWeapons), Level: 2},
		{Frame: 30, Owner: 1, Tech: true, ID: uint8(bwgame.TechTypesPsionicStorm), Level: 1},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("got  %+v\nwant %+v", steps, want)
	}
}

func TestLevelledUpgrades(t *testing.T) {
	weapon := func(up bwgame.UpgradeTypes, bonus int32) *bwgame.WeaponTypeT {
		w := &bwgame.WeaponTypeT{ID: bwgame.WeaponTypes(1), DamageBonus: bonus}
		w.DamageUpgrade.ID = up
		return w
	}
	turret := &bwgame.UnitTypeT{ID: bwgame.UnitTypesTerranSiegeTankTankModeTurret, Flags: bwgame.UnitTypeTFlagTurret}
	turret.GroundWeapon.Ptr = weapon(bwgame.UpgradeTypesTerranVehicleWeapons, 3)
	tank := &bwgame.UnitTypeT{ID: bwgame.UnitTypesTerranSiegeTankTankMode}
	tank.TurretUnitType.Ptr = turret
	tank.ArmorUpgrade.ID, tank.ArmorUpgrade.Ptr = bwgame.UpgradeTypesTerranVehiclePlating, &bwgame.UpgradeTypeT{}
	carrier := &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossCarrier, HasShield: true}
	probe := &bwgame.UnitTypeT{ID: bwgame.UnitTypesProtossProbe}
	probe.GroundWeapon.Ptr = weapon(bwgame.UpgradeTypesProtossGroundWeapons, 0)
	for _, c := range []struct {
		ut   *bwgame.UnitTypeT
		want []uint8
	}{
		{tank, []uint8{8, 1}},
		{carrier, []uint8{14, 15}},
		{probe, nil},
	} {
		if got := levelledUpgrades(c.ut); !slices.Equal(got, c.want) {
			t.Errorf("%v: got %v, want %v", c.ut.ID, got, c.want)
		}
	}
}
