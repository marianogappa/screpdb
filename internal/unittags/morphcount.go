package unittags

import (
	"github.com/icza/screp/rep"
	"github.com/icza/screp/rep/repcmd"
)

// MorphSelection describes one Zerg larva-morph command.
//
// Tags is the selection when the command fired. A single Brood War larva-morph
// command morphs every selected larva at once (select three larvae, press Drone
// → one command, three Drones), but screp records it as one command carrying
// one unit type, so counting commands undercounts supply. The selection is the
// *intended* multiplicity; the early-game filter caps it by the larva and
// minerals actually available.
//
// ProvenDrones counts the selected tags that provably became Drones and whose
// last Drone morph selection is this command: a larva keeps its tag through
// the egg, so a tag that later builds a structure, or is box-selected together
// with such a worker, was a Drone, and it had morphed by the last Drone morph
// that selected it. Summed over the commands so far, it is a floor on the
// Drones morphed so far that the economy sim cannot argue with.
//
// Eligible is how many of the selected tags could have morphed here: a tag that
// is later morphed as the only unit selected was still a larva then, since the
// morph buttons only show for larvae.
//
// CancelledEggs counts the Overlord eggs of this morph that were cancelled:
// the egg keeps the larva's tag, so a Cancel Morph issued while that tag was
// selected, before the Overlord could hatch, undid it. Cancelled marks that
// Cancel Morph command, which cancels one egg.
type MorphSelection struct {
	Tags          []uint16
	Eligible      int
	ProvenDrones  int
	CancelledEggs int
	Cancelled     bool
}

// provenDroneHorizonFrames bounds the selections used as Drone proof. BW
// recycles the tags of dead units, and early-game deaths are rare, so proof
// gathered in the opening cannot point at a recycled tag.
const provenDroneHorizonFrames = 24 * 300

// doubleTapFrames is how close a repeated morph of the same selection must be
// to be a double-tapped key rather than a second order.
const doubleTapFrames = 12

const overlordMorphFrames = 600

// MorphSelections returns a MorphSelection for every larva-morph command,
// keyed by the command's index into r.Commands.Cmds.
//
// Selection is tracked exactly as Analyze does: direct Select/SelectAdd/
// SelectRemove plus hotkey assign/select/add.
func MorphSelections(r *rep.Replay) map[int]MorphSelection {
	out := map[int]MorphSelection{}
	if r == nil || r.Commands == nil {
		return out
	}
	type playerState struct {
		cur         []uint16
		groups      map[byte][]uint16
		droneMorphs []int
		larvaMorphs []int
		lastMorph   struct {
			frame int
			unit  string
			tags  []uint16
		}
		builders     map[uint16]bool
		notDrone     map[uint16]bool
		boxSelection [][]uint16
		overlordEggs map[uint16]overlordEgg
	}
	states := map[byte]*playerState{}
	get := func(pid byte) *playerState {
		if states[pid] == nil {
			states[pid] = &playerState{groups: map[byte][]uint16{}, builders: map[uint16]bool{}, notDrone: map[uint16]bool{}, overlordEggs: map[uint16]overlordEgg{}}
		}
		return states[pid]
	}
	for i, c := range r.Commands.Cmds {
		b := c.BaseCmd()
		if b == nil || b.Type == nil {
			continue
		}
		s := get(b.PlayerID)
		selectionChanged := false
		switch b.Type.ID {
		case repcmd.TypeIDSelect, repcmd.TypeIDSelect121:
			if sc, ok := c.(*repcmd.SelectCmd); ok {
				s.cur = tagsOf(sc.UnitTags)
				selectionChanged = true
			}
		case repcmd.TypeIDSelectAdd, repcmd.TypeIDSelectAdd121:
			if sc, ok := c.(*repcmd.SelectCmd); ok {
				s.cur = unionTags(s.cur, tagsOf(sc.UnitTags))
				selectionChanged = true
			}
		case repcmd.TypeIDSelectRemove, repcmd.TypeIDSelectRemove121:
			if sc, ok := c.(*repcmd.SelectCmd); ok {
				s.cur = removeTags(s.cur, tagsOf(sc.UnitTags))
				selectionChanged = true
			}
		case repcmd.TypeIDHotkey:
			if hc, ok := c.(*repcmd.HotkeyCmd); ok && hc.HotkeyType != nil {
				switch hc.HotkeyType.Name {
				case "Assign":
					s.groups[hc.Group] = append([]uint16(nil), s.cur...)
				case "Select":
					s.cur = append([]uint16(nil), s.groups[hc.Group]...)
					selectionChanged = true
				case "Add":
					s.groups[hc.Group] = unionTags(s.groups[hc.Group], s.cur)
				}
			}
		case repcmd.TypeIDBuild:
			if len(s.cur) == 1 && b.Frame <= provenDroneHorizonFrames {
				s.builders[s.cur[0]] = true
			}
		case repcmd.TypeIDUnitMorph:
			tc, ok := c.(*repcmd.TrainCmd)
			if !ok || tc.Unit == nil || !larvaMorphUnits[tc.Unit.Name] || len(s.cur) == 0 {
				continue
			}
			out[i] = MorphSelection{Tags: append([]uint16(nil), s.cur...)}
			doubleTap := s.lastMorph.unit == tc.Unit.Name && int(b.Frame)-s.lastMorph.frame <= doubleTapFrames && sameTags(s.lastMorph.tags, s.cur)
			s.lastMorph.frame, s.lastMorph.unit, s.lastMorph.tags = int(b.Frame), tc.Unit.Name, out[i].Tags
			if !doubleTap && b.Frame <= provenDroneHorizonFrames {
				s.larvaMorphs = append(s.larvaMorphs, i)
			}
			if tc.Unit.Name == "Overlord" {
				for _, t := range s.cur {
					s.overlordEggs[t] = overlordEgg{cmd: i, frame: int(b.Frame)}
				}
			}
			if tc.Unit.Name == "Drone" {
				if !doubleTap {
					s.droneMorphs = append(s.droneMorphs, i)
				}
			} else {
				for _, t := range s.cur {
					s.notDrone[t] = true
				}
			}
		}
		if b.Type.ID == repcmd.TypeIDCancelMorph {
			for _, t := range s.cur {
				egg, ok := s.overlordEggs[t]
				if !ok {
					continue
				}
				delete(s.overlordEggs, t)
				if int(b.Frame)-egg.frame > overlordMorphFrames {
					continue
				}
				m := out[egg.cmd]
				m.CancelledEggs++
				out[egg.cmd] = m
				out[i] = MorphSelection{Tags: []uint16{t}, Cancelled: true}
				break
			}
		}
		if selectionChanged && len(s.cur) >= 2 && b.Frame <= provenDroneHorizonFrames {
			s.boxSelection = append(s.boxSelection, append([]uint16(nil), s.cur...))
		}
	}
	for _, s := range states {
		soloLater := map[uint16]bool{}
		for j := len(s.larvaMorphs) - 1; j >= 0; j-- {
			m := out[s.larvaMorphs[j]]
			for _, t := range m.Tags {
				if !soloLater[t] {
					m.Eligible++
				}
			}
			m.Eligible = max(m.Eligible, 1)
			out[s.larvaMorphs[j]] = m
			if len(m.Tags) == 1 {
				soloLater[m.Tags[0]] = true
			}
		}
		proven := provenDrones(s.builders, s.notDrone, s.boxSelection)
		attributed := map[uint16]bool{}
		for j := len(s.droneMorphs) - 1; j >= 0; j-- {
			m := out[s.droneMorphs[j]]
			for _, t := range m.Tags {
				if proven[t] && !attributed[t] {
					attributed[t] = true
					m.ProvenDrones++
				}
			}
			out[s.droneMorphs[j]] = m
		}
	}
	return out
}

type overlordEgg struct {
	cmd, frame int
}

// provenDrones spreads Drone proof from builders through every multi-unit
// selection that contains a proven Drone. Tags ever selected for a non-Drone
// larva morph are excluded, since an Overlord can share a box with Drones.
func provenDrones(builders, notDrone map[uint16]bool, selections [][]uint16) map[uint16]bool {
	proven := map[uint16]bool{}
	for t := range builders {
		if !notDrone[t] {
			proven[t] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, sel := range selections {
			hit := false
			for _, t := range sel {
				if proven[t] {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
			for _, t := range sel {
				if !proven[t] && !notDrone[t] {
					proven[t] = true
					changed = true
				}
			}
		}
	}
	return proven
}

func sameTags(a, b []uint16) bool {
	if len(a) != len(b) {
		return false
	}
	in := make(map[uint16]bool, len(a))
	for _, t := range a {
		in[t] = true
	}
	for _, t := range b {
		if !in[t] {
			return false
		}
	}
	return true
}

// MorphSelectionSizes is the selection size of every larva-morph command.
func MorphSelectionSizes(r *rep.Replay) map[int]int {
	out := map[int]int{}
	for i, m := range MorphSelections(r) {
		out[i] = len(m.Tags)
	}
	return out
}
