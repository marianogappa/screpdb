package moments

import (
	"slices"
	"sort"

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
	// DarkTemplar is set when Dark Templar the Zerg could not see broke the bust up.
	DarkTemplar *DarkTemplarEnding `json:",omitempty"`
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
		if !r.Upgrade || r.Cancel != engine.NoFrame || second(r.Start) >= until || !slices.Contains(HydraTimingUpgrades, r.ID) {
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
	h.AtPeak = g.frontArmy(zerg, prot, front, peak)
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
