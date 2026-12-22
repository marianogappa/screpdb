package hdart

import (
	"encoding/binary"
	"errors"
	"testing"
)

func soundFiles(names ...string) fakeSource {
	tbl := binary.LittleEndian.AppendUint16(nil, uint16(len(names)))
	off := 2 + 2*len(names)
	for _, n := range names {
		tbl = binary.LittleEndian.AppendUint16(tbl, uint16(off))
		off += len(n) + 1
	}
	for _, n := range names {
		tbl = append(append(tbl, n...), 0)
	}
	dat := make([]byte, soundCount*9)
	for i := range names {
		binary.LittleEndian.PutUint32(dat[i*4:], uint32(i+1))
		dat[soundCount*8+i] = byte(50 + i)
	}
	return fakeSource{"arr/sfxdata.dat": dat, "arr/sfxdata.tbl": tbl}
}

func TestSoundPrefersTheRemasteredRecording(t *testing.T) {
	src := soundFiles(`Misc\Buzz.wav`, `Bullet\Old.wav`, `Gone.wav`)
	src[`sound/Misc\Buzz.wav`] = []byte("new")
	src[`SD/sound/Misc\Buzz.wav`] = []byte("old")
	src[`SD/sound/Bullet\Old.wav`] = []byte("sd")
	l := &Library{src: src}
	for _, c := range []struct {
		id     int
		want   string
		volume int
		err    error
	}{
		{0, "new", 50, nil},
		{1, "sd", 51, nil},
		{2, "", 0, ErrNoSound},
		{3, "", 0, ErrNoSound},
		{-1, "", 0, ErrNoSound},
		{soundCount, "", 0, ErrNoSound},
	} {
		b, volume, err := l.Sound(c.id)
		if string(b) != c.want || volume != c.volume || !errors.Is(err, c.err) {
			t.Errorf("sound %d: %q %d %v, want %q %d %v", c.id, b, volume, err, c.want, c.volume, c.err)
		}
	}
}

func TestSoundWithoutTables(t *testing.T) {
	if _, _, err := (&Library{src: fakeSource{}}).Sound(1); err == nil {
		t.Fatal("want an error with no sfxdata")
	}
}
