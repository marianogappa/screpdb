package dashboard

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/icza/screp/rep/repcmd"
	"image"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
	"github.com/icza/screp/rep/repcore"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/enginepass"
	"github.com/marianogappa/screpdb/internal/gamedata"
	"github.com/marianogappa/screpdb/internal/hdart"
	"github.com/marianogappa/screpdb/internal/library"
)

const clipMagic = "CLP3"

type hdArtHolder struct {
	mu   sync.Mutex
	done bool
	lib  *hdart.Library
	err  error
	// open is gamedata.FindInstall plus hdart.Open outside tests.
	open func() (*hdart.Library, error)
}

func (h *hdArtHolder) get() (*hdart.Library, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.done {
		open := h.open
		if open == nil {
			open = openInstalledArt
		}
		h.lib, h.err = open()
		h.done = true
	}
	return h.lib, h.err
}

// clear frees the art kept in memory, if any was read.
func (h *hdArtHolder) clear() {
	h.mu.Lock()
	lib := h.lib
	h.mu.Unlock()
	if lib != nil {
		lib.Clear()
	}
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

// handlerHDSound serves one of the game's sounds, by its sfxdata id, from the install, with its volume and whether
// only one of it plays at a time.
func (d *Dashboard) handlerHDSound(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["soundID"])
	if err != nil {
		http.Error(w, "bad sound id", http.StatusBadRequest)
		return
	}
	lib, err := d.hdArt.get()
	if err != nil {
		http.Error(w, "no StarCraft: Remastered install", http.StatusNotFound)
		return
	}
	sound, err := lib.Sound(id)
	if errors.Is(err, hdart.ErrNoSound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("X-Sound-Volume", strconv.Itoa(sound.Volume))
	if sound.Alone {
		w.Header().Set("X-Sound-Alone", "1")
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(sound.Wav)
}

type clipKey struct {
	checksum       [32]byte
	from, to, keep int32
	view, focus    image.Rectangle
	subject        string
}

// quietPadFrames is how long a clip runs on once the fighting in view stops: two seconds.
const quietPadFrames = 48

// clipMemoBytes bounds the clips kept for a page that asks for one again. The browser keeps its own copies, so a few
// are enough.
const clipMemoBytes = 16 << 20

type clipMemo struct {
	mu    sync.Mutex
	order []clipKey
	byKey map[clipKey][]byte
	bytes int
}

func (m *clipMemo) get(k clipKey) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.byKey[k]
	if ok {
		m.order = append(slices.DeleteFunc(m.order, func(o clipKey) bool { return o == k }), k)
	}
	return b, ok
}

func (m *clipMemo) put(k clipKey, b []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byKey[k]; ok || len(b) > clipMemoBytes {
		return
	}
	if m.byKey == nil {
		m.byKey = map[clipKey][]byte{}
	}
	m.byKey[k] = b
	m.order = append(m.order, k)
	m.bytes += len(b)
	for m.bytes > clipMemoBytes {
		m.bytes -= len(m.byKey[m.order[0]])
		delete(m.byKey, m.order[0])
		m.order = m.order[1:]
	}
}

func (m *clipMemo) clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byKey, m.order, m.bytes = nil, nil, 0
}

// clipAheadHeader marks a request for a clip the page loads before it needs it. It is a header rather than part of
// the address so that the browser finds the clip again when the page does need it.
const clipAheadHeader = "X-Clip-Ahead"

// handlerGameClip answers from, to (frames) and x, y, w, h (map pixels) with the gzipped clip (encodeClip).
// With keep (a frame), the clip stops once the fighting does, but not before keep.
func (d *Dashboard) handlerGameClip(w http.ResponseWriter, r *http.Request) {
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
	keep := nums["to"]
	if v := q.Get("keep"); v != "" {
		if keep, err = strconv.Atoi(v); err != nil {
			http.Error(w, "bad keep", http.StatusBadRequest)
			return
		}
	}
	var focus image.Rectangle
	if q.Has("fx") {
		f := map[string]int{}
		for _, name := range []string{"fx", "fy", "fw", "fh"} {
			v, err := strconv.Atoi(q.Get(name))
			if err != nil {
				http.Error(w, "bad "+name, http.StatusBadRequest)
				return
			}
			f[name] = v
		}
		focus = image.Rect(f["fx"], f["fy"], f["fx"]+f["fw"], f["fy"]+f["fh"])
	}
	subject, err := parseClipSubject(q.Get("subject"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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
	k := clipKey{focus: focus, subject: q.Get("subject"),
		checksum: rec.Checksum, from: int32(nums["from"]), to: int32(nums["to"]), keep: int32(keep),
		view: image.Rect(nums["x"], nums["y"], nums["x"]+nums["w"], nums["y"]+nums["h"]),
	}
	cacheControl := "private, max-age=3600"
	body, ok := d.clips.get(k)
	if !ok {
		ahead := r.Header.Get(clipAheadHeader) != ""
		// Until the pass ends the clip would have to be made again for its deaths: only one someone watches is worth it.
		if ahead && runner.Pending(replayID) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		clip, err := runner.Clip(r.Context(), enginepass.ClipRequest{Checksum: k.checksum, Path: rec.Path(), From: k.from, To: k.to, View: k.view, Subject: subject, Ahead: ahead})
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		clip.Colors = playerColors(rec, clip.Colors)
		clip.FollowFightIn(k.focus)
		clip.TrimQuietTail(k.keep, quietPadFrames)
		clip.FollowSubject(k.focus)
		dg, _ := d.engineDigest(replayID)
		if body, err = gzipped(appendUnitTracks(appendCameraCues(encodeClip(clip), clip, clipDeaths(dg, clip), clipPlayers(rec)), clip)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// A clip played before the engine pass ends has no deaths yet, so it is not kept: the next one will.
		if dg == nil && runner.Pending(replayID) {
			cacheControl = "no-store"
		} else {
			d.clips.put(k, body)
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Cache-Control", cacheControl)
	_, _ = w.Write(body)
}

// parseClipSubject reads a clip's subject as "slot:type.type:unit.unit" (workflowEngineSubject), or nil for "".
func parseClipSubject(v string) (*engine.Subject, error) {
	if v == "" {
		return nil, nil
	}
	parts := strings.Split(v, ":")
	if len(parts) != 3 {
		return nil, fmt.Errorf("bad subject")
	}
	slot, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("bad subject slot")
	}
	s := &engine.Subject{Owner: int8(slot), Types: map[uint16]bool{}, Units: map[uint32]bool{}}
	for _, t := range strings.Split(parts[1], ".") {
		if n, err := strconv.ParseUint(t, 10, 16); err == nil {
			s.Types[uint16(n)] = true
		}
	}
	for _, u := range strings.Split(parts[2], ".") {
		if n, err := strconv.ParseUint(u, 10, 32); err == nil {
			s.Units[uint32(n)] = true
		}
	}
	return s, nil
}

// encodeClip lays a clip out for the clip player (hdClip.js reads it), little-endian:
//
//	"CLP3", u32 from frame, u16 frame count, u16 0, i32 view x0, y0, x1, y1, 12 × u32 slot RGB
//	per frame: u16 draw count, i16 action x0, y0, x1, y1 (all 0: no action), then per draw: u16 image,
//	u16 frame, i16 x, i16 y, u8 flags (1: flipped), u8 modifier, u8 modifier data, u8 owner, u16 unit, u8
//	players shown it
//	then u32 sound count, per sound: u16 frame (from the clip's first), u16 sfxdata id, i16 x, i16 y
func encodeClip(c *engine.Clip) []byte {
	n := 4 + 8 + 16 + 48
	for _, f := range c.Frames {
		n += 10 + len(f)*15
	}
	n += 4 + len(c.Sounds)*8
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
	for i, f := range c.Frames {
		b = binary.LittleEndian.AppendUint16(b, uint16(len(f)))
		var a image.Rectangle
		if i < len(c.Action) {
			a = c.Action[i]
		}
		for _, v := range []int{a.Min.X, a.Min.Y, a.Max.X, a.Max.Y} {
			b = binary.LittleEndian.AppendUint16(b, uint16(int16(v)))
		}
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
			b = binary.LittleEndian.AppendUint16(b, dr.Unit)
			b = append(b, dr.Seen)
		}
	}
	b = binary.LittleEndian.AppendUint32(b, uint32(len(c.Sounds)))
	for _, s := range c.Sounds {
		b = binary.LittleEndian.AppendUint16(b, uint16(s.Frame))
		b = binary.LittleEndian.AppendUint16(b, s.ID)
		b = binary.LittleEndian.AppendUint16(b, uint16(s.X))
		b = binary.LittleEndian.AppendUint16(b, uint16(s.Y))
	}
	return b
}

// cameraDeath is a unit that died in a clip: where, whose, by whose hand and what it cost.
type cameraDeath struct {
	frame         int32
	owner, killer int8
	x, y          int32
	value         int32
	unitType      uint16
	killerType    uint16
}

type cameraPlayer struct {
	slot     uint8
	playerID int64
}

// clipDeaths are the deaths of units that cost something during the clip, from the game's digest.
func clipDeaths(dg *engine.Digest, c *engine.Clip) []cameraDeath {
	if dg == nil {
		return nil
	}
	to := c.From + int32(len(c.Frames))
	var out []cameraDeath
	for _, x := range dg.Deaths {
		if x.Frame < c.From || x.Frame >= to || x.Owner < 0 {
			continue
		}
		if v := engine.CostOf(x.Type).Value(); v > 0 {
			out = append(out, cameraDeath{frame: x.Frame - c.From, owner: x.Owner, killer: x.KillerOwner, x: x.X, y: x.Y, value: v, unitType: x.Type, killerType: x.KillerType})
		}
	}
	return out
}

func clipPlayers(rec *library.Replay) []cameraPlayer {
	var out []cameraPlayer
	for ordinal, p := range rec.Players {
		out = append(out, cameraPlayer{slot: p.Slot, playerID: library.PlayerID(rec.ID, uint8(ordinal))})
	}
	return out
}

// appendCameraCues adds what a camera needs to decide where to look after a clip (hdClip.js reads it):
//
//	u32 look count, per look: u16 frame, u8 owner slot, u8 kind, u8 group, u8 0, i16 x, y, selection x, y
//	u32 heat count, per patch and second: u16 frame, i16 x, i16 y, u16 shots
//	u32 death count, per death: u16 frame, u8 owner slot, i8 killer slot, i16 x, i16 y, u16 value, u16 unit type,
//	u16 killer unit type
//	u8 player count, per player: u8 slot, i64 player id
func appendCameraCues(b []byte, c *engine.Clip, deaths []cameraDeath, players []cameraPlayer) []byte {
	le := binary.LittleEndian
	b = le.AppendUint32(b, uint32(len(c.Looks)))
	for _, l := range c.Looks {
		b = le.AppendUint16(b, uint16(l.Frame))
		b = append(b, uint8(l.Owner), uint8(l.Kind), l.Group, 0)
		for _, v := range []int16{l.X, l.Y, l.SX, l.SY} {
			b = le.AppendUint16(b, uint16(v))
		}
	}
	heat := c.Heat()
	b = le.AppendUint32(b, uint32(len(heat)))
	for _, h := range heat {
		b = le.AppendUint16(b, uint16(h.Frame))
		b = le.AppendUint16(b, uint16(h.X))
		b = le.AppendUint16(b, uint16(h.Y))
		b = le.AppendUint16(b, h.Shots)
	}
	b = le.AppendUint32(b, uint32(len(deaths)))
	for _, x := range deaths {
		b = le.AppendUint16(b, uint16(x.frame))
		b = append(b, uint8(x.owner), uint8(x.killer))
		b = le.AppendUint16(b, uint16(int16(x.x)))
		b = le.AppendUint16(b, uint16(int16(x.y)))
		b = le.AppendUint16(b, uint16(min(x.value, 0xffff)))
		b = le.AppendUint16(b, x.unitType)
		b = le.AppendUint16(b, x.killerType)
	}
	b = append(b, uint8(len(players)))
	for _, p := range players {
		b = append(b, p.slot)
		b = le.AppendUint64(b, uint64(p.playerID))
	}
	return b
}

// appendUnitTracks adds the minimap and the stats of the units in view (hdClip.js reads them):
//
//	u16 type count, per type: u16 unit type, u16 most hit points, u16 most shields, u8 selection circle,
//	u8 its vertical offset, u16 main image, u8 flags (1: shows no kills), u8 health bar width, u8 name
//	length, name
//	u32 sample count, per sample: u16 frame, u16 dot count, u16 stat count, then per dot: u8 tile x, u8 tile
//	y, u8 width, u8 height in tiles, u8 owner slot; then per stat: u16 unit, u16 unit type, u8 owner slot,
//	u8 0, u16 hit points, u16 shields, u16 energy, u16 most energy (0: none), u16 kills
//	then the fog of war as the game keeps it, frame by frame: u32 step count, per frame it changed on: u16
//	frame, u32 changed tile count, per tile: u16 tile index, u8 players who see it, u8 players who have
//	explored it
//	then the cargo, a sample to each: u16 count, per unit carried: u16 carrier, u16 unit type, u16 hit
//	points, u16 shields
//	then what the units in view are busy with: u16 name count, per name: u8 kind (0 unit, 1 tech, 2 upgrade),
//	u16 id, u8 length, name; then a sample to each: u16 count, per unit: u16 unit, u8 work kind, u8 upgrade
//	level, u16 what, u16 done (thousandths, or the amount left to gather), 4 u16 queued unit types (0xffff:
//	none)
//	then the players' selections: u32 change count, per change: u16 frame, u8 owner slot, u8 unit count, u16
//	per unit
//	then what upgrades matter to each type: u16 type count, per type: u16 unit type, u8 levelled count, u8 upgrade
//	id each, u8 perk count, per perk: u8 1 for a tech, u8 id; and the players' upgrades: u32 change count, per
//	change: u16 frame, u8 owner slot, u8 1 for a tech, u8 id, u8 level (frame 0: what they already had)
//
// A type's flags: 1 shows no kills, 2 shows no hit points, 4 holds minerals, 8 holds gas.
func appendUnitTracks(b []byte, c *engine.Clip) []byte {
	le := binary.LittleEndian
	types := slices.Sorted(maps.Keys(c.Limits))
	b = le.AppendUint16(b, uint16(len(types)))
	for _, t := range types {
		l := c.Limits[t]
		name := unitName(t)
		if len(name) > 255 {
			name = name[:255]
		}
		b = le.AppendUint16(b, t)
		b = le.AppendUint16(b, l.HP)
		b = le.AppendUint16(b, l.Shields)
		b = append(b, l.Circle, l.CircleY)
		b = le.AppendUint16(b, l.MainImage)
		var flags byte
		if l.NoKills {
			flags |= 1
		}
		if l.NoHP {
			flags |= 2
		}
		switch l.Resource {
		case engine.ResourceMinerals:
			flags |= 4
		case engine.ResourceGas:
			flags |= 8
		}
		b = append(b, flags, l.HealthBar)
		b = append(b, uint8(len(name)))
		b = append(b, name...)
	}
	b = le.AppendUint32(b, uint32(len(c.Tracks)))
	for _, tr := range c.Tracks {
		dots, stats := tr.Dots[:min(len(tr.Dots), 0xffff)], tr.Stats[:min(len(tr.Stats), 0xffff)]
		b = le.AppendUint16(b, uint16(tr.Frame))
		b = le.AppendUint16(b, uint16(len(dots)))
		b = le.AppendUint16(b, uint16(len(stats)))
		for _, d := range dots {
			b = append(b, d.TX, d.TY, d.W, d.H, d.Owner)
		}
		for _, s := range stats {
			b = le.AppendUint16(b, s.Unit)
			b = le.AppendUint16(b, s.Type)
			b = append(b, s.Owner, 0)
			for _, v := range []uint16{s.HP, s.Shields, s.Energy, s.MaxEnergy, s.Kills} {
				b = le.AppendUint16(b, v)
			}
		}
	}
	b = le.AppendUint32(b, uint32(len(c.Fog)))
	for _, step := range c.Fog {
		b = le.AppendUint16(b, uint16(step.Frame))
		b = le.AppendUint32(b, uint32(len(step.Tiles)))
		for _, f := range step.Tiles {
			b = le.AppendUint16(b, f.Index)
			b = append(b, f.Visible, f.Explored)
		}
	}
	for _, tr := range c.Tracks {
		cargo := tr.Cargo[:min(len(tr.Cargo), 0xffff)]
		b = le.AppendUint16(b, uint16(len(cargo)))
		for _, x := range cargo {
			for _, v := range []uint16{x.Transport, x.Type, x.HP, x.Shields} {
				b = le.AppendUint16(b, v)
			}
		}
	}
	return appendCreep(appendUpgrades(appendSelections(appendWork(b, c), c), c), c)
}

// creepWhole is a tile covered in creep, among the edge frames of the tiles around it.
const creepWhole = 255

// appendCreep adds the creep as it is drawn: u16 map width in tiles, u8 length and name of the tileset, u32 step
// count, and per frame it changed on: u16 frame, u32 tile count, per tile: u16 index, u8 look, which is 0 for bare
// ground, creepWhole, or the edge frame (see engineSnapshotCreep). The first step lists every tile that is not bare.
func appendCreep(b []byte, c *engine.Clip) []byte {
	le := binary.LittleEndian
	tileset := tilesetFolder(c.Tileset)
	b = le.AppendUint16(b, uint16(c.TilesW))
	b = append(b, uint8(len(tileset)))
	b = append(b, tileset...)
	b = le.AppendUint32(b, uint32(len(c.Creep)))
	creep := make([]bool, c.TilesW*c.TilesH)
	looks := make([]uint8, len(creep))
	hasCreep := func(tx, ty int) bool {
		return tx >= 0 && tx < c.TilesW && ty >= 0 && ty < c.TilesH && creep[ty*c.TilesW+tx]
	}
	for _, step := range c.Creep {
		var near []int
		for _, i := range step.Tiles {
			if int(i) >= len(creep) {
				continue
			}
			creep[i] = !creep[i]
			tx, ty := int(i)%c.TilesW, int(i)/c.TilesW
			for y := max(0, ty-1); y <= min(c.TilesH-1, ty+1); y++ {
				for x := max(0, tx-1); x <= min(c.TilesW-1, tx+1); x++ {
					near = append(near, y*c.TilesW+x)
				}
			}
		}
		slices.Sort(near)
		near = slices.DeleteFunc(slices.Compact(near), func(i int) bool {
			look := uint8(creepWhole)
			if !creep[i] {
				look = uint8(creepEdge(hasCreep, i%c.TilesW, i/c.TilesW))
			}
			same := looks[i] == look
			looks[i] = look
			return same
		})
		b = le.AppendUint16(b, uint16(step.Frame))
		b = le.AppendUint32(b, uint32(len(near)))
		for _, i := range near {
			b = le.AppendUint16(b, uint16(i))
			b = append(b, looks[i])
		}
	}
	return b
}

func appendUpgrades(b []byte, c *engine.Clip) []byte {
	le := binary.LittleEndian
	b = le.AppendUint16(b, uint16(len(c.Limits)))
	for _, t := range slices.Sorted(maps.Keys(c.Limits)) {
		l := c.Limits[t]
		b = le.AppendUint16(b, t)
		b = append(b, uint8(len(l.Levelled)))
		b = append(b, l.Levelled...)
		b = append(b, uint8(len(l.Perks)))
		for _, p := range l.Perks {
			b = append(b, techByte(p.Tech), p.ID)
		}
	}
	b = le.AppendUint32(b, uint32(len(c.Upgrades)))
	for _, u := range c.Upgrades {
		b = le.AppendUint16(b, uint16(u.Frame))
		b = append(b, u.Owner, techByte(u.Tech), u.ID, u.Level)
	}
	return b
}

func techByte(tech bool) byte {
	if tech {
		return 1
	}
	return 0
}

func appendSelections(b []byte, c *engine.Clip) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(c.Selections)))
	for _, s := range c.Selections {
		b = binary.LittleEndian.AppendUint16(b, uint16(s.Frame))
		b = append(b, s.Owner, uint8(min(len(s.Units), 255)))
		for _, u := range s.Units[:min(len(s.Units), 255)] {
			b = binary.LittleEndian.AppendUint16(b, u)
		}
	}
	return b
}

const (
	workNameUnit = iota
	workNameTech
	workNameUpgrade
)

func appendWork(b []byte, c *engine.Clip) []byte {
	le := binary.LittleEndian
	type key struct {
		kind uint8
		id   uint16
	}
	names := map[key]string{}
	note := func(kind uint8, id uint16) {
		if id == engine.NoWork {
			return
		}
		k := key{kind, id}
		if _, ok := names[k]; ok {
			return
		}
		var name string
		switch kind {
		case workNameUnit:
			name = unitName(id)
		case workNameTech:
			if t := repcmd.TechByID(byte(id)); t != nil && id <= 0xff {
				name = t.Name
			}
		case workNameUpgrade:
			if u := repcmd.UpgradeByID(byte(id)); u != nil && id <= 0xff {
				name = u.Name
			}
		}
		names[k] = name[:min(len(name), 255)]
	}
	for _, tr := range c.Tracks {
		for _, w := range tr.Work {
			switch w.Kind {
			case engine.WorkResearch:
				note(workNameTech, w.What)
			case engine.WorkUpgrade:
				note(workNameUpgrade, w.What)
			case engine.WorkBuild, engine.WorkTrain:
				note(workNameUnit, w.What)
			}
			for _, q := range w.Queue {
				note(workNameUnit, q)
			}
		}
	}
	noteUpgrade := func(tech bool, id uint8) {
		if tech {
			note(workNameTech, uint16(id))
		} else {
			note(workNameUpgrade, uint16(id))
		}
	}
	for _, l := range c.Limits {
		for _, id := range l.Levelled {
			noteUpgrade(false, id)
		}
		for _, p := range l.Perks {
			noteUpgrade(p.Tech, p.ID)
		}
	}
	keys := slices.SortedFunc(maps.Keys(names), func(a, b key) int {
		if a.kind != b.kind {
			return int(a.kind) - int(b.kind)
		}
		return int(a.id) - int(b.id)
	})
	b = le.AppendUint16(b, uint16(len(keys)))
	for _, k := range keys {
		b = append(b, k.kind)
		b = le.AppendUint16(b, k.id)
		b = append(b, uint8(len(names[k])))
		b = append(b, names[k]...)
	}
	for _, tr := range c.Tracks {
		work := tr.Work[:min(len(tr.Work), 0xffff)]
		b = le.AppendUint16(b, uint16(len(work)))
		for _, w := range work {
			b = le.AppendUint16(b, w.Unit)
			b = append(b, uint8(w.Kind), w.Level)
			b = le.AppendUint16(b, w.What)
			b = le.AppendUint16(b, w.Done)
			for _, q := range w.Queue {
				b = le.AppendUint16(b, q)
			}
		}
	}
	return b
}

// playerColors is the slots' colour IDs with each player's own colour in place of the engine's. The engine reads
// the header's pre-Remastered colours, which are not the ones the players saw.
func playerColors(rec *library.Replay, ids [12]int32) [12]int32 {
	for _, p := range rec.Players {
		name := library.Strings.Name(p.Color)
		i := slices.IndexFunc(repcore.Colors, func(c *repcore.Color) bool { return c.Name == name })
		if i >= 0 && int(p.Slot) < len(ids) {
			ids[p.Slot] = int32(repcore.Colors[i].ID)
		}
	}
	return ids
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

func (d *Dashboard) handlerHDMusic(w http.ResponseWriter, r *http.Request) {
	lib, err := d.hdArt.get()
	if err != nil {
		http.Error(w, "no StarCraft: Remastered install", http.StatusNotFound)
		return
	}
	b, kind, err := lib.Music(mux.Vars(r)["track"])
	if errors.Is(err, hdart.ErrNoMusic) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}
