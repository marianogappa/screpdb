//go:build !js

package dashboard

import (
	"reflect"
	"testing"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/screpdb/internal/engine"
)

func TestEngineBuildPlacements(t *testing.T) {
	none := uint16(repcmd.UnitIDNone)
	built := func(owner int8, typ, from uint16, x, y, start, cmd int32) engine.Production {
		return engine.Production{Owner: owner, Type: typ, From: from, X: x, Y: y, Start: start, Complete: engine.NoFrame, Cancel: engine.NoFrame, Cmd: cmd}
	}
	cancelled := built(0, repcmd.UnitIDSpawningPool, none, 400, 400, 500, engine.NoCmd)
	cancelled.Cancel = 900
	dg := &engine.Digest{Productions: []engine.Production{
		built(0, repcmd.UnitIDGateway, none, 10*32+64, 20*32+48, 1500, 1),
		built(0, repcmd.UnitIDSpawningPool, none, 30*32+48, 40*32+32, 2000, engine.NoCmd),
		cancelled,
		built(0, repcmd.UnitIDLair, repcmd.UnitIDHatchery, 400, 400, 3000, engine.NoCmd),
		built(1, repcmd.UnitIDGateway, none, 400, 400, 1500, engine.NoCmd),
		built(0, repcmd.UnitIDGateway, none, 400, 400, 50000, engine.NoCmd),
	}}
	cmds := []repcmd.Cmd{
		&repcmd.GeneralCmd{Base: &repcmd.Base{Frame: 100}},
		&repcmd.GeneralCmd{Base: &repcmd.Base{Frame: 1000}},
	}
	got := engineBuildPlacements(dg, 0, cmds, 600)
	want := []buildOrderMapPlacement{
		{building: "Gateway", second: 42, tileX: 10, tileY: 20},
		{building: "Spawning Pool", second: 84, tileX: 30, tileY: 40},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
