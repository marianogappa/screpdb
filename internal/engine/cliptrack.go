package engine

import (
	"image"

	"github.com/marianogappa/openbw-go/bwgame"
)

// TrackStep is how often, in frames, a clip samples the whole map for the minimap and the units in view for
// their stats: three times a game second.
const TrackStep = 8

// Dot is one unit on the minimap: its top-left tile, its size in tiles (a building's footprint, 1 for a unit)
// and its owner slot (11 for minerals and geysers).
type Dot struct {
	TX, TY, W, H uint8
	Owner        uint8
}

// UnitStat is what the game shows about a unit when it is selected. Unit is its index + 1, as Draw.Unit.
type UnitStat struct {
	Unit    uint16
	Type    uint16
	Owner   uint8
	HP      uint16
	Shields uint16
	Energy  uint16
	Kills   uint16
	// MaxEnergy is 0 for a unit without energy, otherwise 200 or, with its energy upgrade, 250.
	MaxEnergy uint16
}

// TypeLimits are a unit type's most hit points and shields in this game (a map may change them), and how the
// game circles it when selected: the circle's size (0 to 9, image 561 on), how far below the unit's centre it
// sits, and the image whose position is the unit's.
type TypeLimits struct {
	HP, Shields uint16
	Circle      uint8
	CircleY     uint8
	MainImage   uint16
	// NoKills is a building that cannot kill, which the game shows no kill count for.
	NoKills bool
	// HealthBar is how wide, in map pixels, the game draws the unit's health bar.
	HealthBar uint8
	// Resource is what the game counts in its panel instead of hit points (a mineral field or a geyser), or what
	// a Refinery holds besides them.
	Resource Resource
	// NoHP is a type the game shows no hit points for: a mineral field or a bare geyser.
	NoHP bool
	// Levelled are the weapon, armour and shield upgrades its panel shows a level of, and Perks what else makes
	// it better.
	Levelled []uint8
	Perks    []Perk
}

// Resource is what a unit holds for gathering.
type Resource uint8

const (
	ResourceNone Resource = iota
	ResourceMinerals
	ResourceGas
)

// WorkKind is what a unit's panel shows it busy with.
type WorkKind uint8

const (
	WorkNone WorkKind = iota
	// WorkResources is what is left to gather: Done holds the amount.
	WorkResources
	// WorkBuild is a unit still being built or morphed into What.
	WorkBuild
	// WorkTrain is a building making What, with more queued.
	WorkTrain
	WorkResearch
	WorkUpgrade
)

// WorkQueue is how many queued units after the current one a panel shows: the game queues five in all.
const WorkQueue = 4

// UnitWork is what a unit in view is busy with, as the game's panel shows it. What is a unit type, a tech or an
// upgrade by Kind; Done is how far along it is in thousandths, or the amount for WorkResources; Level is the
// upgrade level being reached. Queue holds unit types queued after What, 0xffff for none.
type UnitWork struct {
	Unit  uint16
	Kind  WorkKind
	Level uint8
	What  uint16
	Done  uint16
	Queue [WorkQueue]uint16
}

// NoWork marks an empty queue slot.
const NoWork = 0xffff

// Cargo is one unit inside a transport or a Bunker: Transport is the carrier's index + 1, as UnitStat.Unit.
type Cargo struct {
	Transport   uint16
	Type        uint16
	HP, Shields uint16
}

// Track is one sample of a clip: Frame counts from Clip.From.
type Track struct {
	Frame int32
	Dots  []Dot
	Stats []UnitStat
	// Cargo is what the units in view carry, in the order they were loaded.
	Cargo []Cargo
	// Work is what the units in view are busy with: resources left, building, training or researching.
	Work []UnitWork
}

// FogTile is one map tile's fog of war: the players (a bit per slot) who see it now, and who have ever.
type FogTile struct {
	Index    uint16
	Visible  uint8
	Explored uint8
}

// CreepStep is how the creep changed on one frame of a clip: the tiles that got it or lost it, by index. A clip's
// first step lists every tile that has it.
type CreepStep struct {
	Frame int32
	Tiles []uint16
}

// creepChanges lists the tiles whose creep differs from had, and brings had up to date.
func creepChanges(st *bwgame.State, had []bool) ([]uint16, []bool) {
	n := min(len(st.Tiles), 1<<16)
	if len(had) != n {
		had = make([]bool, n)
	}
	var changed []uint16
	for i := range n {
		if has := st.Tiles[i].Flags&bwgame.TileFlagHasCreep != 0; has != had[i] {
			had[i] = has
			changed = append(changed, uint16(i))
		}
	}
	return changed, had
}

// fogChanges lists the tiles whose fog differs from seen, and brings seen up to date. The game keeps the
// players who do NOT see a tile, hence the complements.
func fogChanges(st *bwgame.State, seen []FogTile) ([]FogTile, []FogTile) {
	n := min(len(st.Tiles), int(st.Game.MapTileWidth)*int(st.Game.MapTileHeight), 1<<16)
	if len(seen) != n {
		seen = make([]FogTile, n)
	}
	var changed []FogTile
	for i := range n {
		t := FogTile{Index: uint16(i), Visible: ^st.Tiles[i].Visible, Explored: ^st.Tiles[i].Explored}
		if t.Visible != seen[i].Visible || t.Explored != seen[i].Explored {
			seen[i] = t
			changed = append(changed, t)
		}
	}
	return changed, seen
}

const neutralSlot = 11

// spriteUnits maps each sprite in view to the unit it shows, a turret's to its body, so a click on any of a
// unit's images finds the unit. It is refilled every frame.
func spriteUnits(st *bwgame.State, view image.Rectangle, into map[*bwgame.Sprite]*bwgame.Unit) {
	clear(into)
	for owner := range st.PlayerUnits {
		for u := range st.PlayerUnits[owner].All() {
			if u.Sprite == nil || u.UnitType == nil || !(image.Point{int(u.Sprite.Position.X), int(u.Sprite.Position.Y)}).In(view) {
				continue
			}
			if u.UnitType.Flags&bwgame.UnitTypeTFlagTurret != 0 {
				if u.Subunit != nil {
					into[u.Sprite] = u.Subunit
				}
				continue
			}
			into[u.Sprite] = u
		}
	}
}

// trackSample reads the whole map for the minimap and the stats of the units in view.
func trackSample(st *bwgame.State, frame int32, view image.Rectangle, limits map[uint16]TypeLimits, killsOf func(*bwgame.Unit) int32) Track {
	tr := Track{Frame: frame}
	for owner := range st.PlayerUnits {
		for u := range st.PlayerUnits[owner].All() {
			if u.UnitType == nil || u.UnitType.Flags&bwgame.UnitTypeTFlagTurret != 0 || hidden(u) {
				continue
			}
			tr.Dots = append(tr.Dots, dotOf(u))
			if !(image.Point{int(u.Position.X), int(u.Position.Y)}).In(view) {
				continue
			}
			t := noteLimits(u, limits)
			s := UnitStat{
				Unit: uint16(u.Index + 1), Type: t, Owner: uint8(u.Owner),
				HP:      hitPoints(u),
				Shields: shields(u),
				Energy:  clampU16(u.Energy.RawValue >> 8),
				Kills:   clampU16(u.KillCount + killsOf(u)),
			}
			if u.UnitType.Flags&bwgame.UnitTypeTFlagHasEnergy != 0 {
				s.MaxEnergy = maxEnergy(st, u)
			}
			tr.Stats = append(tr.Stats, s)
			if w, ok := workOf(u, s.Unit); ok {
				tr.Work = append(tr.Work, w)
			}
			for _, id := range u.LoadedUnits {
				if c := loadedUnit(st, id); c != nil {
					tr.Cargo = append(tr.Cargo, Cargo{Transport: s.Unit, Type: noteLimits(c, limits), HP: hitPoints(c), Shields: shields(c)})
				}
			}
		}
	}
	return tr
}

// noteLimits is u's type, whose limits it notes the first time the clip sees one.
func noteLimits(u *bwgame.Unit, limits map[uint16]TypeLimits) uint16 {
	t := uint16(u.UnitType.ID)
	if _, ok := limits[t]; ok {
		return t
	}
	l := TypeLimits{HP: clampU16(u.UnitType.Hitpoints.RawValue >> 8)}
	if u.UnitType.HasShield {
		l.Shields = clampU16(u.UnitType.ShieldPoints)
	}
	l.NoKills = u.UnitType.Flags&bwgame.UnitTypeTFlagBuilding != 0 && u.UnitType.ID != bwgame.UnitTypesTerranBunker &&
		u.UnitType.GroundWeapon.ID == bwgame.WeaponTypesNone && u.UnitType.AirWeapon.ID == bwgame.WeaponTypesNone
	if u.Sprite != nil && u.Sprite.SpriteType != nil {
		sp := u.Sprite.SpriteType
		l.Circle = uint8(max(0, min(9, sp.SelectionCircle)))
		l.CircleY = uint8(max(0, min(255, sp.SelectionCircleVpos)))
		l.MainImage = uint16(sp.Image.ID)
		l.HealthBar = uint8(max(0, min(255, sp.HealthBarSize)))
	}
	switch u.UnitType.ID {
	case bwgame.UnitTypesResourceMineralField, bwgame.UnitTypesResourceMineralFieldType2, bwgame.UnitTypesResourceMineralFieldType3:
		l.Resource, l.NoHP, l.NoKills = ResourceMinerals, true, true
	case bwgame.UnitTypesResourceVespeneGeyser:
		l.Resource, l.NoHP, l.NoKills = ResourceGas, true, true
	case bwgame.UnitTypesTerranRefinery, bwgame.UnitTypesZergExtractor, bwgame.UnitTypesProtossAssimilator:
		l.Resource = ResourceGas
	}
	if !l.NoKills && cannotKill(u.UnitType) {
		l.NoKills = true
	}
	l.Levelled, l.Perks = levelledUpgrades(u.UnitType), unitPerks[u.UnitType.ID]
	limits[t] = l
	return t
}

// cannotKill is a unit with no weapon and no spells, which the game shows no kill count for: an Overlord, a
// transport, an Observer, an Egg. A Carrier or a Reaver kills through what it launches.
func cannotKill(ut *bwgame.UnitTypeT) bool {
	if ut.GroundWeapon.ID != bwgame.WeaponTypesNone || ut.AirWeapon.ID != bwgame.WeaponTypesNone || ut.Flags&bwgame.UnitTypeTFlagHasEnergy != 0 {
		return false
	}
	switch ut.ID {
	case bwgame.UnitTypesProtossCarrier, bwgame.UnitTypesProtossReaver, bwgame.UnitTypesTerranBunker:
		return false
	}
	return true
}

// workOf is what u's panel shows it busy with, if anything.
func workOf(u *bwgame.Unit, unit uint16) (UnitWork, bool) {
	w := UnitWork{Unit: unit, Queue: [WorkQueue]uint16{NoWork, NoWork, NoWork, NoWork}}
	switch u.UnitType.ID {
	case bwgame.UnitTypesResourceMineralField, bwgame.UnitTypesResourceMineralFieldType2, bwgame.UnitTypesResourceMineralFieldType3, bwgame.UnitTypesResourceVespeneGeyser,
		bwgame.UnitTypesTerranRefinery, bwgame.UnitTypesZergExtractor, bwgame.UnitTypesProtossAssimilator:
		if u.StatusFlags&bwgame.UnitStatusFlagCompleted != 0 {
			w.Kind, w.Done = WorkResources, clampU16(u.Building.Resource.ResourceCount)
			return w, true
		}
	}
	if p := progress(u); p != ProgressDone {
		w.Kind, w.What, w.Done = WorkBuild, uint16(u.UnitType.ID), permille(int32(p), 254)
		if !u.BuildQueue.Empty() && u.BuildQueue.Front() != nil && (u.OrderType != nil && (u.OrderType.ID == bwgame.OrdersIncompleteMorphing || u.OrderType.ID == bwgame.OrdersZergUnitMorph)) {
			w.What = uint16(u.BuildQueue.Front().ID)
		}
		return w, true
	}
	if r := u.Building.ResearchingType; r != nil {
		w.Kind, w.What, w.Done = WorkResearch, uint16(r.ID), permille(r.ResearchTime-u.Building.UpgradeResearchTime, r.ResearchTime)
		return w, true
	}
	if g := u.Building.UpgradingType; g != nil {
		total := g.TimeCostBase + g.TimeCostFactor*max(0, u.Building.UpgradingLevel-1)
		w.Kind, w.What, w.Level, w.Done = WorkUpgrade, uint16(g.ID), uint8(max(0, min(255, u.Building.UpgradingLevel))), permille(total-u.Building.UpgradeResearchTime, total)
		return w, true
	}
	if u.BuildQueue.Empty() || u.BuildQueue.Front() == nil {
		return w, false
	}
	w.Kind, w.What = WorkTrain, uint16(u.BuildQueue.Front().ID)
	if b := u.CurrentBuildUnit; b != nil && b.UnitType != nil && b.UnitType.BuildTime > 0 {
		w.Done = permille(b.UnitType.BuildTime-b.RemainingBuildTime, b.UnitType.BuildTime)
	}
	for i := 1; i < u.BuildQueue.Size() && i <= WorkQueue; i++ {
		if q := u.BuildQueue.At(i); q != nil {
			w.Queue[i-1] = uint16(q.ID)
		}
	}
	return w, true
}

func permille(done, total int32) uint16 {
	if total <= 0 {
		return 0
	}
	return uint16(max(0, min(1000, int64(done)*1000/int64(total))))
}

func hitPoints(u *bwgame.Unit) uint16 { return clampU16((u.Hp.RawValue + 255) >> 8) }

func shields(u *bwgame.Unit) uint16 {
	if !u.UnitType.HasShield {
		return 0
	}
	return clampU16(u.ShieldPoints.RawValue >> 8)
}

// loadedUnit is the live unit a transport's slot holds, as OpenBW's get_unit(unit_id) finds it.
func loadedUnit(st *bwgame.State, id bwgame.UnitID) *bwgame.Unit {
	idx := id.Index()
	if idx == 0 {
		return nil
	}
	u := st.UnitsContainer.TryGet(idx - 1)
	if u == nil || u.UnitType == nil || u.UnitIDGeneration%32 != id.Generation() {
		return nil
	}
	if u.OrderType == nil || (u.OrderType.ID == bwgame.OrdersDie && u.OrderState == 1) {
		return nil
	}
	return u
}

func dotOf(u *bwgame.Unit) Dot {
	owner := uint8(u.Owner)
	if u.Owner > maxPlayerSlot {
		owner = neutralSlot
	}
	w, h := 1, 1
	if u.UnitType.Flags&bwgame.UnitTypeTFlagBuilding != 0 || u.UnitType.Flags&bwgame.UnitTypeTFlagResource != 0 || u.UnitType.Flags&bwgame.UnitTypeTFlagSpriteSizeLarge != 0 {
		w, h = max(1, int(u.UnitType.PlacementSize.X)/32), max(1, int(u.UnitType.PlacementSize.Y)/32)
	}
	x := int(u.Position.X)/32 - (w-1)/2
	y := int(u.Position.Y)/32 - (h-1)/2
	return Dot{TX: uint8(max(0, min(255, x))), TY: uint8(max(0, min(255, y))), W: uint8(w), H: uint8(h), Owner: owner}
}

// energyUpgrades are the upgrades that raise a caster's most energy from 200 to 250 (OpenBW unit_max_energy).
var energyUpgrades = map[bwgame.UnitTypes]bwgame.UpgradeTypes{
	bwgame.UnitTypesTerranGhost:         bwgame.UpgradeTypesMoebiusReactor,
	bwgame.UnitTypesTerranWraith:        bwgame.UpgradeTypesApolloReactor,
	bwgame.UnitTypesTerranScienceVessel: bwgame.UpgradeTypesTitanReactor,
	bwgame.UnitTypesTerranBattlecruiser: bwgame.UpgradeTypesColossusReactor,
	bwgame.UnitTypesTerranMedic:         bwgame.UpgradeTypesCaduceusReactor,
	bwgame.UnitTypesZergQueen:           bwgame.UpgradeTypesGameteMeiosis,
	bwgame.UnitTypesZergDefiler:         bwgame.UpgradeTypesMetasynapticNode,
	bwgame.UnitTypesProtossCorsair:      bwgame.UpgradeTypesArgusJewel,
	bwgame.UnitTypesProtossDarkArchon:   bwgame.UpgradeTypesArgusTalisman,
	bwgame.UnitTypesProtossHighTemplar:  bwgame.UpgradeTypesKhaydarinAmulet,
	bwgame.UnitTypesProtossArbiter:      bwgame.UpgradeTypesKhaydarinCore,
}

func maxEnergy(st *bwgame.State, u *bwgame.Unit) uint16 {
	if u.UnitType.Flags&bwgame.UnitTypeTFlagHero != 0 {
		return 250
	}
	if upg, ok := energyUpgrades[u.UnitType.ID]; ok && u.Owner >= 0 && int(u.Owner) < len(st.UpgradeLevels) && st.UpgradeLevels[u.Owner][upg] != 0 {
		return 250
	}
	return 200
}

func clampU16(v int32) uint16 { return uint16(max(0, min(0xffff, v))) }

// clipKills counts the kills each unit makes while a clip plays, by unit index, crediting a Scarab's to its
// Reaver and an Interceptor's to its Carrier as the game does. A unit's own side is not counted.
type clipKills struct {
	counting bool
	byIndex  map[int]int32
}

func (k *clipKills) note(u *bwgame.Unit, kill bwgame.KillContext) {
	if k.byIndex == nil {
		k.byIndex = map[int]int32{}
	}
	delete(k.byIndex, int(u.Index))
	killer := kill.Killer
	if killer != nil && killer.UnitType != nil && (killer.UnitType.ID == bwgame.UnitTypesProtossScarab || killer.UnitType.ID == bwgame.UnitTypesProtossInterceptor) {
		killer = killer.ConnectedUnit
	}
	if !k.counting || killer == nil || killer.Owner == u.Owner {
		return
	}
	k.byIndex[int(killer.Index)]++
}

func (k *clipKills) of(u *bwgame.Unit) int32 {
	return k.byIndex[int(u.Index)]
}
