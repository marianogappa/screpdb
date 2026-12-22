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
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/hdart"
)

func TestEncodeClip(t *testing.T) {
	c := &engine.Clip{
		From: 1000,
		View: image.Rect(-8, 16, 640, 480),
		Frames: [][]engine.Draw{
			{{Image: 239, Frame: 13, X: -5, Y: 700, Flipped: true, Modifier: 10, ModData: 3, Owner: 1}},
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
	want := []byte{239, 0, 13, 0, 0xfb, 0xff, 0xbc, 0x02, 1, 10, 3, 1}
	if !bytes.Equal(d[10:22], want) {
		t.Fatalf("draw % x, want % x", d[10:22], want)
	}
	if n := binary.LittleEndian.Uint16(d[22:]); n != 0 || !bytes.Equal(d[24:32], make([]byte, 8)) {
		t.Fatalf("second frame: %d draws", n)
	}
	sounds := d[32:]
	if want := []byte{1, 0, 0, 0, 1, 0, 0x2c, 0x01, 0xfe, 0xff, 9, 0}; !bytes.Equal(sounds, want) {
		t.Fatalf("sounds % x, want % x", sounds, want)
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

func TestClipMemoKeepsTheRecentOnes(t *testing.T) {
	var m clipMemo
	for i := range recentClips + 1 {
		m.put(clipKey{from: int32(i)}, []byte{byte(i)})
	}
	if _, ok := m.get(clipKey{from: 0}); ok {
		t.Fatal("the oldest clip should be gone")
	}
	m.put(clipKey{from: recentClips}, []byte{9})
	if b, ok := m.get(clipKey{from: recentClips}); !ok || b[0] != 9 {
		t.Fatal("a clip put again is replaced")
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
	if rec := get("/api/custom/games/1/clip?from=0&to=10&x=0&y=0&w=10&h=10"); rec.Code != http.StatusNotFound {
		t.Fatalf("flag off: %d", rec.Code)
	}
	putFeatureFlag(t, r, featureFlagHDClips, true)
	t.Cleanup(func() { putFeatureFlag(t, r, featureFlagHDClips, false) })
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
		return hdart.New(fakeArt{"arr/images.dat": make([]byte, 999*4), "arr/images.tbl": {0, 0}}, "b")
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
	src := fakeArt{"arr/images.dat": make([]byte, 999*4), "arr/images.tbl": {0, 0}, "arr/sfxdata.dat": dat, "arr/sfxdata.tbl": tbl, "sound/a": []byte("RIFF")}
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) { return hdart.New(src, "b") }}
	if code := get("/api/custom/hd/sound/x").Code; code != http.StatusBadRequest {
		t.Fatalf("bad id: %d", code)
	}
	if code := get("/api/custom/hd/sound/5").Code; code != http.StatusNotFound {
		t.Fatalf("no such sound: %d", code)
	}
	rec := get("/api/custom/hd/sound/0")
	if rec.Code != http.StatusOK || rec.Body.String() != "RIFF" || rec.Header().Get("X-Sound-Volume") != "70" {
		t.Fatalf("sound: %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("X-Sound-Volume"))
	}
	delete(src, "arr/sfxdata.dat")
	d.hdArt = hdArtHolder{open: func() (*hdart.Library, error) { return hdart.New(src, "b") }}
	if code := get("/api/custom/hd/sound/0").Code; code != http.StatusInternalServerError {
		t.Fatalf("no tables: %d", code)
	}
}
