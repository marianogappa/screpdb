// Package prodstyle reads how a player keeps producing army in the late game: from production hotkeys, or by
// clicking buildings, and what happens to the production hotkeys once they stop being pressed.
//
// The styles and thresholds come from a study of 3,448 ladder games of advanced players and progamers
// (MMR 1800+, 18+ minutes): every pro of a race shows one style in most of their games, and it holds when their
// games are split in two at random.
package prodstyle

import (
	"slices"
	"sort"

	"github.com/icza/screp/rep/repcmd"
)

// Style is a player's late-game production habit.
type Style uint8

const (
	Unknown Style = iota
	// KeysAllGame keeps producing from production hotkeys after 14:00.
	KeysAllGame
	// KeyThenClick presses a production hotkey, then clicks the buildings around it.
	KeyThenClick
	// KeysToArmy reassigns production hotkeys to army groups and clicks the buildings.
	KeysToArmy
	// KeysLeftBehind stops pressing production hotkeys but leaves them assigned.
	KeysLeftBehind
	// KeysPlusClicks keeps producing from hotkeys and clicks the buildings that did not fit on one.
	KeysPlusClicks
	// NoSystem holds production hotkeys but has no habit that dominates.
	NoSystem
	// NoProductionKeys holds no production hotkey by 12:00 and clicks its buildings.
	NoProductionKeys
)

var names = [...]string{"", "keys_all_game", "key_then_click", "keys_to_army", "keys_left_behind", "keys_plus_clicks", "no_system", "no_production_keys"}

// String is the style's stable key, used in data files and translations.
func (s Style) String() string {
	if int(s) < len(names) {
		return names[s]
	}
	return ""
}

// Parse is String's inverse; unknown keys are Unknown.
func Parse(key string) Style {
	for i, n := range names {
		if n == key && i > 0 {
			return Style(i)
		}
	}
	return Unknown
}

const (
	framesPerSec   = 1000.0 / 42
	doubleTapFrame = 8
	// sweepGapFrames is the longest pause between two clicked trains of one sweep, about 2 seconds.
	sweepGapFrames = 48
	sweepMinBuilds = 3
	// lateSecond is where the late game starts; keyFateSecond is when production hotkeys are looked at.
	lateSecond    = 14 * 60
	keyFateSecond = 12 * 60
	// A game shorter than MinSeconds, or with too little army production either side of 14:00, says nothing.
	MinSeconds   = 18 * 60
	minEarlyArmy = 15
	minLateArmy  = 20
	// anchorGapSeconds is how soon before a sweep a production hotkey press must come to count as its start.
	anchorGapSeconds = 2
)

// Game is one player's late-game production habits in one game; Classify pools several.
type Game struct {
	Eligible bool
	Seconds  int
	// EarlyArmy counts army trains from 2:00 to 14:00.
	EarlyArmy int
	// LateArmy counts army trains after 14:00; LateKeyArmy those from a hotkey-selected building.
	LateArmy, LateKeyArmy int
	// KeyFates counts what became of the production hotkeys held at 12:00.
	KeyFates [fateCount]int
	// Sweeps counts click sweeps over 3+ buildings after 14:00; AnchoredSweeps those started from a production
	// hotkey press.
	Sweeps, AnchoredSweeps int
}

type fate uint8

const (
	fateProducing fate = iota
	fateArmy
	fateMoved
	fatePressed
	fateUntouched
	fateCount
)

// EligibleAt reports whether the game says enough about the late game when games from minSeconds count.
func (g Game) EligibleAt(minSeconds int) bool {
	return g.Seconds >= minSeconds && g.EarlyArmy >= minEarlyArmy && g.LateArmy >= minLateArmy
}

// Style is the game's own style, or Unknown when it is not eligible.
func (g Game) Style() Style {
	if !g.Eligible {
		return Unknown
	}
	return Classify([]Game{g})
}

// Classify pools the eligible games into one style, or Unknown when none is eligible.
func Classify(games []Game) Style {
	var pooled Game
	for _, g := range games {
		if !g.Eligible {
			continue
		}
		pooled.Eligible = true
		pooled.LateArmy += g.LateArmy
		pooled.LateKeyArmy += g.LateKeyArmy
		pooled.Sweeps += g.Sweeps
		pooled.AnchoredSweeps += g.AnchoredSweeps
		for i := range g.KeyFates {
			pooled.KeyFates[i] += g.KeyFates[i]
		}
	}
	if !pooled.Eligible {
		return Unknown
	}
	keys := 0
	for _, n := range pooled.KeyFates {
		keys += n
	}
	share := func(n, of int) float64 { return float64(n) / float64(max(of, 1)) }
	fates := func(f ...fate) float64 {
		n := 0
		for _, x := range f {
			n += pooled.KeyFates[x]
		}
		return share(n, keys)
	}
	switch {
	case share(pooled.LateKeyArmy, pooled.LateArmy) >= 0.35:
		return KeysAllGame
	case share(pooled.AnchoredSweeps, pooled.Sweeps) >= 0.6:
		return KeyThenClick
	case keys == 0:
		return NoProductionKeys
	case fates(fateUntouched, fatePressed) >= 0.4:
		return KeysLeftBehind
	case fates(fateArmy) >= 0.45:
		return KeysToArmy
	case fates(fateProducing) >= 0.5:
		return KeysPlusClicks
	}
	return NoSystem
}

type origin uint8

const (
	originOther origin = iota
	originKey
	originClick
)

type group struct {
	key        byte
	start, end int32
	tags       []uint16
	kind       byte
}

type press struct {
	frame int32
	group int
	prod  bool
}

type train struct {
	frame        int32
	tag          uint16
	army         bool
	origin       origin
	lastPress    int32
	lastPressGrp int
}

type evidence struct {
	frame int32
	class byte
}

// Analyze reads one player's commands; race is "T", "P" or "Z".
func Analyze(cmds []repcmd.Cmd, race string, endFrame int32) Game {
	a := analyzer{zerg: race == "Z", endFrame: endFrame, current: map[byte]int{}, ev: map[uint16][]evidence{},
		lastSelect: map[byte]int32{}, lastPress: -1e9, lastPressGrp: -1, pending: -1}
	for _, c := range cmds {
		a.step(c)
	}
	return a.finish()
}

type analyzer struct {
	zerg     bool
	endFrame int32

	sel        []uint16
	selOrigin  origin
	selGroup   byte
	current    map[byte]int
	groups     []group
	presses    []press
	trains     []train
	ev         map[uint16][]evidence
	lastSelect map[byte]int32

	lastPress    int32
	lastPressGrp int
	pending      int

	// A Zerg taps a Hatchery, selects its larvae and morphs them: the morph is that Hatchery's production,
	// selected the way the Hatchery was.
	larvaSel     bool
	hatch        uint16
	hatchOrigin  origin
	morphs       []train
	morphClasses []byte
}

func (a *analyzer) settle(prod bool) {
	if a.pending >= 0 {
		a.presses[a.pending].prod = prod
		a.pending = -1
	}
}

func (a *analyzer) step(c repcmd.Cmd) {
	b := c.BaseCmd()
	if b == nil || b.Type == nil {
		return
	}
	f := int32(b.Frame)
	switch b.Type.ID {
	case repcmd.TypeIDSelect, repcmd.TypeIDSelect121, repcmd.TypeIDSelectAdd, repcmd.TypeIDSelectAdd121,
		repcmd.TypeIDSelectRemove, repcmd.TypeIDSelectRemove121:
		sc, ok := c.(*repcmd.SelectCmd)
		if !ok {
			return
		}
		tags := make([]uint16, 0, len(sc.UnitTags))
		for _, t := range sc.UnitTags {
			tags = append(tags, uint16(t))
		}
		a.larvaSel = false
		switch b.Type.ID {
		case repcmd.TypeIDSelect, repcmd.TypeIDSelect121:
			if a.zerg && len(a.sel) == 1 && len(tags) > 0 {
				a.hatch, a.hatchOrigin, a.larvaSel = a.sel[0], a.selOrigin, true
			}
			a.sel = tags
		case repcmd.TypeIDSelectAdd, repcmd.TypeIDSelectAdd121:
			a.sel = union(a.sel, tags)
		default:
			a.sel = without(a.sel, tags)
		}
		a.selOrigin = originClick
		if !a.larvaSel {
			a.settle(false)
		}
		return
	case repcmd.TypeIDHotkey:
		a.larvaSel = false
		a.hotkey(c, f)
		return
	}
	if t, ok := c.(*repcmd.TrainCmd); ok && a.zerg && a.larvaSel && b.Type.ID == repcmd.TypeIDUnitMorph && t.Unit != nil && LarvaMorph[t.Unit.ID] {
		army := !worker[t.Unit.ID]
		class := byte('P')
		if !army {
			class = 'H'
		}
		a.morphs = append(a.morphs, train{frame: f, tag: a.hatch, army: army, origin: a.hatchOrigin, lastPress: a.lastPress, lastPressGrp: a.lastPressGrp})
		a.morphClasses = append(a.morphClasses, class)
		a.settle(true)
		return
	}
	prod, class := productionCmd(c)
	army := armyCmd(c)
	if prod && len(a.sel) == 1 {
		a.ev[a.sel[0]] = append(a.ev[a.sel[0]], evidence{f, class})
	}
	if army {
		for _, t := range a.sel {
			a.ev[t] = append(a.ev[t], evidence{f, 'U'})
		}
	}
	if prod || army {
		a.settle(prod)
	}
	if t, ok := c.(*repcmd.TrainCmd); ok && b.Type.ID == repcmd.TypeIDTrain && t.Unit != nil && len(a.sel) == 1 {
		a.trains = append(a.trains, train{frame: f, tag: a.sel[0], army: !worker[t.Unit.ID], origin: a.selOrigin, lastPress: a.lastPress, lastPressGrp: a.lastPressGrp})
	}
}

func (a *analyzer) hotkey(c repcmd.Cmd, f int32) {
	h, ok := c.(*repcmd.HotkeyCmd)
	if !ok || h.HotkeyType == nil || h.Group > 9 {
		return
	}
	switch h.HotkeyType.ID {
	case repcmd.HotkeyTypeIDAssign, repcmd.HotkeyTypeIDAdd:
		tags := append([]uint16(nil), a.sel...)
		gi, held := a.current[h.Group]
		if held {
			if h.HotkeyType.ID == repcmd.HotkeyTypeIDAdd {
				tags = union(a.groups[gi].tags, a.sel)
			}
			a.groups[gi].end = f
		}
		a.groups = append(a.groups, group{key: h.Group, start: f, end: a.endFrame, tags: tags})
		a.current[h.Group] = len(a.groups) - 1
	case repcmd.HotkeyTypeIDSelect:
		gi, held := a.current[h.Group]
		if !held {
			return
		}
		doubleTap := f-a.lastSelect[h.Group] <= doubleTapFrame && a.selOrigin == originKey && a.selGroup == h.Group
		a.lastSelect[h.Group] = f
		a.sel = append([]uint16(nil), a.groups[gi].tags...)
		if doubleTap {
			return
		}
		a.settle(false)
		a.presses = append(a.presses, press{frame: f, group: gi})
		a.lastPress, a.lastPressGrp = f, gi
		a.pending = len(a.presses) - 1
		a.selOrigin, a.selGroup = originKey, h.Group
	}
}

func (a *analyzer) finish() Game {
	a.settle(false)
	if a.zerg {
		perHatch := map[uint16]int{}
		for _, m := range a.morphs {
			perHatch[m.tag]++
		}
		for i, m := range a.morphs {
			// A tag tapped fewer than three times before larva morphs is more likely a unit than a Hatchery.
			if perHatch[m.tag] < 3 {
				continue
			}
			a.trains = append(a.trains, m)
			a.ev[m.tag] = append(a.ev[m.tag], evidence{m.frame, a.morphClasses[i]})
		}
		for t := range a.ev {
			sort.Slice(a.ev[t], func(i, j int) bool { return a.ev[t][i].frame < a.ev[t][j].frame })
		}
		sort.SliceStable(a.trains, func(i, j int) bool { return a.trains[i].frame < a.trains[j].frame })
	}
	for i := range a.groups {
		a.groups[i].kind = kindOf(a.groups[i], a.ev[firstTag(a.groups[i].tags)])
	}

	seconds := toSec(a.endFrame)
	g := Game{Seconds: seconds}
	for _, t := range a.trains {
		if !t.army {
			continue
		}
		switch s := toSec(t.frame); {
		case s >= lateSecond:
			g.LateArmy++
			if t.origin == originKey {
				g.LateKeyArmy++
			}
		case s >= 2*60:
			g.EarlyArmy++
		}
	}
	g.Eligible = g.EligibleAt(MinSeconds)
	g.KeyFates = a.keyFates(seconds)
	a.sweeps(&g)
	return g
}

func (a *analyzer) keyFates(seconds int) (out [fateCount]int) {
	production := func(kind byte) bool { return kind == 'P' || a.zerg && kind == 'H' }
	byKey := map[byte][]int{}
	for i, gr := range a.groups {
		byKey[gr.key] = append(byKey[gr.key], i)
	}
	pressed := make([]struct{ any, prod bool }, len(a.groups))
	for _, p := range a.presses {
		if toSec(p.frame)/60 >= lateSecond/60 {
			pressed[p.group].any = true
			pressed[p.group].prod = pressed[p.group].prod || p.prod
		}
	}
	for _, list := range byKey {
		held := -1
		for _, i := range list {
			s, e := toSec(a.groups[i].start), toSec(a.groups[i].end)
			if s <= keyFateSecond && (keyFateSecond < e || e >= seconds-2) {
				held = i
			}
		}
		if held < 0 || !production(a.groups[held].kind) {
			continue
		}
		next := byte(0)
		heldEnd := toSec(a.groups[held].end)
		for _, i := range list {
			if toSec(a.groups[i].start) >= heldEnd && a.groups[i].kind != '?' {
				next = a.groups[i].kind
				break
			}
		}
		switch {
		case next == 'U':
			out[fateArmy]++
		case next != 0:
			out[fateMoved]++
		case pressed[held].prod:
			out[fateProducing]++
		case pressed[held].any:
			out[fatePressed]++
		default:
			out[fateUntouched]++
		}
	}
	return out
}

func (a *analyzer) sweeps(g *Game) {
	var run []train
	flush := func() {
		distinct := map[uint16]bool{}
		for _, t := range run {
			distinct[t.tag] = true
		}
		if len(distinct) >= sweepMinBuilds && toSec(run[0].frame) >= lateSecond {
			g.Sweeps++
			first := run[0]
			if first.lastPressGrp >= 0 && toSec(first.frame-first.lastPress) <= anchorGapSeconds {
				switch a.groups[first.lastPressGrp].kind {
				case 'H', 'P', 'T', 'B':
					g.AnchoredSweeps++
				}
			}
		}
		run = run[:0]
	}
	for _, t := range a.trains {
		if !t.army {
			continue
		}
		if t.origin != originClick || len(run) > 0 && t.frame-run[len(run)-1].frame > sweepGapFrames {
			flush()
		}
		if t.origin == originClick {
			run = append(run, t)
		}
	}
	flush()
}

func toSec(frame int32) int { return int(float64(frame) / framesPerSec) }

func firstTag(tags []uint16) uint16 {
	if len(tags) != 1 {
		return 0
	}
	return tags[0]
}

// kindOf names what a hotkey held: a hall or worker producer (H), production (P), tech (T), another building
// (B), units (U), or nothing provable (?). A building is only ever selected alone, so a group of several is units.
func kindOf(g group, es []evidence) byte {
	switch len(g.tags) {
	case 0:
		return '?'
	case 1:
	default:
		return 'U'
	}
	lo := sort.Search(len(es), func(i int) bool { return es[i].frame >= g.start })
	n := map[byte]int{}
	for _, x := range es[lo:] {
		if x.frame > g.end {
			break
		}
		n[x.class]++
	}
	buildings := n['H'] + n['P'] + n['T'] + n['B']
	switch {
	case buildings == 0 && n['U'] == 0:
		return '?'
	case n['U'] > buildings:
		return 'U'
	}
	best, most := byte('B'), 0
	for _, c := range []byte{'H', 'P', 'T'} {
		if n[c] > most {
			best, most = c, n[c]
		}
	}
	return best
}

// worker are the SCV, Probe, Drone and Overlord unit IDs: production that is not army.
var worker = map[uint16]bool{0x07: true, 0x40: true, 0x29: true, 0x2A: true}

// LarvaMorph are the units a larva morphs into.
var LarvaMorph = map[uint16]bool{0x29: true, 0x25: true, 0x26: true, 0x2B: true, 0x2A: true, 0x2E: true, 0x27: true,
	0x2D: true, 0x2F: true, 0x32: true}

var addonClass = map[uint16]byte{0x6B: 'H', 0x6C: 'H', 0x78: 'P', 0x73: 'P', 0x75: 'T', 0x76: 'T'}

func productionCmd(c repcmd.Cmd) (bool, byte) {
	switch c.BaseCmd().Type.ID {
	case repcmd.TypeIDTrain:
		if t, ok := c.(*repcmd.TrainCmd); ok && t.Unit != nil && worker[t.Unit.ID] {
			return true, 'H'
		}
		return true, 'P'
	case repcmd.TypeIDTech, repcmd.TypeIDUpgrade:
		return true, 'T'
	case repcmd.TypeIDCancelTrain, repcmd.TypeIDBuildingMorph, repcmd.TypeIDLiftOff:
		return true, 'B'
	case repcmd.TypeIDBuild:
		if bc, ok := c.(*repcmd.BuildCmd); ok && bc.Unit != nil {
			if class, ok := addonClass[bc.Unit.ID]; ok {
				return true, class
			}
		}
		return false, 0
	}
	t, ok := c.(*repcmd.TargetedOrderCmd)
	return ok && t.Order != nil && (t.Order.ID == repcmd.OrderIDRallyPointUnit || t.Order.ID == repcmd.OrderIDRallyPointTile), 'B'
}

func armyCmd(c repcmd.Cmd) bool {
	switch c.BaseCmd().Type.ID {
	case repcmd.TypeIDTargetedOrder, repcmd.TypeIDTargetedOrder121:
		t, ok := c.(*repcmd.TargetedOrderCmd)
		return ok && t.Order != nil && t.Order.ID != repcmd.OrderIDRallyPointUnit && t.Order.ID != repcmd.OrderIDRallyPointTile
	case repcmd.TypeIDStop, repcmd.TypeIDHoldPosition, repcmd.TypeIDStim, repcmd.TypeIDSiege,
		repcmd.TypeIDUnsiege, repcmd.TypeIDBurrow, repcmd.TypeIDUnburrow, repcmd.TypeIDCloack, repcmd.TypeIDDecloack,
		repcmd.TypeIDUnload, repcmd.TypeIDUnload121, repcmd.TypeIDUnloadAll, repcmd.TypeIDMergeArchon,
		repcmd.TypeIDMergeDarkArchon, repcmd.TypeIDCarrierStop, repcmd.TypeIDReaverStop, repcmd.TypeIDTrainFighter:
		return true
	}
	return false
}

func union(a, b []uint16) []uint16 {
	out := append([]uint16(nil), a...)
	for _, t := range b {
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func without(a, b []uint16) []uint16 {
	var out []uint16
	for _, t := range a {
		if !slices.Contains(b, t) {
			out = append(out, t)
		}
	}
	return out
}
