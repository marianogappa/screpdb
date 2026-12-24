package dashboard

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

func TestAppendCameraCues(t *testing.T) {
	c := &engine.Clip{From: 100, Frames: make([][]engine.Draw, 48), Looks: []engine.Look{{Frame: 5, Owner: 2, Kind: engine.LookTarget, Group: 0, X: 900, Y: -1, SX: 10, SY: 20}}}
	deaths := []cameraDeath{{frame: 7, owner: 1, killer: -1, x: 300, y: 400, value: 125, unitType: 41, killerType: 13}}
	players := []cameraPlayer{{slot: 2, playerID: 1<<40 + 3}}
	b := appendCameraCues([]byte{0xaa}, c, deaths, players)
	want := []byte{0xaa, 1, 0, 0, 0, 5, 0, 2, 2, 0, 0, 0x84, 0x03, 0xff, 0xff, 10, 0, 20, 0, 0, 0, 0, 0, 1, 0, 0, 0, 7, 0, 1, 0xff, 0x2c, 0x01, 0x90, 0x01, 125, 0, 41, 0, 13, 0, 1, 2}
	if !bytes.Equal(b[:len(want)], want) {
		t.Fatalf("cues % x\nwant % x", b[:len(want)], want)
	}
	if id := binary.LittleEndian.Uint64(b[len(want):]); id != 1<<40+3 || len(b) != len(want)+8 {
		t.Fatalf("player id %d, %d bytes", id, len(b))
	}
}

func TestClipDeathsKeepsCostlyDeathsInTheClip(t *testing.T) {
	c := &engine.Clip{From: 100, Frames: make([][]engine.Draw, 10)}
	dg := &engine.Digest{Deaths: []engine.Death{
		{Frame: 99, Type: 0, Owner: 1},
		{Frame: 101, Type: 0, Owner: 1, KillerOwner: 2, KillerType: 13, X: 5, Y: 6},
		{Frame: 102, Type: 0xffff, Owner: 1},
		{Frame: 103, Type: 0, Owner: -1},
		{Frame: 110, Type: 0, Owner: 1},
	}}
	got := clipDeaths(dg, c)
	if len(got) != 1 || got[0] != (cameraDeath{frame: 1, owner: 1, killer: 2, x: 5, y: 6, value: 50, unitType: 0, killerType: 13}) {
		t.Fatalf("deaths %+v", got)
	}
	if clipDeaths(nil, c) != nil {
		t.Fatal("no digest, no deaths")
	}
}

func TestClipPlayersMapsSlotsToPlayerIDs(t *testing.T) {
	rec := &library.Replay{ID: 7, Players: []library.Player{{Slot: 4}, {Slot: 1}}}
	got := clipPlayers(rec)
	if len(got) != 2 || got[0] != (cameraPlayer{slot: 4, playerID: library.PlayerID(7, 0)}) || got[1] != (cameraPlayer{slot: 1, playerID: library.PlayerID(7, 1)}) {
		t.Fatalf("players %+v", got)
	}
}
