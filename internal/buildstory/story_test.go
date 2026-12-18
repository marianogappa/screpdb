package buildstory

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
)

const (
	me, foe = 0, 1

	barracks, factory, starport = 111, 113, 114
)

func frame(second int) int32 { return int32(float64(second)*framesPerSecond + 1) }

func produced(owner int8, kind uint16, start, done int) engine.Production {
	p := engine.Production{Owner: owner, Type: kind, Start: frame(start), Complete: engine.NoFrame, Cancel: engine.NoFrame}
	if done > 0 {
		p.Complete = frame(done)
	}
	return p
}

func richDigest(productions ...engine.Production) *engine.Digest {
	d := &engine.Digest{Productions: productions}
	for at := 0; at <= 600; at += 3 {
		d.Economy = append(d.Economy, engine.EconomySample{Frame: frame(at), Owner: me, Minerals: 900, Gas: 900, GatheredMinerals: int32(at * 10), Workers: 20})
	}
	return d
}

func tell(t *testing.T, d *engine.Digest, matchup string, item Item) *Timing {
	t.Helper()
	d.EndFrame, d.LastFrame = frame(900), frame(900)
	d.Drift.DesyncFrame, d.Drift.ErrorFrame = engine.NoFrame, engine.NoFrame
	side := NewSide(d, me, []int8{foe}, 'T', 'Z', false)
	got := side.Tell("Fighting Spirit", matchup, []Build{{Feature: "bo_test", Steps: []Item{item}}}, nil)["bo_test"].Steps[item.Key]
	if got == nil {
		return &Timing{}
	}
	return got
}

func lateStarport(second int) Item {
	r := &Range{Low: 190, Mid: 200, High: 210}
	return Item{Key: "Starport", Subject: "Starport", Second: second, Pro: r, Usual: r}
}

func TestModelLoads(t *testing.T) {
	m := learned()
	if len(m.Steps) == 0 || len(m.Builds) == 0 || len(m.Sightings) == 0 {
		t.Fatal("the learned ranges are empty")
	}
	for key, r := range m.Steps {
		if r.Low > r.High || r.Mid <= 0 || len(r.Mined) < curvePoints || len(r.Workers) < curvePoints {
			t.Errorf("%s: range %v to %v around %v", key, r.Low, r.High, r.Mid)
		}
	}
}

func TestWaitingForALateBuilding(t *testing.T) {
	d := richDigest(produced(me, barracks, 60, 110), produced(me, factory, 190, 250), produced(me, starport, 252, 300))
	got := tell(t, d, "", lateStarport(252))
	if got.UsualWhy == nil || got.UsualWhy.Kind != "building" || got.UsualWhy.Unit != "Factory" {
		t.Fatalf("got %+v", got.UsualWhy)
	}
	if e := got.UsualWhy.Events[0]; e.End != 250 {
		t.Errorf("waited until %d, the Factory finished at 250", e.End)
	}
	if got.Why != nil {
		t.Error("a team game has no progamer reason")
	}
}

func TestMoneyThatSatThere(t *testing.T) {
	d := richDigest(produced(me, barracks, 60, 110), produced(me, factory, 110, 170), produced(me, starport, 252, 300))
	if why := tell(t, d, "", lateStarport(252)).UsualWhy; why == nil || why.Kind != "minerals" {
		t.Fatalf("got %+v", why)
	}
}

func TestOnTimeHasNoReason(t *testing.T) {
	d := richDigest(produced(me, barracks, 60, 110), produced(me, factory, 110, 170), produced(me, starport, 212, 260))
	if got := tell(t, d, "", lateStarport(212)); !got.empty() {
		t.Fatalf("got %+v", got)
	}
}

func TestMisclickIsNeverPlaced(t *testing.T) {
	p := produced(me, starport, 100, 0)
	p.Cancel = frame(105)
	s := NewSide(richDigest(p, produced(me, starport, 200, 260)), me, []int8{foe}, 'T', 'Z', false)
	if at, ok := s.placed(starport, 1); !ok || at != 200 {
		t.Fatalf("got %d %v", at, ok)
	}
}

func TestABuildNamedBySupplyIsTimedWithItsFamilyUnlessItsStepsAreItsOwn(t *testing.T) {
	const nexus = 154
	d := richDigest(produced(me, nexus, 116, 190))
	d.EndFrame, d.LastFrame = frame(900), frame(900)
	d.Drift.DesyncFrame, d.Drift.ErrorFrame = engine.NoFrame, engine.NoFrame
	r := &Range{Low: 109, Mid: 116, High: 123}
	tell := func(own bool) *Timing {
		b := Build{Feature: "bo_test", Family: "bo_nexus_first", OwnSteps: own, Steps: []Item{{Key: "Nexus", Subject: "Nexus", Second: 116, Pro: r}}}
		return NewSide(d, me, []int8{foe}, 'P', 'T', false).Tell("Fighting Spirit", "PvT", []Build{b}, nil)["bo_test"].Steps["Nexus"]
	}
	if got := tell(false); got == nil || got.Mid != 106 {
		t.Errorf("want the family's range, around 106: %+v", got)
	}
	if got := tell(true); got != nil {
		t.Errorf("want the build's own range left alone: %+v", got)
	}
}

func TestRangesWiderThanAMinuteAreNotShown(t *testing.T) {
	if (&stepRange{Low: -20, High: 40}).tooWide() {
		t.Error("a minute is narrow enough")
	}
	if !(&stepRange{Low: -11, High: 99}).tooWide() {
		t.Error("9 Pool's Lair against Terran spans almost two minutes")
	}
	wide := 0
	for _, r := range learned().Later {
		if r.tooWide() {
			wide++
		}
	}
	if wide == 0 || wide > 5 {
		t.Errorf("%d learned Zerg tech ranges are too wide", wide)
	}
}
