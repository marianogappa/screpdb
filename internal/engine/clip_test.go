package engine

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
)

// SomaJyJ.rep is a ZvT; at 6:00 the Zerg main has a Hatchery and Drones mining.
func TestRenderClipOfARealGame(t *testing.T) {
	if os.Getenv("OPENBW_DATA") == "" {
		t.Skip("OPENBW_DATA is not set")
	}
	data, err := testData()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "testdata", "replays", "SomaJyJ.rep"))
	if err != nil {
		t.Fatal(err)
	}
	snaps, err := Snapshots(context.Background(), b, data, []int{360})
	if err != nil {
		t.Fatal(err)
	}
	var hx, hy int32
	for _, u := range snaps[360].Units {
		if u.Type == 131 || u.Type == 132 {
			hx, hy = u.X, u.Y
		}
	}
	from := FrameAt(360)
	view := image.Rect(int(hx)-320, int(hy)-240, int(hx)+320, int(hy)+240)
	clip, err := RenderClip(context.Background(), b, data, from, from+47, view)
	if err != nil {
		t.Fatal(err)
	}
	if len(clip.Frames) != 48 {
		t.Fatalf("frames %d", len(clip.Frames))
	}
	images := map[uint16]int{}
	moved := false
	for i, f := range clip.Frames {
		for _, d := range f {
			images[d.Image]++
		}
		if i > 0 && len(f) > 0 && len(clip.Frames[0]) > 0 && (f[0] != clip.Frames[0][0]) {
			moved = true
		}
	}
	t.Logf("draws on frame 0: %d; images %v; colors %v", len(clip.Frames[0]), images, clip.Colors)
	if len(clip.Frames[0]) < 10 || !moved {
		t.Fatalf("want a busy, animated main: %d draws, moved %v", len(clip.Frames[0]), moved)
	}
}

func TestDrawListFollowsTheGamesDrawOrder(t *testing.T) {
	st := &bwgame.State{}
	st.SpritesOnTileLine = make([]bwgame.SpriteList, 4)
	sprite := func(x, y int32, elevation int32, flags int32, images ...*bwgame.Image) *bwgame.Sprite {
		s := &bwgame.Sprite{Position: bwgame.Xy{X: x, Y: y}, ElevationLevel: elevation, Flags: flags, Owner: 1}
		for _, img := range images {
			img.Sprite = s
			s.Images.PushBack(img)
		}
		if len(images) > 0 {
			s.MainImage = images[0]
		}
		st.SpritesOnTileLine[y/32].PushBack(s)
		return s
	}
	img := func(id int, frame uint, flags int32) *bwgame.Image {
		return &bwgame.Image{ImageType: &bwgame.ImageTypeT{ID: bwgame.ImageTypes(id)}, FrameIndex: frame, Flags: flags, Modifier: 10, Offset: bwgame.Xy{X: 2, Y: -1}}
	}
	sprite(40, 70, 12, 0, img(1, 0, 0))
	sprite(40, 50, 4, 0, img(2, 3, bwgame.ImageFlagHorizontallyFlipped), img(3, 0, 0), img(4, 0, bwgame.ImageFlagHidden))
	sprite(40, 60, 4, 0, img(5, 0, 0))
	sprite(40, 60, 4, bwgame.SpriteFlagHidden, img(6, 0, 0))
	sprite(900, 60, 4, 0, img(7, 0, 0))
	sprite(40, 120, 4, 0)

	draws, _ := drawList(st, image.Rect(0, 0, 100, 100), nil)
	var order []uint16
	for _, d := range draws {
		order = append(order, d.Image)
	}
	if want := []uint16{3, 2, 5, 1}; !slices.Equal(order, want) {
		t.Fatalf("draw order %v, want %v", order, want)
	}
	if d := draws[1]; !d.Flipped || d.Frame != 3 || d.X != 42 || d.Y != 49 || d.Modifier != 10 || d.Owner != 1 {
		t.Fatalf("draw %+v", d)
	}
}

func TestRenderClipRejectsBadRanges(t *testing.T) {
	for _, r := range [][2]int32{{-1, 10}, {10, 5}, {0, MaxClipFrames}} {
		if _, err := RenderClip(context.Background(), nil, nil, r[0], r[1], image.Rect(0, 0, 1, 1)); err == nil {
			t.Errorf("%v accepted", r)
		}
	}
}
