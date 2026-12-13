package dashboard

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/marianogappa/screpdb/internal/bnetfacade"
	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/library/persist"
	"github.com/marianogappa/screpdb/internal/propack"
)

// featuredProVisitMaxAge is how old a pro's newest profile answer may be before
// opening their page asks again. A profile carries the account's last 25 games,
// so this bounds how far behind "Recent games" can be while someone is looking,
// matching the session view's regulars sweep.
const featuredProVisitMaxAge = 30 * time.Minute

type featuredProRefreshState struct {
	mu        sync.Mutex
	inflight  map[string]bool
	attempted map[bnetToonGateway]time.Time
	// learned holds, per pro, the toons outside the pack that answered for
	// one of its accounts. A renamed pack toon drops out of its account's
	// list, so nothing cached links the pro to the account any more; this
	// does until the pack is rebaked with the new name.
	learned map[string][]string
	// gate runs the refreshes one request at a time: the bridge answers
	// serially, so pros refreshing side by side queue past its timeout and
	// every one of them fails.
	gate bnetFetchGate
}

type bnetToonGateway struct {
	toon    string
	gateway int64
}

// featuredProBnetProfiles returns the cached rows that speak for the pro: the
// rows of the pack's toons, misses included, plus every found profile that
// lists one of them among its account's toons. The latter keeps an account in
// view after one of its toons is renamed, and counts a profile fetched for an
// alias (by the session sweep, say) as the fresh answer about the account it is.
func (d *Dashboard) featuredProBnetProfiles(ctx context.Context, pro *propack.Pro) []persist.BnetProfile {
	names := make([]string, 0, len(pro.Toons))
	for _, toon := range pro.Toons {
		names = append(names, toon.Toon)
	}
	d.featuredRefresh.mu.Lock()
	names = append(names, d.featuredRefresh.learned[pro.ID]...)
	d.featuredRefresh.mu.Unlock()
	keys := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		if key := normalizePlayerKey(name); key != "" && !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	direct, err := d.dbStore.ListBnetProfilesByPlayerKeys(ctx, keys)
	if err != nil {
		return nil
	}
	listing, err := d.dbStore.ListBnetProfilesListingPlayerKeys(ctx, keys)
	if err != nil {
		return direct
	}
	profiles := direct
	have := map[bnetToonGateway]bool{}
	for _, p := range direct {
		have[bnetToonGateway{p.Toon, p.Gateway}] = true
	}
	for _, p := range listing {
		if key := (bnetToonGateway{p.Toon, p.Gateway}); !have[key] {
			have[key] = true
			profiles = append(profiles, p)
		}
	}
	return profiles
}

// featuredProRefreshTargets picks the requests that would bring the pro's
// picture up to maxAge. Battle.net lists a profile's recent games for the toon
// asked about, not for its whole account, so every toon is asked on its own:
// the pack's, and every other toon their accounts list, since a pro can play
// on any of them and an unasked toon's games never show. A toon Battle.net does
// not have keeps that answer for the usual 24h. Toons are compared exactly:
// Battle.net tells I from l, so lowercasing would let a miss for one spelling
// stand in for a found row of another.
func featuredProRefreshTargets(toons []propack.Toon, profiles []persist.BnetProfile, now time.Time, maxAge time.Duration) []bnetToonGateway {
	type account struct {
		freshest time.Time
		toons    []persist.BnetToon
	}
	accounts := map[int64]*account{}
	rows := map[bnetToonGateway]persist.BnetProfile{}
	for _, p := range profiles {
		rows[bnetToonGateway{strings.TrimSpace(p.Toon), p.Gateway}] = p
		if !p.Found || p.AuroraID == 0 {
			continue
		}
		a := accounts[p.AuroraID]
		if a == nil {
			a = &account{}
			accounts[p.AuroraID] = a
		}
		if a.toons == nil || p.FetchedAt.After(a.freshest) {
			a.freshest = p.FetchedAt
			a.toons = p.Toons
		}
	}
	candidates := make([]bnetToonGateway, 0, len(toons))
	for _, toon := range toons {
		candidates = append(candidates, bnetToonGateway{strings.TrimSpace(toon.Toon), int64(toon.Gateway)})
	}
	ids := make([]int64, 0, len(accounts))
	for id := range accounts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		for _, t := range accounts[id].toons {
			candidates = append(candidates, bnetToonGateway{strings.TrimSpace(t.Toon), int64(t.Gateway)})
		}
	}
	var targets []bnetToonGateway
	seen := map[bnetToonGateway]bool{}
	for _, key := range candidates {
		if _, ok := bnetfacade.GatewayNames[int(key.gateway)]; !ok || key.toon == "" || seen[key] {
			continue
		}
		seen[key] = true
		row, cached := rows[key]
		if !cached {
			targets = append(targets, key)
			continue
		}
		freshFor := bnetProfileTTL
		if row.Found {
			freshFor = maxAge
		}
		if now.Sub(row.FetchedAt) >= freshFor {
			targets = append(targets, key)
		}
	}
	return targets
}

// refreshFeaturedProBnet starts, in the background, the requests that bring a
// pro's toons up to maxAge, and reports whether a refresh for this pro is in
// flight. The refresh plans again after each round, since the answers name
// toons nothing cached knew of, and stays in flight until no toon is left, so
// the page's notice covers every toon. Each request is tried at most once per
// maxAge whatever its outcome, so a page that reloads itself when the refresh
// ends cannot turn a refused or failing request into a loop. The end is
// announced as an observation either way, which is what tells an open page to
// stop showing the refresh.
func (d *Dashboard) refreshFeaturedProBnet(pro *propack.Pro, profiles []persist.BnetProfile, prio bnetfacade.Priority, maxAge time.Duration) bool {
	if d.bnetDisabled.Load() {
		return false
	}
	if addr, _ := d.bnetAddr.Load().(string); addr == "" {
		return false
	}
	s := &d.featuredRefresh
	s.mu.Lock()
	if s.inflight[pro.ID] {
		s.mu.Unlock()
		return true
	}
	pending := s.claimLocked(pro, profiles, time.Now(), maxAge)
	if len(pending) == 0 {
		s.mu.Unlock()
		return false
	}
	s.inflight[pro.ID] = true
	s.mu.Unlock()

	pack := map[string]bool{}
	for _, toon := range pro.Toons {
		pack[strings.TrimSpace(toon.Toon)] = true
	}
	d.bnetBackfillActive.Add(1)
	go func() {
		defer crashreport.GuardNonFatal(nil)
		defer func() {
			s.mu.Lock()
			delete(s.inflight, pro.ID)
			s.mu.Unlock()
			d.bnetBackfillActive.Add(-1)
			if d.libraryHub != nil {
				d.libraryHub.publishObservation()
			}
		}()
		for len(pending) > 0 {
			for _, ask := range pending {
				s.gate.acquire(prio)
				res, err := d.getOrFetchBnetProfile(d.ctx, ask.toon, ask.gateway, prio, maxAge)
				s.gate.release()
				if err == nil && res.Found && !pack[ask.toon] {
					s.mu.Lock()
					if !slices.Contains(s.learned[pro.ID], ask.toon) {
						s.learned[pro.ID] = append(s.learned[pro.ID], ask.toon)
					}
					s.mu.Unlock()
				}
			}
			if d.ctx.Err() != nil {
				return
			}
			profiles := d.featuredProBnetProfiles(d.ctx, pro)
			s.mu.Lock()
			pending = s.claimLocked(pro, profiles, time.Now(), maxAge)
			s.mu.Unlock()
		}
	}()
	return true
}

// claimLocked returns the pro's toons due a request and marks them attempted.
func (s *featuredProRefreshState) claimLocked(pro *propack.Pro, profiles []persist.BnetProfile, now time.Time, maxAge time.Duration) []bnetToonGateway {
	if s.inflight == nil {
		s.inflight = map[string]bool{}
		s.attempted = map[bnetToonGateway]time.Time{}
		s.learned = map[string][]string{}
	}
	for key, at := range s.attempted {
		if now.Sub(at) >= bnetProfileTTL {
			delete(s.attempted, key)
		}
	}
	var pending []bnetToonGateway
	for _, target := range featuredProRefreshTargets(pro.Toons, profiles, now, maxAge) {
		if at, ok := s.attempted[target]; ok && now.Sub(at) < maxAge {
			continue
		}
		s.attempted[target] = now
		pending = append(pending, target)
	}
	return pending
}

// bnetFetchGate runs the pro refreshes one request at a time, the requests of
// a page someone has open ahead of the background sweep's: the sweep may be
// halfway through a pro with a dozen toons when another pro's page opens.
type bnetFetchGate struct {
	mu          sync.Mutex
	cond        *sync.Cond
	busy        bool
	userWaiting int
}

func (g *bnetFetchGate) acquire(prio bnetfacade.Priority) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cond == nil {
		g.cond = sync.NewCond(&g.mu)
	}
	background := prio == bnetfacade.PriorityBackground
	if !background {
		g.userWaiting++
	}
	for g.busy || (background && g.userWaiting > 0) {
		g.cond.Wait()
	}
	if !background {
		g.userWaiting--
	}
	g.busy = true
}

func (g *bnetFetchGate) release() {
	g.mu.Lock()
	g.busy = false
	if g.cond != nil {
		g.cond.Broadcast()
	}
	g.mu.Unlock()
}

// bnetRecentGamesWindow is how far back the page lists games: a profile answer
// holds each toon's last 25, so a toon that went quiet months ago would
// otherwise trail the account's current games with its old ones.
const bnetRecentGamesWindow = 30 * 24 * time.Hour

// latestListedGames keeps the games of the profile's latest answer played in
// the last bnetRecentGamesWindow, from the account's archived games sorted
// newest first.
func latestListedGames(p persist.BnetProfile, archived []persist.BnetGame, now time.Time) []persist.BnetGame {
	from := now.Add(-bnetRecentGamesWindow)
	if p.ListedFrom.After(from) {
		from = p.ListedFrom
	}
	n := 0
	for n < len(archived) && !archived[n].CreateTime.Before(from) {
		n++
	}
	return archived[:n]
}

// mergeFeaturedBnetDetail builds one Battle.net section out of all of a pro's
// accounts. The account that played most recently leads: its ratings, totals
// and recent games are the page's, and the games are its latest answer's from
// the last 30 days, so an older account's games, a quiet toon's or ones that
// answer has rolled off never pad the list with months-old play. Every account's toons still show as
// aliases, most recently played first.
func mergeFeaturedBnetDetail(profiles []persist.BnetProfile, gamesByAccount map[int64][]persist.BnetGame, now time.Time) *bnetProfileDetail {
	byAccount := map[int64]persist.BnetProfile{}
	for _, p := range profiles {
		if !p.Found || p.AuroraID == 0 {
			continue
		}
		if existing, ok := byAccount[p.AuroraID]; ok && !p.FetchedAt.After(existing.FetchedAt) {
			continue
		}
		byAccount[p.AuroraID] = p
	}
	if len(byAccount) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(byAccount))
	for id := range byAccount {
		ids = append(ids, id)
	}
	latestGame := func(id int64) time.Time {
		var latest time.Time
		for _, g := range gamesByAccount[id] {
			if g.CreateTime.After(latest) {
				latest = g.CreateTime
			}
		}
		return latest
	}
	sort.Slice(ids, func(i, j int) bool {
		li, lj := latestGame(ids[i]), latestGame(ids[j])
		if !li.Equal(lj) {
			return li.After(lj)
		}
		fi, fj := byAccount[ids[i]].FetchedAt, byAccount[ids[j]].FetchedAt
		if !fi.Equal(fj) {
			return fi.After(fj)
		}
		return ids[i] < ids[j]
	})
	lead := byAccount[ids[0]]
	lead.Toons = append([]persist.BnetToon(nil), lead.Toons...)
	for _, id := range ids[1:] {
		lead.Toons = append(lead.Toons, byAccount[id].Toons...)
	}
	archived := append([]persist.BnetGame(nil), gamesByAccount[ids[0]]...)
	sort.SliceStable(archived, func(i, j int) bool { return archived[i].CreateTime.After(archived[j].CreateTime) })
	games := latestListedGames(lead, archived, now)
	detail := bnetProfileDetailFromRecord(lead, games)
	if checked := leastRecentlyChecked(profiles); !checked.IsZero() {
		detail.FetchedAt = checked.UTC().Format(time.RFC3339)
	}
	if len(archived) > 0 {
		detail.LastPlayedAt = archived[0].CreateTime.UTC().Format(time.RFC3339)
	}
	var allGames []bnetRecentGame
	for _, id := range ids {
		allGames = append(allGames, bnetRecentGamesFromArchive(lead, gamesByAccount[id])...)
	}
	sortBnetToonsByRecency(detail.Toons, allGames)
	return detail
}

// leastRecentlyChecked is when the pro's least recently asked toon answered:
// each toon lists only its own games, so the page has seen everything up to
// then and no later.
func leastRecentlyChecked(profiles []persist.BnetProfile) time.Time {
	var oldest time.Time
	for _, p := range profiles {
		if p.Found && p.AuroraID != 0 && (oldest.IsZero() || p.FetchedAt.Before(oldest)) {
			oldest = p.FetchedAt
		}
	}
	return oldest
}

// featuredProSweepEvery paces the background refresh of the pros nobody has
// opened: one pro per tick, at background priority and Blizzard's 24h
// freshness, so the whole curated set costs a few dozen requests a day and
// never queues ahead of anything the user asked for.
const featuredProSweepEvery = 10 * time.Minute

func (d *Dashboard) startFeaturedProSweep(ctx context.Context) {
	go func() {
		defer crashreport.GuardNonFatal(nil)
		ticker := time.NewTicker(featuredProSweepEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				d.sweepOneFeaturedPro()
				d.sweepOneFeaturedProSB()
			}
		}
	}()
}

func (d *Dashboard) sweepOneFeaturedPro() bool {
	if d.bnetDisabled.Load() {
		return false
	}
	if addr, _ := d.bnetAddr.Load().(string); addr == "" {
		return false
	}
	for _, pro := range d.featuredPros() {
		if d.refreshFeaturedProBnet(pro, d.featuredProBnetProfiles(d.ctx, pro), bnetfacade.PriorityBackground, bnetProfileTTL) {
			return true
		}
	}
	return false
}
