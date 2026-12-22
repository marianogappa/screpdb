package hdart

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/marianogappa/screpdb/internal/casc"
	"github.com/marianogappa/screpdb/internal/gamedata"
)

// ErrNoSound is a sound id the install has no file for.
var ErrNoSound = errors.New("hdart: no file for this sound")

// soundCount is sfxdata.dat's entries: a u32 file name per entry, then a byte of flags we skip, a byte
// of flags, a u16 race and a byte of volume, each field for every entry in turn.
const soundCount = 1144

type soundTable struct {
	once   sync.Once
	names  []string
	volume []uint8
	err    error
}

func (l *Library) sounds() *soundTable {
	st := &l.soundTable
	st.once.Do(func() { st.names, st.volume, st.err = readSoundTable(l.src) })
	return st
}

func readSoundTable(src Source) ([]string, []uint8, error) {
	dat, err := src.ReadFile("arr/sfxdata.dat")
	if err != nil {
		return nil, nil, err
	}
	tbl, err := src.ReadFile("arr/sfxdata.tbl")
	if err != nil {
		return nil, nil, err
	}
	if len(dat) < soundCount*9 {
		return nil, nil, fmt.Errorf("hdart: sfxdata.dat is %d bytes", len(dat))
	}
	strs, err := gamedata.ParseTable(tbl)
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, soundCount)
	volume := make([]uint8, soundCount)
	for i := range soundCount {
		idx := int(uint32(dat[i*4]) | uint32(dat[i*4+1])<<8 | uint32(dat[i*4+2])<<16 | uint32(dat[i*4+3])<<24)
		if idx >= 1 && idx <= len(strs) {
			names[i] = strs[idx-1]
		}
		volume[i] = dat[soundCount*8+i]
	}
	return names, volume, nil
}

// Sound is the wav file of an sfxdata entry and its volume, 0 to 100: the remastered recording when the
// install has one, the original otherwise.
func (l *Library) Sound(id int) ([]byte, int, error) {
	st := l.sounds()
	if st.err != nil {
		return nil, 0, st.err
	}
	if id < 0 || id >= soundCount || strings.TrimSpace(st.names[id]) == "" {
		return nil, 0, ErrNoSound
	}
	for _, dir := range []string{"sound/", "SD/sound/"} {
		b, err := l.src.ReadFile(dir + st.names[id])
		if errors.Is(err, casc.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		return b, int(st.volume[id]), nil
	}
	return nil, 0, ErrNoSound
}
