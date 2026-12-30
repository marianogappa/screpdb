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
		dat[soundCount*5+i] = byte(0x10 * (i % 2))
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
		alone  bool
		err    error
	}{
		{0, "new", 50, false, nil},
		{1, "sd", 51, true, nil},
		{2, "", 0, false, ErrNoSound},
		{3, "", 0, false, ErrNoSound},
		{-1, "", 0, false, ErrNoSound},
		{soundCount, "", 0, false, ErrNoSound},
	} {
		got, err := l.Sound(c.id)
		if string(got.Wav) != c.want || got.Volume != c.volume || got.Alone != c.alone || !errors.Is(err, c.err) {
			t.Errorf("sound %d: %+v %v, want %+v", c.id, got, err, c)
		}
	}
}

func TestSoundWithoutTables(t *testing.T) {
	if _, err := (&Library{src: fakeSource{}}).Sound(1); err == nil {
		t.Fatal("want an error with no sfxdata")
	}
}
