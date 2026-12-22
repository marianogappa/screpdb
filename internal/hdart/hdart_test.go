package hdart

import (
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"github.com/marianogappa/screpdb/internal/casc"
)

type fakeSource map[string][]byte

func (f fakeSource) ReadFile(name string) ([]byte, error) {
	if b, ok := f[name]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("%w: %s", casc.ErrNotFound, name)
}

func dds(format string, w, h int) []byte {
	b := make([]byte, ddsHeaderSize)
	copy(b, "DDS ")
	binary.LittleEndian.PutUint32(b[12:], uint32(h))
	binary.LittleEndian.PutUint32(b[16:], uint32(w))
	copy(b[84:], format)
	block := 16
	if format == "DXT1" {
		block = 8
	}
	return append(b, make([]byte, w/4*h/4*block)...)
}

// animBlob builds a main_NNN.anim with one frame and the given layers; frames 0 makes a reference entry.
func animBlob(frames int, layers map[string][]byte) []byte {
	b := make([]byte, animHeaderSize+12+animLayerSlots*12)
	copy(b, animMagic)
	names := []string{"diffuse", "bright", "teamcolor"}
	for i, n := range names {
		copy(b[12+i*32:], n)
	}
	e := b[animHeaderSize:]
	binary.LittleEndian.PutUint16(e, uint16(frames))
	binary.LittleEndian.PutUint16(e[4:], 96)
	binary.LittleEndian.PutUint16(e[6:], 80)
	for i, n := range names {
		data, ok := layers[n]
		if !ok {
			continue
		}
		binary.LittleEndian.PutUint32(e[12+i*12:], uint32(len(b)))
		binary.LittleEndian.PutUint32(e[12+i*12+4:], uint32(len(data)))
		b = append(b, data...)
		e = b[animHeaderSize:]
	}
	binary.LittleEndian.PutUint32(e[8:], uint32(len(b)))
	frame := make([]byte, 16)
	binary.LittleEndian.PutUint16(frame[0:], 8)
	xOff := int16(-6)
	binary.LittleEndian.PutUint16(frame[4:], uint16(xOff))
	binary.LittleEndian.PutUint16(frame[8:], 16)
	binary.LittleEndian.PutUint16(frame[10:], 12)
	return append(b, frame...)
}

// imagesTables gives images 0 and 1 the same grp and image 2 its own.
func imagesTables() fakeSource {
	dat := make([]byte, imageCount*(remapAt+1))
	binary.LittleEndian.PutUint32(dat[0:], 1)
	binary.LittleEndian.PutUint32(dat[4:], 1)
	binary.LittleEndian.PutUint32(dat[8:], 2)
	tbl := []byte{2, 0, 6, 0, 13, 0}
	tbl = append(tbl, "a.grp\x00B.grp\x00"...)
	return fakeSource{"arr/images.dat": dat, "arr/images.tbl": tbl}
}

func TestEncodedFallsBackToAnImageSharingTheGrp(t *testing.T) {
	src := imagesTables()
	src["HD2/anim/main_000.anim"] = animBlob(0, nil)
	src["HD2/anim/main_001.anim"] = animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 8, 4), "teamcolor": dds("DXT1", 8, 4)})
	l, err := New(src, "build")
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Encoded(0)
	if err != nil {
		t.Fatal(err)
	}
	if string(b[:4]) != wireMagic || binary.LittleEndian.Uint16(b[4:]) != 96 || binary.LittleEndian.Uint16(b[8:]) != 8 {
		t.Fatalf("header % x", b[:18])
	}
	if b[14] != 5 || b[15] != 1 {
		t.Fatalf("formats %d %d", b[14], b[15])
	}
	if xOff := int16(binary.LittleEndian.Uint16(b[18+8:])); xOff != -6 {
		t.Fatalf("frame x offset %d", xOff)
	}
	if n := binary.LittleEndian.Uint32(b[30:]); n != 2*16 {
		t.Fatalf("diffuse length %d", n)
	}
	if _, err := l.Encoded(2); !errors.Is(err, ErrNoArt) {
		t.Fatalf("image without art: %v", err)
	}
	if _, err := l.Encoded(-1); !errors.Is(err, ErrNoArt) {
		t.Fatalf("out of range: %v", err)
	}
}

func TestBorrowedArtBurnsInItsOwnColours(t *testing.T) {
	src := imagesTables()
	dat := src["arr/images.dat"]
	binary.LittleEndian.PutUint32(dat[3*4:], 1)
	dat[imageCount*remapAt+1] = 1
	dat[imageCount*remapAt] = 4
	dat[imageCount*remapAt+3] = 4
	src["HD2/anim/main_000.anim"] = animBlob(0, nil)
	src["HD2/anim/main_001.anim"] = animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 8, 4)})
	src["HD2/anim/main_003.anim"] = animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 4, 4)})
	l, err := New(src, "build")
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Encoded(0)
	if err != nil {
		t.Fatal(err)
	}
	if w := binary.LittleEndian.Uint16(b[8:]); w != 4 {
		t.Fatalf("image 0 burns blue like image 3, got the art %d wide", w)
	}
}

func TestEncodedWithoutTeamColour(t *testing.T) {
	src := imagesTables()
	src["HD2/anim/main_002.anim"] = animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 4, 4), "teamcolor": dds("DXT1", 8, 8)})
	l, err := New(src, "build")
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Encoded(2)
	if err != nil {
		t.Fatal(err)
	}
	if b[15] != 0 || binary.LittleEndian.Uint32(b[len(b)-4:]) != 0 {
		t.Fatal("a team-colour layer of another size must be dropped")
	}
}

func TestParseAnimRejectsBrokenFiles(t *testing.T) {
	for name, raw := range map[string][]byte{
		"short":      []byte("ANIM"),
		"no diffuse": animBlob(1, map[string][]byte{"teamcolor": dds("DXT1", 4, 4)}),
		"not dds":    animBlob(1, map[string][]byte{"diffuse": make([]byte, 200)}),
		"odd size":   animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 6, 4)}),
		"bad format": animBlob(1, map[string][]byte{"diffuse": dds("ARGB", 4, 4)}),
		"truncated":  animBlob(1, map[string][]byte{"diffuse": dds("DXT5", 4, 4)[:ddsHeaderSize+4]}),
	} {
		if _, err := parseAnim(raw); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

func TestCacheEvictsTheOldest(t *testing.T) {
	l := &Library{cache: map[int][]byte{}, limit: 10}
	l.store(1, make([]byte, 6))
	l.store(2, make([]byte, 3))
	l.touch(1)
	l.store(3, make([]byte, 4))
	if _, ok := l.cache[2]; ok {
		t.Fatal("2 was least recently used")
	}
	if _, ok := l.cache[1]; !ok {
		t.Fatal("1 was touched")
	}
}

func TestNewNeedsTheImageTables(t *testing.T) {
	if _, err := New(fakeSource{}, ""); err == nil {
		t.Fatal("no images.dat")
	}
	src := imagesTables()
	src["arr/images.dat"] = []byte{1}
	if _, err := New(src, ""); err == nil {
		t.Fatal("short images.dat")
	}
}
