package milestones

import (
	"math"

	"github.com/marianogappa/screpdb/internal/models"
)

// Seconds to build at Fastest; models.BuildTimeOf only carries the opening's buildings.
var buildSeconds = map[string]int{
	models.GeneralUnitLair:               63,
	models.GeneralUnitSporeColony:        12,
	models.GeneralUnitHive:               79,
	models.GeneralUnitHydraliskDen:       25,
	models.GeneralUnitQueensNest:         38,
	models.GeneralUnitArmory:             50,
	models.GeneralUnitComSat:             25,
	models.GeneralUnitControlTower:       25,
	models.GeneralUnitScienceFacility:    38,
	models.GeneralUnitRoboticsFacility:   50,
	models.GeneralUnitObservatory:        19,
	models.GeneralUnitRoboticsSupportBay: 19,
	models.GeneralUnitTemplarArchives:    38,
	models.GeneralUnitCitadelOfAdun:      38,
	models.GeneralUnitStargate:           44,
	models.GeneralUnitObserver:           25,
	models.GeneralUnitReaver:             44,
	models.GeneralUnitShuttle:            38,
	models.GeneralUnitDragoon:            31,
	models.GeneralUnitCorsair:            25,
	models.GeneralUnitHighTemplar:        31,
	models.GeneralUnitDarkTemplar:        31,
	models.GeneralUnitSiegeTankTankMode:  31,
	models.GeneralUnitVulture:            19,
	models.GeneralUnitGoliath:            25,
	models.GeneralUnitMedic:              19,
	models.GeneralUnitScienceVessel:      50,
	models.GeneralUnitWraith:             38,
	models.GeneralUnitValkyrie:           31,
	models.GeneralUnitDropship:           31,
	models.GeneralUnitScourge:            19,
	models.GeneralUnitHydralisk:          19,
	models.GeneralUnitLurker:             25,
	models.GeneralUnitMutalisk:           25,
	models.GeneralUnitNexus:              75,
	models.GeneralUnitCommandCenter:      75,
	models.GeneralUnitHatchery:           75,
}

func BuildSeconds(subject string) int {
	if s, ok := buildSeconds[subject]; ok {
		return s
	}
	if t, ok := models.LookupTech(subject); ok {
		return int(math.Round(t.DurationS))
	}
	if u, ok := models.LookupUpgrade(subject); ok {
		return int(math.Round(u.Levels[0].DurationS))
	}
	if s, ok := models.BuildTimeOf(subject); ok {
		return int(math.Round(s))
	}
	return 0
}

var structures = func() map[string]bool {
	out := map[string]bool{}
	for _, b := range models.AllBuildingGeometry() {
		out[b.Name] = true
	}
	return out
}()

func IsStructure(subject string) bool { return structures[subject] }
