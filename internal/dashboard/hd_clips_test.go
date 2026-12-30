package dashboard

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/moments"
	"github.com/marianogappa/screpdb/internal/hdart"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
	"github.com/marianogappa/screpdb/internal/models"
)

func TestEncodeClip(t *testing.T) {
	c := &engine.Clip{
		From: 1000,
		View: image.Rect(-8, 16, 640, 480),
		Frames: [][]engine.Draw{
			{{Image: 239, Frame: 13, X: -5, Y: 700, Flipped: true, Modifier: 10, ModData: 3, Owner: 1, Unit: 0x0102, Seen: 5}},
			{},
		},
		Action: []image.Rectangle{image.Rect(10, 20, 30, 40)},
		Sounds: []engine.Sound{{Frame: 1, ID: 300, X: -2, Y: 9}},
	}
	c.Colors[1] = 1
	c.Colors[2] = 999
	b := encodeClip(c)
	if string(b[:4]) != clipMagic || binary.LittleEndian.Uint32(b[4:]) != 1000 || binary.LittleEndian.Uint16(b[8:]) != 2 {
		t.Fatalf("header % x", b[:12])
	}
	if x0 := int32(binary.LittleEndian.Uint32(b[12:])); x0 != -8 {
		t.Fatalf("view x0 %d", x0)
	}
	if rgb := binary.LittleEndian.Uint32(b[28+4:]); rgb != 0x0c48cc {
		t.Fatalf("blue slot %06x", rgb)
	}
	if rgb := binary.LittleEndian.Uint32(b[28+8:]); rgb != 0x808080 {
		t.Fatalf("unknown colour %06x", rgb)
	}
	d := b[76:]
	if n := binary.LittleEndian.Uint16(d); n != 1 {
		t.Fatalf("draws %d", n)
	}
	if action := d[2:10]; !bytes.Equal(action, []byte{10, 0, 20, 0, 30, 0, 40, 0}) {
		t.Fatalf("action % x", action)
	}
	want := []byte{239, 0, 13, 0, 0xfb, 0xff, 0xbc, 0x02, 1, 10, 3, 1, 2, 1, 5}
	if !bytes.Equal(d[10:25], want) {
		t.Fatalf("draw % x, want % x", d[10:25], want)
	}
	if n := binary.LittleEndian.Uint16(d[25:]); n != 0 || !bytes.Equal(d[27:35], make([]byte, 8)) {
		t.Fatalf("second frame: %d draws", n)
	}
	sounds := d[35:]
	if want := []byte{1, 0, 0, 0, 1, 0, 0x2c, 0x01, 0xfe, 0xff, 9, 0}; !bytes.Equal(sounds, want) {
		t.Fatalf("sounds % x, want % x", sounds, want)
	}
}

func TestAppendUnitTracks(t *testing.T) {
	c := &engine.Clip{
		Limits: map[uint16]engine.TypeLimits{0: {HP: 40, Circle: 1, CircleY: 7, MainImage: 239, NoKills: true, HealthBar: 19}},
		Tracks: []engine.Track{{
			Frame: 8,
			Dots:  []engine.Dot{{TX: 3, TY: 4, W: 1, H: 1, Owner: 2}},
			Stats: []engine.UnitStat{{Unit: 7, Type: 0, Owner: 2, HP: 33, Energy: 0, Kills: 5}},
			Cargo: []engine.Cargo{{Transport: 7, Type: 0, HP: 20, Shields: 0}},
			Work:  []engine.UnitWork{{Unit: 7, Kind: engine.WorkTrain, What: 0, Done: 500, Queue: [engine.WorkQueue]uint16{0, engine.NoWork, engine.NoWork, engine.NoWork}}},
		}},
		Fog: []engine.FogStep{{Frame: 8, Tiles: []engine.FogTile{{Index: 258, Visible: 1, Explored: 3}}}},
	}
	b := appendUnitTracks(nil, c)
	name := "Marine"
	want := []byte{1, 0, 0, 0, 40, 0, 0, 0, 1, 7, 239, 0, 1, 19, byte(len(name))}
	want = append(want, name...)
	want = append(want, 1, 0, 0, 0, 8, 0, 1, 0, 1, 0, 3, 4, 1, 1, 2)
	want = append(want, 7, 0, 0, 0, 2, 0, 33, 0, 0, 0, 0, 0, 0, 0, 5, 0)
	want = append(want, 1, 0, 0, 0, 8, 0, 1, 0, 0, 0, 2, 1, 1, 3)
	want = append(want, 1, 0, 7, 0, 0, 0, 20, 0, 0, 0)
	want = append(want, 1, 0, 0, 0, 0, byte(len(name)))
	want = append(want, name...)
	want = append(want, 1, 0, 7, 0, 3, 0, 0, 0, 0xf4, 0x01, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)
	want = append(want, 0, 0, 0, 0)
	want = append(want, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	want = append(want, 0, 0, byte(len("badlands")))
	want = append(want, "badlands"...)
	want = append(want, 0, 0, 0, 0)
	if !bytes.Equal(b, want) {
		t.Fatalf("got % x\nwant % x", b, want)
	}
}

func TestGzipped(t *testing.T) {
	b, err := gzipped([]byte("clip"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(zr)
	if string(got) != "clip" {
		t.Fatalf("got %q", got)
	}
}

func TestClipMemoStaysUnderItsSize(t *testing.T) {
	var m clipMemo
	third := make([]byte, clipMemoBytes/3)
	for i := range 3 {
		m.put(clipKey{from: int32(i)}, third)
	}
	m.get(clipKey{from: 0})
	m.put(clipKey{from: 3}, third)
	for from, want := range []bool{true, false, true, true} {
		if _, ok := m.get(clipKey{from: int32(from)}); ok != want {
			t.Errorf("clip %d kept: %v, want %v", from, ok, want)
		}
	}
	m.put(clipKey{from: 3}, third)
	m.put(clipKey{from: 9}, make([]byte, clipMemoBytes+1))
	if _, ok := m.get(clipKey{from: 9}); ok || m.bytes != 3*len(third) {
		t.Fatalf("a clip over the whole size was kept, or one put twice counted twice: %d bytes", m.bytes)
	}
	m.clear()
	if _, ok := m.get(clipKey{from: 3}); ok || m.bytes != 0 {
		t.Fatal("clips left after clearing")
	}
}

func TestHandlerGameClip(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec
	}
	for url, code := range map[string]int{
		"/api/custom/games/x/clip?from=0&to=10&x=0&y=0&w=10&h=10":                     http.StatusBadRequest,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10":                          http.StatusBadRequest,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=0&h=10":                      http.StatusBadRequest,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10&h=10&keep=z":              http.StatusBadRequest,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10&h=10&fx=1&fy=1&fw=2":      http.StatusBadRequest,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10&h=10&fx=1&fy=1&fw=2&fh=2": http.StatusServiceUnavailable,
		"/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10&h=10":                     http.StatusServiceUnavailable,
	} {
		if rec := get(url); rec.Code != code {
			t.Errorf("%s: %d, want %d", url, rec.Code, code)
		}
	}
}

type fakeArt map[string][]byte

func (f fakeArt) ReadFile(name string) ([]byte, error) {
	if b, ok := f[name]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("not found: %s", name)
}

func TestHandlerHDAnim(t *testing.T) {
	d := &Dashboard{}
	r := d.setupRouter()
	get := func(url string) int {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec.Code
	}
	d.hdArt.open = func() (*hdart.Library, error) { return nil, errors.New("no install") }
	if code := get("/api/custom/hd/anim/1"); code != http.StatusNotFound {
		t.Fatalf("no install: %d", code)
	}
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) {
		return hdart.New(fakeArt{"arr/images.dat": make([]byte, 999*10), "arr/images.tbl": {0, 0}}, "b")
	}}
	if code := get("/api/custom/hd/anim/x"); code != http.StatusBadRequest {
		t.Fatalf("bad id: %d", code)
	}
	if code := get("/api/custom/hd/anim/1"); code != http.StatusInternalServerError {
		t.Fatalf("unreadable anim: %d", code)
	}
	if code := get("/api/custom/hd/anim/1000"); code != http.StatusNotFound {
		t.Fatalf("no such image: %d", code)
	}
}

func TestHandlerHDSound(t *testing.T) {
	d := &Dashboard{}
	r := d.setupRouter()
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec
	}
	d.hdArt.open = func() (*hdart.Library, error) { return nil, errors.New("no install") }
	if code := get("/api/custom/hd/sound/1").Code; code != http.StatusNotFound {
		t.Fatalf("no install: %d", code)
	}
	tbl := []byte{1, 0, 4, 0, 'a', 0}
	dat := make([]byte, 1144*9)
	dat[0] = 1
	dat[1144*8] = 70
	dat[1144*5] = 0x10
	src := fakeArt{"arr/images.dat": make([]byte, 999*10), "arr/images.tbl": {0, 0}, "arr/sfxdata.dat": dat, "arr/sfxdata.tbl": tbl, "sound/a": []byte("RIFF")}
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) { return hdart.New(src, "b") }}
	if code := get("/api/custom/hd/sound/x").Code; code != http.StatusBadRequest {
		t.Fatalf("bad id: %d", code)
	}
	if code := get("/api/custom/hd/sound/5").Code; code != http.StatusNotFound {
		t.Fatalf("no such sound: %d", code)
	}
	rec := get("/api/custom/hd/sound/0")
	if rec.Code != http.StatusOK || rec.Body.String() != "RIFF" || rec.Header().Get("X-Sound-Volume") != "70" || rec.Header().Get("X-Sound-Alone") != "1" {
		t.Fatalf("sound: %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("X-Sound-Volume"))
	}
	delete(src, "arr/sfxdata.dat")
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) { return hdart.New(src, "b") }}
	if code := get("/api/custom/hd/sound/0").Code; code != http.StatusInternalServerError {
		t.Fatalf("no tables: %d", code)
	}
}

func TestHandlerHDMusic(t *testing.T) {
	d := &Dashboard{}
	r := d.setupRouter()
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec
	}
	d.hdArt.open = func() (*hdart.Library, error) { return nil, errors.New("no install") }
	if code := get("/api/custom/hd/music/zerg1").Code; code != http.StatusNotFound {
		t.Fatalf("no install: %d", code)
	}
	src := fakeArt{"arr/images.dat": make([]byte, 999*10), "arr/images.tbl": {0, 0}, "music/zerg1.ogg": []byte("OggS")}
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) { return hdart.New(src, "b") }}
	if code := get("/api/custom/hd/music/radiofreezerg").Code; code != http.StatusNotFound {
		t.Fatalf("not a viewer track: %d", code)
	}
	rec := get("/api/custom/hd/music/zerg1")
	if rec.Code != http.StatusOK || rec.Body.String() != "OggS" || rec.Header().Get("Content-Type") != "audio/ogg" {
		t.Fatalf("music: %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
	}
	if code := get("/api/custom/hd/music/zerg2").Code; code != http.StatusInternalServerError {
		t.Fatalf("unreadable track: %d", code)
	}
}

func TestAppendSelections(t *testing.T) {
	c := &engine.Clip{Selections: []engine.SelectionStep{{Frame: 3, Owner: 1, Units: []uint16{7, 300}}, {Frame: 9, Owner: 1}}}
	want := []byte{2, 0, 0, 0, 3, 0, 1, 2, 7, 0, 0x2c, 1, 9, 0, 1, 0}
	if got := appendSelections(nil, c); !bytes.Equal(got, want) {
		t.Fatalf("selections % x, want % x", got, want)
	}
}

func TestAppendUpgrades(t *testing.T) {
	got := appendUpgrades(nil, &engine.Clip{
		Limits:   map[uint16]engine.TypeLimits{65: {Levelled: []uint8{13, 5}, Perks: []engine.Perk{{ID: 34}, {Tech: true, ID: 2}}}},
		Upgrades: []engine.UpgradeStep{{Frame: 300, Owner: 1, ID: 13, Level: 2}, {Frame: 301, Owner: 1, Tech: true, ID: 2, Level: 1}},
	})
	want := []byte{1, 0, 65, 0, 2, 13, 5, 2, 0, 34, 1, 2, 2, 0, 0, 0, 0x2c, 1, 1, 0, 13, 2, 0x2d, 1, 1, 1, 2, 1}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
}

func TestAppendCreepSendsLooksThatChanged(t *testing.T) {
	c := &engine.Clip{TilesW: 5, TilesH: 5, Creep: []engine.CreepStep{{Frame: 0, Tiles: []uint16{12}}, {Frame: 16, Tiles: []uint16{13}}, {Frame: 32, Tiles: []uint16{12, 13}}}}
	b := appendCreep(nil, c)
	le := binary.LittleEndian
	o := 3 + int(b[2])
	if w := le.Uint16(b); w != 5 || le.Uint32(b[o:]) != 3 {
		t.Fatalf("width %d, %d steps", w, le.Uint32(b[o:]))
	}
	o += 4
	looks := map[uint16]uint8{}
	sent := []int{}
	for range 3 {
		n := int(le.Uint32(b[o+2:]))
		o += 6
		sent = append(sent, n)
		for range n {
			looks[le.Uint16(b[o:])] = b[o+2]
			o += 3
		}
		if len(sent) == 2 {
			if looks[12] != creepWhole || looks[13] != creepWhole || looks[11] == 0 || looks[14] == 0 || looks[14] == creepWhole {
				t.Fatalf("two tiles of creep with edges on both sides: %v", looks)
			}
		}
	}
	for i, look := range looks {
		if look != 0 {
			t.Fatalf("tile %d still drawn as %d once the creep is gone", i, look)
		}
	}
	if o != len(b) || sent[1] >= len(looks) {
		t.Fatalf("read %d of %d bytes, steps of %v tiles", o, len(b), sent)
	}
}

func TestPlayerColorsAreTheOnesTheNamesShow(t *testing.T) {
	rec := librarytest.Replay(librarytest.WithPlayer("Bisu"), librarytest.WithPlayer("Flash"))
	rec.Players[0].Slot, rec.Players[0].Color = 1, library.Strings.Intern("Olive")
	rec.Players[1].Slot, rec.Players[1].Color = 2, library.Strings.Intern("no such colour")
	got := playerColors(rec, [12]int32{4, 5, 6})
	if slotRGB(got[1]) != 0x787800 || got[0] != 4 || got[2] != 6 {
		t.Fatalf("colours %v", got)
	}
}

func TestWithMainsPairsEachNaturalWithItsOwnMain(t *testing.T) {
	layout := &models.MapContextLayout{Bases: []models.MapContextBase{
		{Name: "1", Kind: "start", NaturalExpansion: "1 natural"}, {Name: "12", Kind: "start"}, {Name: "1 natural", Kind: "natural"},
	}}
	bases := withMains([]moments.Base{{Kind: moments.BaseStart}, {Kind: moments.BaseStart}, {Kind: moments.BaseNatural}}, layout)
	if len(bases[0].Mains) != 0 || !slices.Equal(bases[2].Mains, []int{0}) {
		t.Fatalf("mains %+v", bases)
	}
	if got := withMains([]moments.Base{{Kind: moments.BaseNatural}}, layout); got[0].Mains != nil {
		t.Fatalf("a layout of another map: %+v", got)
	}
}
