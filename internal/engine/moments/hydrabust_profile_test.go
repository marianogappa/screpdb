package moments

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

// TestHydraBustProfile prints, every 10 seconds, what each reviewed replay in HYDRA_PROFILE_DIR (hb*.rep) had at
// the Protoss front, to tune the Hydra bust rules against review verdicts. Dev-only research.
func TestHydraBustProfile(t *testing.T) {
	dir, bwdata := os.Getenv("HYDRA_PROFILE_DIR"), os.Getenv("SKILL_BWDATA")
	if dir == "" || bwdata == "" {
		t.Skip("set HYDRA_PROFILE_DIR and SKILL_BWDATA")
	}
	data, err := engine.LoadData(bwdata)
	if err != nil {
		t.Fatal(err)
	}
	var hash [32]byte
	hex.Decode(hash[:], []byte(data.FilesHash()))
	digestsPath := procorpus.DefaultDigestsPath()
	if p := os.Getenv("HYDRA_PROFILE_DIGESTS"); p != "" {
		digestsPath = p
	}
	iofacade.AllowDir(filepath.Dir(digestsPath))
	iofacade.AllowDir(dir)
	cache, err := digestcache.Open(digestsPath, func(digestcache.Key) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	digests := cachedDigests{cache, hash}
	pattern := os.Getenv("HYDRA_PROFILE_GLOB")
	if pattern == "" {
		pattern = "hb*.rep"
	}
	files, _ := filepath.Glob(filepath.Join(dir, pattern))
	sort.Strings(files)
	for _, p := range files {
		t.Log(profileHydraGame(digests, p))
	}
}

func profileHydraGame(digests cachedDigests, path string) string {
	g, zerg, prot, _, _, ok := hydraGameOf(digests, path)
	if !ok {
		return filepath.Base(path) + ": no digest"
	}
	var b strings.Builder
	main := g.mains[prot]
	nat := g.naturalOfMain(main)
	fmt.Fprintf(&b, "\n=== %s  main=%d nat=%d natTaken=%v\n", filepath.Base(path), main, nat, g.tookBase(prot, nat, 900))
	for _, pr := range g.d.Productions {
		if pr.Cancel != engine.NoFrame {
			continue
		}
		switch {
		case pr.Owner == prot && IsTownHall(pr.Type):
			fmt.Fprintf(&b, "  nexus %s base=%d\n", clk(second(pr.Start)), g.baseOf(pr.X, pr.Y))
		case pr.Owner == zerg && (pr.Type == hydraDen || pr.Type == ut(bwgame.UnitTypesZergSpire) || pr.Type == ut(bwgame.UnitTypesZergLair)):
			fmt.Fprintf(&b, "  type%d %s\n", pr.Type, clk(second(pr.Start)))
		}
	}
	if ev := g.hydraBusts(); len(ev) > 0 {
		fmt.Fprintf(&b, "  DETECTED %s %s seconds=%d peak=%s workers=%d killed=%d lost=%d killedBy=%v lost=%v dt=%+v\n", clk(ev[0].Second), ev[0].Result, ev[0].Seconds, clk(ev[0].SnapshotSecond), ev[0].Outcome.Workers, ev[0].Outcome.Killed, ev[0].Outcome.Lost, ev[0].Hydra.Killed, ev[0].Hydra.Lost, ev[0].Hydra.DarkTemplar)
	}
	for _, e := range g.lurkerContains() {
		fmt.Fprintf(&b, "  LURKER CONTAIN %s for %ds actor=%d\n", clk(e.Second), e.Seconds, e.Actor)
	}
	for _, r := range g.d.Research {
		if r.Owner == prot && r.Upgrade && r.ID == uint8(bwgame.UpgradeTypesProtossGroundWeapons) {
			fmt.Fprintf(&b, "  +1 ground weapons start %s complete %d cancel %d\n", clk(second(r.Start)), r.Complete, r.Cancel)
		}
	}
	for _, d := range g.deaths {
		if d.Owner == prot && d.Type == ut(bwgame.UnitTypesProtossForge) {
			fmt.Fprintf(&b, "  forge died %s killer=%d\n", clk(second(d.Frame)), d.KillerOwner)
		}
	}
	there := g.bustFront(main, nat)
	home := func(x, y int32) bool {
		bb := g.baseOf(x, y)
		return there(x, y) || bb == main || bb == nat
	}
	wide := func(x, y int32) bool {
		return within(x, y, g.bases[nat].X, g.bases[nat].Y, 20*tile) || there(x, y)
	}
	mutas := 0
	for _, pr := range g.d.Productions {
		if pr.Owner == zerg && pr.Type == mutalisk && pr.Complete != engine.NoFrame {
			mutas++
			if mutas == 1 || mutas == 6 {
				fmt.Fprintf(&b, "  muta#%d %s\n", mutas, clk(second(pr.Complete)))
			}
		}
	}
	for _, r := range g.d.Research {
		if r.Owner == zerg && r.ID == uint8(bwgame.UpgradeTypesGroovedSpines) && r.Complete != engine.NoFrame {
			fmt.Fprintf(&b, "  range done %s\n", clk(second(r.Complete)))
		}
	}
	fmt.Fprintln(&b, "  t     zH zL zO wH | pF pOut pAway | can bld | kill(bld/unit) lost | det")
	for _, snap := range g.d.Army {
		sec := second(snap.Frame)
		if sec < 240 || sec > 720 || sec >= g.trusted {
			continue
		}
		var zH, zL, zO, wH, pF, pOut, pAway int
		for _, u := range snap.Units {
			if !fighting(u.Type) {
				continue
			}
			x, y := armyCell(u)
			switch u.Owner {
			case zerg:
				if u.Type == hydralisk && wide(x, y) {
					wH++
				}
				if there(x, y) {
					switch u.Type {
					case hydralisk:
						zH++
					case zergling:
						zL++
					default:
						zO++
					}
				}
			case prot:
				switch {
				case there(x, y):
					pF++
				case !home(x, y):
					pOut++
					if bb := g.baseOf(x, y); bb != NoBase && g.holder(bb, sec) == zerg {
						pAway++
					}
				}
			}
		}
		can, bld := 0, 0
		for _, pr := range g.d.Productions {
			if pr.Owner != prot || pr.Complete == engine.NoFrame || second(pr.Complete) > sec || g.diedAt(pr.Unit) <= sec || !there(pr.X, pr.Y) {
				continue
			}
			if _, building := FootprintOf(pr.Type); !building || IsTownHall(pr.Type) {
				continue
			}
			if pr.Type == photonCannon {
				can++
			} else {
				bld++
			}
		}
		kb, ku, lost := 0, 0, 0
		for _, d := range g.deaths {
			s := second(d.Frame)
			if s <= sec-10 || s > sec || !there(d.X, d.Y) {
				continue
			}
			if d.Owner == prot && d.KillerOwner == zerg {
				if _, building := FootprintOf(d.Type); building {
					kb++
				} else {
					ku++
				}
			}
			if d.Owner == zerg && d.KillerOwner == prot {
				lost++
			}
		}
		if zH+zL+zO+wH == 0 && kb+ku+lost == 0 {
			continue
		}
		fmt.Fprintf(&b, "  %s  %2d %2d %2d %2d | %2d %3d %3d | %2d %2d | %2d/%2d %2d\n", clk(sec), zH, zL, zO, wH, pF, pOut, pAway, can, bld, kb, ku, lost)
	}
	return b.String()
}

func clk(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }
