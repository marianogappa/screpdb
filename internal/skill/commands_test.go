package skill

import (
	"math"
	"testing"

	"github.com/icza/screp/rep/repcmd"
	"github.com/icza/screp/rep/repcore"
)

const sec = 1000 / millisPerFrame

func base(frame int, typeID byte) *repcmd.Base {
	return &repcmd.Base{Frame: repcore.Frame(frame), PlayerID: 1, Type: repcmd.TypeByID(typeID)}
}

func recall(frame int, group byte) repcmd.Cmd {
	return &repcmd.HotkeyCmd{Base: base(frame, repcmd.TypeIDHotkey), HotkeyType: repcmd.HotkeyTypeByID(repcmd.HotkeyTypeIDSelect), Group: group}
}

func order(frame int) repcmd.Cmd {
	return &repcmd.TargetedOrderCmd{Base: base(frame, repcmd.TypeIDTargetedOrder), Order: repcmd.OrderByID(repcmd.OrderIDMove)}
}

func train(frame int, unit uint16) repcmd.Cmd {
	return &repcmd.TrainCmd{Base: base(frame, repcmd.TypeIDTrain), Unit: repcmd.UnitByID(unit)}
}

func TestCommandsSplitRecallsAndCountArmyWindows(t *testing.T) {
	const marine, scv = 0x00, 0x07
	at := func(s int) int { return fromFrame + s*sec }
	cmds := []repcmd.Cmd{
		recall(at(0)-sec, 1), order(at(0) - sec + 5),
		recall(at(1), 1), recall(at(1)+3, 1), order(at(1) + 10),
		recall(at(2), 2), recall(at(3), 3), order(at(3) + 5),
		train(at(5), marine), train(at(7), marine), train(at(25), scv),
		recall(at(30), 4),
	}
	end := int32(at(120))
	got := CommandsOf(cmds, end)[1]
	minutes := float64(end-fromFrame) * millisPerFrame / 60000
	if math.Abs(got.UsedRecalls-2/minutes) > 1e-9 || math.Abs(got.CheckRecalls-2/minutes) > 1e-9 {
		t.Fatalf("used %v checks %v per minute, want 2 of each over %.2f minutes: a double tap is one recall and the opening is skipped", got.UsedRecalls, got.CheckRecalls, minutes)
	}
	bins := float64((int(end)-fromFrame)/cadenceBinFrames + 1)
	if math.Abs(got.ArmyCadence-1/bins) > 1e-9 {
		t.Fatalf("army cadence %v, want one window of %v (SCVs are not army)", got.ArmyCadence, bins)
	}
	if CommandsOf(cmds, int32(at(30))) != nil {
		t.Fatal("under a minute past 2:00 measures nothing")
	}
}

func TestMicroActionsCountWindowsWithAnAbility(t *testing.T) {
	at := func(s int) int { return fromFrame + s*sec }
	storm := &repcmd.TargetedOrderCmd{Base: base(at(10), repcmd.TypeIDTargetedOrder), Order: repcmd.OrderByID(0x8e)}
	dropAt := &repcmd.TargetedOrderCmd{Base: base(at(20), repcmd.TypeIDTargetedOrder), Order: repcmd.OrderByID(repcmd.OrderIDMoveUnload)}
	cmds := []repcmd.Cmd{
		&repcmd.GeneralCmd{Base: base(at(0)-sec, repcmd.TypeIDStim)},
		&repcmd.GeneralCmd{Base: base(at(1), repcmd.TypeIDStim)}, &repcmd.GeneralCmd{Base: base(at(1)+5, repcmd.TypeIDStim)},
		&repcmd.GeneralCmd{Base: base(at(1)+6, repcmd.TypeIDHoldPosition)},
		&repcmd.GeneralCmd{Base: base(at(2), repcmd.TypeIDSiege)}, &repcmd.GeneralCmd{Base: base(at(2)+3, repcmd.TypeIDUnsiege)},
		&repcmd.GeneralCmd{Base: base(at(3), repcmd.TypeIDBurrow)},
		&repcmd.GeneralCmd{Base: base(at(4), repcmd.TypeIDUnloadAll)},
		storm, dropAt, order(at(30)),
	}
	end := int32(at(120))
	minutes := float64(end-fromFrame) * millisPerFrame / 60000
	// Stim and Hold Position in the first 15 seconds are one window, the transport drop is a second one (the
	// opening's Stim is dropped); sieging, spells, emptying a Bunker, burrowing and moving are not micro actions.
	if got := CommandsOf(cmds, end)[1].MicroActions; math.Abs(got-2/minutes) > 1e-9 {
		t.Fatalf("micro actions %v per minute, want %v", got, 2/minutes)
	}
}

func TestABurstOfHoldPositionIsOneOrTwoWindows(t *testing.T) {
	at := func(s int) int { return fromFrame + s*sec }
	var cmds []repcmd.Cmd
	for i := range 20 {
		cmds = append(cmds, &repcmd.GeneralCmd{Base: base(at(100+i), repcmd.TypeIDHoldPosition)})
	}
	end := int32(at(13 * 60))
	minutes := float64(end-fromFrame) * millisPerFrame / 60000
	if got := CommandsOf(cmds, end)[1].MicroActions; math.Abs(got-2/minutes) > 1e-9 {
		t.Fatalf("20 presses a second apart: %v per minute, want the 2 windows they span", got)
	}
}

func TestScaledMicroWeighsActionsByArmy(t *testing.T) {
	if got := ScaledMicro(2, microArmyValue/4); got != 0.5 {
		t.Fatalf("a quarter of a real army: %v, want 0.5", got)
	}
	if got := ScaledMicro(2, 2*microArmyValue); got != 2 {
		t.Fatalf("a big army: %v, want 2", got)
	}
	if got := ScaledMicro(2, math.NaN()); got != 2 {
		t.Fatalf("no army measured: %v, want 2", got)
	}
}

func TestStartedCadenceHoldsClicksToStartedUnits(t *testing.T) {
	if got := StartedCadence(0.5, 0.2); got != 0.25 {
		t.Fatalf("clicking twice as often as units start: %v, want 0.25", got)
	}
	if got := StartedCadence(0.4, 0.38); got != 0.4 {
		t.Fatalf("units start about as often as clicked: %v, want 0.4", got)
	}
	if got := StartedCadence(0.4, math.NaN()); got != 0.4 {
		t.Fatalf("no engine pass: %v, want 0.4", got)
	}
}

func TestZergHatcheryRecallThenLarvaMorphIsProduction(t *testing.T) {
	const drone, zergling = 0x29, 0x25
	at := func(s int) int { return fromFrame + s*sec }
	sel := func(frame int) repcmd.Cmd {
		return &repcmd.SelectCmd{Base: base(frame, repcmd.TypeIDSelect), UnitTags: []repcmd.UnitTag{1, 2, 3}}
	}
	morph := func(frame int, unit uint16) repcmd.Cmd {
		return &repcmd.TrainCmd{Base: base(frame, repcmd.TypeIDUnitMorph), Unit: repcmd.UnitByID(unit)}
	}
	cmds := []repcmd.Cmd{
		recall(at(10), 4), sel(at(10) + 6), morph(at(10)+10, zergling),
		recall(at(20), 4), sel(at(20) + 6), morph(at(20)+10, drone),
		recall(at(30), 4), sel(at(30) + 3*sec), morph(at(30)+3*sec+5, zergling),
		recall(at(40), 4), sel(at(40) + 6), order(at(40) + 10),
	}
	end := int32(at(120))
	got := CommandsOf(cmds, end)[1]
	minutes := float64(end-fromFrame) * millisPerFrame / 60000
	if math.Abs(got.ProductionRecalls-2/minutes) > 1e-9 || math.Abs(got.CheckRecalls-4/minutes) > 1e-9 || got.UsedRecalls != 0 {
		t.Fatalf("production %v checks %v used %v, want 2, 4 and 0: S right after a Hatchery recall then a larva morph is production, a slow select or a move is not, and none is a used recall", got.ProductionRecalls*minutes, got.CheckRecalls*minutes, got.UsedRecalls*minutes)
	}
}
