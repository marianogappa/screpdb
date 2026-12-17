package buildstory

import "slices"

const (
	scv, probe, drone                   = 7, 64, 41
	spiderMine                          = 13
	egg                                 = 36
	scourge, mutalisk                   = 47, 43
	firstBuilding, lastBuilding         = 106, 202
	commandCenter, nexus, hatchery      = 106, 154, 131
	supplyDepot, pylon, overlord        = 109, 156, 42
	refinery, assimilator, extractor    = 110, 157, 149
	lair, spire                         = 132, 141
	creepColony, sporeColony, sunkenCol = 143, 144, 146
	firstResearch                       = 900
)

func isWorker(t uint16) bool   { return t == scv || t == probe || t == drone }
func isBase(t uint16) bool     { return t == commandCenter || t == nexus || t == hatchery }
func isSupply(t uint16) bool   { return t == supplyDepot || t == pylon || t == overlord }
func isGas(t uint16) bool      { return t == refinery || t == assimilator || t == extractor }
func IsBuilding(t uint16) bool { return t >= firstBuilding && t <= lastBuilding }

var researches = []struct {
	name          string
	minerals, gas int
	at            uint16
}{
	{"Tank Siege Mode", 150, 150, 120}, {"Spider Mines", 100, 100, 120}, {"Ion Thrusters (Vulture Speed)", 100, 100, 120},
	{"Singularity Charge (Dragoon Range)", 150, 150, 164}, {"Leg Enhancement (Zealot Speed)", 150, 150, 163},
	{"Protoss Ground Weapons", 100, 100, 166}, {"Protoss Ground Armor", 100, 100, 166}, {"Terran Vehicle Weapons", 100, 100, 123},
	{"Terran Infantry Weapons", 100, 100, 122}, {"Terran Infantry Armor", 100, 100, 122}, {"U-238 Shells (Marine Range)", 150, 150, 112},
	{"Stim Packs", 100, 100, 112}, {"Metabolic Boost (Zergling Speed)", 100, 100, 142}, {"Lurker Aspect", 200, 200, 135},
	{"Gravitic Drive (Shuttle Speed)", 200, 200, 171},
}

var needs = map[uint16][]uint16{
	0: {111}, 2: {113}, 3: {123}, 5: {120}, 8: {114}, 9: {116, 115}, 11: {115}, 32: {112}, 34: {112}, 58: {115, 123},
	37: {142}, 38: {135}, 43: {141}, 47: {141}, 103: {135},
	60: {167}, 61: {165}, 65: {160}, 66: {164}, 67: {165}, 69: {155}, 70: {167}, 83: {155, 171}, 84: {159},
	107: {112}, 112: {111}, 113: {111}, 114: {113}, 115: {114}, 116: {114}, 120: {113}, 122: {111}, 123: {113}, 124: {122}, 125: {111},
	132: {142}, 135: {142}, 138: {132}, 141: {132}, 144: {139}, 146: {143},
	155: {164}, 159: {155}, 160: {156}, 162: {166}, 163: {164}, 164: {160}, 165: {163}, 167: {164}, 169: {167}, 170: {165}, 171: {155}, 172: {160},
}

var makers = func() map[uint16]uint16 {
	out := map[uint16]uint16{}
	for maker, made := range map[uint16][]uint16{
		111: {0, 32, 34, 1}, 113: {2, 3, 5, 120}, 114: {8, 9, 11, 58, 115}, 160: {65, 66, 61, 67}, 155: {69, 83, 84}, 167: {60, 70, 72},
	} {
		for _, t := range made {
			out[t] = maker
		}
	}
	return out
}()

func needsOf(t uint16) []uint16 {
	if t >= firstResearch {
		return []uint16{researches[t-firstResearch].at}
	}
	return slices.Clone(needs[t])
}
