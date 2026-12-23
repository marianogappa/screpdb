package engine

import (
	"io"
	"log"
	"slices"

	"github.com/icza/screp/rep"
	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/rep/repcore"
	"github.com/icza/screp/repparser"
	openbw "github.com/marianogappa/openbw-go"
)

// LookKind is what a player's command tells about where their screen was.
type LookKind uint8

const (
	// LookSelect is a click or a box around units: they were on the player's screen.
	LookSelect LookKind = 1
	// LookTarget is an order at a point, which may have been given on the minimap.
	LookTarget LookKind = 2
	// LookBuild is a building placed: the spot was on the player's screen.
	LookBuild LookKind = 3
	// LookRecall is a hotkey group recalled; recalled twice in a row it moves the player's screen to it.
	LookRecall LookKind = 4
	// LookOrder is an order with no point (train, stop, siege, burrow) to the units selected.
	LookOrder LookKind = 5
)

// NoPoint marks a Look's selection point as unknown: no unit selected is alive.
const NoPoint = -1

// Look is one command of a player and where it happened on the map, in map pixels: the point it names, or
// where the units it selects or acts on are. SX and SY are where the selected units are when X and Y are a
// target; NoPoint when not known.
type Look struct {
	Frame  int32
	Owner  int8
	Kind   LookKind
	Group  uint8
	X, Y   int16
	SX, SY int16
}

const tilePixels = 32

// lookTracker follows each player's selection and hotkey groups through the replay's commands, by unit tag,
// so a command in the clip can be placed where its units are.
type lookTracker struct {
	cmds      []repcmd.Cmd
	next      int
	slotOf    map[byte]int8
	selection map[int8][]repcmd.UnitTag
	groups    map[int8]*[10][]repcmd.UnitTag
	scrTags   bool
	looks     []Look
}

func newLookTracker(replay []byte, info openbw.EngineInfo) *lookTracker {
	parsed, err := repparser.ParseConfig(replay, repparser.Config{Commands: true, Logger: log.New(io.Discard, "", 0)})
	if err != nil || parsed.Commands == nil {
		return nil
	}
	return &lookTracker{
		cmds:      parsed.Commands.Cmds,
		slotOf:    slotsByPlayerID(parsed),
		selection: map[int8][]repcmd.UnitTag{},
		groups:    map[int8]*[10][]repcmd.UnitTag{},
		scrTags:   info.SourceFormat == "1.21+" && info.UnitLimit > openBWUnitCapacity,
	}
}

func slotsByPlayerID(r *rep.Replay) map[byte]int8 {
	out := map[byte]int8{}
	if r.Header == nil {
		return out
	}
	for _, p := range r.Header.Players {
		out[p.ID] = int8(p.SlotID)
	}
	return out
}

// skipTo follows the commands before frame without placing them.
func (t *lookTracker) skipTo(frame int32) {
	for t.next < len(t.cmds) && int32(t.cmds[t.next].BaseCmd().Frame) < frame {
		t.follow(t.cmds[t.next])
		t.next++
	}
}

// placeAt places the commands of frame, with units where units says.
func (t *lookTracker) placeAt(frame, from int32, units func() map[repcmd.UnitTag]point) {
	var at map[repcmd.UnitTag]point
	where := func(tags []repcmd.UnitTag) (point, bool) {
		if at == nil {
			at = units()
		}
		return centroid(tags, at)
	}
	for t.next < len(t.cmds) && int32(t.cmds[t.next].BaseCmd().Frame) <= frame {
		c := t.cmds[t.next]
		t.next++
		t.follow(c)
		owner, ok := t.slotOf[c.BaseCmd().PlayerID]
		if !ok {
			continue
		}
		if l, ok := t.place(c, owner, where); ok {
			l.Frame = frame - from
			l.Owner = owner
			t.looks = append(t.looks, l)
		}
	}
}

func (t *lookTracker) place(c repcmd.Cmd, owner int8, where func([]repcmd.UnitTag) (point, bool)) (Look, bool) {
	sel := t.selection[owner]
	switch x := c.(type) {
	case *repcmd.SelectCmd:
		if x.Type == nil || (x.Type.ID != repcmd.TypeIDSelect && x.Type.ID != repcmd.TypeIDSelect121 && x.Type.ID != repcmd.TypeIDSelectAdd && x.Type.ID != repcmd.TypeIDSelectAdd121) {
			return Look{}, false
		}
		p, ok := where(x.UnitTags)
		return Look{Kind: LookSelect, X: p.x, Y: p.y, SX: NoPoint, SY: NoPoint}, ok
	case *repcmd.HotkeyCmd:
		if x.HotkeyType == nil || x.HotkeyType.ID != repcmd.HotkeyTypeIDSelect || x.Group > 9 {
			return Look{}, false
		}
		p, ok := where(sel)
		return Look{Kind: LookRecall, Group: x.Group, X: p.x, Y: p.y, SX: NoPoint, SY: NoPoint}, ok
	case *repcmd.BuildCmd:
		return Look{Kind: LookBuild, X: int16(int(x.Pos.X)*tilePixels + tilePixels), Y: int16(int(x.Pos.Y)*tilePixels + tilePixels), SX: NoPoint, SY: NoPoint}, true
	case *repcmd.RightClickCmd:
		return target(x.Pos, sel, where), true
	case *repcmd.TargetedOrderCmd:
		return target(x.Pos, sel, where), true
	case *repcmd.TrainCmd, *repcmd.QueueableCmd, *repcmd.GeneralCmd:
		if len(sel) == 0 {
			return Look{}, false
		}
		p, ok := where(sel)
		return Look{Kind: LookOrder, X: p.x, Y: p.y, SX: NoPoint, SY: NoPoint}, ok
	}
	return Look{}, false
}

func target(pos repcore.Point, sel []repcmd.UnitTag, where func([]repcmd.UnitTag) (point, bool)) Look {
	l := Look{Kind: LookTarget, X: int16(pos.X), Y: int16(pos.Y), SX: NoPoint, SY: NoPoint}
	if p, ok := where(sel); ok {
		l.SX, l.SY = p.x, p.y
	}
	return l
}

// follow keeps the player's selection and hotkey groups as the command leaves them.
func (t *lookTracker) follow(c repcmd.Cmd) {
	owner, ok := t.slotOf[c.BaseCmd().PlayerID]
	if !ok {
		return
	}
	switch x := c.(type) {
	case *repcmd.SelectCmd:
		if x.Type == nil {
			return
		}
		switch x.Type.ID {
		case repcmd.TypeIDSelect, repcmd.TypeIDSelect121:
			t.selection[owner] = slices.Clone(x.UnitTags)
		case repcmd.TypeIDSelectAdd, repcmd.TypeIDSelectAdd121:
			t.selection[owner] = union(t.selection[owner], x.UnitTags)
		case repcmd.TypeIDSelectRemove, repcmd.TypeIDSelectRemove121:
			t.selection[owner] = slices.DeleteFunc(slices.Clone(t.selection[owner]), func(tag repcmd.UnitTag) bool { return slices.Contains(x.UnitTags, tag) })
		}
	case *repcmd.HotkeyCmd:
		if x.HotkeyType == nil || x.Group > 9 {
			return
		}
		g := t.groups[owner]
		if g == nil {
			g = &[10][]repcmd.UnitTag{}
			t.groups[owner] = g
		}
		switch x.HotkeyType.ID {
		case repcmd.HotkeyTypeIDAssign:
			g[x.Group] = slices.Clone(t.selection[owner])
		case repcmd.HotkeyTypeIDAdd:
			g[x.Group] = union(g[x.Group], t.selection[owner])
		case repcmd.HotkeyTypeIDSelect:
			t.selection[owner] = slices.Clone(g[x.Group])
		}
	}
}

func union(a, b []repcmd.UnitTag) []repcmd.UnitTag {
	out := slices.Clone(a)
	for _, tag := range b {
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}

type point struct{ x, y int16 }

// centroid is the middle of the live units among tags, or of the largest share of them within a screen of
// each other: a group split across the map is looked at where most of it is.
func centroid(tags []repcmd.UnitTag, at map[repcmd.UnitTag]point) (point, bool) {
	var pts []point
	for _, tag := range tags {
		if p, ok := at[tag]; ok {
			pts = append(pts, p)
		}
	}
	if len(pts) == 0 {
		return point{}, false
	}
	const reach = 320
	best, bestN := pts[0], 0
	for _, c := range pts {
		n := 0
		for _, p := range pts {
			if abs16(p.x-c.x) <= reach && abs16(p.y-c.y) <= reach {
				n++
			}
		}
		if n > bestN {
			best, bestN = c, n
		}
	}
	var sx, sy, n int
	for _, p := range pts {
		if abs16(p.x-best.x) <= reach && abs16(p.y-best.y) <= reach {
			sx += int(p.x)
			sy += int(p.y)
			n++
		}
	}
	return point{int16(sx / n), int16(sy / n)}, true
}

func abs16(v int16) int16 {
	if v < 0 {
		return -v
	}
	return v
}

const (
	openBWUnitCapacity = 1700
	scrIndexBits       = 13
	scrGenerationLimit = 1 << (16 - scrIndexBits)
)

// tagOf is the unit tag screp reads from this replay's commands for an engine unit. A 1.21 replay with a
// 3400-unit array keeps the low 16 bits of its 32-bit tag: the engine's 13-bit index and the generation
// modulo 8. Other replays carry the 1.16 tag.
func tagOf(id openbw.UnitID, scrTags bool) repcmd.UnitTag {
	if !scrTags {
		return repcmd.UnitTag(id.LegacyTag())
	}
	return repcmd.UnitTag(uint32(id.Index()) | id.Generation()%scrGenerationLimit<<scrIndexBits)
}

// unitsByTag places every live unit of the game by its tag.
func unitsByTag(e *openbw.Game, scrTags bool) map[repcmd.UnitTag]point {
	out := map[repcmd.UnitTag]point{}
	for u := range e.Units() {
		if u.Dying || u.Owner > maxPlayerSlot {
			continue
		}
		out[tagOf(u.ID, scrTags)] = point{int16(u.X), int16(u.Y)}
	}
	return out
}
