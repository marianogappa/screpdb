package dashboard

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
	"github.com/icza/screp/rep/repcore"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/gamedata"
	"github.com/marianogappa/screpdb/internal/hdart"
)

// featureFlagHDClips turns on the animated HD game clips on game events.
const featureFlagHDClips = "hd_clips"

const clipMagic = "CLP1"

type hdArtHolder struct {
	once sync.Once
	lib  *hdart.Library
	err  error
	// open is gamedata.FindInstall plus hdart.Open outside tests.
	open func() (*hdart.Library, error)
}

func (h *hdArtHolder) get() (*hdart.Library, error) {
	h.once.Do(func() {
		open := h.open
		if open == nil {
			open = openInstalledArt
		}
		h.lib, h.err = open()
	})
	return h.lib, h.err
}

func openInstalledArt() (*hdart.Library, error) {
	dir, err := gamedata.FindInstall()
	if err != nil {
		return nil, err
	}
	return hdart.Open(dir)
}

func (d *Dashboard) handlerHDAnim(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["imageID"])
	if err != nil {
		http.Error(w, "bad image id", http.StatusBadRequest)
		return
	}
	lib, err := d.hdArt.get()
	if err != nil {
		http.Error(w, "no StarCraft: Remastered install", http.StatusNotFound)
		return
	}
	b, err := lib.Encoded(id)
	if errors.Is(err, hdart.ErrNoArt) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

type clipKey struct {
	checksum [32]byte
	from, to int32
	view     image.Rectangle
}

const recentClips = 6

type clipMemo struct {
	mu    sync.Mutex
	order []clipKey
	byKey map[clipKey][]byte
}

func (m *clipMemo) get(k clipKey) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.byKey[k]
	return b, ok
}

func (m *clipMemo) put(k clipKey, b []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.byKey == nil {
		m.byKey = map[clipKey][]byte{}
	}
	if _, ok := m.byKey[k]; !ok {
		if len(m.order) >= recentClips {
			delete(m.byKey, m.order[0])
			m.order = m.order[1:]
		}
		m.order = append(m.order, k)
	}
	m.byKey[k] = b
}

// handlerGameClip answers from, to (frames) and x, y, w, h (map pixels) with the gzipped clip (encodeClip).
func (d *Dashboard) handlerGameClip(w http.ResponseWriter, r *http.Request) {
	if !d.featureFlagEnabled(r.Context(), featureFlagHDClips) {
		http.Error(w, "HD clips are off", http.StatusNotFound)
		return
	}
	replayID, err := strconv.ParseInt(mux.Vars(r)["replayID"], 10, 64)
	if err != nil {
		http.Error(w, "bad replay id", http.StatusBadRequest)
		return
	}
	q := r.URL.Query()
	nums := map[string]int{}
	for _, name := range []string{"from", "to", "x", "y", "w", "h"} {
		v, err := strconv.Atoi(q.Get(name))
		if err != nil {
			http.Error(w, "bad "+name, http.StatusBadRequest)
			return
		}
		nums[name] = v
	}
	if nums["w"] <= 0 || nums["h"] <= 0 {
		http.Error(w, "empty view", http.StatusBadRequest)
		return
	}
	runner := d.enginePass.get()
	if runner == nil || d.library == nil {
		http.Error(w, "the engine is off", http.StatusServiceUnavailable)
		return
	}
	rec, ok := d.library.lib.Snapshot().ByID(replayID)
	if !ok {
		http.Error(w, "no such game", http.StatusNotFound)
		return
	}
	k := clipKey{
		checksum: rec.Checksum, from: int32(nums["from"]), to: int32(nums["to"]),
		view: image.Rect(nums["x"], nums["y"], nums["x"]+nums["w"], nums["y"]+nums["h"]),
	}
	body, ok := d.clips.get(k)
	if !ok {
		clip, err := runner.Clip(r.Context(), k.checksum, rec.Path(), k.from, k.to, k.view)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if body, err = gzipped(encodeClip(clip)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.clips.put(k, body)
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(body)
}

// encodeClip lays a clip out for the clip player (hdClip.js reads it), little-endian:
//
//	"CLP1", u32 from frame, u16 frame count, u16 0, i32 view x0, y0, x1, y1, 12 × u32 slot RGB
//	per frame: u16 draw count, then per draw: u16 image, u16 frame, i16 x, i16 y, u8 flags (1: flipped),
//	u8 modifier, u8 modifier data, u8 owner
func encodeClip(c *engine.Clip) []byte {
	n := 4 + 8 + 16 + 48
	for _, f := range c.Frames {
		n += 2 + len(f)*12
	}
	b := make([]byte, 0, n)
	b = append(b, clipMagic...)
	b = binary.LittleEndian.AppendUint32(b, uint32(c.From))
	b = binary.LittleEndian.AppendUint16(b, uint16(len(c.Frames)))
	b = binary.LittleEndian.AppendUint16(b, 0)
	for _, v := range []int{c.View.Min.X, c.View.Min.Y, c.View.Max.X, c.View.Max.Y} {
		b = binary.LittleEndian.AppendUint32(b, uint32(int32(v)))
	}
	for _, id := range c.Colors {
		b = binary.LittleEndian.AppendUint32(b, slotRGB(id))
	}
	for _, f := range c.Frames {
		b = binary.LittleEndian.AppendUint16(b, uint16(len(f)))
		for _, dr := range f {
			b = binary.LittleEndian.AppendUint16(b, dr.Image)
			b = binary.LittleEndian.AppendUint16(b, dr.Frame)
			b = binary.LittleEndian.AppendUint16(b, uint16(dr.X))
			b = binary.LittleEndian.AppendUint16(b, uint16(dr.Y))
			flags := byte(0)
			if dr.Flipped {
				flags = 1
			}
			b = append(b, flags, dr.Modifier, dr.ModData, dr.Owner)
		}
	}
	return b
}

// slotRGB is the colour the game gives a slot's colour ID; an ID screp does not know is grey.
func slotRGB(id int32) uint32 {
	for _, c := range repcore.Colors {
		if int32(c.ID) == id {
			return c.RGB
		}
	}
	return 0x808080
}

func gzipped(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(b); err != nil {
		return nil, fmt.Errorf("gzip clip: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
