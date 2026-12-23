package dashboard

import (
	"encoding/json"
	"image"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/macro"
	"github.com/marianogappa/screpdb/internal/library"
)

const (
	// A bank is too big from overbankFromSecond, as macro counts floating from, to overbankUntilSecond, after
	// which maxed armies and big banks are normal play. Too big is a minute of that resource's income, the bank
	// the banks_resources habit flags, and at least overbankLeast of it so a trickle of gas never counts.
	overbankFromSecond  = 240
	overbankUntilSecond = 900
	incomeSeconds       = 60
	overbankLeast       = 300
	// supplyCap is 200 supply, which the engine counts in halves.
	supplyCap = 400
	// mostMomentSeconds bounds a request to about the longest clip.
	mostMomentSeconds = 90
)

type momentPlayer struct {
	PlayerID   int64 `json:"player_id"`
	SupplyUsed int32 `json:"supply_used"`
	SupplyMax  int32 `json:"supply_max"`
	Blocked    bool  `json:"blocked,omitempty"`
	Minerals   int32 `json:"minerals"`
	Gas        int32 `json:"gas"`
	Workers    int32 `json:"workers"`
	// MineralsOver and GasOver are banks bigger than they should be at this point of the game.
	MineralsOver bool         `json:"minerals_over,omitempty"`
	GasOver      bool         `json:"gas_over,omitempty"`
	ArmyValue    int32        `json:"army_value"`
	Army         []momentUnit `json:"army,omitempty"`
}

type momentUnit struct {
	Unit  string `json:"unit"`
	Count int    `json:"count"`
}

type momentSecond struct {
	Second  int            `json:"second"`
	Players []momentPlayer `json:"players"`
	// Win is the first player's chance to win a 1v1 from this second's state; nil in other games.
	Win *float64 `json:"win,omitempty"`
}

type momentDeath struct {
	Second   int    `json:"second"`
	PlayerID int64  `json:"player_id"`
	Unit     string `json:"unit"`
	Value    int32  `json:"value"`
	X        int32  `json:"x"`
	Y        int32  `json:"y"`
}

type engineMoments struct {
	Seconds []momentSecond `json:"seconds"`
	Deaths  []momentDeath  `json:"deaths,omitempty"`
}

type momentWindow struct {
	from, to int
	area     image.Rectangle
	hasArea  bool
}

// handlerEngineMoment answers what each player had at every second from from to to: supply, bank, army and, in
// a 1v1, the chance to win. With x, y, w, h (map pixels) it also lists what died there meanwhile, so a clip's
// details can play along with it.
func (d *Dashboard) handlerEngineMoment(w http.ResponseWriter, r *http.Request) {
	replayID, err := strconv.ParseInt(mux.Vars(r)["replayID"], 10, 64)
	if err != nil {
		http.Error(w, "bad replay id", http.StatusBadRequest)
		return
	}
	q := r.URL.Query()
	nums := map[string]int{}
	names := []string{"from", "to"}
	if q.Has("x") {
		names = append(names, "x", "y", "w", "h")
	}
	for _, name := range names {
		v, err := strconv.Atoi(q.Get(name))
		if err != nil || v < 0 {
			http.Error(w, "bad "+name, http.StatusBadRequest)
			return
		}
		nums[name] = v
	}
	if nums["to"] < nums["from"] || nums["to"]-nums["from"] > mostMomentSeconds {
		http.Error(w, "bad range", http.StatusBadRequest)
		return
	}
	win := momentWindow{from: nums["from"], to: nums["to"], hasArea: q.Has("x")}
	if win.hasArea {
		win.area = image.Rect(nums["x"], nums["y"], nums["x"]+nums["w"], nums["y"]+nums["h"])
	}
	dg, rec := d.engineDigest(replayID)
	if dg == nil {
		http.Error(w, "no engine data for this game", http.StatusNotFound)
		return
	}
	playerBySlot := map[int8]int64{}
	var slots []int8
	for ordinal, p := range rec.Players {
		playerBySlot[int8(p.Slot)] = library.PlayerID(rec.ID, uint8(ordinal))
		slots = append(slots, int8(p.Slot))
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(momentsOf(dg, slots, playerBySlot, win))
}

func momentsOf(dg *engine.Digest, slots []int8, playerBySlot map[int8]int64, win momentWindow) engineMoments {
	econ := map[int8][]engine.EconomySample{}
	for _, s := range dg.Economy {
		econ[s.Owner] = append(econ[s.Owner], s)
	}
	var states *winStates
	if len(slots) == 2 && loadWinModel() != nil {
		states = newWinStates(dg, econ)
	}
	var out engineMoments
	for sec := win.from; sec <= win.to; sec++ {
		frame := engine.FrameAt(sec)
		m := momentSecond{Second: sec}
		for _, slot := range slots {
			s, ok := sampleAt(econ[slot], frame)
			if !ok {
				continue
			}
			units := macro.ArmyUnitsAt(dg, slot, frame)
			p := momentPlayer{
				PlayerID:   playerBySlot[slot],
				SupplyUsed: s.SupplyUsed,
				SupplyMax:  min(s.SupplyMax, supplyCap),
				Blocked:    s.SupplyMax > 0 && s.SupplyMax < supplyCap && s.SupplyUsed >= s.SupplyMax,
				Minerals:   s.Minerals,
				Gas:        s.Gas,
				Workers:    s.Workers,
				ArmyValue:  macro.ArmyValueAt(dg, slot, frame),
				Army:       armyOf(units),
			}
			if sec >= overbankFromSecond && sec < overbankUntilSecond {
				if before, ok := sampleAt(econ[slot], frame-engine.FrameAt(incomeSeconds)); ok {
					p.MineralsOver = overbanked(s.Minerals, s.GatheredMinerals-before.GatheredMinerals)
					p.GasOver = overbanked(s.Gas, s.GatheredGas-before.GatheredGas)
				}
			}
			m.Players = append(m.Players, p)
		}
		if states != nil && len(m.Players) == 2 {
			if p, ok := winChance(states.at(slots[0], frame), states.at(slots[1], frame), sec); ok {
				m.Win = &p
			}
		}
		out.Seconds = append(out.Seconds, m)
	}
	if win.hasArea {
		out.Deaths = deathsIn(dg, win, playerBySlot)
	}
	return out
}

func overbanked(bank, minuteIncome int32) bool {
	return bank >= overbankLeast && bank >= minuteIncome
}

// armyOf lists an army's units, the most numerous first.
func armyOf(units map[uint16]int) []momentUnit {
	var out []momentUnit
	for t, n := range units {
		if engine.CostOf(t).Value() == 0 {
			continue
		}
		out = append(out, momentUnit{Unit: unitName(t), Count: n})
	}
	slices.SortFunc(out, func(a, b momentUnit) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Unit, b.Unit)
	})
	return out
}

func sampleAt(samples []engine.EconomySample, frame int32) (engine.EconomySample, bool) {
	i := sort.Search(len(samples), func(i int) bool { return samples[i].Frame > frame })
	if i == 0 {
		return engine.EconomySample{}, false
	}
	return samples[i-1], true
}

func deathsIn(dg *engine.Digest, win momentWindow, playerBySlot map[int8]int64) []momentDeath {
	from, to := engine.FrameAt(win.from), engine.FrameAt(win.to+1)
	var out []momentDeath
	for _, x := range dg.Deaths {
		if x.Frame < from || x.Frame >= to || !countsAsLoss(x) || !image.Pt(int(x.X), int(x.Y)).In(win.area) {
			continue
		}
		id, ok := playerBySlot[x.Owner]
		if !ok {
			continue
		}
		out = append(out, momentDeath{Second: engine.Second(x.Frame), PlayerID: id, Unit: unitName(x.Type), Value: engine.CostOf(x.Type).Value(), X: x.X, Y: x.Y})
	}
	slices.SortStableFunc(out, func(a, b momentDeath) int { return a.Second - b.Second })
	return out
}

// countsAsLoss is a death that cost its owner: killed in a fight, a transport's cargo going down with it, a
// mine going off. Friendly fire counts; a Defiler consuming its own Zergling does not.
func countsAsLoss(x engine.Death) bool {
	if x.Class != uint8(openbw.ClassNormal) || engine.CostOf(x.Type).Value() == 0 {
		return false
	}
	switch openbw.DeathReason(x.Reason) {
	case openbw.ReasonDamage, openbw.ReasonContainer, openbw.ReasonDetonated:
		return true
	case openbw.ReasonSpell:
		return x.KillerOwner != x.Owner
	}
	return false
}
