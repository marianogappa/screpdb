package engine

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"maps"
	"math"
	"slices"

	"github.com/icza/screp/rep/repcmd"
	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

// Draw is one image as the game draws it on one frame. X and Y are map pixels: the sprite's position plus
// the image's offset, where the centre of the image's grp frame box goes.
type Draw struct {
	Image    uint16
	Frame    uint16
	X, Y     int16
	Flipped  bool
	Modifier uint8
	// ModData is the modifier's state, such as how far a cloak has faded; for a remapped image (fire, which
	// burns orange, green or blue by race) it is the image's remapping.
	ModData uint8
	Owner   uint8
	// Unit is the index + 1 of the unit the image shows, 0 for none (a bullet, a spell, a corpse).
	Unit uint16
	// Seen is the players (a bit per slot) the game shows the image to: those who see any tile under its
	// sprite, less those who cannot detect it when it is cloaked or burrowed.
	Seen uint8
}

// FogStep is how the fog of war changed on one frame of a clip: the tiles whose seeing or explored players
// changed. A clip's first step lists every tile anyone has seen.
// SelectionStep is a player's selection from Frame on: the units (as Draw.Unit names them) the player has
// selected, as the game keeps it.
type SelectionStep struct {
	Frame int32
	Owner uint8
	Units []uint16
}

type FogStep struct {
	Frame int32
	Tiles []FogTile
}

// Clip is every frame from From to From+len(Frames)-1, each in the game's draw order, back to front.
type Clip struct {
	From   int32
	View   image.Rectangle
	Frames [][]Draw
	// Action is, per frame, the box around the shots in flight in View and the units that fired them: where a
	// fight is. Empty on a frame with none.
	Action []image.Rectangle
	// Colors are the RGB colour IDs of the slots, as the game read them from the replay.
	Colors [12]int32
	// Resumed is the frame the run started from: a checkpoint's, or 0.
	Resumed int32
	// Sounds are the sounds the game played in earshot of View, in order. A sound with no place is a player's
	// own interface (an advisor's warning), not something heard on the map, and is left out, except the warning
	// every player gets: a nuclear launch (NukeWarning, at NoPlace).
	Sounds []Sound
	// Fog is the fog of war, frame by frame, as the game keeps it.
	Fog []FogStep
	// Creep is the creep on the map, frame by frame, as it spreads and recedes; TilesW and TilesH are the map's size
	// in tiles.
	Creep          []CreepStep
	TilesW, TilesH int
	Tileset        int
	// Selections are the players' selections, each time one changes.
	Selections []SelectionStep
	// Upgrades are the players' upgrade levels and techs, each time one changes.
	Upgrades []UpgradeStep
	// Looks are the players' commands in the clip and where they happened, for a camera that follows a player
	// or decides who to watch.
	Looks []Look
	// Tracks sample the clip every TrackStep frames: the whole map for a minimap, and the stats of the units
	// in view for whichever one is picked. Limits are the unit types' most hit points and shields.
	Tracks   []Track
	Limits   map[uint16]TypeLimits
	shots    [][]image.Point
	subjects []subjectFrame
}

// subjectFrame is where, on one frame, the subject's named units are, and its units of its types.
type subjectFrame struct{ named, typed []image.Point }

// Subject is the units an event is about, for a camera that follows them rather than whatever fight is near:
// Owner's units of Types, and Units whoever owns them.
type Subject struct {
	Owner int8
	Types map[uint16]bool
	Units map[uint32]bool
}

// subjectReach is how near a named unit a unit of the subject's types must be to join it in frame: about
// ten tiles, so a Shuttle beside a stolen worker joins it but the actor's other Shuttles do not.
const subjectReach = 320

// Sound is one sound the game played: Frame counts from Clip.From, ID is the sfxdata entry, X and Y are
// where in map pixels.
type Sound struct {
	Frame int32
	ID    uint16
	X, Y  int16
}

// NukeWarning is the sfxdata entry of the Zerg advisor's "Nuclear launch detected"; the Terran and Protoss ones
// follow it.
const NukeWarning = 127

// NoPlace is the X and Y of a sound heard everywhere.
const NoPlace = math.MinInt16

// remapModifier is the draw function that recolours an image by its remapping (images.dat).
const remapModifier = 9

// earshot keeps sounds from a little outside the view, as the game does from just off screen.
const earshot = 320

// FollowFightIn frames the main fight in focus, when there is shooting there, rather than in the whole view:
// an event knows where its fight is, and a cannon firing all clip long elsewhere must not take the camera.
func (c *Clip) FollowFightIn(focus image.Rectangle) {
	c.Action = mainFights(c.shots, focus)
}

// subjectZone is how far around the event's focus its units count: about twenty tiles, room for a recall's
// Arbiter or a drop's Shuttle to fly in, not for the same kind of unit elsewhere on the map.
const subjectZone = 640

// FollowSubject frames the event's own units in its zone (focus and subjectZone around it) on every frame where
// any are there: its named units and its typed units beside them, or else the typed units' densest group
// near where the subject last was. On frames with neither, such as while they ride in a transport, the fight
// stays framed.
func (c *Clip) FollowSubject(focus image.Rectangle) {
	zone := focus.Inset(-subjectZone)
	if focus.Empty() {
		zone = c.View
	}
	in := func(pts []image.Point) []image.Point {
		return slices.DeleteFunc(slices.Clone(pts), func(p image.Point) bool { return !p.In(zone) })
	}
	var last *image.Point
	for i, f := range c.subjects {
		if i >= len(c.Action) {
			break
		}
		named, typed := in(f.named), in(f.typed)
		pts := named
		if len(pts) > 0 {
			for _, p := range typed {
				if slices.ContainsFunc(named, func(n image.Point) bool { return nearPoint(p, n, subjectReach) }) {
					pts = append(pts, p)
				}
			}
		} else {
			pts = densestGroup(typed, subjectReach)
			if last != nil && !slices.ContainsFunc(pts, func(p image.Point) bool { return nearPoint(p, *last, 2*subjectReach) }) {
				pts = nil
			}
		}
		if len(pts) == 0 {
			continue
		}
		box := image.Rectangle{Min: pts[0], Max: pts[0].Add(image.Pt(1, 1))}
		for _, p := range pts[1:] {
			box = box.Union(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))})
		}
		c.Action[i] = box
		centre := image.Pt((box.Min.X+box.Max.X)/2, (box.Min.Y+box.Max.Y)/2)
		last = &centre
	}
}

func nearPoint(a, b image.Point, reach int) bool {
	d := a.Sub(b)
	return d.X*d.X+d.Y*d.Y <= reach*reach
}

// densestGroup is the points within reach of the point that has the most of them so near.
func densestGroup(pts []image.Point, reach int) []image.Point {
	var best []image.Point
	for _, c := range pts {
		var group []image.Point
		for _, p := range pts {
			if nearPoint(p, c, reach) {
				group = append(group, p)
			}
		}
		if len(group) > len(best) {
			best = group
		}
	}
	return best
}

func subjectIn(e *openbw.Game, subject *Subject, view image.Rectangle) subjectFrame {
	var f subjectFrame
	for u := range e.Units() {
		if u.Loaded || u.Dying {
			continue
		}
		p := image.Pt(int(u.X), int(u.Y))
		if !p.In(view) {
			continue
		}
		switch {
		case subject.Units[uint32(u.ID)]:
			f.named = append(f.named, p)
		case u.Owner == subject.Owner && subject.Types[uint16(u.Type)]:
			f.typed = append(f.typed, p)
		}
	}
	return f
}

// MaxClipFrames bounds one clip to a minute of game time.
const MaxClipFrames = 24 * 60

// clipMargin keeps sprites whose position is outside the view but whose art reaches into it: the largest
// images (Battlecruiser, Nuke explosions) extend about this far from their position.
const clipMargin = 160

// RenderClip records what the game draws in view, in map pixels, from frame from to frame to. It resumes
// from the latest of starts at or before from, so getting there replays only the gap; with none that
// resumes, it plays from the start of the game.
func RenderClip(ctx context.Context, replay []byte, data *Data, starts []Checkpoint, from, to int32, view image.Rectangle) (*Clip, error) {
	return RenderSubjectClip(ctx, replay, data, starts, from, to, view, nil)
}

// RenderSubjectClip is RenderClip that also records where subject's units are in view on each frame, for
// FollowSubject.
func RenderSubjectClip(ctx context.Context, replay []byte, data *Data, starts []Checkpoint, from, to int32, view image.Rectangle, subject *Subject) (*Clip, error) {
	if from < 0 || to < from || to-from >= MaxClipFrames {
		return nil, fmt.Errorf("engine clip: bad frame range %d..%d", from, to)
	}
	var heard func(id int32, at bwgame.Xy)
	opts := snapshotOptions(data)
	opts.Engine.Hooks.PlaySound = func(id int32, at bwgame.Xy, _ *bwgame.Unit, _ bool) {
		if heard != nil {
			heard(id, at)
		}
	}
	// The simulator never counts kills, which the game shows when a unit is selected: the clip counts its own.
	var kills clipKills
	opts.Engine.Hooks.OnKillUnit = kills.note
	e, err := openNear(replay, opts, starts, from)
	if err != nil {
		return nil, fmt.Errorf("engine clip: %w", err)
	}
	st := e.Engine().State()
	clip := &Clip{From: from, View: view, Resumed: e.Frame(), Limits: map[uint16]TypeLimits{}}
	for i := range clip.Colors {
		clip.Colors[i] = st.Players[i].Color
	}
	for e.Frame() < from && !e.Done() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := e.AdvanceTo(min(from, e.Frame()+snapshotStep)); err != nil {
			return nil, fmt.Errorf("engine clip: %w", err)
		}
	}
	kills.counting = true
	looks := newLookTracker(replay, e.Info())
	if looks != nil {
		looks.skipTo(from)
	}
	var scratch []sortedSprite
	var shots [][]image.Point
	units := map[*bwgame.Sprite]*bwgame.Unit{}
	var fog []FogTile
	var creep []bool
	clip.TilesW, clip.TilesH, clip.Tileset = int(st.Game.MapTileWidth), int(st.Game.MapTileHeight), int(st.Game.TilesetIndex)
	var selected [selectionOwners][]uint16
	var upgraded playerUpgrades
	drawn := view.Inset(-clipMargin)
	hearing := view.Inset(-earshot)
	at := int32(0)
	heard = func(id int32, p bwgame.Xy) {
		if id == NukeWarning && p == (bwgame.Xy{}) {
			clip.Sounds = append(clip.Sounds, Sound{Frame: at, ID: NukeWarning, X: NoPlace, Y: NoPlace})
			return
		}
		if id <= 0 || id > 0xffff || p == (bwgame.Xy{}) || !(image.Point{int(p.X), int(p.Y)}).In(hearing) {
			return
		}
		for _, s := range slices.Backward(clip.Sounds) {
			if s.Frame != at {
				break
			}
			if s.ID == uint16(id) {
				return
			}
		}
		clip.Sounds = append(clip.Sounds, Sound{Frame: at, ID: uint16(id), X: int16(p.X), Y: int16(p.Y)})
	}
	for frame := from; frame <= to && !e.Done(); frame++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		at = frame - from
		if err := e.AdvanceTo(frame); err != nil {
			return nil, fmt.Errorf("engine clip: %w", err)
		}
		if looks != nil {
			looks.placeAt(frame, from, func() map[repcmd.UnitTag]point { return unitsByTag(e, looks.scrTags) })
		}
		spriteUnits(st, drawn, units)
		var draws []Draw
		draws, scratch = drawList(st, drawn, scratch[:0], units)
		clip.Frames = append(clip.Frames, draws)
		if at%TrackStep == 0 {
			clip.Tracks = append(clip.Tracks, trackSample(st, at, drawn, clip.Limits, kills.of))
		}
		var changed []FogTile
		if changed, fog = fogChanges(st, fog); len(changed) > 0 || at == 0 {
			clip.Fog = append(clip.Fog, FogStep{Frame: at, Tiles: changed})
		}
		var spread []uint16
		if spread, creep = creepChanges(st, creep); len(spread) > 0 {
			clip.Creep = append(clip.Creep, CreepStep{Frame: at, Tiles: spread})
		}
		selected = selectionChanges(e, at, selected, &clip.Selections)
		upgraded = upgradeChanges(st, at, upgraded, &clip.Upgrades)
		shots = append(shots, shotsIn(st, view))
		if subject != nil {
			clip.subjects = append(clip.subjects, subjectIn(e, subject, view))
		}
	}
	clip.shots = shots
	clip.Action = mainFights(shots, image.Rectangle{})
	if looks != nil {
		clip.Looks = looks.looks
	}
	return clip, nil
}

// openNear resumes the game from the latest checkpoint at or before frame, trying earlier ones when one
// does not resume (a checkpoint of another simulator build), and opens it from the start otherwise.
func openNear(replay []byte, opts openbw.Options, starts []Checkpoint, frame int32) (*openbw.Game, error) {
	cps := slices.Clone(starts)
	slices.SortFunc(cps, func(a, b Checkpoint) int { return cmp.Compare(b.Frame, a.Frame) })
	for _, c := range cps {
		if c.Frame > frame {
			continue
		}
		if e, err := openbw.Resume(replay, opts, c.Data); err == nil {
			return e, nil
		}
	}
	return openbw.Open(replay, opts)
}

// shotsIn are the shots in flight in view and the units that fired them. Every weapon fires a bullet, melee
// ones included, so they are where the fighting is; a worker's at minerals, a refinery or its own buildings
// is mining or building, not fighting.
func shotsIn(st *bwgame.State, view image.Rectangle) []image.Point {
	var pts []image.Point
	add := func(p bwgame.Xy) {
		if pt := image.Pt(int(p.X), int(p.Y)); pt.In(view) {
			pts = append(pts, pt)
		}
	}
	for b := range st.ActiveBullets.All() {
		if t := b.BulletTarget; t != nil && (t.Owner == b.Owner || t.Owner > maxPlayerSlot) {
			continue
		}
		add(b.Position)
		if b.BulletOwnerUnit != nil {
			add(b.BulletOwnerUnit.Position)
		}
	}
	return pts
}

// fightCell is the patch shots are counted in to find the main fight; fightReach is how far from the fight's
// centre a shot still belongs to it, about a screen across; fightDrift is how far the centre moves each frame
// toward the shots in reach, so it follows a fight that walks but never jumps to another one.
const (
	fightCell  = 256
	fightReach = 400
	fightDrift = 0.08
)

// mainFights commits to the one fight with the most shots in the clip, in focus when any shooting is, and
// bounds, per frame, the shots of that fight alone: a second fight elsewhere, or defenders shooting at
// reinforcements back home, never pull the camera away from it.
func mainFights(shots [][]image.Point, focus image.Rectangle) []image.Rectangle {
	out := make([]image.Rectangle, len(shots))
	counts := map[image.Point]int{}
	for _, frame := range shots {
		for _, p := range frame {
			counts[image.Pt(p.X/fightCell, p.Y/fightCell)]++
		}
	}
	centre := func(c image.Point) image.Point { return c.Mul(fightCell).Add(image.Pt(fightCell/2, fightCell/2)) }
	inFocus := !focus.Empty() && slices.ContainsFunc(slices.Collect(maps.Keys(counts)), func(c image.Point) bool { return centre(c).In(focus) })
	best, most := image.Point{}, 0
	for c := range counts {
		if inFocus && !centre(c).In(focus) {
			continue
		}
		n := 0
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				n += counts[c.Add(image.Pt(dx, dy))]
			}
		}
		if n > most || (n == most && (c.Y < best.Y || c.Y == best.Y && c.X < best.X)) {
			best, most = c, n
		}
	}
	if most == 0 {
		return out
	}
	anchor := centre(best)
	peak, peakShots := 0, -1
	for i, frame := range shots {
		if n := len(within(frame, anchor)); n > peakShots {
			peak, peakShots = i, n
		}
	}
	follow := func(from, to, step int) {
		cx, cy := float64(anchor.X), float64(anchor.Y)
		for i := from; i != to; i += step {
			near := within(shots[i], image.Pt(int(cx), int(cy)))
			if len(near) == 0 {
				continue
			}
			out[i] = bounds(near)
			var sx, sy float64
			for _, p := range near {
				sx += float64(p.X)
				sy += float64(p.Y)
			}
			cx += fightDrift * (sx/float64(len(near)) - cx)
			cy += fightDrift * (sy/float64(len(near)) - cy)
		}
	}
	follow(peak, len(shots), 1)
	follow(peak, -1, -1)
	return out
}

func within(pts []image.Point, centre image.Point) []image.Point {
	near := image.Rectangle{Min: centre.Sub(image.Pt(fightReach, fightReach)), Max: centre.Add(image.Pt(fightReach, fightReach))}
	var in []image.Point
	for _, p := range pts {
		if p.In(near) {
			in = append(in, p)
		}
	}
	return in
}

func bounds(pts []image.Point) image.Rectangle {
	var box image.Rectangle
	for _, p := range pts {
		r := image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))}
		if box.Empty() {
			box = r
		} else {
			box = box.Union(r)
		}
	}
	return box
}

type sortedSprite struct {
	depth  uint32
	sprite *bwgame.Sprite
}

// drawList mirrors OpenBW's draw_sprites: the sprites on the tile lines in view, ordered by elevation, then
// by y for those on the ground, turrets above their base; each sprite's images from the last to the first.
func drawList(st *bwgame.State, view image.Rectangle, scratch []sortedSprite, units map[*bwgame.Sprite]*bwgame.Unit) ([]Draw, []sortedSprite) {
	lines := len(st.SpritesOnTileLine)
	fromLine := max(0, view.Min.Y/32)
	toLine := min(lines, (view.Max.Y+31)/32)
	for line := fromLine; line < toLine; line++ {
		for s := range st.SpritesOnTileLine[line].All() {
			if s.Flags&bwgame.SpriteFlagHidden != 0 || s.MainImage == nil {
				continue
			}
			if !(image.Point{int(s.Position.X), int(s.Position.Y)}).In(view) {
				continue
			}
			scratch = append(scratch, sortedSprite{depth: depthOrder(s), sprite: s})
		}
	}
	slices.SortStableFunc(scratch, func(a, b sortedSprite) int { return int(a.depth) - int(b.depth) })
	var draws []Draw
	for _, ss := range scratch {
		s := ss.sprite
		var unit uint16
		u := units[s]
		if u != nil {
			unit = uint16(u.Index + 1)
		}
		seen := seenBy(st, s, u)
		for img := range s.Images.Backward() {
			if img.Flags&bwgame.ImageFlagHidden != 0 || img.ImageType == nil {
				continue
			}
			modData := uint8(max(0, min(255, img.ModifierData1)))
			if img.Modifier == remapModifier {
				modData = uint8(max(0, min(255, img.ImageType.ColorShift)))
			}
			draws = append(draws, Draw{
				Image:    uint16(img.ImageType.ID),
				Frame:    uint16(img.FrameIndex),
				X:        int16(s.Position.X + img.Offset.X),
				Y:        int16(s.Position.Y + img.Offset.Y),
				Flipped:  img.Flags&bwgame.ImageFlagHorizontallyFlipped != 0,
				Modifier: uint8(img.Modifier),
				ModData:  modData,
				Owner:    uint8(s.Owner),
				Unit:     unit,
				Seen:     seen,
			})
		}
	}
	return draws, scratch
}

// seenBy is the players the game draws sprite s for, as OpenBW decides it: those who see any tile under it
// (its visibility flags), and for a cloaked or burrowed unit only its owner, the players it shares vision with
// and those who detect it.
func seenBy(st *bwgame.State, s *bwgame.Sprite, u *bwgame.Unit) uint8 {
	seen := uint32(s.VisibilityFlags)
	if u != nil && u.StatusFlags&(bwgame.UnitStatusFlagCloaked|bwgame.UnitStatusFlagRequiresDetector) != 0 {
		allowed := u.DetectedFlags
		if u.Owner >= 0 && int(u.Owner) < len(st.SharedVision) {
			allowed |= 1<<uint(u.Owner) | st.SharedVision[u.Owner]
		}
		seen &= allowed
	}
	return uint8(seen)
}

// depthOrder is OpenBW's sprite_depth_order.
func depthOrder(s *bwgame.Sprite) uint32 {
	d := uint32(s.ElevationLevel) << 13
	if s.ElevationLevel <= 4 {
		d |= uint32(s.Position.Y)
	}
	d <<= 1
	if s.Flags&bwgame.SpriteFlagTurret != 0 {
		d |= 1
	}
	return d
}

// heatCell is the patch, in map pixels, that Heat counts shots in.
const (
	heatCell   = 128
	heatFrames = 24
)

// Heat is how many shots were in flight in one patch of the view over one second of the clip: where every
// fight is, not only the main one. Frame counts from Clip.From and starts the second; X and Y are the patch's
// middle.
type Heat struct {
	Frame int32
	X, Y  int16
	Shots uint16
}

// Heat counts the clip's shots per patch and per second.
func (c *Clip) Heat() []Heat {
	var out []Heat
	for start := 0; start < len(c.shots); start += heatFrames {
		counts := map[image.Point]int{}
		for _, frame := range c.shots[start:min(len(c.shots), start+heatFrames)] {
			for _, p := range frame {
				counts[image.Pt(p.X/heatCell, p.Y/heatCell)]++
			}
		}
		cells := slices.SortedFunc(maps.Keys(counts), func(a, b image.Point) int { return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X)) })
		for _, cell := range cells {
			out = append(out, Heat{Frame: int32(start), X: int16(cell.X*heatCell + heatCell/2), Y: int16(cell.Y*heatCell + heatCell/2), Shots: uint16(min(counts[cell], 0xffff))})
		}
	}
	return out
}

// TrimQuietTail drops the frames after the fighting in view ends, pad frames on, but never one up to frame
// keep: an event's clip asks for its longest span and plays only as long as it lasts.
func (c *Clip) TrimQuietTail(keep, pad int32) {
	last := int32(-1)
	for i, a := range c.Action {
		if !a.Empty() {
			last = int32(i)
		}
	}
	end := max(keep-c.From, last+pad) + 1
	if end < int32(len(c.Frames)) {
		c.Frames = c.Frames[:max(1, end)]
		c.Action = c.Action[:min(len(c.Action), len(c.Frames))]
		c.Sounds = slices.DeleteFunc(c.Sounds, func(s Sound) bool { return s.Frame >= int32(len(c.Frames)) })
		c.Looks = slices.DeleteFunc(c.Looks, func(l Look) bool { return l.Frame >= int32(len(c.Frames)) })
		c.Selections = slices.DeleteFunc(c.Selections, func(x SelectionStep) bool { return x.Frame >= int32(len(c.Frames)) })
		c.Upgrades = slices.DeleteFunc(c.Upgrades, func(x UpgradeStep) bool { return x.Frame >= int32(len(c.Frames)) })
		c.Tracks = slices.DeleteFunc(c.Tracks, func(tr Track) bool { return tr.Frame >= int32(len(c.Frames)) })
		c.Fog = slices.DeleteFunc(c.Fog, func(f FogStep) bool { return f.Frame >= int32(len(c.Frames)) })
		c.Creep = slices.DeleteFunc(c.Creep, func(s CreepStep) bool { return s.Frame >= int32(len(c.Frames)) })
		c.shots = c.shots[:min(len(c.shots), len(c.Frames))]
		c.subjects = c.subjects[:min(len(c.subjects), len(c.Frames))]
	}
}

const selectionOwners = 8

// selectionChanges adds to steps each player whose selection is not what it was (was), and returns the
// selections now.
func selectionChanges(e *openbw.Game, at int32, was [selectionOwners][]uint16, steps *[]SelectionStep) [selectionOwners][]uint16 {
	all := &e.Engine().ActionState().Selection
	for owner := 0; owner < selectionOwners && owner < len(all); owner++ {
		units := all[owner].Values()
		now := make([]uint16, 0, len(units))
		for _, u := range units {
			now = append(now, uint16(u.Index+1))
		}
		if slices.Equal(now, was[owner]) && !(at == 0 && len(now) > 0) {
			continue
		}
		was[owner] = now
		*steps = append(*steps, SelectionStep{Frame: at, Owner: uint8(owner), Units: now})
	}
	return was
}
