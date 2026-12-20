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

// ZergPlan follows what an opening led to: the first tech and how many Hatcheries stood behind it when that
// tech started. Later Hatcheries, however soon, do not change the name.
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
	if hasSpire && (!hasDen || spire < den) {
		muta, madeMutas := p.first[subjMutalisk]
		hydra, madeHydras := p.first[subjHydralisk]
		hydrasFirst := madeHydras && (!madeMutas || hydra < muta)
		// Against Protoss the Spire often makes Scourge first while the Zerg drones, and its Mutas come later. They
		// still name the plan, unless Hydras came before them: then the Spire only answered air.
		scourgeForHydras := hydrasFirst && MatchupAdmits([]string{"PvZ"}, matchup, "1v1")
		switch {
		case madeMutas && !scourgeForHydras:
			return fmt.Sprintf("%d Hatch Muta", before(spire))
		case hydrasFirst:
			return fmt.Sprintf("%d Hatch Hydra", before(hydra))
		}
		// Until Mutas or Hydras show, the Spire alone does not say which plan it was.
		return ""
	}
	if !hasDen {
		return ""
	}
	hydra, ok := p.first[subjHydralisk]
	if !ok {
		return ""
	}
	lair, hasLair := p.first[subjLair]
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

// intoPlan is the opener named in front of the plan it led to. An opener that already counts the Hatcheries
// does not say the same count twice: "3 Hatch before Pool into Muta".
func (m *Marker) intoPlan(plan string) string {
	if m.Family() == featureNinePool {
		return "9 Pool into " + plan
	}
	if count, ok := strings.CutSuffix(m.Name, " before Pool"); ok {
		if tech, same := strings.CutPrefix(plan, count+" "); same {
			return m.Name + " into " + tech
		}
	}
	return m.Name + " into " + plan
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
	p.Label = m.intoPlan(plan)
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
