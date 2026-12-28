package moments

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/library"
)

func parsedReplay(t *testing.T, path string) (*library.Replay, []byte) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := libraryReplay(path, b)
	if err != nil {
		t.Fatal(err)
	}
	return rec, b
}

func buildingRushEvents(events []Event) []Event {
	return append(ofType(events, "cannon_rush"), ofType(events, "bunker_rush")...)
}

// A 2v2v2v2 on Big Game Hunters, where the main nearest to a natural is often not the one it belongs to.
func bghGame(t *testing.T) (*engine.Digest, []Base, []Player) {
	t.Helper()
	rec, _ := parsedReplay(t, filepath.Join("..", "..", "testdata", "replays", "bgh.rep"))
	_, players := basesAndPlayers(rec)
	d := digest()
	d.Players, d.Initial = nil, nil
	for i, p := range rec.Players {
		players[i].Team = int(p.Team)
		d.Players = append(d.Players, engine.Player{Slot: int8(p.Slot)})
		d.Initial = append(d.Initial, engine.InitialUnit{Unit: uint32(i + 1), Type: ut(bwgame.UnitTypesProtossNexus), Owner: int8(p.Slot), X: int32(p.StartX), Y: int32(p.StartY)})
	}
	return d, LayoutBases(rec.Layout), players
}

// Every Cannon and Bunker the owner reported as falsely called a rush, and the rest of that game's early ones:
// all stand at the builder's own base or an ally's.
func TestDefensiveCannonsAndBunkersAreNotRushes(t *testing.T) {
	const cannon, bunker = bwgame.UnitTypesProtossPhotonCannon, bwgame.UnitTypesTerranBunker
	d, bases, players := bghGame(t)
	for i, b := range []struct {
		sec   int
		what  bwgame.UnitTypes
		owner int8
		x, y  int32
	}{
		{118, cannon, 5, 1504, 2560}, {127, cannon, 5, 1376, 2560}, {135, cannon, 2, 2848, 992}, {139, cannon, 3, 2816, 1920},
		{142, cannon, 1, 1760, 960}, {153, cannon, 2, 3040, 1120}, {153, cannon, 1, 1696, 960}, {188, cannon, 1, 1632, 960},
		{241, bunker, 7, 688, 1760}, {277, cannon, 6, 96, 3232}, {286, cannon, 2, 3872, 128},
	} {
		d.Productions = append(d.Productions, building(b.owner, b.what, uint32(100+i), b.x, b.y, f(b.sec), f(b.sec+30), engine.NoFrame))
	}
	d.Army = []engine.ArmySnapshot{army(245, 7, bwgame.UnitTypesTerranMarine, 4, 700, 1780)}
	if got := buildingRushEvents(Detect(d, bases, players)); len(got) != 0 {
		t.Fatalf("defensive buildings called rushes: %+v", got)
	}
}

func TestABuildingRushOnBigGameHuntersNamesTheNaturalsRealOwner(t *testing.T) {
	d, bases, players := bghGame(t)
	d.Productions = []engine.Production{building(1, bwgame.UnitTypesProtossPhotonCannon, 100, 2868, 868, f(150), f(180), engine.NoFrame)}
	got := buildingRushEvents(Detect(d, bases, players))
	if len(got) != 1 || got[0].Actor != 1 || got[0].Target != 2 {
		t.Fatalf("a Cannon in slot 2's empty natural: %+v", got)
	}
}

func TestACannonBetweenAnAllyAndAnEnemyDefendsTheNearerAlly(t *testing.T) {
	d, bases, players := bghGame(t)
	d.Productions = []engine.Production{
		building(3, bwgame.UnitTypesProtossNexus, 100, 2948, 2212, f(100), f(170), engine.NoFrame),
		building(5, bwgame.UnitTypesProtossPhotonCannon, 101, 2400, 2600, f(200), f(230), engine.NoFrame),
	}
	for _, e := range buildingRushEvents(Detect(d, bases, players)) {
		t.Fatalf("a Cannon nearer its owner's natural than the enemy's: %+v", e)
	}
}

// The rushes a human confirmed by watching the replay (worldstate's rush goldens) must stay rushes.
func TestConfirmedBuildingRushesStayRushes(t *testing.T) {
	if os.Getenv("OPENBW_DATA") == "" {
		t.Skip("OPENBW_DATA is not set")
	}
	data, err := engine.LoadData(os.Getenv("OPENBW_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"rush_bunker_horang2_pvt.rep": "bunker_rush",
		"rush_cannon_lyx2008.rep":     "cannon_rush",
		"rush_cannon_undertaker.rep":  "cannon_rush",
	} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			rec, b := parsedReplay(t, filepath.Join("..", "..", "patterns", "worldstate", "testdata", "replays", file))
			d, err := engine.Pass(context.Background(), b, data)
			if err != nil {
				t.Fatal(err)
			}
			_, players := basesAndPlayers(rec)
			if got := buildingRushEvents(Detect(d, LayoutBases(rec.Layout), players)); len(got) != 1 || got[0].Type != want {
				t.Fatalf("want one %s: %+v", want, got)
			}
		})
	}
}
