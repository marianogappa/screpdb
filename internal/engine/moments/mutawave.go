package moments

import (
	"math"
	"slices"

	"github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	mutaArrivalRadius  = 10 * tile
	mutaBuildingRadius = 8 * tile
	mutaBaseSpan       = 24 * tile
	mutaWaveSeconds    = 60
)

// MutaWave is how a Zerg's Mutalisks met a Terran: when the first ones reached a Terran base, what anti-air
// stood there by then, and what Mutalisks killed and lost over the game. Frames are engine frames.
type MutaWave struct {
	FirstHatch      int32
	Arrival         int32
	ArrivalX        int32
	ArrivalY        int32
	MutasAtArrival  int
	TurretsUp       int
	TurretsBuilding int
	TurretsReady    []int32
	// GoliathsAtArrival and ValkyriesAtArrival are the Terran's mobile anti-air standing when the first
	// Mutalisks arrived.
	GoliathsAtArrival  int
	ValkyriesAtArrival int
	// Builds are what each side started towards the harass and its answer, by unit type, up to a minute after
	// the arrival: Spire and Mutalisks, Engineering Bay, Turrets, Goliaths and Valkyries.
	Builds map[uint16][]FrameBuild
	Wave   MutaLedger
	Game   MutaLedger
	Kills  []MutaKill
}

// FrameBuild is one production in engine frames; Done is engine.NoFrame when it never finished.
type FrameBuild struct{ Start, Done int32 }

// MutaWaveTypes are the unit types MutaWave.Builds covers.
var MutaWaveTypes = []uint16{
	ut(bwgame.UnitTypesZergSpire), mutaType, ut(bwgame.UnitTypesTerranEngineeringBay), turretType,
	ut(bwgame.UnitTypesTerranGoliath), ut(bwgame.UnitTypesTerranValkyrie),
}

// MutaLedger counts Terran losses to Mutalisks and the Mutalisks Zerg lost, with what killed them.
type MutaLedger struct {
	Workers, Turrets, OtherBuildings, Units int
	Killed                                  Cost
	MutasLost                               int
	MutasLostToTurrets                      int
	Lost                                    Cost
}

// MutaKill is one death on either side of the harass: a Terran unit a Mutalisk killed, or a Mutalisk.
type MutaKill struct {
	Frame int32
	Type  uint16
	Muta  bool
}

var (
	mutaType   = ut(bwgame.UnitTypesZergMutalisk)
	turretType = ut(bwgame.UnitTypesTerranMissileTurret)
	ccType     = ut(bwgame.UnitTypesTerranCommandCenter)
)

// DetectMutaWave is nil when zerg never hatched a Mutalisk inside the trusted part of the replay.
func DetectMutaWave(d *engine.Digest, bases []Base, zerg, terran int8) *MutaWave {
	trusted := d.TrustedUntil()
	w := &MutaWave{FirstHatch: engine.NoFrame, Arrival: engine.NoFrame}
	for _, p := range d.Productions {
		if p.Owner == zerg && p.Type == mutaType && p.Complete != engine.NoFrame && p.Complete < trusted &&
			(w.FirstHatch == engine.NoFrame || p.Complete < w.FirstHatch) {
			w.FirstHatch = p.Complete
		}
	}
	if w.FirstHatch == engine.NoFrame {
		return nil
	}
	died := map[uint32]int32{}
	for _, dt := range d.Deaths {
		died[dt.Unit] = dt.Frame
	}
	inBase := inTerranBase(d, bases, terran, died)
	w.Arrival, w.ArrivalX, w.ArrivalY = mutaArrival(d, zerg, terran, inBase, w.FirstHatch, trusted)
	if w.Arrival != engine.NoFrame {
		w.countAtArrival(d, zerg, terran, died)
	}
	w.builds(d, zerg, terran, trusted)
	w.ledger(d, zerg, terran, trusted)
	return w
}

func (w *MutaWave) builds(d *engine.Digest, zerg, terran int8, trusted int32) {
	until := trusted
	if w.Arrival != engine.NoFrame {
		until = min(trusted, w.Arrival+engine.FrameAt(mutaWaveSeconds))
	}
	w.Builds = map[uint16][]FrameBuild{}
	for _, p := range d.Productions {
		if p.Cancel != engine.NoFrame || p.Start >= until || !slices.Contains(MutaWaveTypes, p.Type) {
			continue
		}
		zergSide := p.Type == mutaType || p.Type == ut(bwgame.UnitTypesZergSpire)
		if zergSide && p.Owner != zerg || !zergSide && p.Owner != terran {
			continue
		}
		done := p.Complete
		if done != engine.NoFrame && done >= trusted {
			done = engine.NoFrame
		}
		w.Builds[p.Type] = append(w.Builds[p.Type], FrameBuild{p.Start, done})
	}
}

type hallLife struct {
	x, y       int32
	from, upTo int32
	radius     float64
}

// inTerranBase says whether a point is in a base the Terran holds at a frame: inside a base polygon a
// Terran town hall holds when the map layout is known, else within reach of a Terran town hall or of a
// building around one.
func inTerranBase(d *engine.Digest, bases []Base, terran int8, died map[uint32]int32) func(frame, x, y int32) bool {
	if len(bases) > 0 {
		g := &game{d: d, bases: bases, mains: map[int8]int{}}
		g.ownership = g.buildOwnership()
		return func(frame, x, y int32) bool { return g.holder(g.baseOf(x, y), second(frame)) == terran }
	}
	near := terranBuildings(d, terran, died)
	return func(frame, x, y int32) bool {
		for _, h := range near {
			if frame >= h.from && frame < h.upTo && math.Hypot(float64(x-h.x), float64(y-h.y)) <= h.radius {
				return true
			}
		}
		return false
	}
}

func terranBuildings(d *engine.Digest, terran int8, died map[uint32]int32) []hallLife {
	alive := func(unit uint32) int32 {
		if f, ok := died[unit]; ok {
			return f
		}
		return math.MaxInt32
	}
	var halls []hallLife
	for _, u := range d.Initial {
		if u.Owner == terran && u.Type == ccType {
			halls = append(halls, hallLife{u.X, u.Y, 0, alive(u.Unit), mutaArrivalRadius})
		}
	}
	for _, p := range d.Productions {
		if p.Owner == terran && p.Type == ccType && p.Complete != engine.NoFrame {
			halls = append(halls, hallLife{p.X, p.Y, p.Complete, alive(p.Unit), mutaArrivalRadius})
		}
	}
	out := slices.Clone(halls)
	for _, p := range d.Productions {
		if p.Owner != terran || p.Type == ccType || p.Complete == engine.NoFrame || !isBuilding(p.Type) {
			continue
		}
		for _, h := range halls {
			if p.Complete < h.upTo && math.Hypot(float64(p.X-h.x), float64(p.Y-h.y)) <= mutaBaseSpan {
				out = append(out, hallLife{p.X, p.Y, p.Complete, alive(p.Unit), mutaBuildingRadius})
				break
			}
		}
	}
	return out
}

// mutaArrival is the first frame a Mutalisk entered a Terran base. Army positions come every
// ArmyEveryFrames, so the entry is interpolated along the Mutalisk's path from the snapshot before; a
// Terran unit a Mutalisk killed in the base caps it from below. x and y are where it happened.
func mutaArrival(d *engine.Digest, zerg, terran int8, inBase func(frame, x, y int32) bool, firstHatch, trusted int32) (arrival, x, y int32) {
	arrival = engine.NoFrame
	earlier := func(f, px, py int32) {
		if f >= firstHatch && f < trusted && (arrival == engine.NoFrame || f < arrival) {
			arrival, x, y = f, px, py
		}
	}
	for _, dt := range d.Deaths {
		if dt.Frame >= firstHatch && dt.Owner == terran && dt.KillerOwner == zerg && dt.KillerType == mutaType && inBase(dt.Frame, dt.X, dt.Y) {
			earlier(dt.Frame, dt.X, dt.Y)
			break
		}
	}
	prev := map[uint32][2]int32{}
	prevFrame := int32(engine.NoFrame)
	for _, s := range d.Army {
		if s.Frame < firstHatch {
			continue
		}
		if s.Frame >= trusted || arrival != engine.NoFrame && s.Frame >= arrival {
			break
		}
		cur := map[uint32][2]int32{}
		for _, u := range s.Units {
			if u.Owner != zerg || u.Type != mutaType {
				continue
			}
			at := [2]int32{u.X*engine.ArmyCellPixels + engine.ArmyCellPixels/2, u.Y*engine.ArmyCellPixels + engine.ArmyCellPixels/2}
			cur[u.ID] = at
			if !inBase(s.Frame, at[0], at[1]) {
				continue
			}
			f, pos := s.Frame, at
			if from, ok := prev[u.ID]; ok && prevFrame != engine.NoFrame {
				f, pos = entry(inBase, prevFrame, s.Frame, from, at)
			}
			earlier(f, pos[0], pos[1])
		}
		prev, prevFrame = cur, s.Frame
	}
	return arrival, x, y
}

func entry(inBase func(frame, x, y int32) bool, f0, f1 int32, a, b [2]int32) (int32, [2]int32) {
	const steps = 20
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		p := [2]int32{a[0] + int32(t*float64(b[0]-a[0])), a[1] + int32(t*float64(b[1]-a[1]))}
		if f := f0 + int32(t*float64(f1-f0)); inBase(f, p[0], p[1]) {
			return f, p
		}
	}
	return f1, b
}

func (w *MutaWave) countAtArrival(d *engine.Digest, zerg, terran int8, died map[uint32]int32) {
	gone := func(unit uint32, at int32) bool {
		f, ok := died[unit]
		return ok && f < at
	}
	for _, p := range d.Productions {
		cancelled := p.Cancel != engine.NoFrame && p.Cancel <= w.Arrival
		switch {
		case p.Owner == zerg && p.Type == mutaType:
			if p.Complete != engine.NoFrame && p.Complete <= w.Arrival && !gone(p.Unit, w.Arrival) {
				w.MutasAtArrival++
			}
		case p.Owner == terran && (p.Type == ut(bwgame.UnitTypesTerranGoliath) || p.Type == ut(bwgame.UnitTypesTerranValkyrie)):
			if p.Complete == engine.NoFrame || p.Complete > w.Arrival || gone(p.Unit, w.Arrival) {
				continue
			}
			if p.Type == ut(bwgame.UnitTypesTerranGoliath) {
				w.GoliathsAtArrival++
			} else {
				w.ValkyriesAtArrival++
			}
		case p.Owner == terran && p.Type == turretType:
			if p.Complete != engine.NoFrame && p.Complete <= w.Arrival+engine.FrameAt(mutaWaveSeconds) {
				w.TurretsReady = append(w.TurretsReady, p.Complete)
			}
			if cancelled || p.Start > w.Arrival || gone(p.Unit, w.Arrival) {
				continue
			}
			if p.Complete != engine.NoFrame && p.Complete <= w.Arrival {
				w.TurretsUp++
			} else {
				w.TurretsBuilding++
			}
		}
	}
}

func (w *MutaWave) ledger(d *engine.Digest, zerg, terran int8, trusted int32) {
	for _, dt := range d.Deaths {
		if dt.Frame >= trusted {
			break
		}
		inWave := w.Arrival != engine.NoFrame && dt.Frame >= w.Arrival && dt.Frame < w.Arrival+engine.FrameAt(mutaWaveSeconds)
		switch {
		case dt.Owner == terran && dt.KillerOwner == zerg && dt.KillerType == mutaType:
			w.Game.addKill(dt.Type)
			if inWave {
				w.Wave.addKill(dt.Type)
			}
			w.Kills = append(w.Kills, MutaKill{Frame: dt.Frame, Type: dt.Type})
		case dt.Owner == zerg && dt.Type == mutaType && dt.KillerOwner == terran:
			w.Game.addLoss(dt.KillerType)
			if inWave {
				w.Wave.addLoss(dt.KillerType)
			}
			w.Kills = append(w.Kills, MutaKill{Frame: dt.Frame, Type: dt.KillerType, Muta: true})
		}
	}
}

func (l *MutaLedger) addKill(t uint16) {
	switch {
	case isWorker(t):
		l.Workers++
	case t == turretType:
		l.Turrets++
	case isBuilding(t):
		l.OtherBuildings++
	default:
		l.Units++
	}
	c := CostOf(t)
	l.Killed.Minerals += c.Minerals
	l.Killed.Gas += c.Gas
}

func (l *MutaLedger) addLoss(killer uint16) {
	l.MutasLost++
	if killer == turretType {
		l.MutasLostToTurrets++
	}
	c := CostOf(mutaType)
	l.Lost.Minerals += c.Minerals
	l.Lost.Gas += c.Gas
}

func isBuilding(t uint16) bool {
	_, ok := FootprintOf(t)
	return ok
}

// MutaArrival is what met the first Mutalisks at a Terran base.
type MutaArrival struct{ Mutas, TurretsUp, TurretsBuilding int }

func (g *game) mutaArrivals() []Event {
	zerg, terran, ok := OneVsOneTvZ(g.d)
	if !ok {
		return nil
	}
	w := DetectMutaWave(g.d, g.bases, zerg, terran)
	if w == nil || w.Arrival == engine.NoFrame {
		return nil
	}
	e := g.event("muta_arrival", second(w.Arrival), zerg, terran, g.baseOf(w.ArrivalX, w.ArrivalY), w.ArrivalX, w.ArrivalY, []uint16{mutaType, turretType})
	e.Muta = &MutaArrival{w.MutasAtArrival, w.TurretsUp, w.TurretsBuilding}
	return []Event{e}
}

// OneVsOneTvZ is the Zerg and Terran slots of a game with exactly those two players.
func OneVsOneTvZ(d *engine.Digest) (zerg, terran int8, ok bool) {
	if len(d.Players) != 2 {
		return 0, 0, false
	}
	zerg, terran = -1, -1
	for _, p := range d.Players {
		switch openbw.Race(p.Race) {
		case openbw.RaceZerg:
			zerg = p.Slot
		case openbw.RaceTerran:
			terran = p.Slot
		}
	}
	return zerg, terran, zerg >= 0 && terran >= 0
}
