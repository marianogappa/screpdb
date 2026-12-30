package hdart

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/marianogappa/screpdb/internal/casc"
	"github.com/marianogappa/screpdb/internal/gamedata"
)

const imageCount = 999

// ErrNoArt is an image with no HD2 anim of its own or of an image sharing its grp.
var ErrNoArt = errors.New("hdart: no HD2 anim for this image")

// Source reads a file of the install by its CASC path.
type Source interface {
	ReadFile(name string) ([]byte, error)
}

// Library serves the anims of one install, keeping the most recently encoded ones in memory.
type Library struct {
	src      Source
	Build    string
	grpNames []string
	remaps   []byte

	mu      sync.Mutex
	cache   map[int][]byte
	order   []int
	bytes   int
	limit   int
	loading map[int]*sync.WaitGroup

	soundTable soundTable
}

// cacheLimit holds the anims several pages may ask for at about the same time. The browser keeps each one it has read
// for a day, so more would only sit in memory.
const cacheLimit = 24 << 20

func Open(installDir string) (*Library, error) {
	s, err := casc.Open(installDir)
	if err != nil {
		return nil, err
	}
	l, err := New(s, s.BuildKey)
	if err != nil {
		s.Close()
		return nil, err
	}
	return l, nil
}

// New reads the image tables of src, the install of build.
func New(src Source, build string) (*Library, error) {
	dat, err := src.ReadFile("arr/images.dat")
	if err != nil {
		return nil, err
	}
	tbl, err := src.ReadFile("arr/images.tbl")
	if err != nil {
		return nil, err
	}
	names, err := gamedata.ParseTable(tbl)
	if err != nil {
		return nil, err
	}
	if len(dat) < imageCount*remapAt+imageCount {
		return nil, fmt.Errorf("hdart: images.dat is %d bytes", len(dat))
	}
	grps := make([]string, imageCount)
	for i := range grps {
		idx := int(binary.LittleEndian.Uint32(dat[i*4:]))
		if idx >= 1 && idx <= len(names) {
			grps[i] = strings.ToLower(names[idx-1])
		}
	}
	remaps := slices.Clone(dat[imageCount*remapAt : imageCount*remapAt+imageCount])
	return &Library{src: src, Build: build, grpNames: grps, remaps: remaps, cache: map[int][]byte{}, limit: cacheLimit, loading: map[int]*sync.WaitGroup{}}, nil
}

// Encoded is the wire form of an image's anim (see Encode), read once and kept while it is recent.
func (l *Library) Encoded(imageID int) ([]byte, error) {
	if imageID < 0 || imageID >= imageCount {
		return nil, ErrNoArt
	}
	for {
		l.mu.Lock()
		if b, ok := l.cache[imageID]; ok {
			l.touch(imageID)
			l.mu.Unlock()
			return b, nil
		}
		wg, busy := l.loading[imageID]
		if !busy {
			wg = &sync.WaitGroup{}
			wg.Add(1)
			l.loading[imageID] = wg
			l.mu.Unlock()
			break
		}
		l.mu.Unlock()
		wg.Wait()
	}
	a, err := l.anim(imageID)
	var b []byte
	if err == nil {
		b = Encode(a)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loading[imageID].Done()
	delete(l.loading, imageID)
	if err != nil {
		return nil, err
	}
	l.store(imageID, b)
	return b, nil
}

// remapAt is where images.dat's remapping column starts, in columns of imageCount bytes: after the u32 grp
// column and five u8 ones.
const remapAt = 9

// anim reads an image's anim, falling back to an image that shares its grp: several images.dat ids
// share one grp and only one of them ships the anim (the Dark Templar's 933 and 129, the Lurker's 921 and 920).
// A sibling burning in the same colours goes first: the HD art has each remapping's colours painted in, and a
// Protoss building's blue flames share their grp with a Terran building's orange ones.
func (l *Library) anim(imageID int) (*Anim, error) {
	candidates := []int{imageID}
	if grp := l.grpNames[imageID]; grp != "" {
		for i, g := range l.grpNames {
			if i != imageID && g == grp {
				candidates = append(candidates, i)
			}
		}
	}
	slices.SortStableFunc(candidates[1:], func(a, b int) int {
		return cmp.Compare(l.remapRank(imageID, a), l.remapRank(imageID, b))
	})
	for _, id := range candidates {
		raw, err := l.src.ReadFile(fmt.Sprintf("HD2/anim/main_%03d.anim", id))
		if errors.Is(err, casc.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		a, err := parseAnim(raw)
		if errors.Is(err, errReference) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("main_%03d.anim: %w", id, err)
		}
		return a, nil
	}
	return nil, ErrNoArt
}

func (l *Library) remapRank(of, sibling int) int {
	if len(l.remaps) > max(of, sibling) && l.remaps[of] == l.remaps[sibling] {
		return 0
	}
	return 1
}

func (l *Library) touch(id int) {
	for i, v := range l.order {
		if v == id {
			l.order = append(append(l.order[:i:i], l.order[i+1:]...), id)
			return
		}
	}
}

func (l *Library) store(id int, b []byte) {
	l.cache[id] = b
	l.order = append(l.order, id)
	l.bytes += len(b)
	for l.bytes > l.limit && len(l.order) > 1 {
		old := l.order[0]
		l.order = l.order[1:]
		l.bytes -= len(l.cache[old])
		delete(l.cache, old)
	}
}

// Clear frees the anims kept in memory; the next one asked for is read from the install again.
func (l *Library) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cache, l.order, l.bytes = map[int][]byte{}, nil, 0
}

// Close releases the install's archive files.
func (l *Library) Close() error {
	if c, ok := l.src.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}
