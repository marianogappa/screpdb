package dashboard

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/macro"
	"github.com/marianogappa/screpdb/internal/library"
)

var (
	townHalls = map[uint16]bool{106: true, 154: true, 131: true}
	// production is what makes army units: Barracks, Factory, Starport, Gateway, Stargate, Robotics Facility,
	// and for Zerg every Hatchery.
	productionBuildings = map[uint16]bool{111: true, 113: true, 114: true, 160: true, 167: true, 155: true, 131: true}
)

// minuteSeries samples a player's economy at the end of every minute: workers, supply, money in the bank, total
// gathered, seconds supply blocked so far, and town halls and production buildings finished and still alive.
func minuteSeries(d *engine.Digest, slot int8) map[string][]float64 {
	const minute = 24 * 60
	out := map[string][]float64{}
	blocked, lastFrame := 0.0, int32(0)
	next := int32(minute)
	var last engine.EconomySample
	alive := func(types map[uint16]bool, at int32) float64 {
		n := 0
		for _, pr := range d.Productions {
			if pr.Owner == slot && types[pr.Type] && pr.Complete != engine.NoFrame && pr.Complete <= at && (pr.Cancel == engine.NoFrame || pr.Cancel > at) {
				n++
			}
		}
		for _, in := range d.Initial {
			if in.Owner == slot && types[in.Type] {
				n++
			}
		}
		for _, de := range d.Deaths {
			if de.Owner == slot && types[de.Type] && de.Frame <= at {
				n--
			}
		}
		return float64(max(0, n))
	}
	emit := func(at int32) {
		out["workers"] = append(out["workers"], float64(last.Workers))
		out["supply"] = append(out["supply"], float64(last.SupplyUsed)/2)
		out["bank"] = append(out["bank"], float64(last.Minerals+last.Gas))
		out["gathered"] = append(out["gathered"], float64(last.GatheredMinerals+last.GatheredGas))
		out["blocked_seconds"] = append(out["blocked_seconds"], blocked)
		out["bases"] = append(out["bases"], alive(townHalls, at))
		out["production"] = append(out["production"], alive(productionBuildings, at))
	}
	for _, e := range d.Economy {
		if e.Owner != slot {
			continue
		}
		for e.Frame > next {
			emit(next)
			next += minute
		}
		if last.SupplyMax > 0 && last.SupplyUsed >= last.SupplyMax && last.SupplyMax < 400 {
			blocked += float64(e.Frame-lastFrame) / 24
		}
		last, lastFrame = e, e.Frame
	}
	idle := macro.ProductionIdleSeries(d, slot)
	for m := 0; m*60 < len(idle); m++ {
		sum, n := 0.0, 0
		for _, v := range idle[m*60 : min(len(idle), (m+1)*60)] {
			if !math.IsNaN(v) {
				sum += v
				n++
			}
		}
		if n == 0 {
			out["production_idle"] = append(out["production_idle"], -1)
		} else {
			out["production_idle"] = append(out["production_idle"], sum/float64(n))
		}
	}
	return out
}

func gameFormat(rec *library.Replay) string {
	sizes := map[uint8]int{}
	for i := range rec.Players {
		if p := &rec.Players[i]; !p.IsObserver() {
			sizes[p.Team]++
		}
	}
	counts := []string{}
	for _, n := range sizes {
		counts = append(counts, fmt.Sprint(n))
	}
	sort.Strings(counts)
	switch strings.Join(counts, "v") {
	case "1v1":
		return "1v1"
	case "2v2":
		return "2v2"
	case "2v2v2v2":
		return "2v2v2v2"
	case "3v3":
		return "3v3"
	case "4v4":
		return "4v4"
	}
	return "other"
}

// traitSeriesMinutes is as far as the insights read a game's economy: ten minutes plus two to tell an early
// attack apart.
const traitSeriesMinutes = 13

// traitSeries is a player's economy at the end of each of the first minutes of a game.
type traitSeries struct {
	workers, supply, bank, gathered []float64
}

type traitSeriesCache struct {
	mu    sync.Mutex
	byKey map[string]*traitSeries
}

const traitSeriesCacheMax = 20000

func (d *Dashboard) traitSeriesOf(rec *library.Replay, me *library.Player) *traitSeries {
	if rec.EngineData == nil || rec.EngineData.LowConfidence {
		return nil
	}
	key := fmt.Sprintf("%x/%d/%d", rec.Checksum, rec.EngineData.EngineVersion, me.Slot)
	c := &d.traitSeries
	c.mu.Lock()
	if s, ok := c.byKey[key]; ok {
		c.mu.Unlock()
		return s
	}
	c.mu.Unlock()
	dg, _ := d.engineDigest(rec.ID)
	if dg == nil {
		return nil
	}
	m := minuteSeries(dg, int8(me.Slot))
	cut := func(v []float64) []float64 { return append([]float64(nil), v[:min(len(v), traitSeriesMinutes)]...) }
	s := &traitSeries{workers: cut(m["workers"]), supply: cut(m["supply"]), bank: cut(m["bank"]), gathered: cut(m["gathered"])}
	c.mu.Lock()
	if c.byKey == nil || len(c.byKey) >= traitSeriesCacheMax {
		c.byKey = map[string]*traitSeries{}
	}
	c.byKey[key] = s
	c.mu.Unlock()
	return s
}
