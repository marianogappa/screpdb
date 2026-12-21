package engine

import (
	"context"
	"fmt"
	"image"
	"slices"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpsim"
)

// Draw is one image as the game draws it on one frame. X and Y are map pixels: the sprite's position plus
// the image's offset, where the centre of the image's grp frame box goes.
type Draw struct {
	Image    uint16
	Frame    uint16
	X, Y     int16
	Flipped  bool
	Modifier uint8
	// ModData is the modifier's state, such as how far a cloak has faded.
	ModData uint8
	Owner   uint8
}

// Clip is every frame from From to From+len(Frames)-1, each in the game's draw order, back to front.
type Clip struct {
	From   int32
	View   image.Rectangle
	Frames [][]Draw
	// Colors are the RGB colour IDs of the slots, as the game read them from the replay.
	Colors [12]int32
}

// MaxClipFrames bounds one clip to a minute of game time.
const MaxClipFrames = 24 * 60

// clipMargin keeps sprites whose position is outside the view but whose art reaches into it: the largest
// images (Battlecruiser, Nuke explosions) extend about this far from their position.
const clipMargin = 160

// RenderClip replays the game to frame from and records what the game draws in view, in map pixels, up to
// frame to. Getting to from costs an engine pass up to it.
func RenderClip(ctx context.Context, replay []byte, data *Data, from, to int32, view image.Rectangle) (*Clip, error) {
	if from < 0 || to < from || to-from >= MaxClipFrames {
		return nil, fmt.Errorf("engine clip: bad frame range %d..%d", from, to)
	}
	g, err := screpsim.Open(replay, screpsim.Options{Engine: openbw.Options{Data: data, Kinds: openbw.NoKinds, Engine: &openbw.EngineOptions{}}})
	if err != nil {
		return nil, fmt.Errorf("engine clip: %w", err)
	}
	e := g.Engine()
	st := e.Engine().State()
	clip := &Clip{From: from, View: view}
	for i := range clip.Colors {
		clip.Colors[i] = st.Players[i].Color
	}
	var scratch []sortedSprite
	for frame := from; frame <= to && frame <= e.EndFrame(); frame++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := e.AdvanceTo(frame); err != nil {
			return nil, fmt.Errorf("engine clip: %w", err)
		}
		var draws []Draw
		draws, scratch = drawList(st, view.Inset(-clipMargin), scratch[:0])
		clip.Frames = append(clip.Frames, draws)
	}
	return clip, nil
}

type sortedSprite struct {
	depth  uint32
	sprite *bwgame.Sprite
}

// drawList mirrors OpenBW's draw_sprites: the sprites on the tile lines in view, ordered by elevation, then
// by y for those on the ground, turrets above their base; each sprite's images from the last to the first.
func drawList(st *bwgame.State, view image.Rectangle, scratch []sortedSprite) ([]Draw, []sortedSprite) {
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
		for img := range s.Images.Backward() {
			if img.Flags&bwgame.ImageFlagHidden != 0 || img.ImageType == nil {
				continue
			}
			draws = append(draws, Draw{
				Image:    uint16(img.ImageType.ID),
				Frame:    uint16(img.FrameIndex),
				X:        int16(s.Position.X + img.Offset.X),
				Y:        int16(s.Position.Y + img.Offset.Y),
				Flipped:  img.Flags&bwgame.ImageFlagHorizontallyFlipped != 0,
				Modifier: uint8(img.Modifier),
				ModData:  uint8(max(0, min(255, img.ModifierData1))),
				Owner:    uint8(s.Owner),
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
