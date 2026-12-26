package moments

import (
	"math"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

// armyBuildings are the buildings that make an army: what a player has several of to make more of it.
var armyBuildings = map[bwgame.UnitTypes]bool{
	bwgame.UnitTypesTerranBarracks: true, bwgame.UnitTypesTerranFactory: true, bwgame.UnitTypesTerranStarport: true,
	bwgame.UnitTypesProtossGateway: true, bwgame.UnitTypesProtossRoboticsFacility: true, bwgame.UnitTypesProtossStargate: true,
	bwgame.UnitTypesZergHatchery: true,
}

// BuildingCount is an army building starting while its player already has others of its kind: Count is how many that
// makes, itself included. Until is the frame it finishes, or is cancelled or destroyed before that.
type BuildingCount struct {
	Owner        int8
	Type         uint16
	Count        int
	X, Y         int32
	Frame, Until int32
}

// BuildingCounts are the second and later army buildings of each kind each player starts, counting those standing or
// going up at that moment. A Lair and a Hive count as the Hatchery they were, and a Hatchery that takes a base counts
// towards the next one without being told itself.
func BuildingCounts(d *engine.Digest, bases []Base, players []Player) []BuildingCount {
	g := newGame(d, bases, players)
	died := map[uint32]int32{}
	for _, x := range d.Deaths {
		if _, seen := died[x.Unit]; !seen {
			died[x.Unit] = x.Frame
		}
	}
	type standing struct {
		base     int
		from, to int32
	}
	type kind struct {
		owner int8
		of    uint16
	}
	had := map[kind][]standing{}
	end := func(unit uint32) int32 {
		if f, ok := died[unit]; ok {
			return f
		}
		return math.MaxInt32
	}
	hatchery := ut(bwgame.UnitTypesZergHatchery)
	for _, u := range d.Initial {
		if u.Type == hatchery {
			k := kind{u.Owner, u.Type}
			had[k] = append(had[k], standing{base: g.baseOf(u.X, u.Y), to: end(u.Unit)})
		}
	}
	var out []BuildingCount
	for _, pr := range d.Productions {
		if !armyBuildings[bwgame.UnitTypes(pr.Type)] || IsTownHall(pr.From) || second(pr.Start) >= g.trusted {
			continue
		}
		k := kind{pr.Owner, pr.Type}
		at := standing{base: g.baseOf(pr.X, pr.Y), from: pr.Start, to: end(pr.Unit)}
		if pr.Cancel != engine.NoFrame {
			at.to = min(at.to, pr.Cancel)
		}
		count, held := 1, false
		for _, s := range had[k] {
			if s.from <= pr.Start && s.to > pr.Start {
				count++
				held = held || s.base == at.base
			}
		}
		had[k] = append(had[k], at)
		if count < 2 || (pr.Type == hatchery && at.base != NoBase && !held) {
			continue
		}
		until := at.to
		if pr.Complete != engine.NoFrame {
			until = min(until, pr.Complete)
		}
		out = append(out, BuildingCount{Owner: pr.Owner, Type: pr.Type, Count: count, X: pr.X, Y: pr.Y, Frame: pr.Start, Until: until})
	}
	return out
}
