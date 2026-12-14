package moments

import (
	"slices"
	"sort"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

// HydraTimings is how a Hydra bust was built, what it met and what it cost, in game seconds: the Zerg's
// Hydralisk Den, Hydralisks, the rest of its army and the Hydralisk upgrades against the Protoss Forge,
// Cannons, army and its upgrades, everything started before the fight ended. A Build's Done is NotYet when it never finished.
type HydraTimings struct {
	Arrival, End int
	// Peak is the second the fight cost the most, the moment Game Events shows; the faceoff is counted there.
	Peak     int
	Builds   map[uint16][]Build
	Upgrades map[uint8][]Build
	// AtDen and AtPeak are what stood at the Protoss front, where the bust lands, when the Hydralisk Den started
	// and at the fight's peak: every fighting unit by type, and the Protoss Cannons.
	AtDen, AtPeak HydraArmy
	// Committed is every unit, by type, that stood at the front at some point of the fight, each counted once:
	// what the losses come out of.
	Committed HydraArmy
	// Killed and Lost are the units and buildings, by type, the fight cost the Protoss and the Zerg.
	Killed, Lost map[uint16]int
	// Attacks are when each push into the front began: Zerg losses there with no quiet stretch of attackQuiet
	// seconds, at least attackMinLosses of them.
	Attacks []int `json:",omitempty"`
	// ForgeKills are the Forge upgrades the bust stopped by killing the Forge researching them.
	ForgeKills []ForgeKill `json:",omitempty"`
	// DarkTemplar is set when Dark Templar the Zerg could not see broke the bust up.
	DarkTemplar *DarkTemplarEnding `json:",omitempty"`
}

// ForgeKill is a Forge upgrade the Zerg stopped by killing the Forge researching it: when it started, when the
// Forge died, and whether the Protoss lost its cost (the Forge died still researching; a cancel just before
// gets the money back).
type ForgeKill struct {
	Upgrade       uint8
	Level         int
	Start, Second int
	CostLost      bool
	X, Y          int32 `json:"-"`
}

// forgeUpgradeCosts are each Forge upgrade's first level cost and how much each further level adds.
var forgeUpgradeCosts = map[uint8][2]engine.Cost{
	uint8(bwgame.UpgradeTypesProtossGroundWeapons): {{Minerals: 100, Gas: 100}, {Minerals: 50, Gas: 50}},
	uint8(bwgame.UpgradeTypesProtossGroundArmor):   {{Minerals: 100, Gas: 100}, {Minerals: 75, Gas: 75}},
	uint8(bwgame.UpgradeTypesProtossPlasmaShields): {{Minerals: 200, Gas: 200}, {Minerals: 100, Gas: 100}},
}

const forgeKillCancelReach = 20

// forgeKills are the Forge upgrades in progress when the Zerg killed their Forge, or cancelled shortly before.
func (g *game) forgeKills(zerg, prot int8, from, to int) []ForgeKill {
	var out []ForgeKill
	for _, r := range g.d.Research {
		if r.Owner != prot || !r.Upgrade || r.Cancel == engine.NoFrame {
			continue
		}
		if _, forge := forgeUpgradeCosts[r.ID]; !forge {
			continue
		}
		for _, d := range g.deaths {
			if d.Unit != r.Producer || d.Owner != prot || d.KillerOwner != zerg || d.Frame < r.Cancel || second(d.Frame)-second(r.Cancel) > forgeKillCancelReach {
				continue
			}
			if sec := second(d.Frame); sec >= from && sec <= to {
				out = append(out, ForgeKill{Upgrade: r.ID, Level: int(max(r.Level, 1)), Start: second(r.Start), Second: sec, CostLost: d.Frame-r.Cancel <= engine.FrameAt(1), X: d.X, Y: d.Y})
			}
			break
		}
	}
	return out
}

const (
	attackQuiet     = 15
	attackMinLosses = 2
)

func attacks(zerg int8, deaths []engine.Death) []int {
	var out []int
	start, last, losses := 0, -attackQuiet-1, 0
	flush := func() {
		if losses >= attackMinLosses {
			out = append(out, start)
		}
	}
	for _, d := range deaths {
		if d.Owner != zerg {
			continue
		}
		sec := second(d.Frame)
		if sec-last > attackQuiet {
			flush()
			start, losses = sec, 0
		}
		losses++
		last = sec
	}
	flush()
	return out
}

// EventForgeSnipe is a Zerg killing the Protoss Forge while it researched an upgrade, stopping it.
const EventForgeSnipe = "forge_snipe"

func (g *game) forgeSnipes() []Event {
	hs := g.humans()
	if len(hs) != 2 {
		return nil
	}
	zerg, prot := hs[0], hs[1]
	if zerg.Race != openbw.RaceZerg {
		zerg, prot = prot, zerg
	}
	if zerg.Race != openbw.RaceZerg || prot.Race != openbw.RaceProtoss {
		return nil
	}
	var out []Event
	for _, k := range g.forgeKills(zerg.Slot, prot.Slot, 0, g.trusted) {
		e := g.event(EventForgeSnipe, k.Second, zerg.Slot, prot.Slot, g.baseOf(k.X, k.Y), k.X, k.Y, []uint16{ut(bwgame.UnitTypesProtossForge)})
		e.Count = k.Level
		out = append(out, e)
	}
	return out
}

// value is what the Protoss paid for the upgrade level the kill stopped.
func (k ForgeKill) value() int32 {
	c := forgeUpgradeCosts[k.Upgrade]
	return c[0].Value() + int32(k.Level-1)*c[1].Value()
}

// DarkTemplarEnding is when Dark Templar started killing the bust's Zerg, how many they killed in it, and the
// Zerg's detection there: CloakNoDetection when it had none at all, CloakNotThere when it was elsewhere.
type DarkTemplarEnding struct {
	Second, Kills int
	Detection     string
}

type HydraArmy struct{ Zerg, Protoss map[uint16]int }

var (
	hydraDen      = ut(bwgame.UnitTypesZergHydraliskDen)
	zealot        = ut(bwgame.UnitTypesProtossZealot)
	darkTemplar   = ut(bwgame.UnitTypesProtossDarkTemplar)
	dragoon       = ut(bwgame.UnitTypesProtossDragoon)
	zergling      = ut(bwgame.UnitTypesZergZergling)
	mutalisk      = ut(bwgame.UnitTypesZergMutalisk)
	hydraZergSide = map[uint16]bool{hydraDen: true, hydralisk: true, zergling: true, lurker: true, mutalisk: true}
	// HydraTimingTypes are the unit types HydraTimings.Builds covers, Zerg's first.
	HydraTimingTypes = []uint16{
		hydraDen, hydralisk, zergling, lurker, mutalisk,
		ut(bwgame.UnitTypesProtossForge), photonCannon, zealot, dragoon, ut(bwgame.UnitTypesProtossHighTemplar),
		ut(bwgame.UnitTypesProtossArchon), darkTemplar, ut(bwgame.UnitTypesProtossReaver),
	}
	// HydraTimingUpgrades are the upgrades HydraTimings.Upgrades covers, Zerg's first.
	HydraTimingUpgrades = []uint8{
		uint8(bwgame.UpgradeTypesGroovedSpines), uint8(bwgame.UpgradeTypesMuscularAugments),
		uint8(bwgame.UpgradeTypesSingularityCharge), uint8(bwgame.UpgradeTypesLegEnhancements),
		uint8(bwgame.UpgradeTypesProtossGroundWeapons),
	}
	hydraZergUpgrades = map[uint8]bool{uint8(bwgame.UpgradeTypesGroovedSpines): true, uint8(bwgame.UpgradeTypesMuscularAugments): true}
)

func (g *game) hydraTimings(zerg, prot int8, front func(x, y int32) bool, arrival, peak, end int, deaths []engine.Death) *HydraTimings {
	h := &HydraTimings{Arrival: arrival, Peak: peak, End: end, Builds: map[uint16][]Build{}, Upgrades: map[uint8][]Build{}, Killed: map[uint16]int{}, Lost: map[uint16]int{}}
	until := min(end, g.trusted)
	done := func(f int32) int {
		if f == engine.NoFrame || second(f) >= g.trusted {
			return NotYet
		}
		return second(f)
	}
	h.ForgeKills = g.forgeKills(zerg, prot, arrival-bustFightBefore, end+bustFightBefore)
	for _, pr := range g.d.Productions {
		if pr.Cancel != engine.NoFrame || second(pr.Start) >= until || !slices.Contains(HydraTimingTypes, pr.Type) {
			continue
		}
		if hydraZergSide[pr.Type] && pr.Owner != zerg || !hydraZergSide[pr.Type] && pr.Owner != prot {
			continue
		}
		h.Builds[pr.Type] = append(h.Builds[pr.Type], Build{second(pr.Start), done(pr.Complete)})
	}
	for _, r := range g.d.Research {
		stopped := slices.ContainsFunc(h.ForgeKills, func(k ForgeKill) bool { return k.Upgrade == r.ID && k.Start == second(r.Start) })
		if !r.Upgrade || r.Cancel != engine.NoFrame && !stopped || second(r.Start) >= until || !slices.Contains(HydraTimingUpgrades, r.ID) {
			continue
		}
		if hydraZergUpgrades[r.ID] && r.Owner != zerg || !hydraZergUpgrades[r.ID] && r.Owner != prot {
			continue
		}
		h.Upgrades[r.ID] = append(h.Upgrades[r.ID], Build{second(r.Start), done(r.Complete)})
	}
	for _, bs := range h.Builds {
		sort.Slice(bs, func(i, j int) bool { return bs[i].Start < bs[j].Start })
	}
	if dens := h.Builds[hydraDen]; len(dens) > 0 {
		h.AtDen = g.frontArmy(zerg, prot, front, dens[0].Start)
	}
	h.Attacks = attacks(zerg, deaths)
	h.AtPeak = g.frontArmy(zerg, prot, front, g.fullestSnapshot(zerg, front, peak))
	h.Committed = g.committed(zerg, prot, front, arrival, end)
	for _, d := range deaths {
		switch d.Owner {
		case prot:
			h.Killed[d.Type]++
		case zerg:
			h.Lost[d.Type]++
		}
	}
	return h
}

// frontArmy is what stood at the Protoss front at a second: the Cannons finished and alive there, and every
// fighting unit of the army snapshot nearest that second.
func (g *game) frontArmy(zerg, prot int8, front func(x, y int32) bool, sec int) HydraArmy {
	a := HydraArmy{Zerg: map[uint16]int{}, Protoss: map[uint16]int{}}
	for _, pr := range g.d.Productions {
		if pr.Owner == prot && pr.Type == photonCannon && pr.Complete != engine.NoFrame && second(pr.Complete) <= sec && g.diedAt(pr.Unit) > sec && front(pr.X, pr.Y) {
			a.Protoss[photonCannon]++
		}
	}
	snap, ok := g.snapshotAt(sec)
	if !ok {
		return a
	}
	for _, u := range snap.Units {
		if !fighting(u.Type) || !front(armyCell(u)) {
			continue
		}
		switch u.Owner {
		case zerg:
			a.Zerg[u.Type]++
		case prot:
			a.Protoss[u.Type]++
		}
	}
	return a
}

// committed counts each fighting unit seen at the front in the army snapshots from one second to another once.
func (g *game) committed(zerg, prot int8, front func(x, y int32) bool, from, to int) HydraArmy {
	a := HydraArmy{Zerg: map[uint16]int{}, Protoss: map[uint16]int{}}
	seen := map[uint32]bool{}
	for _, snap := range g.d.Army {
		if s := second(snap.Frame); s < from || s > to {
			continue
		}
		for _, u := range snap.Units {
			if seen[u.ID] || !fighting(u.Type) || !front(armyCell(u)) {
				continue
			}
			switch u.Owner {
			case zerg:
				a.Zerg[u.Type]++
			case prot:
				a.Protoss[u.Type]++
			default:
				continue
			}
			seen[u.ID] = true
		}
	}
	return a
}

// fullestSnapshot is the second of the snapshot near sec with the most Zerg fighters at the front: the peak of
// deaths can fall between a snapshot from before the army arrived and one with all of it there.
func (g *game) fullestSnapshot(zerg int8, front func(x, y int32) bool, sec int) int {
	best, most := sec, -1
	for _, s := range g.d.Army {
		at := second(s.Frame)
		if abs(at-sec) > faceoffReach {
			continue
		}
		n := 0
		for _, u := range s.Units {
			if u.Owner == zerg && fighting(u.Type) && front(armyCell(u)) {
				n++
			}
		}
		if n > most {
			best, most = at, n
		}
	}
	return best
}

const faceoffReach = 10

func (g *game) snapshotAt(sec int) (engine.ArmySnapshot, bool) {
	best, bestGap := -1, 1<<30
	for i, s := range g.d.Army {
		if gap := abs(second(s.Frame) - sec); gap < bestGap {
			best, bestGap = i, gap
		}
	}
	if best < 0 {
		return engine.ArmySnapshot{}, false
	}
	return g.d.Army[best], true
}
