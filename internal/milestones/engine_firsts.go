package milestones

import (
	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

// orderLeadSeconds forgives the rounding that can date an order just after what it made.
const orderLeadSeconds = 2

// EngineFirsts is when the engine saw the player's first of each unit, building and research start, up to
// where it is trusted. The game's starting units are left out.
func EngineFirsts(dg *engine.Digest, slot int8) map[string]int {
	out := map[string]int{}
	until := dg.TrustedUntil()
	add := func(owner int8, name string, start, cancel int32) {
		if owner != slot || name == "" || start <= 0 || start > until || cancel != engine.NoFrame {
			return
		}
		sec := engine.Second(start)
		if first, ok := out[name]; !ok || sec < first {
			out[name] = sec
		}
	}
	for _, p := range dg.Productions {
		if u := repcmd.UnitByID(p.Type); u != nil {
			add(p.Owner, u.Name, p.Start, p.Cancel)
		}
	}
	for _, r := range dg.Research {
		if r.Upgrade {
			if u := repcmd.UpgradeByID(r.ID); u != nil {
				add(r.Owner, u.Name, r.Start, r.Cancel)
			}
		} else if t := repcmd.TechByID(r.ID); t != nil {
			add(r.Owner, t.Name, r.Start, r.Cancel)
		}
	}
	return out
}

// CorrectFirsts takes the engine's time for each first the commands date later than it really went down, or
// miss: the commands can drop an order the game could not afford yet, such as an Assimilator ordered while
// the Nexus was being paid for. Orders the engine agrees with keep their order time.
func CorrectFirsts(firsts, engineFirsts map[string]int) map[string]int {
	for name, sec := range engineFirsts {
		if ordered, ok := firsts[name]; !ok || sec < ordered-orderLeadSeconds {
			firsts[name] = sec
		}
	}
	return firsts
}

// SeenFirsts is FirstSeconds corrected by the engine where it ran.
func SeenFirsts(r *library.Replay, ordinal uint8, dg *engine.Digest) map[string]int {
	firsts := FirstSeconds(r, ordinal)
	if dg == nil || dg.Confidence() == engine.ConfidenceLow {
		return firsts
	}
	return CorrectFirsts(firsts, EngineFirsts(dg, int8(r.Players[ordinal].Slot)))
}
