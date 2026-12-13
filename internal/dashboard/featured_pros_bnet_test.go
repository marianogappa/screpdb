package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/bnetfacade"
	"github.com/marianogappa/screpdb/internal/library/persist"
	"github.com/marianogappa/screpdb/internal/propack"
)

func TestFeaturedProRefreshTargetsAskEveryToonOfEveryAccount(t *testing.T) {
	now := time.Now()
	stale := now.Add(-2 * time.Hour)
	toons := []propack.Toon{
		{Toon: "kimsabuho", Gateway: 30},
		{Toon: "DemonHunterho", Gateway: 30},
		{Toon: "NeverSeen", Gateway: 20},
		{Toon: "FreshMiss", Gateway: 10},
		{Toon: "OldMiss", Gateway: 11},
		{Toon: "Fresh", Gateway: 30},
	}
	accountToons := []persist.BnetToon{{Toon: "kimsabuho", Gateway: 30}, {Toon: "DemonHunterho", Gateway: 30}, {Toon: "VOOVIDVOODAW", Gateway: 45}, {Toon: "AltMiss", Gateway: 20}, {Toon: "Bogus", Gateway: 99}}
	profiles := []persist.BnetProfile{
		{Toon: "kimsabuho", Gateway: 30, Found: true, AuroraID: 1, FetchedAt: now.Add(-time.Minute), Toons: accountToons},
		{Toon: "DemonHunterho", Gateway: 30, Found: true, AuroraID: 1, FetchedAt: stale, Toons: accountToons},
		{Toon: "AltMiss", Gateway: 20, FetchedAt: now.Add(-time.Hour)},
		{Toon: "FreshMiss", Gateway: 10, FetchedAt: now.Add(-time.Hour)},
		{Toon: "OldMiss", Gateway: 11, FetchedAt: now.Add(-25 * time.Hour)},
		{Toon: "Fresh", Gateway: 30, Found: true, AuroraID: 2, FetchedAt: now.Add(-time.Minute), Toons: []persist.BnetToon{{Toon: "Fresh", Gateway: 30}, {Toon: "FreshAlt", Gateway: 30}}},
	}
	got := featuredProRefreshTargets(toons, profiles, now, featuredProVisitMaxAge)
	want := "[{DemonHunterho 30} {NeverSeen 20} {OldMiss 11} {VOOVIDVOODAW 45} {FreshAlt 30}]"
	if fmt.Sprint(got) != want {
		t.Fatalf("targets %v, want %v", got, want)
	}
}

func TestFeaturedProRefreshTargetsAskTheActiveToonWhenAQuietOneIsFresh(t *testing.T) {
	now := time.Now()
	toons := []propack.Toon{{Toon: "lIlIIIIIIllIIll", Gateway: 30}}
	profiles := []persist.BnetProfile{
		{Toon: "lIlIIIIIIllIIll", Gateway: 30, Found: true, AuroraID: 14447359, FetchedAt: now.Add(-time.Minute),
			Toons: []persist.BnetToon{{Toon: "SpeedTube`", Gateway: 30}, {Toon: "lIlIIIIIIllIIll", Gateway: 30}}},
	}
	got := featuredProRefreshTargets(toons, profiles, now, featuredProVisitMaxAge)
	if fmt.Sprint(got) != "[{SpeedTube` 30}]" {
		t.Fatalf("targets %v, want SpeedTube`: Battle.net lists only the asked toon's games", got)
	}
}

func TestFeaturedProRefreshTargetsSurviveARenamedToon(t *testing.T) {
	now := time.Now()
	toons := []propack.Toon{{Toon: "llalllllIIIlllI", Gateway: 30}}
	profiles := []persist.BnetProfile{
		{Toon: "llalllllIIIlllI", Gateway: 30, FetchedAt: now.Add(-time.Minute)},
		{Toon: "llallllliiillli", Gateway: 30, Found: true, AuroraID: 7, FetchedAt: now.Add(-48 * time.Hour),
			Toons: []persist.BnetToon{{Toon: "llalllllIIIlllI", Gateway: 30}, {Toon: "RoyaL1123", Gateway: 30}, {Toon: "llallllliiillli", Gateway: 30}}},
	}
	got := featuredProRefreshTargets(toons, profiles, now, featuredProVisitMaxAge)
	if fmt.Sprint(got) != "[{RoyaL1123 30} {llallllliiillli 30}]" {
		t.Fatalf("targets %v, want the account's other toons, not the lowercase twin of the fresh miss", got)
	}
}

func bnetGameAt(id string, at time.Time, toon string) persist.BnetGame {
	return persist.BnetGame{
		GameID: id, CreateTime: at, Gateway: 30, MapName: "Map",
		Players: []persist.BnetGamePlayer{{Toon: toon, Race: "zerg", Team: 1}, {Toon: "rival", Race: "terran", Team: 2}},
	}
}

func TestMergeFeaturedBnetDetailShowsTheLeadAccountsLatestList(t *testing.T) {
	base := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	profiles := []persist.BnetProfile{
		{Toon: "oldmain", Gateway: 30, Found: true, AuroraID: 1, BattleTag: "Old#1", FetchedAt: base,
			Toons: []persist.BnetToon{{Toon: "oldmain", Gateway: 30, GamesLastWeek: 9}}},
		{Toon: "newmain", Gateway: 30, Found: true, AuroraID: 2, BattleTag: "New#2", FetchedAt: base.Add(-time.Hour),
			Toons: []persist.BnetToon{{Toon: "newmain", Gateway: 30}, {Toon: "newalt", Gateway: 30, GamesLastWeek: 1}}},
	}
	games := map[int64][]persist.BnetGame{
		1: {bnetGameAt("a1", base.Add(-24*time.Hour), "oldmain")},
		2: {bnetGameAt("b1", base.Add(2*time.Hour), "newmain"), bnetGameAt("b0", base.Add(-48*time.Hour), "newalt")},
	}
	for i := 0; i < 30; i++ {
		games[2] = append(games[2], bnetGameAt(fmt.Sprintf("old%d", i), base.Add(-time.Duration(70+i)*24*time.Hour), "newmain"))
	}
	detail := mergeFeaturedBnetDetail(profiles, games, base.Add(3*time.Hour))
	if detail == nil || detail.BattleTag != "New#2" {
		t.Fatalf("lead account: %+v", detail)
	}
	if len(detail.RecentGames) != 2 {
		t.Fatalf("recent games %d, want the lead account's two from the last 30 days", len(detail.RecentGames))
	}
	if detail.RecentGames[0].GameID != "b1" || detail.RecentGames[1].GameID != "b0" {
		t.Fatalf("recent games start %s,%s, want the lead account's newest first", detail.RecentGames[0].GameID, detail.RecentGames[1].GameID)
	}
	for _, g := range detail.RecentGames {
		if g.GameID == "a1" {
			t.Fatal("another account's games leaked into the lead's list")
		}
	}
	var aliases []string
	for _, toon := range detail.Toons {
		aliases = append(aliases, toon.Toon)
	}
	if strings.Join(aliases, ",") != "newmain,oldmain,newalt" {
		t.Fatalf("aliases %v, want every account's toons by recency", aliases)
	}
}

func TestMergeFeaturedBnetDetailWithoutAnAccount(t *testing.T) {
	if detail := mergeFeaturedBnetDetail([]persist.BnetProfile{{Toon: "x", Gateway: 30}}, nil, time.Now()); detail != nil {
		t.Fatalf("a miss should not make a section: %+v", detail)
	}
}

func TestRefreshFeaturedProBnetArchivesNewGamesOncePerWindow(t *testing.T) {
	d := newTestDashboard(t)
	ctx := context.Background()
	played := time.Now().Add(-10 * time.Minute).Unix()

	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		fmt.Fprintf(w, `{"aurora_id": 5, "toons": [{"toon": "ProMain", "gateway_id": 30}, {"toon": "ProAlt", "gateway_id": 30}],
			"game_results": [{"game_id": "fresh-game", "create_time": "%d", "gateway_id": 30, "attributes": {"mapName": "Map"},
			"players": [{"toon": "ProMain", "result": "win", "attributes": {"type": "player", "race": "zerg", "team": "1"}},
			{"toon": "Rival", "attributes": {"type": "player", "race": "terran", "team": "2"}}]}]}`, played)
	}))
	defer srv.Close()

	pro := &propack.Pro{ID: "testpro", Toons: []propack.Toon{{Toon: "ProMain", Gateway: 30}, {Toon: "ProAlt", Gateway: 30}}}
	seed := persist.BnetProfile{Toon: "ProMain", Gateway: 30, Found: true, AuroraID: 5, FetchedAt: time.Now().Add(-3 * time.Hour),
		Toons: []persist.BnetToon{{Toon: "ProMain", Gateway: 30}, {Toon: "ProAlt", Gateway: 30}}}
	if err := d.dbStore.UpsertBnetProfile(ctx, seed); err != nil {
		t.Fatal(err)
	}

	if d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(ctx, pro), bnetfacade.PriorityUser, featuredProVisitMaxAge) {
		t.Fatal("no bridge, yet a refresh was reported")
	}
	d.bnetAddr.Store(srv.Listener.Addr().String())
	if !d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(ctx, pro), bnetfacade.PriorityUser, featuredProVisitMaxAge) {
		t.Fatal("stale account was not refreshed")
	}
	waitFor(t, func() bool {
		d.featuredRefresh.mu.Lock()
		defer d.featuredRefresh.mu.Unlock()
		return !d.featuredRefresh.inflight[pro.ID]
	})
	mu.Lock()
	requests := len(paths)
	mu.Unlock()
	if requests != 2 {
		t.Fatalf("bridge requests %d, want one per toon", requests)
	}
	games, err := d.dbStore.ListBnetGamesByAccount(ctx, 5)
	if err != nil || len(games) != 1 || games[0].GameID != "fresh-game" {
		t.Fatalf("archive %v (%v), want the new game", games, err)
	}
	if d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(ctx, pro), bnetfacade.PriorityUser, featuredProVisitMaxAge) {
		t.Fatal("a just refreshed account was asked again")
	}
}

func waitFor(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestRefreshFeaturedProBnetAsksAnAlternateWhenAToonIsGone(t *testing.T) {
	d := newTestDashboard(t)
	ctx := context.Background()
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		if strings.Contains(r.URL.Path, "/Renamed/") {
			fmt.Fprint(w, `{"aurora_id": 0}`)
			return
		}
		fmt.Fprint(w, `{"aurora_id": 9, "toons": [{"toon": "Current", "gateway_id": 30}]}`)
	}))
	defer srv.Close()
	d.bnetAddr.Store(srv.Listener.Addr().String())

	pro := &propack.Pro{ID: "renamed", Toons: []propack.Toon{{Toon: "Renamed", Gateway: 30}}}
	seed := persist.BnetProfile{Toon: "Renamed", Gateway: 30, Found: true, AuroraID: 9, FetchedAt: time.Now().Add(-48 * time.Hour),
		Toons: []persist.BnetToon{{Toon: "Renamed", Gateway: 30}, {Toon: "Current", Gateway: 30}}}
	if err := d.dbStore.UpsertBnetProfile(ctx, seed); err != nil {
		t.Fatal(err)
	}
	if !d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(ctx, pro), bnetfacade.PriorityUser, featuredProVisitMaxAge) {
		t.Fatal("stale account was not refreshed")
	}
	waitFor(t, func() bool {
		d.featuredRefresh.mu.Lock()
		defer d.featuredRefresh.mu.Unlock()
		return !d.featuredRefresh.inflight[pro.ID]
	})
	mu.Lock()
	defer mu.Unlock()
	if len(asked) != 2 || !strings.Contains(asked[1], "/Current/") {
		t.Fatalf("asked %v, want the renamed toon then its account's current one", asked)
	}
	detail := mergeFeaturedBnetDetail(d.featuredProBnetProfiles(ctx, pro), nil, time.Now())
	if detail == nil || detail.Toon != "Current" {
		t.Fatalf("section %+v, want the account found through its current toon", detail)
	}
}

func TestMergeFeaturedBnetDetailKeepsOnlyTheLatestAnswersGames(t *testing.T) {
	base := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	profiles := []persist.BnetProfile{{Toon: "hero", Gateway: 30, Found: true, AuroraID: 3, FetchedAt: base.Add(72 * time.Hour), ListedFrom: base.Add(-time.Hour),
		Toons: []persist.BnetToon{{Toon: "hero", Gateway: 30}}}}
	games := map[int64][]persist.BnetGame{3: {
		bnetGameAt("sept", base.Add(-60*24*time.Hour), "hero"),
		bnetGameAt("nov-a", base.Add(-time.Hour), "hero"),
		bnetGameAt("nov-b", base, "hero"),
	}}
	detail := mergeFeaturedBnetDetail(profiles, games, base.Add(72*time.Hour))
	var ids []string
	for _, g := range detail.RecentGames {
		ids = append(ids, g.GameID)
	}
	if strings.Join(ids, ",") != "nov-b,nov-a" {
		t.Fatalf("recent games %v, want only what the latest answer listed", ids)
	}

	profiles[0].ListedFrom = profiles[0].FetchedAt
	detail = mergeFeaturedBnetDetail(profiles, games, base.Add(72*time.Hour))
	if len(detail.RecentGames) != 0 || detail.LastPlayedAt != base.Format(time.RFC3339) {
		t.Fatalf("an answer listing nothing: %d games, last played %q", len(detail.RecentGames), detail.LastPlayedAt)
	}
}

func TestBnetFetchGateLetsAnOpenPageAheadOfTheSweep(t *testing.T) {
	var g bnetFetchGate
	g.acquire(bnetfacade.PriorityUser)
	order := make(chan string, 2)
	go func() {
		g.acquire(bnetfacade.PriorityBackground)
		order <- "background"
		g.release()
	}()
	go func() {
		g.acquire(bnetfacade.PriorityUser)
		order <- "user"
		g.release()
	}()
	waitFor(t, func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.userWaiting == 1
	})
	g.release()
	if first := <-order; first != "user" {
		t.Fatalf("%s went first, want the open page's request", first)
	}
	<-order
}

func TestRefreshFeaturedProBnetAsksToonsItsAnswersReveal(t *testing.T) {
	d := newTestDashboard(t)
	ctx := context.Background()
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		fmt.Fprint(w, `{"aurora_id": 3, "toons": [{"toon": "Main", "gateway_id": 30}, {"toon": "Hidden", "gateway_id": 30}]}`)
	}))
	defer srv.Close()
	d.bnetAddr.Store(srv.Listener.Addr().String())

	pro := &propack.Pro{ID: "reveals", Toons: []propack.Toon{{Toon: "Main", Gateway: 30}}}
	if !d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(ctx, pro), bnetfacade.PriorityUser, featuredProVisitMaxAge) {
		t.Fatal("unknown pro was not refreshed")
	}
	waitFor(t, func() bool {
		d.featuredRefresh.mu.Lock()
		defer d.featuredRefresh.mu.Unlock()
		return !d.featuredRefresh.inflight[pro.ID]
	})
	mu.Lock()
	defer mu.Unlock()
	if len(asked) != 2 || !strings.Contains(asked[1], "/Hidden/") {
		t.Fatalf("asked %v, want Main then the Hidden toon its answer named, in one refresh", asked)
	}
}

func TestMergeFeaturedBnetDetailIsCheckedWhenItsLeastRecentToonWas(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	profiles := []persist.BnetProfile{
		{Toon: "Active", Gateway: 30, Found: true, AuroraID: 1, FetchedAt: now},
		{Toon: "Quiet", Gateway: 30, Found: true, AuroraID: 1, FetchedAt: now.Add(-5 * time.Hour)},
		{Toon: "Missing", Gateway: 30, FetchedAt: now.Add(-20 * time.Hour)},
	}
	detail := mergeFeaturedBnetDetail(profiles, nil, now)
	if want := now.Add(-5 * time.Hour).Format(time.RFC3339); detail == nil || detail.FetchedAt != want {
		t.Fatalf("checked %v, want %s", detail, want)
	}
}
