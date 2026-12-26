package engine

import (
	"slices"

	"github.com/marianogappa/openbw-go/bwgame"
)

// UpgradeStep is a player reaching an upgrade level or finishing a tech, on a frame counted from Clip.From. The
// ones on frame 0 are what the players already had.
type UpgradeStep struct {
	Frame int32
	Owner uint8
	Tech  bool
	ID    uint8
	Level uint8
}

// Perk is an upgrade bought once, or a tech, that makes a unit type better.
type Perk struct {
	Tech bool
	ID   uint8
}

// lastLevelledUpgrade is the last of the weapon, armour and shield upgrades, which go up level by level.
const lastLevelledUpgrade = bwgame.UpgradeTypesProtossPlasmaShields

const upgradeOwners = 8

type playerUpgrades struct {
	levels [upgradeOwners][bwgame.UpgradeTypesNone]int32
	techs  [upgradeOwners][bwgame.TechTypesNone]bool
}

// upgradeChanges adds to steps what the players have that was does not, and returns what they have.
func upgradeChanges(st *bwgame.State, frame int32, was playerUpgrades, steps *[]UpgradeStep) playerUpgrades {
	for owner := range upgradeOwners {
		if was.levels[owner] != st.UpgradeLevels[owner] {
			for id, level := range st.UpgradeLevels[owner] {
				if level != was.levels[owner][id] {
					*steps = append(*steps, UpgradeStep{Frame: frame, Owner: uint8(owner), ID: uint8(id), Level: uint8(max(0, min(255, level)))})
				}
			}
			was.levels[owner] = st.UpgradeLevels[owner]
		}
		if was.techs[owner] != st.TechResearched[owner] {
			for id, done := range st.TechResearched[owner] {
				if done && !was.techs[owner][id] {
					*steps = append(*steps, UpgradeStep{Frame: frame, Owner: uint8(owner), Tech: true, ID: uint8(id), Level: 1})
				}
			}
			was.techs[owner] = st.TechResearched[owner]
		}
	}
	return was
}

// levelledUpgrades are the upgrades the game shows a level of on ut's panel: weapons, armour, shields.
func levelledUpgrades(ut *bwgame.UnitTypeT) []uint8 {
	var out []uint8
	add := func(id bwgame.UpgradeTypes) {
		if id >= 0 && id <= lastLevelledUpgrade && !slices.Contains(out, uint8(id)) {
			out = append(out, uint8(id))
		}
	}
	armed := ut
	if t := ut.TurretUnitType.Ptr; t != nil && t.Flags&bwgame.UnitTypeTFlagTurret != 0 {
		armed = t
	}
	for _, w := range []*bwgame.WeaponTypeT{armed.GroundWeapon.Ptr, armed.AirWeapon.Ptr} {
		if w != nil && w.ID != bwgame.WeaponTypesNone && w.DamageBonus > 0 {
			add(w.DamageUpgrade.ID)
		}
	}
	if ut.ID == bwgame.UnitTypesProtossCarrier {
		add(bwgame.UpgradeTypesProtossAirWeapons)
	}
	if ut.ArmorUpgrade.Ptr != nil {
		add(ut.ArmorUpgrade.ID)
	}
	if ut.HasShield {
		add(bwgame.UpgradeTypesProtossPlasmaShields)
	}
	return out
}

func upgradePerk(id bwgame.UpgradeTypes) Perk { return Perk{ID: uint8(id)} }
func techPerk(id bwgame.TechTypes) Perk       { return Perk{Tech: true, ID: uint8(id)} }

// unitPerks are what each unit type gains besides weapon, armour and shield levels: speed, range, energy, spells.
var unitPerks = map[bwgame.UnitTypes][]Perk{
	bwgame.UnitTypesTerranMarine:             {upgradePerk(bwgame.UpgradeTypesU238Shells), techPerk(bwgame.TechTypesStimPacks)},
	bwgame.UnitTypesTerranFirebat:            {techPerk(bwgame.TechTypesStimPacks)},
	bwgame.UnitTypesTerranMedic:              {upgradePerk(bwgame.UpgradeTypesCaduceusReactor), techPerk(bwgame.TechTypesRestoration), techPerk(bwgame.TechTypesOpticalFlare)},
	bwgame.UnitTypesTerranGhost:              {upgradePerk(bwgame.UpgradeTypesOcularImplants), upgradePerk(bwgame.UpgradeTypesMoebiusReactor), techPerk(bwgame.TechTypesLockdown), techPerk(bwgame.TechTypesPersonnelCloaking)},
	bwgame.UnitTypesTerranVulture:            {upgradePerk(bwgame.UpgradeTypesIonThrusters), techPerk(bwgame.TechTypesSpiderMines)},
	bwgame.UnitTypesTerranGoliath:            {upgradePerk(bwgame.UpgradeTypesCharonBoosters)},
	bwgame.UnitTypesTerranSiegeTankTankMode:  {techPerk(bwgame.TechTypesTankSiegeMode)},
	bwgame.UnitTypesTerranSiegeTankSiegeMode: {techPerk(bwgame.TechTypesTankSiegeMode)},
	bwgame.UnitTypesTerranWraith:             {upgradePerk(bwgame.UpgradeTypesApolloReactor), techPerk(bwgame.TechTypesCloakingField)},
	bwgame.UnitTypesTerranScienceVessel:      {upgradePerk(bwgame.UpgradeTypesTitanReactor), techPerk(bwgame.TechTypesEMPShockwave), techPerk(bwgame.TechTypesIrradiate)},
	bwgame.UnitTypesTerranBattlecruiser:      {upgradePerk(bwgame.UpgradeTypesColossusReactor), techPerk(bwgame.TechTypesYamatoGun)},
	bwgame.UnitTypesZergZergling:             {upgradePerk(bwgame.UpgradeTypesMetabolicBoost), upgradePerk(bwgame.UpgradeTypesAdrenalGlands)},
	bwgame.UnitTypesZergHydralisk:            {upgradePerk(bwgame.UpgradeTypesMuscularAugments), upgradePerk(bwgame.UpgradeTypesGroovedSpines), techPerk(bwgame.TechTypesLurkerAspect)},
	bwgame.UnitTypesZergUltralisk:            {upgradePerk(bwgame.UpgradeTypesAnabolicSynthesis), upgradePerk(bwgame.UpgradeTypesChitinousPlating)},
	bwgame.UnitTypesZergOverlord:             {upgradePerk(bwgame.UpgradeTypesPneumatizedCarapace), upgradePerk(bwgame.UpgradeTypesVentralSacs), upgradePerk(bwgame.UpgradeTypesAntennae)},
	bwgame.UnitTypesZergQueen:                {upgradePerk(bwgame.UpgradeTypesGameteMeiosis), techPerk(bwgame.TechTypesSpawnBroodlings), techPerk(bwgame.TechTypesEnsnare)},
	bwgame.UnitTypesZergDefiler:              {upgradePerk(bwgame.UpgradeTypesMetasynapticNode), techPerk(bwgame.TechTypesPlague), techPerk(bwgame.TechTypesConsume)},
	bwgame.UnitTypesProtossZealot:            {upgradePerk(bwgame.UpgradeTypesLegEnhancements)},
	bwgame.UnitTypesProtossDragoon:           {upgradePerk(bwgame.UpgradeTypesSingularityCharge)},
	bwgame.UnitTypesProtossHighTemplar:       {upgradePerk(bwgame.UpgradeTypesKhaydarinAmulet), techPerk(bwgame.TechTypesPsionicStorm), techPerk(bwgame.TechTypesHallucination)},
	bwgame.UnitTypesProtossDarkArchon:        {upgradePerk(bwgame.UpgradeTypesArgusTalisman), techPerk(bwgame.TechTypesMindControl), techPerk(bwgame.TechTypesMaelstrom)},
	bwgame.UnitTypesProtossReaver:            {upgradePerk(bwgame.UpgradeTypesScarabDamage), upgradePerk(bwgame.UpgradeTypesReaverCapacity)},
	bwgame.UnitTypesProtossShuttle:           {upgradePerk(bwgame.UpgradeTypesGraviticDrive)},
	bwgame.UnitTypesProtossObserver:          {upgradePerk(bwgame.UpgradeTypesSensorArray), upgradePerk(bwgame.UpgradeTypesGraviticBoosters)},
	bwgame.UnitTypesProtossScout:             {upgradePerk(bwgame.UpgradeTypesApialSensors), upgradePerk(bwgame.UpgradeTypesGraviticThrusters)},
	bwgame.UnitTypesProtossCorsair:           {upgradePerk(bwgame.UpgradeTypesArgusJewel), techPerk(bwgame.TechTypesDisruptionWeb)},
	bwgame.UnitTypesProtossCarrier:           {upgradePerk(bwgame.UpgradeTypesCarrierCapacity)},
	bwgame.UnitTypesProtossArbiter:           {upgradePerk(bwgame.UpgradeTypesKhaydarinCore), techPerk(bwgame.TechTypesRecall), techPerk(bwgame.TechTypesStasisField)},
}
