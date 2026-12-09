package dashboard

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/propack"
	"github.com/marianogappa/screpdb/internal/sbfacade"
)

func TestRefreshFeaturedProSBArchivesEveryAccountOncePerWindow(t *testing.T) {
	d := newTestDashboard(t)
	d.sbProfiles = newSBProfiles(allowedTempDir(t))
	now := time.Now()
	var calls atomic.Int32
	d.sbProfiles.fetch = func(_ context.Context, id uint32) (*sbfacade.Profile, error) {
		calls.Add(1)
		played := now.Add(-time.Duration(id) * time.Hour)
		return &sbfacade.Profile{
			UserID: id,
			Name:   "acct",
			Ladder: map[string]sbfacade.LadderStats{"1v1": {Rank: int(id), Rating: 2000, LastPlayed: played}},
			RecentGames: []sbfacade.RecentGame{
				{ID: "recent", StartTime: played, MapName: "Fighting Spirit", Players: []sbfacade.RecentPlayer{
					{UserID: id, Race: "z", Team: 0, Result: sbfacade.Result("win")},
					{UserID: 99, Name: "Rival", Race: "t", Team: 1},
				}},
				{ID: "ancient", StartTime: now.Add(-60 * 24 * time.Hour)},
			},
		}, nil
	}
	pro := &propack.Pro{ID: "testpro", ShieldBattery: []propack.SBAccount{{ID: 1}, {ID: 2}}}

	if !d.refreshFeaturedProSB(pro, sbProfileTTL) {
		t.Fatal("uncached accounts were not refreshed")
	}
	waitFor(t, func() bool {
		d.featuredSBRefresh.mu.Lock()
		defer d.featuredSBRefresh.mu.Unlock()
		return !d.featuredSBRefresh.inflight[pro.ID]
	})
	if calls.Load() != 2 {
		t.Fatalf("fetched %d profiles, want one per account", calls.Load())
	}
	if d.refreshFeaturedProSB(pro, sbProfileTTL) {
		t.Fatal("just refreshed accounts were asked again")
	}

	detail := d.featuredProSBDetail(pro, now)
	if detail == nil {
		t.Fatal("no section for a cached pro")
	}
	if detail.Ladder[0].Rank != 1 {
		t.Fatalf("lead %+v, want the account that played last", detail.Ladder)
	}
	if len(detail.RecentGames) != 1 || detail.RecentGames[0].Result != "win" || detail.RecentGames[0].Race != "Zerg" {
		t.Fatalf("games %+v, want the one game of the window seen from the pro's side", detail.RecentGames)
	}
}

func TestFeaturedProSBDetailNeedsAnAccount(t *testing.T) {
	d := newTestDashboard(t)
	d.sbProfiles = newSBProfiles(allowedTempDir(t))
	if d.featuredProSBDetail(&propack.Pro{ID: "x"}, time.Now()) != nil || d.refreshFeaturedProSB(&propack.Pro{ID: "x"}, sbProfileTTL) {
		t.Fatal("a pro without a ShieldBattery account got a section")
	}
}

func allowedTempDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := iofacade.AllowDir(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSBLinks(t *testing.T) {
	if got := sbGameURL("019a1b2c-3d4e-7f80-9a1b-2c3d4e5f6071"); got != "https://shieldbattery.net/games/AZobLD1Of4CaGyw9Tl9gcQ" {
		t.Errorf("game url %q", got)
	}
	if got := sbGameURL("not-a-uuid"); got != "" {
		t.Errorf("malformed id gave %q", got)
	}
	if got := sbProfileURL(19701, "Bisu 89"); got != "https://shieldbattery.net/users/19701/Bisu%2089" {
		t.Errorf("profile url %q", got)
	}
}
