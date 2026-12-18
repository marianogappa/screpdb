package milestones

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/patterns/markers"
)

const Fourth = "fourth"

// openers.json lists, for each matchup and opening build order, the moments after the opening that tell
// that build's story, each with the opponent's counter, detection or mirror moment beside it. A key of
// "base:N" is the Nth town hall, the main counting as the first.
//
//go:embed data/openers.json
var openersJSON []byte

type openerRow struct {
	Key string `json:"key"`
	Opp string `json:"opp,omitempty"`
}

var (
	openersOnce sync.Once
	openers     map[string]map[string][]Milestone
)

func byOpener() map[string]map[string][]Milestone {
	openersOnce.Do(func() {
		var raw map[string]map[string][]openerRow
		if err := json.Unmarshal(openersJSON, &raw); err != nil {
			panic(err)
		}
		openers = map[string]map[string][]Milestone{}
		for matchup, byBO := range raw {
			openers[matchup] = map[string][]Milestone{}
			for bo, rows := range byBO {
				defs := make([]Milestone, 0, len(rows))
				for _, row := range rows {
					defs = append(defs, openerMilestone(row))
				}
				openers[matchup][bo] = defs
			}
		}
	})
	return openers
}

func openerMilestone(row openerRow) Milestone {
	opp := row.Opp
	if nth, ok := townHallNth(opp); ok {
		opp = baseKey(nth)
	}
	if nth, ok := townHallNth(row.Key); ok {
		return Milestone{Key: baseKey(nth), Kind: KindBase, Nth: nth - 1, Opp: opp}
	}
	kind := KindProduce
	if IsResearch(row.Key) {
		kind = KindResearch
	}
	return Milestone{Key: row.Key, Kind: kind, Subject: row.Key, Opp: opp}
}

func townHallNth(key string) (int, bool) {
	n, ok := strings.CutPrefix(key, "base:")
	if !ok {
		return 0, false
	}
	nth, err := strconv.Atoi(n)
	return nth, err == nil && nth >= 2
}

func baseKey(townHalls int) string {
	switch townHalls {
	case 2:
		return Natural
	case 3:
		return Third
	}
	return Fourth
}

func expansionNth(key string) (int, bool) {
	switch key {
	case Natural:
		return 1, true
	case Third:
		return 2, true
	case Fourth:
		return 3, true
	}
	return 0, false
}

func IsBase(key string) bool {
	_, ok := expansionNth(key)
	return ok
}

func IsResearch(subject string) bool {
	if _, ok := models.LookupTech(subject); ok {
		return true
	}
	_, ok := models.LookupUpgrade(subject)
	return ok
}

// Opener is the feature key of the opening build order the player was detected playing, or "". A build named
// by supply is timed with the broad one it refines.
func Opener(r *library.Replay, ordinal uint8) string {
	for i := range r.Markers {
		m := &r.Markers[i]
		if m.Player != ordinal {
			continue
		}
		if marker := markers.ByFeatureKey(library.Features.Name(m.Feature)); marker != nil && marker.Kind == markers.KindInitialBuildOrder {
			return marker.Family()
		}
	}
	return ""
}

// branchBuildings are the tech buildings an opener splits on: a 9 Overpool that goes Spire and one that
// goes Hydralisk Den are timed against different progamer games.
var branchBuildings = map[byte][]string{
	'Z': {"Spire", "Hydralisk Den"},
	'T': {"Starport", "Armory"},
	'P': {"Stargate", "Citadel of Adun", "Robotics Facility"},
}

const branchSep = "@"

// earlyBranch splits an opener whose progamer games come at two speeds: by the time its subject goes down.
type earlyBranch struct {
	subject string
	before  int
}

const EarlyGateway = "early Gateway"

// earlyBranches are named by what tells them apart. A PvP Gate Expand with its Gateway down by 1:05 takes
// its Nexus about a minute sooner and its gas after the Cybernetics Core, so the two share no timings.
var earlyBranches = map[string]map[string]earlyBranch{
	"bo_gate_expand": {EarlyGateway: {subject: "Gateway", before: 65}},
}

// Branch is the first of its race's branch buildings the player made, or "".
func Branch(r *library.Replay, ordinal uint8, matchup string) string {
	firsts := FirstSeconds(r, ordinal)
	branch, at := "", 0
	for _, building := range branchBuildings[matchup[0]] {
		if sec, ok := firsts[building]; ok && (branch == "" || sec < at) {
			branch, at = building, sec
		}
	}
	return branch
}

// Line is the key of the opener milestones a game is timed on: its opener's branch when that has its own
// milestones, else its opener, else "" when the opener has none.
func Line(r *library.Replay, ordinal uint8, matchup string) string {
	opener := Opener(r, ordinal)
	lines := byOpener()[matchup]
	if _, ok := lines[opener]; !ok {
		return ""
	}
	for name, b := range earlyBranches[opener] {
		if sec, ok := FirstSeconds(r, ordinal)[b.subject]; ok && sec < b.before {
			if _, ok := lines[opener+branchSep+name]; ok {
				return opener + branchSep + name
			}
		}
	}
	if branch := Branch(r, ordinal, matchup); branch != "" {
		if _, ok := lines[opener+branchSep+branch]; ok {
			return opener + branchSep + branch
		}
	}
	return opener
}

// For is what a player's game is timed on: their opener line's milestones when it has them, else the
// matchup's. The line is returned only when its milestones are used.
func For(r *library.Replay, ordinal uint8, matchup string) ([]Milestone, string) {
	if line := Line(r, ordinal, matchup); line != "" {
		return byOpener()[matchup][line], line
	}
	return ByMatchup[matchup], ""
}

func ForOpener(matchup, line string) []Milestone {
	return byOpener()[matchup][line]
}
