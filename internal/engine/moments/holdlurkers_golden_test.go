package moments

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
)

// holdLurkersGoldens are the owner's verdicts from watching each replay in testdata/hold_lurkers: the second
// the Lurkers opened fire and how the surprise went. A rule change that breaks one needs a new review.
var holdLurkersGoldens = []struct {
	file         string
	at           int
	result       string
	turnsTheGame bool
}{
	{file: "lh01_ZvT_11m34.rep", at: 11*60 + 34, result: HoldLurkersSucceeded, turnsTheGame: true},
	{file: "lh02_ZvT_10m16.rep", at: 10*60 + 16, result: HoldLurkersSucceeded},
	{file: "lh03_ZvT_9m58.rep", at: 9*60 + 58, result: HoldLurkersSucceeded},
	{file: "lh04_ZvT_8m35.rep", at: 8*60 + 35, result: HoldLurkersSucceeded},
	{file: "lh05_ZvP_10m05.rep", at: 10*60 + 5, result: HoldLurkersSucceeded},
	{file: "lh06_ZvT_11m02.rep", at: 11*60 + 2, result: HoldLurkersSucceeded},
	{file: "lh07_ZvP_16m40.rep", at: 16*60 + 40, result: HoldLurkersSucceeded},
	{file: "lh08_ZvT_11m08.rep", at: 11*60 + 8, result: HoldLurkersSucceeded},
	{file: "lh09_ZvT_11m01.rep", at: 11*60 + 1, result: HoldLurkersSucceeded},
	{file: "lh10_ZvT_8m45.rep", at: 8*60 + 45, result: HoldLurkersSucceeded},
	{file: "lh11_own_expansion_choke_ZvT_8m52.rep"},
	{file: "lh12_ZvT_9m50.rep", at: 9*60 + 50, result: HoldLurkersFailed},
	{file: "lh13_ZvT_14m10.rep", at: 14*60 + 10, result: HoldLurkersSucceeded},
	{file: "lh14_single_lurker_ZvT_10m00.rep", at: 10 * 60},
}

const holdLurkersSlack = 3

func TestHoldLurkersGoldens(t *testing.T) {
	bwdata := os.Getenv("OPENBW_DATA")
	if bwdata == "" {
		t.Skip("OPENBW_DATA is not set")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range holdLurkersGoldens {
		t.Run(g.file, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join("testdata", "hold_lurkers", g.file)
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			rec, err := libraryReplay(path, b)
			if err != nil {
				t.Fatal(err)
			}
			d, err := engine.Pass(context.Background(), b, data)
			if err != nil {
				t.Fatal(err)
			}
			_, players := basesAndPlayers(rec)
			bases := LayoutBases(rec.Layout)
			in := DetectInsights(d, bases, players)
			events, _ := Combine(append(ChainPushes(Detect(d, bases, players)), in.Events...), -1)
			final := TurningPoints(d, bases, players, events, NoPlayer).Final
			var found *Event
			for i, e := range in.Events {
				if e.Type != InsightHoldLurkers {
					continue
				}
				if g.at == 0 {
					t.Fatalf("not hold Lurkers, detected one at %s", clk(e.Second))
				}
				if e.Second >= g.at-holdLurkersSlack && e.Second <= g.at+holdLurkersSlack {
					found = &in.Events[i]
				}
			}
			if g.at == 0 {
				return
			}
			if found == nil {
				t.Fatalf("hold Lurkers at %s not detected", clk(g.at))
			}
			if g.result != "" && found.Result != g.result {
				t.Errorf("result %s, want %s (killed %d, lost %d)", found.Result, g.result, found.Outcome.Killed, found.Outcome.Lost)
			}
			if g.turnsTheGame && (final == nil || events[final.Event].Type != InsightHoldLurkers || events[final.Event].Second != found.Second) {
				why := "none"
				if final != nil {
					why = events[final.Event].Type + " at " + clk(events[final.Event].Second)
				}
				for _, e := range events {
					if e.Second > found.Second-240 {
						t.Logf("%s %s %d->%d killed %d lost %d", clk(e.Second), e.Type, e.Actor, e.Target, e.Outcome.Killed, e.Outcome.Lost)
					}
				}
				t.Errorf("turning point is %s, want the hold Lurkers", why)
			}
		})
	}
}
