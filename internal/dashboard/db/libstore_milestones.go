package db

import (
	"context"
	"sort"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/milestones"
	"github.com/marianogappa/screpdb/internal/models"
)

const milestoneUsualMinGames = 3

type MilestoneRow struct {
	Key        string
	Kind       string
	Subject    string
	Reached    bool
	Second     int64
	Pro        *milestones.Range
	Usual      *[3]int64
	UsualGames int
	OppSubject string
	OppKind    string
	OppReached bool
	OppSecond  int64
	// Placed and Done are when the engine saw it go down and finish; 0 without the engine.
	Placed, Done       int64
	OppPlaced, OppDone int64
}

type PlayerMilestones struct {
	PlayerID int64
	Matchup  string
	Line     string
	Rows     []MilestoneRow
}

var townHallByRace = map[library.Race]string{
	library.RaceProtoss: models.GeneralUnitNexus,
	library.RaceTerran:  models.GeneralUnitCommandCenter,
	library.RaceZerg:    models.GeneralUnitHatchery,
}

// ListGameMilestones times each player's matchup milestones in a 1v1, beside the progamer range, the
// player's usual timing over their other games of the matchup, and the opponent's paired timing. bases,
// by player, replaces the replay's own expansion times where the engine saw them, and firsts, by player, the
// first time each thing was made.
func (s *LibStore) ListGameMilestones(_ context.Context, replayID int64, bases map[int64][]int, firsts map[int64]map[string]int) ([]PlayerMilestones, error) {
	r, err := s.replay(replayID)
	if err != nil {
		return nil, err
	}
	pro := milestones.Pro()
	var out []PlayerMilestones
	for i := range r.Players {
		ordinal := uint8(i)
		matchup, opp, ok := milestones.Matchup(r, ordinal)
		if !ok {
			continue
		}
		defs, line := milestones.For(r, ordinal, matchup)
		plan, hasPlan := milestones.Plan(r, ordinal)
		if hasPlan {
			defs = plan.WithHatcheries(defs)
		}
		comparable := line != "" || pro.Comparable(matchup, milestones.Opener(r, ordinal))
		timings := milestones.MeasureSeen(r, ordinal, defs, basesOf(r, ordinal, bases), firstsOf(r, ordinal, firsts))
		usual := s.usualMilestones(r.Players[i].Key, replayID, matchup, line, defs, timings)
		pm := PlayerMilestones{PlayerID: r.PlayerID(ordinal), Matchup: matchup, Line: line}
		seconds := map[string]int{}
		for key, t := range timings {
			if t.Reached {
				seconds[key] = t.Second
			}
		}
		for _, m := range defs {
			t := timings[m.Key]
			row := MilestoneRow{Key: m.Key, Subject: m.Subject, Reached: t.Reached, Second: int64(t.Second)}
			if m.Kind == milestones.KindBase {
				row.Subject = townHallByRace[r.Players[i].Race]
			}
			row.Kind = kindName(m.Kind, row.Subject)
			if rng, ok := proRange(pro, matchup, line, m.Key, t.Variant); ok && comparable {
				row.Pro = &rng
			}
			if m.Kind == milestones.KindHatchery {
				if rng, ok := plan.Range(matchup, m.Key); ok {
					row.Pro = &rng
				}
			}
			if rng, reordered, ok := pro.Reordered(matchup, line, m.Key, seconds); reordered && comparable {
				row.Pro = nil
				if ok {
					row.Pro = &rng
				}
			}
			if u, ok := usual[m.Key]; ok {
				row.Usual, row.UsualGames = &u.p, u.games
			}
			if m.Opp != "" {
				row.OppSubject = m.Opp
				if milestones.IsBase(m.Opp) {
					row.OppSubject = townHallByRace[r.Players[opp].Race]
				}
				row.OppKind = oppKind(m.Opp, row.OppSubject)
				if sec, ok := milestones.OpponentTimingBases(r, opp, m, basesOf(r, opp, bases)); ok {
					row.OppReached, row.OppSecond = true, int64(sec)
				}
			}
			pm.Rows = append(pm.Rows, row)
		}
		out = append(out, pm)
	}
	return out, nil
}

func basesOf(r *library.Replay, ordinal uint8, bases map[int64][]int) []int {
	if b, ok := bases[r.PlayerID(ordinal)]; ok {
		return b
	}
	return milestones.ExpansionSeconds(r, ordinal)
}

func firstsOf(r *library.Replay, ordinal uint8, firsts map[int64]map[string]int) map[string]int {
	if f, ok := firsts[r.PlayerID(ordinal)]; ok {
		return f
	}
	return milestones.FirstSeconds(r, ordinal)
}

type usualMilestone struct {
	p     [3]int64
	games int
}

func proRange(pro *milestones.ProRanges, matchup, opener, key, variant string) (milestones.Range, bool) {
	if opener != "" {
		return pro.ForOpener(matchup, opener, key)
	}
	return pro.For(matchup, key, variant)
}

// usualMilestones is the player's own spread over their other games of the matchup, and of the same
// opener and branch when the game is timed on its opener's milestones.
func (s *LibStore) usualMilestones(playerKey string, replayID int64, matchup, line string, defs []milestones.Milestone, current map[string]milestones.Timing) map[string]usualMilestone {
	game, ok := s.view().ByID(replayID)
	if !ok {
		return nil
	}
	seconds := map[string][]int64{}
	for _, ref := range s.playerGames(playerKey) {
		if gameKindOf(ref.Replay) != gameKindOf(game) {
			continue
		}
		if ref.Replay.ID == replayID {
			continue
		}
		mu, _, ok := milestones.Matchup(ref.Replay, ref.Ordinal)
		if !ok || mu != matchup || (line != "" && milestones.Line(ref.Replay, ref.Ordinal, matchup) != line) {
			continue
		}
		for key, t := range milestones.MeasureDefs(ref.Replay, ref.Ordinal, defs) {
			if !t.Reached {
				continue
			}
			if want := current[key]; want.Reached && want.Variant != t.Variant {
				continue
			}
			seconds[key] = append(seconds[key], int64(t.Second))
		}
	}
	out := map[string]usualMilestone{}
	for key, secs := range seconds {
		if len(secs) < milestoneUsualMinGames {
			continue
		}
		sort.Slice(secs, func(i, j int) bool { return secs[i] < secs[j] })
		out[key] = usualMilestone{p: [3]int64{milestoneQuantile(secs, .25), milestoneQuantile(secs, .5), milestoneQuantile(secs, .75)}, games: len(secs)}
	}
	return out
}

func milestoneQuantile(sorted []int64, q float64) int64 {
	pos := q * float64(len(sorted)-1)
	lo := int(pos)
	if lo+1 >= len(sorted) {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo] + int64(frac*float64(sorted[lo+1]-sorted[lo])+0.5)
}

func kindName(k milestones.Kind, subject string) string {
	switch {
	case k == milestones.KindBase:
		return "base"
	case k == milestones.KindResearch:
		return "research"
	case milestones.IsStructure(subject):
		return "building"
	}
	return "unit"
}

func oppKind(key, subject string) string {
	switch {
	case milestones.IsBase(key):
		return "base"
	case milestones.IsResearch(key):
		return "research"
	case milestones.IsStructure(subject):
		return "building"
	}
	return "unit"
}
