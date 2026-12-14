package engine

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const codecMagic = "SDG3"

var errCorrupt = errors.New("engine digest: corrupt")

func Encode(d *Digest) ([]byte, error) {
	var w writer
	w.int(int64(d.EngineVersion))
	w.int(int64(d.EndFrame))
	w.int(int64(d.LastFrame))
	w.uint(uint64(len(d.Players)))
	for _, p := range d.Players {
		w.int(int64(p.Slot))
		w.int(int64(p.PlayerID))
		w.uint(uint64(p.Race))
	}
	w.uint(uint64(len(d.Initial)))
	for _, u := range d.Initial {
		w.uint(uint64(u.Unit))
		w.uint(uint64(u.Type))
		w.int(int64(u.Owner))
		w.int(int64(u.X))
		w.int(int64(u.Y))
	}
	w.uint(uint64(len(d.Productions)))
	var prev int32
	for _, p := range d.Productions {
		w.int(int64(p.Start - prev))
		prev = p.Start
		w.int(int64(p.Owner))
		w.uint(uint64(p.Type))
		w.uint(uint64(p.From))
		w.uint(uint64(p.Unit))
		w.uint(uint64(p.Producer))
		w.int(int64(p.X))
		w.int(int64(p.Y))
		w.int(int64(p.Complete - p.Start))
		w.int(int64(p.Cancel - p.Start))
		w.int(int64(p.Cmd))
	}
	w.uint(uint64(len(d.Research)))
	prev = 0
	for _, r := range d.Research {
		w.int(int64(r.Start - prev))
		prev = r.Start
		w.int(int64(r.Owner))
		w.bool(r.Upgrade)
		w.uint(uint64(r.ID))
		w.int(int64(r.Level))
		w.uint(uint64(r.Producer))
		w.int(int64(r.Complete - r.Start))
		w.int(int64(r.Cancel - r.Start))
	}
	w.uint(uint64(len(d.Deaths)))
	prev = 0
	for _, x := range d.Deaths {
		w.int(int64(x.Frame - prev))
		prev = x.Frame
		w.uint(uint64(x.Unit))
		w.uint(uint64(x.Type))
		w.int(int64(x.Owner))
		w.uint(uint64(x.Class))
		w.int(int64(x.X))
		w.int(int64(x.Y))
		w.uint(uint64(x.Reason))
		w.uint(uint64(x.KillerType))
		w.int(int64(x.KillerOwner))
		if d.EngineVersion >= 13 {
			w.uint(uint64(x.Killer))
		}
	}
	w.uint(uint64(len(d.OwnerChanges)))
	prev = 0
	for _, c := range d.OwnerChanges {
		w.int(int64(c.Frame - prev))
		prev = c.Frame
		w.uint(uint64(c.Unit))
		w.uint(uint64(c.Type))
		w.int(int64(c.From))
		w.int(int64(c.To))
		w.uint(uint64(c.Reason))
	}
	w.uint(uint64(len(d.Outcomes)))
	for _, o := range d.Outcomes {
		w.int(int64(o.Frame))
		w.int(int64(o.Owner))
		w.uint(uint64(o.Kind))
	}
	writeEconomy(&w, d.Economy)
	writeArmy(&w, d.Army, d.EngineVersion)
	writeUnloads(&w, d.Unloads, d.EngineVersion)
	writeTeleports(&w, d.Teleports)
	w.uint(uint64(len(d.Casts)))
	prev = 0
	for _, c := range d.Casts {
		w.int(int64(c.Frame - prev))
		prev = c.Frame
		w.int(int64(c.Owner))
		w.uint(uint64(c.Order))
		w.int(int64(c.X))
		w.int(int64(c.Y))
		if d.EngineVersion >= 12 {
			w.uint(uint64(c.CasterType))
			w.uint(uint64(c.Target))
			w.uint(uint64(c.TargetType))
			w.int(int64(c.TargetOwner))
		}
	}
	w.uint(uint64(len(d.Hotkeys)))
	prev = 0
	for _, h := range d.Hotkeys {
		w.int(int64(h.Frame - prev))
		prev = h.Frame
		w.uint(uint64(h.Owner)<<4 | uint64(h.Group))
		if d.EngineVersion < 14 {
			w.uint(uint64(h.MainType))
			w.uint(uint64(h.Count))
			continue
		}
		w.uint(uint64(h.Count))
		w.uint(uint64(len(h.Units)))
		for _, u := range h.Units {
			w.uint(uint64(u.Type))
			w.uint(uint64(u.Count))
		}
	}
	if d.EngineVersion >= 15 {
		writeSpellHits(&w, d.SpellHits)
	}
	if d.EngineVersion >= 16 {
		w.uint(uint64(len(d.Sightings)))
		prev = 0
		for _, s := range d.Sightings {
			w.int(int64(s.Frame - prev))
			prev = s.Frame
			w.int(int64(s.Viewer))
			w.uint(uint64(s.Unit))
			w.uint(uint64(s.Type))
		}
	}
	if d.EngineVersion >= 17 {
		writeLurkerHolds(&w, d.LurkerHolds)
	}
	w.str(d.Drift.EngineError)
	w.int(int64(d.Drift.ErrorFrame))
	w.int(int64(d.Drift.Selects))
	w.int(int64(d.Drift.MissingSelects))
	w.int(int64(d.Drift.FirstMissing))
	w.int(int64(d.Drift.DesyncFrame))
	w.int(int64(d.Drift.UnlinkedCommands))
	w.int(int64(d.Drift.LinkedCommands))

	var out bytes.Buffer
	out.WriteString(codecMagic)
	fw, err := flate.NewWriter(&out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(w.buf); err != nil {
		return nil, err
	}
	if err := fw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Economy is written per owner so each value is a delta from the same owner's previous second.
func writeEconomy(w *writer, samples []EconomySample) {
	w.uint(uint64(len(samples)))
	var prev [maxPlayerSlot + 1]EconomySample
	var prevFrame int32
	for _, s := range samples {
		w.int(int64(s.Frame - prevFrame))
		prevFrame = s.Frame
		w.int(int64(s.Owner))
		p := &prev[s.Owner&maxPlayerSlot]
		w.int(int64(s.Minerals - p.Minerals))
		w.int(int64(s.Gas - p.Gas))
		w.int(int64(s.GatheredMinerals - p.GatheredMinerals))
		w.int(int64(s.GatheredGas - p.GatheredGas))
		w.int(int64(s.SupplyUsed - p.SupplyUsed))
		w.int(int64(s.SupplyMax - p.SupplyMax))
		w.int(int64(s.Workers - p.Workers))
		w.int(int64(s.Larva - p.Larva))
		*p = s
	}
}

func writeArmy(w *writer, snaps []ArmySnapshot, version int32) {
	w.uint(uint64(len(snaps)))
	var prevFrame int32
	for _, s := range snaps {
		w.int(int64(s.Frame - prevFrame))
		prevFrame = s.Frame
		w.uint(uint64(len(s.Units)))
		for _, u := range s.Units {
			w.int(int64(u.Owner))
			w.uint(uint64(u.Type))
			w.int(int64(u.X))
			w.int(int64(u.Y))
			if version >= 8 {
				w.uint(uint64(u.ID))
				w.uint(uint64(u.Order))
				w.int(int64(u.Energy))
			}
			if version >= 10 {
				w.int(int64(u.Commanded))
			}
		}
	}
}

func writeTypes(w *writer, types []uint16) {
	w.uint(uint64(len(types)))
	for _, t := range types {
		w.uint(uint64(t))
	}
}

func readTypes(r *reader) []uint16 {
	types := makeN[[]uint16](r.count())
	for i := range types {
		types[i] = uint16(r.uint())
	}
	return types
}

func writeUnloads(w *writer, unloads []Unload, version int32) {
	w.uint(uint64(len(unloads)))
	var prev int32
	for _, u := range unloads {
		w.int(int64(u.Frame - prev))
		prev = u.Frame
		w.uint(uint64(u.Transport))
		w.uint(uint64(u.TransportType))
		w.int(int64(u.Owner))
		w.int(int64(u.X))
		w.int(int64(u.Y))
		writeTypes(w, u.Cargo)
		if version >= 12 {
			w.int(int64(u.LoadFrame))
			w.int(int64(u.LoadX))
			w.int(int64(u.LoadY))
		}
		if version >= 13 {
			w.uint(uint64(len(u.Units)))
			for _, id := range u.Units {
				w.uint(uint64(id))
			}
		}
	}
}

func readUnloads(r *reader, version int32) []Unload {
	unloads := makeN[[]Unload](r.count())
	var prev int32
	for i := range unloads {
		u := &unloads[i]
		u.Frame = prev + int32(r.int())
		prev = u.Frame
		u.Transport = uint32(r.uint())
		u.TransportType = uint16(r.uint())
		u.Owner = int8(r.int())
		u.X = int32(r.int())
		u.Y = int32(r.int())
		u.Cargo = readTypes(r)
		u.LoadFrame = NoFrame
		if version >= 12 {
			u.LoadFrame = int32(r.int())
			u.LoadX = int32(r.int())
			u.LoadY = int32(r.int())
		}
		if version >= 13 {
			u.Units = makeN[[]uint32](r.count())
			for j := range u.Units {
				u.Units[j] = uint32(r.uint())
			}
		}
	}
	return unloads
}

func writeSpellHits(w *writer, hits []SpellHit) {
	w.uint(uint64(len(hits)))
	prev := int32(0)
	for _, h := range hits {
		w.int(int64(h.Frame - prev))
		prev = h.Frame
		w.int(int64(h.Owner))
		w.uint(uint64(h.Order))
		w.int(int64(h.X))
		w.int(int64(h.Y))
		w.uint(uint64(len(h.Units)))
		for _, u := range h.Units {
			w.uint(uint64(u.ID))
			w.uint(uint64(u.Type))
			w.int(int64(u.X))
			w.int(int64(u.Y))
		}
	}
}

func readSpellHits(r *reader) []SpellHit {
	hits := makeN[[]SpellHit](r.count())
	prev := int32(0)
	for i := range hits {
		h := &hits[i]
		h.Frame = prev + int32(r.int())
		prev = h.Frame
		h.Owner = int8(r.int())
		h.Order = uint8(r.uint())
		h.X, h.Y = int32(r.int()), int32(r.int())
		h.Units = makeN[[]SpellTarget](r.count())
		for j := range h.Units {
			h.Units[j] = SpellTarget{ID: uint32(r.uint()), Type: uint16(r.uint()), X: int32(r.int()), Y: int32(r.int())}
		}
	}
	return hits
}

func writeLurkerHolds(w *writer, holds []LurkerHold) {
	w.uint(uint64(len(holds)))
	prev := int32(0)
	for _, h := range holds {
		w.int(int64(h.Start - prev))
		prev = h.Start
		w.int(int64(h.End - h.Start))
		w.uint(uint64(h.Lurker))
		w.int(int64(h.Owner))
		w.int(int64(h.X))
		w.int(int64(h.Y))
		w.uint(uint64(h.Method))
		w.int(int64(h.Exposed))
		w.bool(h.Released)
	}
}

func readLurkerHolds(r *reader) []LurkerHold {
	holds := makeN[[]LurkerHold](r.count())
	prev := int32(0)
	for i := range holds {
		h := &holds[i]
		h.Start = prev + int32(r.int())
		prev = h.Start
		h.End = h.Start + int32(r.int())
		h.Lurker = uint32(r.uint())
		h.Owner = int8(r.int())
		h.X, h.Y = int32(r.int()), int32(r.int())
		h.Method = uint8(r.uint())
		h.Exposed = int32(r.int())
		h.Released = r.bool()
	}
	return holds
}

func writeTeleports(w *writer, teleports []Teleport) {
	w.uint(uint64(len(teleports)))
	var prev int32
	for _, t := range teleports {
		w.int(int64(t.Frame - prev))
		prev = t.Frame
		w.int(int64(t.Owner))
		w.int(int64(t.FromX))
		w.int(int64(t.FromY))
		w.int(int64(t.ToX))
		w.int(int64(t.ToY))
		writeTypes(w, t.Units)
	}
}

func readTeleports(r *reader) []Teleport {
	teleports := makeN[[]Teleport](r.count())
	var prev int32
	for i := range teleports {
		t := &teleports[i]
		t.Frame = prev + int32(r.int())
		prev = t.Frame
		t.Owner = int8(r.int())
		t.FromX = int32(r.int())
		t.FromY = int32(r.int())
		t.ToX = int32(r.int())
		t.ToY = int32(r.int())
		t.Units = readTypes(r)
	}
	return teleports
}

func Decode(b []byte) (*Digest, error) {
	if !bytes.HasPrefix(b, []byte(codecMagic)) {
		return nil, errCorrupt
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(b[len(codecMagic):])))
	if err != nil {
		return nil, fmt.Errorf("engine digest: %w", err)
	}
	r := reader{buf: raw}
	d := &Digest{}
	d.EngineVersion = int32(r.int())
	d.EndFrame = int32(r.int())
	d.LastFrame = int32(r.int())
	d.Players = makeN[[]Player](r.count())
	for i := range d.Players {
		d.Players[i] = Player{Slot: int8(r.int()), PlayerID: int32(r.int()), Race: uint8(r.uint())}
	}
	d.Initial = makeN[[]InitialUnit](r.count())
	for i := range d.Initial {
		d.Initial[i] = InitialUnit{Unit: uint32(r.uint()), Type: uint16(r.uint()), Owner: int8(r.int()), X: int32(r.int()), Y: int32(r.int())}
	}
	d.Productions = makeN[[]Production](r.count())
	var prev int32
	for i := range d.Productions {
		p := &d.Productions[i]
		p.Start = prev + int32(r.int())
		prev = p.Start
		p.Owner = int8(r.int())
		p.Type = uint16(r.uint())
		p.From = uint16(r.uint())
		p.Unit = uint32(r.uint())
		p.Producer = uint32(r.uint())
		p.X = int32(r.int())
		p.Y = int32(r.int())
		p.Complete = p.Start + int32(r.int())
		p.Cancel = p.Start + int32(r.int())
		p.Cmd = int32(r.int())
	}
	d.Research = makeN[[]Research](r.count())
	prev = 0
	for i := range d.Research {
		x := &d.Research[i]
		x.Start = prev + int32(r.int())
		prev = x.Start
		x.Owner = int8(r.int())
		x.Upgrade = r.bool()
		x.ID = uint8(r.uint())
		x.Level = int32(r.int())
		x.Producer = uint32(r.uint())
		x.Complete = x.Start + int32(r.int())
		x.Cancel = x.Start + int32(r.int())
	}
	d.Deaths = makeN[[]Death](r.count())
	prev = 0
	for i := range d.Deaths {
		x := &d.Deaths[i]
		x.Frame = prev + int32(r.int())
		prev = x.Frame
		x.Unit = uint32(r.uint())
		x.Type = uint16(r.uint())
		x.Owner = int8(r.int())
		x.Class = uint8(r.uint())
		x.X = int32(r.int())
		x.Y = int32(r.int())
		x.Reason = uint8(r.uint())
		x.KillerType = uint16(r.uint())
		x.KillerOwner = int8(r.int())
		if d.EngineVersion >= 13 {
			x.Killer = uint32(r.uint())
		}
	}
	d.OwnerChanges = makeN[[]OwnerChange](r.count())
	prev = 0
	for i := range d.OwnerChanges {
		c := &d.OwnerChanges[i]
		c.Frame = prev + int32(r.int())
		prev = c.Frame
		c.Unit = uint32(r.uint())
		c.Type = uint16(r.uint())
		c.From = int8(r.int())
		c.To = int8(r.int())
		c.Reason = uint8(r.uint())
	}
	d.Outcomes = makeN[[]Outcome](r.count())
	for i := range d.Outcomes {
		d.Outcomes[i] = Outcome{Frame: int32(r.int()), Owner: int8(r.int()), Kind: OutcomeKind(r.uint())}
	}
	d.Economy = readEconomy(&r)
	d.Army = readArmy(&r, d.EngineVersion)
	d.Unloads = readUnloads(&r, d.EngineVersion)
	d.Teleports = readTeleports(&r)
	d.Casts = makeN[[]Cast](r.count())
	prev = 0
	for i := range d.Casts {
		c := &d.Casts[i]
		c.Frame = prev + int32(r.int())
		prev = c.Frame
		c.Owner = int8(r.int())
		c.Order = uint8(r.uint())
		c.X = int32(r.int())
		c.Y = int32(r.int())
		c.TargetOwner = NoOwner
		if d.EngineVersion >= 12 {
			c.CasterType = uint16(r.uint())
			c.Target = uint32(r.uint())
			c.TargetType = uint16(r.uint())
			c.TargetOwner = int8(r.int())
		}
	}
	d.Hotkeys = makeN[[]HotkeyAssign](r.count())
	prev = 0
	for i := range d.Hotkeys {
		h := &d.Hotkeys[i]
		h.Frame = prev + int32(r.int())
		prev = h.Frame
		og := r.uint()
		h.Owner, h.Group = int8(og>>4), uint8(og&0xF)
		if d.EngineVersion < 14 {
			h.MainType = uint16(r.uint())
			h.Count = uint8(r.uint())
			continue
		}
		h.Count = uint8(r.uint())
		h.Units = makeN[[]UnitCount](r.count())
		for j := range h.Units {
			h.Units[j] = UnitCount{Type: uint16(r.uint()), Count: uint8(r.uint())}
		}
		if len(h.Units) > 0 {
			h.MainType = h.Units[0].Type
		}
	}
	if d.EngineVersion >= 15 {
		d.SpellHits = readSpellHits(&r)
	}
	if d.EngineVersion >= 16 {
		d.Sightings = makeN[[]Sighting](r.count())
		prev = 0
		for i := range d.Sightings {
			s := &d.Sightings[i]
			s.Frame = prev + int32(r.int())
			prev = s.Frame
			s.Viewer = int8(r.int())
			s.Unit = uint32(r.uint())
			s.Type = uint16(r.uint())
		}
	}
	if d.EngineVersion >= 17 {
		d.LurkerHolds = readLurkerHolds(&r)
	}
	d.Drift.EngineError = r.str()
	d.Drift.ErrorFrame = int32(r.int())
	d.Drift.Selects = int32(r.int())
	d.Drift.MissingSelects = int32(r.int())
	d.Drift.FirstMissing = int32(r.int())
	d.Drift.DesyncFrame = int32(r.int())
	d.Drift.UnlinkedCommands = int32(r.int())
	d.Drift.LinkedCommands = int32(r.int())
	if r.err != nil || len(r.buf) != 0 {
		return nil, errCorrupt
	}
	return d, nil
}

func readEconomy(r *reader) []EconomySample {
	samples := makeN[[]EconomySample](r.count())
	var prev [maxPlayerSlot + 1]EconomySample
	var prevFrame int32
	for i := range samples {
		s := &samples[i]
		s.Frame = prevFrame + int32(r.int())
		prevFrame = s.Frame
		s.Owner = int8(r.int())
		p := &prev[s.Owner&maxPlayerSlot]
		s.Minerals = p.Minerals + int32(r.int())
		s.Gas = p.Gas + int32(r.int())
		s.GatheredMinerals = p.GatheredMinerals + int32(r.int())
		s.GatheredGas = p.GatheredGas + int32(r.int())
		s.SupplyUsed = p.SupplyUsed + int32(r.int())
		s.SupplyMax = p.SupplyMax + int32(r.int())
		s.Workers = p.Workers + int32(r.int())
		s.Larva = p.Larva + int32(r.int())
		*p = *s
	}
	return samples
}

func readArmy(r *reader, version int32) []ArmySnapshot {
	snaps := makeN[[]ArmySnapshot](r.count())
	var prevFrame int32
	for i := range snaps {
		s := &snaps[i]
		s.Frame = prevFrame + int32(r.int())
		prevFrame = s.Frame
		s.Units = makeN[[]ArmyUnit](r.count())
		for j := range s.Units {
			u := ArmyUnit{Owner: int8(r.int()), Type: uint16(r.uint()), X: int32(r.int()), Y: int32(r.int())}
			if version >= 8 {
				u.ID, u.Order, u.Energy = uint32(r.uint()), uint8(r.uint()), int32(r.int())
			}
			if version >= 10 {
				u.Commanded = int32(r.int())
			}
			s.Units[j] = u
		}
	}
	return snaps
}

func makeN[S ~[]E, E any](n int) S {
	if n == 0 {
		return nil
	}
	return make(S, n)
}

type writer struct{ buf []byte }

func (w *writer) int(v int64)   { w.buf = binary.AppendVarint(w.buf, v) }
func (w *writer) uint(v uint64) { w.buf = binary.AppendUvarint(w.buf, v) }
func (w *writer) str(s string)  { w.uint(uint64(len(s))); w.buf = append(w.buf, s...) }
func (w *writer) bool(b bool) {
	if b {
		w.uint(1)
	} else {
		w.uint(0)
	}
}

type reader struct {
	buf []byte
	err error
}

func (r *reader) uint() uint64 {
	v, n := binary.Uvarint(r.buf)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.buf = r.buf[n:]
	return v
}

func (r *reader) int() int64 {
	v, n := binary.Varint(r.buf)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.buf = r.buf[n:]
	return v
}

func (r *reader) bool() bool { return r.uint() != 0 }

func (r *reader) str() string {
	n := r.count()
	s := string(r.buf[:n])
	r.buf = r.buf[n:]
	return s
}

// count bounds a length by the bytes left so a corrupt record cannot force a huge allocation.
func (r *reader) count() int {
	n := r.uint()
	if n > uint64(len(r.buf)) {
		r.fail()
		return 0
	}
	return int(n)
}

func (r *reader) fail() {
	if r.err == nil {
		r.err = errCorrupt
	}
	r.buf = nil
}
