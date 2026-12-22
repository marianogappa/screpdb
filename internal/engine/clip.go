package engine

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"maps"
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
	// own interface (an advisor's warning), not something heard on the map, and is left out.
	Sounds []Sound
	// Looks are the players' commands in the clip and where they happened, for a camera that follows a player
	// or decides who to watch.
	Looks []Look
	// Tracks sample the clip every TrackStep frames: the whole map for a minimap, and the stats of the units
	// in view for whichever one is picked. Limits are the unit types' most hit points and shields.
	Tracks []Track
	Limits map[uint16]TypeLimits
	shots  [][]image.Point
}

// Sound is one sound the game played: Frame counts from Clip.From, ID is the sfxdata entry, X and Y are
// where in map pixels.
type Sound struct {
	Frame int32
	ID    uint16
	X, Y  int16
}

// remapModifier is the draw function that recolours an image by its remapping (images.dat).
const remapModifier = 9

// earshot keeps sounds from a little outside the view, as the game does from just off screen.
const earshot = 320

// FollowFightIn frames the main fight in focus, when there is shooting there, rather than in the whole view:
// an event knows where its fight is, and a cannon firing all clip long elsewhere must not take the camera.
func (c *Clip) FollowFightIn(focus image.Rectangle) {
	c.Action = mainFights(c.shots, focus)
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
	looks := newLookTracker(replay, e.Info())
	if looks != nil {
		looks.skipTo(from)
	}
	var scratch []sortedSprite
	var shots [][]image.Point
	units := map[*bwgame.Sprite]*bwgame.Unit{}
	var fog []FogTile
	drawn := view.Inset(-clipMargin)
	hearing := view.Inset(-earshot)
	at := int32(0)
	heard = func(id int32, p bwgame.Xy) {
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
			tr := trackSample(st, at, drawn, clip.Limits)
			tr.Fog, fog = fogChanges(st, fog)
			clip.Tracks = append(clip.Tracks, tr)
		}
		shots = append(shots, shotsIn(st, view))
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
		if u := units[s]; u != nil {
			unit = uint16(u.Index + 1)
		}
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
			})
		}
	}
	return draws, scratch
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
		c.Tracks = slices.DeleteFunc(c.Tracks, func(tr Track) bool { return tr.Frame >= int32(len(c.Frames)) })
		c.shots = c.shots[:min(len(c.shots), len(c.Frames))]
	}
}
