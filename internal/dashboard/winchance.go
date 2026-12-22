package dashboard

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"sync"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/macro"
)

// winmodel.json is a logistic model of who wins a 1v1 from the state at each minute, fitted on about 15k
// cached ladder games: per minute, one weight per feature of player A minus player B, over that feature's
// standard deviation.
//
//go:embed winmodel.json
var winModelJSON []byte

type winMinute struct {
	Minute int       `json:"minute"`
	SD     []float64 `json:"sd"`
	W      []float64 `json:"w"`
}

var loadWinModel = sync.OnceValue(func() []winMinute {
	var m struct {
		Minutes []winMinute `json:"minutes"`
	}
	if json.Unmarshal(winModelJSON, &m) != nil || len(m.Minutes) == 0 {
		return nil
	}
	for _, mm := range m.Minutes {
		if len(mm.SD) != winFeatureCount || len(mm.W) != winFeatureCount {
			return nil
		}
	}
	return m.Minutes
})

const (
	featGatheredMinerals = iota
	featGatheredGas
	featWorkers
	featUpgrades
	featArmyMinerals
	featArmyGas
	featLostMinerals
	featLostGas
	featLostWorkers
	winFeatureCount
)

type winVector [winFeatureCount]float64

func (m winMinute) z(a, b winVector) float64 {
	var z float64
	for i := range a {
		if m.SD[i] > 0 {
			z += m.W[i] * (a[i] - b[i]) / m.SD[i]
		}
	}
	return z
}

// winChance is player A's chance to win from both players' state at second, blending the two minutes'
// models around it so the chance moves smoothly; false before the model's first minute.
func winChance(a, b winVector, second int) (float64, bool) {
	minutes := loadWinModel()
	if len(minutes) == 0 || second < minutes[0].Minute*60 {
		return 0, false
	}
	z := minutes[len(minutes)-1].z(a, b)
	for i := 0; i+1 < len(minutes); i++ {
		lo, hi := minutes[i], minutes[i+1]
		if second < hi.Minute*60 {
			t := float64(second-lo.Minute*60) / float64((hi.Minute-lo.Minute)*60)
			z = (1-t)*lo.z(a, b) + t*hi.z(a, b)
			break
		}
	}
	return math.Round(1000/(1+math.Exp(-z))) / 1000, true
}

type winStates struct {
	dg     *engine.Digest
	econ   map[int8][]engine.EconomySample
	deaths []engine.Death
}

func newWinStates(dg *engine.Digest, econ map[int8][]engine.EconomySample) *winStates {
	w := &winStates{dg: dg, econ: econ}
	for _, x := range dg.Deaths {
		if countsAsLoss(x) {
			w.deaths = append(w.deaths, x)
		}
	}
	slices.SortStableFunc(w.deaths, func(a, b engine.Death) int { return cmp.Compare(a.Frame, b.Frame) })
	return w
}

func (w *winStates) at(slot int8, frame int32) winVector {
	var v winVector
	if s, ok := sampleAt(w.econ[slot], frame); ok {
		v[featGatheredMinerals], v[featGatheredGas], v[featWorkers] = float64(s.GatheredMinerals), float64(s.GatheredGas), float64(s.Workers)
	}
	for _, r := range w.dg.Research {
		if r.Owner == slot && r.Upgrade && r.Complete != engine.NoFrame && r.Complete <= frame {
			v[featUpgrades]++
		}
	}
	army := macro.ArmyCostAt(w.dg, slot, frame)
	v[featArmyMinerals], v[featArmyGas] = float64(army.Minerals), float64(army.Gas)
	for _, x := range w.deaths {
		if x.Frame > frame {
			break
		}
		if x.Owner != slot {
			continue
		}
		c := engine.CostOf(x.Type)
		v[featLostMinerals] += float64(c.Minerals)
		v[featLostGas] += float64(c.Gas)
		if isWorkerType(x.Type) {
			v[featLostWorkers]++
		}
	}
	return v
}

func isWorkerType(t uint16) bool {
	switch bwgame.UnitTypes(t) {
	case bwgame.UnitTypesTerranSCV, bwgame.UnitTypesProtossProbe, bwgame.UnitTypesZergDrone:
		return true
	}
	return false
}
