package markers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/marianogappa/screpdb/internal/cmdenrich"
	"github.com/marianogappa/screpdb/internal/models"
)

// lurkerResearchGrace is how long after the first Hydralisk Lurker research can start and still be what the
// Hydralisks were made for. A Hydralisk build researches their own upgrades first.
const lurkerResearchGrace = 15

// ZergPlan follows what a Zerg opening led to: the first tech and how many Hatcheries stood behind it. Players
// count those when they commit to the tech, so later Hatcheries, however soon, do not change the name.
type ZergPlan struct{ first map[string]int }

// ObserveCommand also reads the order to morph a Lair, which no other marker needs and Classify leaves out.
func (p *ZergPlan) ObserveCommand(c *models.Command) {
	if c.ActionType == "Building Morph" && c.UnitType != nil {
		p.Observe(cmdenrich.EnrichedCommand{Kind: cmdenrich.KindMakeBuilding, Subject: *c.UnitType, Second: c.SecondsFromGameStart})
		return
	}
	if fact, ok := cmdenrich.Classify(c); ok {
		p.Observe(fact)
	}
}

func (p *ZergPlan) Observe(f cmdenrich.EnrichedCommand) {
	if f.Kind != cmdenrich.KindMakeBuilding && f.Kind != cmdenrich.KindMakeUnit && f.Kind != cmdenrich.KindTech {
		return
	}
	switch f.Subject {
	case subjLair, subjSpire, subjHydraliskDen, subjMutalisk, subjHydralisk, subjLurker, models.TechLurkerAspect:
		if _, seen := p.first[f.Subject]; !seen {
			if p.first == nil {
				p.first = map[string]int{}
			}
			p.first[f.Subject] = f.Second
		}
	}
}

// Name is the plan as players say it ("3 Hatch Muta"), or "" when the game showed none. hatcheries are the
// seconds each Hatchery after the first was placed.
func (p *ZergPlan) Name(matchup string, hatcheries []int) string {
	before := func(second int) int {
		n := 1
		for _, h := range hatcheries {
			if h < second {
				n++
			}
		}
		return n
	}
	spire, hasSpire := p.first[subjSpire]
	den, hasDen := p.first[subjHydraliskDen]
	lair, hasLair := p.first[subjLair]
	if hasSpire && (!hasDen || spire < den) {
		if hasLair {
			spire = min(spire, lair)
		}
		n := before(spire)
		_, madeMutas := p.first[subjMutalisk]
		// Against Protoss a Spire behind three or more Hatcheries is for Scourge first, and is named after the Spire.
		if !madeMutas || n >= 3 && MatchupAdmits([]string{"PvZ"}, matchup, "1v1") {
			return fmt.Sprintf("%d Hatch Spire", n)
		}
		return fmt.Sprintf("%d Hatch Muta", n)
	}
	if !hasDen {
		return ""
	}
	hydra, ok := p.first[subjHydralisk]
	if !ok {
		return ""
	}
	research, researched := p.first[models.TechLurkerAspect]
	if _, made := p.first[subjLurker]; made && researched && hasLair && research <= hydra+lurkerResearchGrace {
		return fmt.Sprintf("%d Hatch Lurker", before(min(lair, den)))
	}
	// A Hatchery between the Den and the first Hydralisk leaves the count open to argument, so it is not given.
	if before(den) != before(hydra) {
		return "Hydra"
	}
	return fmt.Sprintf("%d Hatch Hydra", before(den))
}

// opensInto is what an opener is called in front of the plan it led to.
func (m *Marker) opensInto() string {
	if m.Family() == featureNinePool {
		return "9 Pool"
	}
	return m.Name
}

// WithPlan is a build order's payload with the name it takes from plan.
func (m *Marker) WithPlan(payload json.RawMessage, plan string) json.RawMessage {
	if plan == "" || m.Race != RaceZerg || m.Kind != KindInitialBuildOrder {
		return payload
	}
	var p ExpertPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return payload
		}
	}
	if p.ExpertActuals == nil {
		p.ExpertActuals = []ExpertActual{}
	}
	p.Label = m.opensInto() + " into " + plan
	out, err := json.Marshal(p)
	if err != nil {
		return payload
	}
	return out
}

// WithPlanCount is an "N Hatch <tech>" tag's payload, counting Hatcheries as plan does when both name the same
// tech: the two are shown side by side in places and must not disagree.
func (m *Marker) WithPlanCount(payload json.RawMessage, plan string) json.RawMessage {
	tech := map[string]zergTech{"nhatch_hydra": techHydra, "nhatch_muta": techMuta, "nhatch_lurker": techLurker}
	t, ok := tech[m.FeatureKey]
	if !ok || !strings.HasSuffix(plan, t.unit()) {
		return payload
	}
	out, err := json.Marshal(map[string]string{"label": plan})
	if err != nil {
		return payload
	}
	return out
}

const (
	subjLair        = models.GeneralUnitLair
	featureNinePool = "bo_9_pool"
)
