package dashboard

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/gorilla/mux"
	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

// mostWhereGapSeconds is how far the engine's timing may sit from the one asked about: the tabs date some
// things by the commands, which can run a little ahead of what the engine saw made.
const mostWhereGapSeconds = 120

type engineWhere struct {
	Start int   `json:"start"`
	Done  int   `json:"done"`
	X     int32 `json:"x"`
	Y     int32 `json:"y"`
}

type madePlace struct {
	name        string
	start, done int32
	x, y        int32
}

// handlerEngineWhere answers where and when a player made subject, a unit, building, upgrade or tech, the
// one made nearest to second, so a timing elsewhere can open the game right there.
func (d *Dashboard) handlerEngineWhere(w http.ResponseWriter, r *http.Request) {
	replayID, err := strconv.ParseInt(mux.Vars(r)["replayID"], 10, 64)
	if err != nil {
		http.Error(w, "bad replay id", http.StatusBadRequest)
		return
	}
	q := r.URL.Query()
	playerID, err := strconv.ParseInt(q.Get("player_id"), 10, 64)
	if err != nil {
		http.Error(w, "bad player_id", http.StatusBadRequest)
		return
	}
	second, err := strconv.Atoi(q.Get("second"))
	if err != nil || second < 0 {
		http.Error(w, "bad second", http.StatusBadRequest)
		return
	}
	subject := subjectKey(q.Get("subject"))
	if subject == "" {
		http.Error(w, "bad subject", http.StatusBadRequest)
		return
	}
	dg, rec := d.engineDigest(replayID)
	if dg == nil {
		http.Error(w, "no engine data for this game", http.StatusNotFound)
		return
	}
	slot, found := int8(0), false
	for ordinal, p := range rec.Players {
		if library.PlayerID(rec.ID, uint8(ordinal)) == playerID {
			slot, found = int8(p.Slot), true
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	where, ok := whereMade(dg, slot, subject, second)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(where)
}

func whereMade(dg *engine.Digest, slot int8, subject string, second int) (engineWhere, bool) {
	places := madePlaces(dg, slot)
	best, bestGap := -1, mostWhereGapSeconds+1
	for _, exact := range []bool{true, false} {
		for i, p := range places {
			if exact && p.name != subject || !exact && !strings.Contains(p.name, subject) {
				continue
			}
			gap := min(abs(frameSecondInt(p.start)-second), abs(frameSecondInt(p.done)-second))
			if gap < bestGap {
				best, bestGap = i, gap
			}
		}
		if best >= 0 {
			break
		}
	}
	if best < 0 {
		return engineWhere{}, false
	}
	p := places[best]
	return engineWhere{Start: frameSecondInt(p.start), Done: frameSecondInt(p.done), X: p.x, Y: p.y}, true
}

// madePlaces is everything slot made and did not cancel, where it stood: research stands where the building
// researching it did.
func madePlaces(dg *engine.Digest, slot int8) []madePlace {
	var out []madePlace
	at := map[uint32][2]int32{}
	for _, u := range dg.Initial {
		at[u.Unit] = [2]int32{u.X, u.Y}
	}
	for _, p := range dg.Productions {
		if p.Owner != slot || p.Cancel != engine.NoFrame {
			continue
		}
		at[p.Unit] = [2]int32{p.X, p.Y}
		out = append(out, madePlace{name: subjectKey(unitName(p.Type)), start: p.Start, done: doneOr(p.Complete, p.Start), x: p.X, y: p.Y})
	}
	for _, r := range dg.Research {
		if r.Owner != slot || r.Cancel != engine.NoFrame {
			continue
		}
		xy, ok := at[r.Producer]
		if !ok {
			continue
		}
		name := ""
		if r.Upgrade {
			if u := repcmd.UpgradeByID(r.ID); u != nil {
				name = u.Name
			}
		} else if t := repcmd.TechByID(r.ID); t != nil {
			name = t.Name
		}
		if name != "" {
			out = append(out, madePlace{name: subjectKey(name), start: r.Start, done: doneOr(r.Complete, r.Start), x: xy[0], y: xy[1]})
		}
	}
	return out
}

func doneOr(complete, start int32) int32 {
	if complete == engine.NoFrame {
		return start
	}
	return complete
}

func frameSecondInt(frame int32) int {
	return int(frameSecond(frame))
}

// subjectKey compares names however a tab spells them: "Spawning Pool", "spawningpool".
func subjectKey(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
