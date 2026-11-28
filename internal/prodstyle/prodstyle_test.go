package prodstyle

import (
	"testing"

	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/rep/repcore"
)

func TestClassifyThresholds(t *testing.T) {
	fates := func(producing, army, pressed, untouched int) [fateCount]int {
		var f [fateCount]int
		f[fateProducing], f[fateArmy], f[fatePressed], f[fateUntouched] = producing, army, pressed, untouched
		return f
	}
	cases := []struct {
		name string
		game Game
		want Style
	}{
		{"late key production", Game{Eligible: true, LateArmy: 100, LateKeyArmy: 40}, KeysAllGame},
		{"sweeps start from a key", Game{Eligible: true, LateArmy: 100, Sweeps: 10, AnchoredSweeps: 7}, KeyThenClick},
		{"keys left behind", Game{Eligible: true, LateArmy: 100, KeyFates: fates(1, 1, 2, 2)}, KeysLeftBehind},
		{"keys to army", Game{Eligible: true, LateArmy: 100, KeyFates: fates(1, 4, 1, 0)}, KeysToArmy},
		{"keys plus clicks", Game{Eligible: true, LateArmy: 100, KeyFates: fates(3, 1, 1, 0)}, KeysPlusClicks},
		{"nothing dominates", Game{Eligible: true, LateArmy: 100, Sweeps: 10, AnchoredSweeps: 3, KeyFates: fates(2, 2, 1, 0)}, NoSystem},
		{"no production keys", Game{Eligible: true, LateArmy: 100, Sweeps: 10, AnchoredSweeps: 1}, NoProductionKeys},
		{"ineligible", Game{LateArmy: 100, LateKeyArmy: 100}, Unknown},
	}
	for _, c := range cases {
		if got := c.game.Style(); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestClassifyPoolsOnlyEligibleGames(t *testing.T) {
	keys := Game{Eligible: true, LateArmy: 100, LateKeyArmy: 90}
	clicks := Game{LateArmy: 1000}
	if got := Classify([]Game{keys, clicks}); got != KeysAllGame {
		t.Fatalf("got %v, want %v", got, KeysAllGame)
	}
}

func TestParseRoundTrips(t *testing.T) {
	for s := KeysAllGame; s <= NoProductionKeys; s++ {
		if Parse(s.String()) != s {
			t.Errorf("%v does not round-trip", s)
		}
	}
	if Parse("") != Unknown || Parse("nope") != Unknown {
		t.Error("unknown keys must parse as Unknown")
	}
}

const (
	marine   = 0x00
	barracks = 0x6F
)

func frameAt(sec float64) uint32 { return uint32(sec * framesPerSec) }

func selectCmd(sec float64, tags ...uint16) repcmd.Cmd {
	c := &repcmd.SelectCmd{Base: &repcmd.Base{Frame: repcore.Frame(frameAt(sec)), Type: repcmd.TypeSelect121}}
	for _, t := range tags {
		c.UnitTags = append(c.UnitTags, repcmd.UnitTag(t))
	}
	return c
}

func hotkeyCmd(sec float64, kind *repcmd.HotkeyType, group byte) repcmd.Cmd {
	return &repcmd.HotkeyCmd{Base: &repcmd.Base{Frame: repcore.Frame(frameAt(sec)), Type: repcmd.TypeHotkey}, HotkeyType: kind, Group: group}
}

func trainCmd(sec float64) repcmd.Cmd {
	return &repcmd.TrainCmd{Base: &repcmd.Base{Frame: repcore.Frame(frameAt(sec)), Type: repcmd.TypeTrain}, Unit: repcmd.UnitByID(marine)}
}

// A Terran who binds one Barracks to 4 and trains from it every 15 seconds for 22 minutes plays keys all game.
func TestAnalyzeKeysAllGame(t *testing.T) {
	cmds := []repcmd.Cmd{selectCmd(60, 100), hotkeyCmd(61, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDAssign), 4)}
	for sec := 120.0; sec < 22*60; sec += 15 {
		cmds = append(cmds, hotkeyCmd(sec, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDSelect), 4), trainCmd(sec+0.5))
	}
	g := Analyze(cmds, "T", int32(frameAt(22*60)))
	if !g.Eligible {
		t.Fatalf("game should be eligible: %+v", g)
	}
	if g.Style() != KeysAllGame {
		t.Fatalf("got %v, want %v (%+v)", g.Style(), KeysAllGame, g)
	}
	if g.KeyFates[fateProducing] != 1 {
		t.Fatalf("the Barracks key should still be producing: %+v", g.KeyFates)
	}
}

// After 14:00 the same Terran stops pressing 4 and clicks three Barracks in a row instead.
func TestAnalyzeKeysLeftBehind(t *testing.T) {
	cmds := []repcmd.Cmd{selectCmd(60, 100), hotkeyCmd(61, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDAssign), 4)}
	for sec := 120.0; sec < 14*60; sec += 15 {
		cmds = append(cmds, hotkeyCmd(sec, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDSelect), 4), trainCmd(sec+0.5))
	}
	for sec := 14*60 + 30.0; sec < 22*60; sec += 30 {
		for i, tag := range []uint16{100, 101, 102} {
			at := sec + float64(i)
			cmds = append(cmds, selectCmd(at, tag), trainCmd(at+0.3))
		}
	}
	g := Analyze(cmds, "T", int32(frameAt(22*60)))
	if g.Style() != KeysLeftBehind {
		t.Fatalf("got %v, want %v (%+v)", g.Style(), KeysLeftBehind, g)
	}
	if g.Sweeps == 0 || g.AnchoredSweeps != 0 {
		t.Fatalf("clicked sweeps should not count as anchored: %+v", g)
	}
}

func TestAnalyzeShortGameIsNotEligible(t *testing.T) {
	cmds := []repcmd.Cmd{selectCmd(60, 100), hotkeyCmd(61, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDAssign), 4)}
	for sec := 120.0; sec < 10*60; sec += 10 {
		cmds = append(cmds, hotkeyCmd(sec, repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDSelect), 4), trainCmd(sec+0.5))
	}
	if g := Analyze(cmds, "T", int32(frameAt(10*60))); g.Eligible {
		t.Fatalf("a 10 minute game must not be eligible: %+v", g)
	}
}
