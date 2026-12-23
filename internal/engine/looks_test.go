package engine

import (
	"image"
	"testing"

	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/rep/repcore"
)

func TestCentroidLooksWhereMostOfTheUnitsAre(t *testing.T) {
	at := map[repcmd.UnitTag]point{1: {100, 100}, 2: {140, 120}, 3: {120, 80}, 4: {3000, 3000}}
	p, ok := centroid([]repcmd.UnitTag{1, 2, 3, 4, 9}, at)
	if !ok || p != (point{120, 100}) {
		t.Fatalf("centroid %+v %v", p, ok)
	}
	if _, ok := centroid([]repcmd.UnitTag{9}, at); ok {
		t.Fatal("no live unit has no centroid")
	}
}

func TestLookTrackerFollowsSelectionsAndHotkeys(t *testing.T) {
	base := func(frame int32, typ byte) *repcmd.Base {
		return &repcmd.Base{Frame: repcore.Frame(frame), PlayerID: 0, Type: repcmd.TypeByID(typ)}
	}
	sel := func(frame int32, typ byte, tags ...repcmd.UnitTag) repcmd.Cmd {
		return &repcmd.SelectCmd{Base: base(frame, typ), UnitTags: tags}
	}
	hot := func(frame int32, kind byte, group byte) repcmd.Cmd {
		return &repcmd.HotkeyCmd{Base: base(frame, repcmd.TypeIDHotkey), HotkeyType: repcmd.HotkeyTypeByID(kind), Group: group}
	}
	tr := &lookTracker{
		cmds: []repcmd.Cmd{
			sel(1, repcmd.TypeIDSelect, 1, 2),
			hot(2, repcmd.HotkeyTypeIDAssign, 1),
			sel(3, repcmd.TypeIDSelectAdd, 3),
			sel(4, repcmd.TypeIDSelectRemove, 1),
			hot(5, repcmd.HotkeyTypeIDAdd, 1),
			sel(10, repcmd.TypeIDSelect, 7),
			hot(11, repcmd.HotkeyTypeIDSelect, 1),
			&repcmd.RightClickCmd{Base: base(12, repcmd.TypeIDRightClick), Pos: repcore.Point{X: 900, Y: 800}},
			&repcmd.BuildCmd{Base: base(13, repcmd.TypeIDBuild), Pos: repcore.Point{X: 10, Y: 20}},
			&repcmd.TrainCmd{Base: base(14, repcmd.TypeIDTrain)},
		},
		slotOf:    map[byte]int8{0: 3},
		selection: map[int8][]repcmd.UnitTag{},
		groups:    map[int8]*[10][]repcmd.UnitTag{},
	}
	tr.skipTo(10)
	if g := tr.groups[3][1]; len(g) != 3 {
		t.Fatalf("group 1 %v", g)
	}
	at := map[repcmd.UnitTag]point{1: {10, 10}, 2: {20, 20}, 3: {30, 30}, 7: {500, 500}}
	for f := int32(10); f <= 14; f++ {
		tr.placeAt(f, 10, func() map[repcmd.UnitTag]point { return at })
	}
	want := []Look{
		{Frame: 0, Owner: 3, Kind: LookSelect, X: 500, Y: 500, SX: NoPoint, SY: NoPoint},
		{Frame: 1, Owner: 3, Kind: LookRecall, Group: 1, X: 20, Y: 20, SX: NoPoint, SY: NoPoint},
		{Frame: 2, Owner: 3, Kind: LookTarget, X: 900, Y: 800, SX: 20, SY: 20},
		{Frame: 3, Owner: 3, Kind: LookBuild, X: 352, Y: 672, SX: NoPoint, SY: NoPoint},
		{Frame: 4, Owner: 3, Kind: LookOrder, X: 20, Y: 20, SX: NoPoint, SY: NoPoint},
	}
	if len(tr.looks) != len(want) {
		t.Fatalf("looks %+v", tr.looks)
	}
	for i := range want {
		if tr.looks[i] != want[i] {
			t.Fatalf("look %d: %+v, want %+v", i, tr.looks[i], want[i])
		}
	}
}

func TestHeatCountsShotsPerPatchAndSecond(t *testing.T) {
	c := &Clip{shots: make([][]image.Point, 30)}
	c.shots[0] = []image.Point{{10, 10}, {20, 20}, {300, 10}}
	c.shots[25] = []image.Point{{10, 10}}
	got := c.Heat()
	want := []Heat{{Frame: 0, X: 64, Y: 64, Shots: 2}, {Frame: 0, X: 320, Y: 64, Shots: 1}, {Frame: 24, X: 64, Y: 64, Shots: 1}}
	if len(got) != len(want) {
		t.Fatalf("heat %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("heat %d: %+v, want %+v", i, got[i], want[i])
		}
	}
}
