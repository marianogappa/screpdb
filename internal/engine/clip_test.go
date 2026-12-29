package engine

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	openbw "github.com/marianogappa/openbw-go"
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
	clip, err := RenderClip(context.Background(), b, data, nil, from, from+47, view)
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
	whole := image.Rect(0, 0, 128*32, 128*32)
	long, err := RenderClip(context.Background(), b, data, nil, from, from+24*20, whole)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[LookKind]int{}
	owners := map[int8]int{}
	for _, l := range long.Looks {
		kinds[l.Kind]++
		owners[l.Owner]++
		if l.Frame < 0 || l.Frame >= int32(len(long.Frames)) || l.X < 0 || l.Y < 0 {
			t.Fatalf("look out of the clip: %+v", l)
		}
	}
	t.Logf("looks %d by kind %v by owner %v", len(long.Looks), kinds, owners)
	if len(owners) != 2 || kinds[LookSelect] == 0 || kinds[LookTarget] == 0 {
		t.Fatalf("want both players' clicks and orders: kinds %v owners %v", kinds, owners)
	}
}

// nuke_tvp_polestar.rep has a Ghost launch at a Nexus just before 12:00.
func TestRenderClipHearsANuclearLaunchEverywhere(t *testing.T) {
	if os.Getenv("OPENBW_DATA") == "" {
		t.Skip("OPENBW_DATA is not set")
	}
	data, err := testData()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "patterns", "worldstate", "testdata", "replays", "nuke_tvp_polestar.rep"))
	if err != nil {
		t.Fatal(err)
	}
	farFromTheTarget := image.Rect(3000, 200, 3640, 680)
	clip, err := RenderClip(context.Background(), b, data, nil, FrameAt(712), FrameAt(724), farFromTheTarget)
	if err != nil {
		t.Fatal(err)
	}
	launches := 0
	for _, s := range clip.Sounds {
		if s.ID == NukeWarning {
			launches++
			if s.X != NoPlace || s.Y != NoPlace {
				t.Errorf("launch warning placed at %d,%d", s.X, s.Y)
			}
		}
	}
	if launches != 1 {
		t.Fatalf("launch warnings %d, want 1", launches)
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

	draws, _ := drawList(st, image.Rect(0, 0, 100, 100), nil, nil)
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
		if _, err := RenderClip(context.Background(), nil, nil, nil, r[0], r[1], image.Rect(0, 0, 1, 1)); err == nil {
			t.Errorf("%v accepted", r)
		}
	}
}

func TestRenderClipFromACheckpointMatchesAColdRun(t *testing.T) {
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
	from := FrameAt(300)
	e, err := openbw.Open(b, snapshotOptions(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.AdvanceTo(from - 100); err != nil {
		t.Fatal(err)
	}
	blob, err := e.Checkpoint()
	if err != nil {
		t.Fatal(err)
	}
	view := image.Rect(0, 0, 4096, 4096)
	cold, err := RenderClip(context.Background(), b, data, nil, from, from+23, view)
	if err != nil {
		t.Fatal(err)
	}
	late := Checkpoint{Frame: from + 500, Data: blob}
	warm, err := RenderClip(context.Background(), b, data, []Checkpoint{{Frame: e.Frame(), Data: blob}, late}, from, from+23, view)
	if err != nil {
		t.Fatal(err)
	}
	if warm.Resumed != e.Frame() || cold.Resumed != 0 {
		t.Fatalf("resumed at %d and %d", warm.Resumed, cold.Resumed)
	}
	if !reflect.DeepEqual(cold.Frames, warm.Frames) || !reflect.DeepEqual(cold.Action, warm.Action) {
		t.Fatal("a clip resumed from a checkpoint differs from one played from the start")
	}
	busy := 0
	for _, a := range cold.Action {
		if !a.Empty() {
			busy++
		}
	}
	t.Logf("frames with shots in flight: %d of %d", busy, len(cold.Action))
}

func TestTrimQuietTailKeepsTheFightAndTheEvent(t *testing.T) {
	fight := image.Rect(0, 0, 4, 4)
	clip := func() *Clip {
		c := &Clip{From: 100, Frames: make([][]Draw, 10), Action: make([]image.Rectangle, 10)}
		c.Action[3] = fight
		return c
	}
	for _, tc := range []struct {
		keep, pad int32
		want      int
	}{
		{keep: 100, pad: 2, want: 6},
		{keep: 107, pad: 2, want: 8},
		{keep: 200, pad: 2, want: 10},
		{keep: 100, pad: 20, want: 10},
	} {
		c := clip()
		c.TrimQuietTail(tc.keep, tc.pad)
		if len(c.Frames) != tc.want || len(c.Action) != tc.want {
			t.Fatalf("keep %d pad %d: %d frames, %d actions, want %d", tc.keep, tc.pad, len(c.Frames), len(c.Action), tc.want)
		}
	}
	quiet := &Clip{From: 0, Frames: make([][]Draw, 5), Action: make([]image.Rectangle, 5)}
	quiet.TrimQuietTail(-10, 0)
	if len(quiet.Frames) != 1 {
		t.Fatalf("a quiet clip keeps %d frames", len(quiet.Frames))
	}
}

func TestMainFightsFramesTheBiggerOfTwoFights(t *testing.T) {
	big := make([]image.Point, 6)
	for i := range big {
		big[i] = image.Pt(3000+i*20, 3000+i*10)
	}
	turret := []image.Point{image.Pt(100, 100), image.Pt(120, 110)}
	shots := [][]image.Point{big, turret, nil, slices.Concat(big, turret)}
	got := mainFights(shots, image.Rectangle{})
	want := []image.Rectangle{image.Rect(3000, 3000, 3101, 3051), {}, {}, image.Rect(3000, 3000, 3101, 3051)}
	if !slices.Equal(got, want) {
		t.Fatalf("main fights %v, want %v", got, want)
	}
}

func TestShotsInSeesBulletsAndTheirShootersInView(t *testing.T) {
	st := &bwgame.State{}
	shooter := &bwgame.Unit{}
	shooter.Position = bwgame.Xy{X: 900, Y: 900}
	inside := &bwgame.Bullet{BulletOwnerUnit: shooter}
	inside.Position = bwgame.Xy{X: 10, Y: 20}
	outside := &bwgame.Bullet{}
	outside.Position = bwgame.Xy{X: 500, Y: 20}
	st.ActiveBullets.PushBack(inside)
	st.ActiveBullets.PushBack(outside)
	if got, want := shotsIn(st, image.Rect(0, 0, 1000, 100)), []image.Point{image.Pt(10, 20), image.Pt(500, 20)}; !slices.Equal(got, want) {
		t.Fatalf("shots %v, want %v", got, want)
	}
	if got, want := shotsIn(st, image.Rect(0, 0, 1000, 1000)), []image.Point{image.Pt(10, 20), image.Pt(900, 900), image.Pt(500, 20)}; !slices.Equal(got, want) {
		t.Fatalf("shots %v, want %v", got, want)
	}
}

func TestMainFightsFollowsTheFightAsItWalksButNotToAnother(t *testing.T) {
	var shots [][]image.Point
	for i := range 60 {
		x := 1000 + i*10
		shots = append(shots, []image.Point{image.Pt(x, 1000), image.Pt(x+30, 1020), image.Pt(x+60, 1010)})
	}
	home := []image.Point{image.Pt(3500, 3500), image.Pt(3520, 3510)}
	for range 20 {
		shots = append(shots, home)
	}
	got := mainFights(shots, image.Rectangle{})
	if !got[0].Overlaps(image.Rect(990, 990, 1100, 1030)) || !got[59].Overlaps(image.Rect(1580, 990, 1660, 1030)) {
		t.Fatalf("lost the walking fight: first %v, last %v", got[0], got[59])
	}
	for i := 60; i < len(got); i++ {
		if !got[i].Empty() {
			t.Fatalf("frame %d jumped to the shots at home: %v", i, got[i])
		}
	}
}

func TestMainFightsPrefersTheFightInFocus(t *testing.T) {
	cannon := []image.Point{image.Pt(1200, 3600), image.Pt(1210, 3700), image.Pt(1220, 3650)}
	drop := []image.Point{image.Pt(700, 2100)}
	var shots [][]image.Point
	for range 30 {
		shots = append(shots, slices.Concat(cannon, drop))
	}
	if got := mainFights(shots, image.Rectangle{})[0]; !got.Overlaps(image.Rect(1190, 3590, 1230, 3710)) {
		t.Fatalf("no focus: %v, want the busier cannon", got)
	}
	if got := mainFights(shots, image.Rect(0, 1324, 2048, 2860))[0]; got != image.Rect(700, 2100, 701, 2101) {
		t.Fatalf("focus: %v, want the drop", got)
	}
}
