package dashboard

import (
	"slices"
	"strings"

	"github.com/marianogappa/screpdb/internal/dashboard/db"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/skill"
)

func (d *Dashboard) populateMilestonesForGameDetail(detail *workflowGameDetail) error {
	players, err := d.dbStore.ListGameMilestones(d.ctx, detail.ReplayID, engineBases(detail.GameEvents), d.engineFirsts(detail.ReplayID))
	if err != nil {
		return err
	}
	d.dateMilestones(detail.ReplayID, players)
	for _, p := range players {
		out := workflowPlayerMilestones{PlayerID: p.PlayerID, Matchup: p.Matchup}
		for _, r := range p.Rows {
			row := workflowMilestoneRow{Key: r.Key, Kind: r.Kind, Subject: r.Subject, Reached: r.Reached, Second: r.Second, BuildSeconds: milestones.BuildSeconds(r.Subject), workflowRealTimes: workflowRealTimes{PlacedSecond: r.Placed, DoneSecond: r.Done}}
			if r.Pro != nil {
				row.Pro = &workflowMilestoneRange{
					Floor: int64(r.Pro.P[0]), Low: int64(r.Pro.P[1]), Mid: int64(r.Pro.P[2]), High: int64(r.Pro.P[3]), Ceil: int64(r.Pro.P[4]),
					Games: r.Pro.N, Reach: r.Pro.Reach,
				}
			}
			if r.Usual != nil {
				row.Usual = &workflowMilestoneRange{Low: r.Usual[0], Mid: r.Usual[1], High: r.Usual[2], Games: r.UsualGames}
			}
			if r.OppSubject != "" {
				row.Opponent = &workflowMilestoneOpponent{Subject: r.OppSubject, Kind: r.OppKind, Reached: r.OppReached, Second: r.OppSecond, BuildSeconds: milestones.BuildSeconds(r.OppSubject), workflowRealTimes: workflowRealTimes{PlacedSecond: r.OppPlaced, DoneSecond: r.OppDone}}
			}
			out.Rows = append(out.Rows, row)
		}
		if !beginner(detail, p.PlayerID) {
			out.Drift = d.milestoneDrift(detail, p)
		}
		detail.Milestones = append(detail.Milestones, out)
	}
	annotateConsequences(detail, players)
	return nil
}

// dateMilestones adds when each milestone really went down and finished, and drops the ones whose order
// never made anything.
func (d *Dashboard) dateMilestones(replayID int64, players []db.PlayerMilestones) {
	for i := range players {
		p := &players[i]
		mine := d.realTimesByPlayer(replayID)[p.PlayerID]
		if mine == nil {
			return
		}
		for j := range p.Rows {
			r := &p.Rows[j]
			r.Reached, r.Second, r.Placed, r.Done = mine.date(r.Reached, r.Subject, r.Second)
		}
	}
	if len(players) != 2 {
		return
	}
	for i := range players {
		theirs := d.realTimesByPlayer(replayID)[players[1-i].PlayerID]
		for j := range players[i].Rows {
			r := &players[i].Rows[j]
			r.OppReached, r.OppSecond, r.OppPlaced, r.OppDone = theirs.date(r.OppReached, r.OppSubject, r.OppSecond)
		}
	}
}

// beginner says the game rates the player Beginner: below the ladder games progamer timings were checked
// against, so whether they were late or on schedule by progamer standards says little.
func beginner(detail *workflowGameDetail, playerID int64) bool {
	for _, p := range detail.Players {
		if p.PlayerID == playerID {
			return p.Skill != nil && p.Skill.Combined != nil && p.Skill.Combined.Tier == skill.TierBeginner
		}
	}
	return false
}

// onScheduleMilestones is how many progamer-ranged milestones after an event must all be in time before
// the player is said to have stayed on schedule: one alone says too little.
const onScheduleMilestones = 2

// annotateConsequences tells on each rush and gas steal whether it arguably slowed the victim's or the
// actor's first late milestone, or whether the victim stayed on schedule. No seconds: they are measured
// against progamers and would overstate how precise that is for other players.
func annotateConsequences(detail *workflowGameDetail, players []db.PlayerMilestones) {
	if len(players) != 2 || len(detail.Milestones) != 2 {
		return
	}
	rows := map[int64][]db.MilestoneRow{}
	for _, p := range players {
		rows[p.PlayerID] = p.Rows
	}
	drifts := map[int64]*workflowMilestoneDrift{}
	for _, m := range detail.Milestones {
		drifts[m.PlayerID] = m.Drift
	}
	who := map[int64]workflowGameEventPlayer{}
	for _, p := range detail.Players {
		who[p.PlayerID] = workflowGameEventPlayer{PlayerID: p.PlayerID, Name: p.Name, Color: p.Color}
	}
	for i := range detail.GameEvents {
		e := &detail.GameEvents[i]
		if e.Actor == nil || (e.Type != milestones.EventGasSteal && !milestones.IsRush(e.Type)) {
			continue
		}
		victim := players[0].PlayerID
		if victim == e.Actor.PlayerID {
			victim = players[1].PlayerID
		}
		c := workflowEventConsequence{
			Victim:       who[victim],
			VictimSlowed: slowedBy(drifts[victim], rows[victim], e.Type),
			ActorSlowed:  slowedBy(drifts[e.Actor.PlayerID], rows[e.Actor.PlayerID], e.Type),
		}
		c.VictimOnSchedule = c.VictimSlowed == nil && drifts[victim] == nil && !beginner(detail, victim) && onSchedule(rows[victim], e.Second)
		if c.VictimSlowed != nil || c.VictimOnSchedule || c.ActorSlowed != nil {
			e.Consequence = &c
		}
	}
}

func slowedBy(drift *workflowMilestoneDrift, rows []db.MilestoneRow, eventType string) *workflowMilestoneRef {
	if drift == nil || !slices.ContainsFunc(drift.Reasons, func(r workflowMilestoneReason) bool { return r.Rush == eventType }) {
		return nil
	}
	for _, r := range rows {
		if r.Key == drift.Key {
			return &workflowMilestoneRef{Key: r.Key, Kind: r.Kind, Subject: r.Subject}
		}
	}
	return nil
}

func onSchedule(rows []db.MilestoneRow, after int64) bool {
	n := 0
	for _, r := range rows {
		if !r.Reached || r.Pro == nil || r.Second <= after {
			continue
		}
		if r.Second >= int64(r.Pro.P[3]+lateMargin) {
			return false
		}
		n++
	}
	return n >= onScheduleMilestones
}

// engineBases is when each player took each expansion by the engine, which sees the town halls the
// command stream's affordability filter wrongly drops, such as an early Command Center.
func engineBases(events []workflowGameEvent) map[int64][]int {
	var out map[int64][]int
	for _, e := range events {
		if e.Type != "expansion" || e.Engine == nil || e.Actor == nil {
			continue
		}
		if out == nil {
			out = map[int64][]int{}
		}
		out[e.Actor.PlayerID] = append(out[e.Actor.PlayerID], int(e.Second))
	}
	for _, b := range out {
		slices.Sort(b)
	}
	return out
}

// engineFirsts is when the engine saw each player's first of everything, where it ran.
func (d *Dashboard) engineFirsts(replayID int64) map[int64]map[string]int {
	dg, rec := d.engineDigest(replayID)
	if dg == nil {
		return nil
	}
	out := map[int64]map[string]int{}
	for ordinal := range rec.Players {
		out[library.PlayerID(rec.ID, uint8(ordinal))] = milestones.SeenFirsts(rec, uint8(ordinal), dg)
	}
	return out
}

// lateMargin is how far past the top of the progamer range a milestone must land to be worth explaining:
// a few seconds past it is still a normal game.
const lateMargin = 30

func firstLate(rows []db.MilestoneRow) (db.MilestoneRow, bool) {
	var first db.MilestoneRow
	found := false
	for _, r := range rows {
		if r.Reached && r.Pro != nil && r.Second >= int64(r.Pro.P[3]+lateMargin) && (!found || r.Second < first.Second) {
			first, found = r, true
		}
	}
	if !found {
		return first, false
	}
	// A milestone taken early before the late one means the player chose to spend there first rather than
	// fell behind, so nothing went wrong to explain.
	for _, r := range rows {
		if r.Reached && r.Pro != nil && r.Second < first.Second && r.Second < int64(r.Pro.P[1]) {
			return first, false
		}
	}
	return first, true
}

func (d *Dashboard) milestoneDrift(detail *workflowGameDetail, p db.PlayerMilestones) *workflowMilestoneDrift {
	late, ok := firstLate(p.Rows)
	if !ok {
		return nil
	}
	base, ok := milestones.DriftFor(p.Matchup, p.Line)
	if !ok {
		return nil
	}
	dg, rec := d.engineDigest(detail.ReplayID)
	if dg == nil {
		return nil
	}
	for ordinal, pl := range rec.Players {
		if library.PlayerID(rec.ID, uint8(ordinal)) != p.PlayerID {
			continue
		}
		reasons := milestones.Reasons(base, milestones.DigestCurves(dg, int8(pl.Slot)), int(late.Second))
		if late.Kind == "base" || mineralsOnly[late.Subject] {
			reasons = slices.DeleteFunc(reasons, func(r milestones.Reason) bool {
				return r.Kind == milestones.ReasonGas || r.Kind == milestones.ReasonGasLate
			})
		}
		if e, ok := gasStealBefore(detail.GameEvents, p.PlayerID, late.Second); ok {
			reasons = milestones.GasSteal(reasons, gasStealUnit(e), int(e.Second))
		}
		if e, rushed, ok := rushBefore(detail.GameEvents, p.PlayerID, late.Second); ok && (rushed || !plannedRush(detail.Markers, p.PlayerID, e.Type)) {
			reasons = milestones.Rush(reasons, e.Type, int(e.Second), rushed)
		}
		behind := late.Second - int64(late.Pro.P[3])
		reasons = dropMinorLateGas(reasons, behind)
		if len(reasons) == 0 {
			return nil
		}
		out := &workflowMilestoneDrift{Key: late.Key, Second: late.Second, Behind: behind}
		for _, r := range reasons {
			out.Reasons = append(out.Reasons, workflowMilestoneReason{Kind: r.Kind, Rush: r.Rush, Seconds: r.Seconds, Events: r.Events, Spans: r.Spans, Series: r.Series})
		}
		return out
	}
	return nil
}

// dropMinorLateGas hides a late first gas that explains under half of how far behind the milestone is,
// because a small gas delay in front of a much later milestone points at some other cause.
func dropMinorLateGas(reasons []milestones.Reason, behind int64) []milestones.Reason {
	return slices.DeleteFunc(reasons, func(r milestones.Reason) bool {
		return r.Kind == milestones.ReasonGasLate && int64(r.Seconds)*2 < behind
	})
}

// gasStealBefore is the opponent's steal of the player's main geyser before second.
func gasStealBefore(events []workflowGameEvent, playerID, second int64) (workflowGameEvent, bool) {
	for _, e := range events {
		if e.Type == milestones.EventGasSteal && e.Second < second && e.Target != nil && e.Target.PlayerID == playerID {
			return e, true
		}
	}
	return workflowGameEvent{}, false
}

func gasStealUnit(e workflowGameEvent) string {
	if len(e.AttackUnitTypes) > 0 {
		return e.AttackUnitTypes[0]
	}
	return "Assimilator"
}

// rushBefore is the first rush the player made or faced before second; rushed says they faced it.
func rushBefore(events []workflowGameEvent, playerID, second int64) (workflowGameEvent, bool, bool) {
	for _, e := range events {
		if e.Second >= second || !milestones.IsRush(e.Type) {
			continue
		}
		if e.Actor == nil {
			continue
		}
		// Proxy events name no target: in a 1v1 the other player's proxy is aimed at this one.
		return e, e.Actor.PlayerID != playerID, true
	}
	return workflowGameEvent{}, false, false
}

// mineralsOnly are the milestones that cost no gas, which gas taken late or mined slowly cannot delay.
var mineralsOnly = map[string]bool{
	"Cybernetics Core": true, "Forge": true, "Gateway": true, "Photon Cannon": true, "Pylon": true, "Zealot": true,
	"Barracks": true, "Engineering Bay": true, "Bunker": true, "Missile Turret": true, "Supply Depot": true, "Marine": true,
	"Spawning Pool": true, "Evolution Chamber": true, "Creep Colony": true, "Sunken Colony": true, "Spore Colony": true,
	"Zergling": true, "Overlord": true,
}

var zerglingRushOpeners = map[string]bool{"bo_4_pool": true, "bo_5_pool": true, "bo_6_pool": true, "bo_7_pool": true, "bo_8_pool": true}

// plannedRush says the player's build order is the rush itself, so its progamer ranges already carry what
// the rush costs and it explains nothing.
func plannedRush(markers []workflowMarkerPlayer, playerID int64, eventType string) bool {
	for _, m := range markers {
		if m.PlayerID != playerID {
			continue
		}
		switch {
		case eventType == "bunker_rush":
			return m.FeatureKey == "bo_bunker_rush"
		case eventType == "zergling_rush":
			return zerglingRushOpeners[m.FeatureKey]
		case strings.HasPrefix(eventType, "proxy_"):
			return slices.Contains(m.Modifiers, "proxy")
		}
	}
	return false
}
