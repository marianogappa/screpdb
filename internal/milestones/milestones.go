// Package milestones times a 1v1 player's key moments after the opening (expansions and the first of a
// matchup's signature units or research) and holds the progamer ranges they are compared against.
package milestones

import (
	"slices"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
)

type Kind uint8

const (
	KindBase Kind = iota + 1
	KindProduce
	KindResearch
	KindHatchery
)

// Milestone is one moment worth timing in a matchup. Before splits the progamer range in two where pros
// take two routes to it: whether Before came first decides which half a game is compared against.
type Milestone struct {
	Key     string
	Kind    Kind
	Subject string
	Nth     int
	Before  []string
	Opp     string
}

const (
	VariantPooled = ""
	VariantBefore = "before"
	VariantAfter  = "after"
)

func base(key string, nth int, before ...string) Milestone {
	return Milestone{Key: key, Kind: KindBase, Nth: nth, Before: before, Opp: key}
}

func produce(subject, opp string, before ...string) Milestone {
	return Milestone{Key: subject, Kind: KindProduce, Subject: subject, Before: before, Opp: opp}
}

func research(subject, opp string, before ...string) Milestone {
	return Milestone{Key: subject, Kind: KindResearch, Subject: subject, Before: before, Opp: opp}
}

const (
	Natural = "natural"
	Third   = "third"
)

// ByMatchup lists each matchup's milestones in the order they usually happen. The splits are the ones
// the progamer corpus showed to cut a milestone's spread by a third or more.
var ByMatchup = map[string][]Milestone{
	"PvP": {
		base(Natural, 1, models.GeneralUnitRoboticsFacility),
		produce(models.GeneralUnitObserver, models.GeneralUnitObserver),
		produce(models.GeneralUnitReaver, models.GeneralUnitReaver),
		base(Third, 2),
	},
	"PvZ": {
		base(Natural, 1),
		produce(models.GeneralUnitCorsair, models.GeneralUnitMutalisk),
		produce(models.GeneralUnitHighTemplar, ""),
		base(Third, 2),
	},
	"PvT": {
		base(Natural, 1, models.GeneralUnitCyberneticsCore),
		produce(models.GeneralUnitObserver, models.TechSpiderMines),
		base(Third, 2),
		produce(models.GeneralUnitReaver, "", models.GeneralUnitObserver),
	},
	"TvP": {
		base(Natural, 1, models.GeneralUnitFactory),
		produce(models.GeneralUnitSiegeTankTankMode, ""),
		research(models.TechSpiderMines, models.GeneralUnitObserver, models.UpgradeIonThrustersVultureSpeed),
		base(Third, 2),
	},
	"TvZ": {
		base(Natural, 1),
		produce(models.GeneralUnitMedic, ""),
		produce(models.GeneralUnitScienceVessel, models.GeneralUnitMutalisk),
		base(Third, 2),
	},
	"TvT": {
		base(Natural, 1, models.GeneralUnitFactory),
		produce(models.GeneralUnitSiegeTankTankMode, models.GeneralUnitSiegeTankTankMode, models.GeneralUnitArmory),
		produce(models.GeneralUnitWraith, models.GeneralUnitWraith, models.GeneralUnitArmory),
		base(Third, 2),
	},
	"ZvT": {
		base(Natural, 1),
		produce(models.GeneralUnitLair, ""),
		base(Third, 2),
		produce(models.GeneralUnitMutalisk, ""),
	},
	"ZvP": {
		base(Natural, 1),
		base(Third, 2),
		produce(models.GeneralUnitLair, "", models.GeneralUnitHydraliskDen),
		produce(models.GeneralUnitMutalisk, models.GeneralUnitCorsair, models.GeneralUnitHydraliskDen),
	},
	"ZvZ": {
		base(Natural, 1, models.GeneralUnitSpire),
		produce(models.GeneralUnitLair, models.GeneralUnitLair),
		research(models.UpgradeMetabolicBoostZerglingSpeed, ""),
		produce(models.GeneralUnitMutalisk, models.GeneralUnitMutalisk),
	},
}

// Timing is when a player reached a milestone, and which half of a split progamer range applies.
type Timing struct {
	Second  int
	Reached bool
	Variant string
}

// Matchup is the player's race letter, "v", and the opponent's, for a 1v1 between two known races.
func Matchup(r *library.Replay, ordinal uint8) (string, uint8, bool) {
	var players []uint8
	for i := range r.Players {
		p := &r.Players[i]
		if p.IsHuman() && !p.IsObserver() {
			players = append(players, uint8(i))
		}
	}
	if len(players) != 2 || library.Strings.Name(r.TeamFormat) != "1v1" {
		return "", 0, false
	}
	opp := players[0]
	if opp == ordinal {
		opp = players[1]
	} else if players[1] != ordinal {
		return "", 0, false
	}
	mine, theirs := raceLetter(r.Players[ordinal].Race), raceLetter(r.Players[opp].Race)
	if mine == "" || theirs == "" {
		return "", 0, false
	}
	return mine + "v" + theirs, opp, true
}

func raceLetter(race library.Race) string {
	switch race {
	case library.RaceProtoss:
		return "P"
	case library.RaceTerran:
		return "T"
	case library.RaceZerg:
		return "Z"
	}
	return ""
}

// Measure times every milestone of the player's matchup.
func Measure(r *library.Replay, ordinal uint8, matchup string) map[string]Timing {
	return MeasureDefs(r, ordinal, ByMatchup[matchup])
}

func MeasureDefs(r *library.Replay, ordinal uint8, defs []Milestone) map[string]Timing {
	return MeasureBases(r, ordinal, defs, ExpansionSeconds(r, ordinal))
}

// MeasureBases times the milestones with the expansions given, in order, in place of the replay's own.
func MeasureBases(r *library.Replay, ordinal uint8, defs []Milestone, bases []int) map[string]Timing {
	return MeasureSeen(r, ordinal, defs, bases, FirstSeconds(r, ordinal))
}

// MeasureSeen times the milestones with the expansions and first timings given in place of the replay's own.
func MeasureSeen(r *library.Replay, ordinal uint8, defs []Milestone, bases []int, firsts map[string]int) map[string]Timing {
	if len(defs) == 0 {
		return nil
	}
	var hatcheries []int
	if slices.ContainsFunc(defs, func(m Milestone) bool { return m.Kind == KindHatchery }) {
		hatcheries = HatcherySeconds(r, ordinal)
	}
	out := make(map[string]Timing, len(defs))
	for _, m := range defs {
		t := Timing{}
		switch m.Kind {
		case KindBase:
			if len(bases) >= m.Nth {
				t = Timing{Second: bases[m.Nth-1], Reached: true}
			}
		case KindHatchery:
			if len(hatcheries) >= m.Nth {
				t = Timing{Second: hatcheries[m.Nth-1], Reached: true}
			}
		default:
			if sec, ok := firsts[m.Subject]; ok {
				t = Timing{Second: sec, Reached: true}
			}
		}
		if len(m.Before) > 0 && t.Reached {
			t.Variant = VariantAfter
			for _, b := range m.Before {
				if sec, ok := firsts[b]; ok && sec < t.Second {
					t.Variant = VariantBefore
				}
			}
		}
		out[m.Key] = t
	}
	return out
}

func FirstSeconds(r *library.Replay, ordinal uint8) map[string]int {
	out := map[string]int{}
	prod := &r.Prod
	for i := 0; i < prod.Len(); i++ {
		if prod.Player[i] != ordinal {
			continue
		}
		switch prod.Kind[i] {
		case library.ProdTrain, library.ProdUnitMorph, library.ProdBuildingMorph, library.ProdBuild, library.ProdTech, library.ProdUpgrade:
		default:
			continue
		}
		name := prod.SubjectName(i)
		if _, seen := out[name]; !seen && name != "" {
			out[name] = int(prod.Sec[i])
		}
	}
	return out
}

func ExpansionSeconds(r *library.Replay, ordinal uint8) []int {
	expansion, ok := library.EventTypes.Lookup("expansion")
	if !ok {
		return nil
	}
	var out []int
	for i := range r.Events {
		e := &r.Events[i]
		if e.Type == expansion && e.Source == ordinal {
			out = append(out, int(e.Sec))
		}
	}
	return out
}

// OpponentTiming is when the opponent reached the subject a milestone is paired with.
func OpponentTiming(r *library.Replay, opp uint8, m Milestone) (int, bool) {
	return OpponentTimingBases(r, opp, m, ExpansionSeconds(r, opp))
}

// OpponentTimingBases is OpponentTiming with the opponent's expansions given, in order.
func OpponentTimingBases(r *library.Replay, opp uint8, m Milestone, bases []int) (int, bool) {
	if m.Opp == "" {
		return 0, false
	}
	if nth, ok := expansionNth(m.Opp); ok {
		if len(bases) >= nth {
			return bases[nth-1], true
		}
		return 0, false
	}
	sec, ok := FirstSeconds(r, opp)[m.Opp]
	return sec, ok
}
