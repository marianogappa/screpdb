package moments

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
)

func TestCancelledResearchesTellLossesFromCancels(t *testing.T) {
	d := digest()
	none := int32(engine.NoFrame)
	d.Research = []engine.Research{
		{Owner: 0, ID: 1, Producer: 30, Start: f(100), Complete: f(200), Cancel: none},
		{Owner: 0, ID: 2, Producer: 30, Start: f(300), Complete: none, Cancel: f(320)},
		{Owner: 1, Upgrade: true, ID: 3, Producer: 31, Start: f(300), Complete: none, Cancel: f(350)},
		{Owner: 1, ID: 4, Producer: 32, Start: f(400), Complete: none, Cancel: none},
		{Owner: 0, ID: 5, Producer: 33, Start: f(500), Complete: none, Cancel: none},
		{Owner: 0, ID: 6, Producer: 34, Start: f(500), Complete: none, Cancel: f(700)},
	}
	d.Research = append(d.Research, engine.Research{Owner: 0, ID: 7, Producer: 34, Start: f(600), Complete: none, Cancel: f(601)})
	for u := uint32(30); u < 35; u++ {
		d.Productions = append(d.Productions, engine.Production{Unit: u, X: int32(u), Y: 9})
	}
	d.Deaths = []engine.Death{{Frame: f(330), Unit: 30}, {Frame: f(350), Unit: 31}, {Frame: f(450), Unit: 32}}
	d.Outcomes = []engine.Outcome{{Frame: f(700), Owner: 0, Kind: engine.OutcomeLeft}}
	got := CancelledResearches(d)
	if len(got) != 3 || got[0].ID != 2 || got[0].Destroyed || got[1].ID != 3 || !got[1].Destroyed || got[2].ID != 4 || !got[2].Destroyed || got[2].Frame != f(450) || got[2].X != 32 {
		t.Fatalf("want a cancel and two losses, and nothing from a misclick or a player leaving: %+v", got)
	}
}
