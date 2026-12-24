package dashboard

import (
	"sort"
	"sync"
	"time"

	"github.com/marianogappa/screpdb/internal/crashreport"
	"github.com/marianogappa/screpdb/internal/library/persist"
	"github.com/marianogappa/screpdb/internal/propack"
	"github.com/marianogappa/screpdb/internal/sbfacade"
)

// featuredProSBState tracks ShieldBattery refreshes of built-in pros. It is
// separate from the Battle.net one because the two servers rate-limit
// independently, so a pro's accounts on both are asked at the same time.
type featuredProSBState struct {
	mu        sync.Mutex
	inflight  map[string]bool
	attempted map[uint32]time.Time
}

func (d *Dashboard) featuredProSBDetail(pro *propack.Pro, now time.Time) *sbProfileDetail {
	ids := make([]uint32, 0, len(pro.ShieldBattery))
	for _, account := range pro.ShieldBattery {
		ids = append(ids, account.ID)
	}
	return d.sbAccountsDetail(ids, now)
}

// sbAccountsDetail builds one player's ShieldBattery section from the cache:
// the account that played most recently leads with its ladder and totals, and
// the games are every account's archived games of the last
// bnetRecentGamesWindow, so they line up with the Battle.net ones.
func (d *Dashboard) sbAccountsDetail(ids []uint32, now time.Time) *sbProfileDetail {
	if d.sbProfiles == nil || len(ids) == 0 {
		return nil
	}
	own := map[uint32]bool{}
	var profiles []persist.SBProfile
	for _, id := range ids {
		own[id] = true
		if p, ok := d.sbProfiles.cached(id); ok {
			profiles = append(profiles, p)
		}
	}
	if len(profiles) == 0 {
		return nil
	}
	var games []sbfacade.RecentGame
	seen := map[string]bool{}
	for _, id := range ids {
		archived, err := d.sbProfiles.archive.List(id)
		if err != nil {
			continue
		}
		for _, g := range archived {
			if !seen[g.ID] {
				seen[g.ID] = true
				games = append(games, g)
			}
		}
	}
	for _, p := range profiles {
		for _, g := range p.Profile.RecentGames {
			if !seen[g.ID] {
				seen[g.ID] = true
				games = append(games, g)
			}
		}
	}
	sort.SliceStable(games, func(i, j int) bool { return games[i].StartTime.After(games[j].StartTime) })

	lastPlayed := func(p persist.SBProfile) time.Time {
		var latest time.Time
		for _, l := range p.Profile.Ladder {
			if l.LastPlayed.After(latest) {
				latest = l.LastPlayed
			}
		}
		for _, g := range games {
			if !g.Canceled && g.StartTime.After(latest) && sbGameHasPlayer(g, p.Profile.UserID) {
				latest = g.StartTime
				break
			}
		}
		return latest
	}
	sort.SliceStable(profiles, func(i, j int) bool { return lastPlayed(profiles[i]).After(lastPlayed(profiles[j])) })
	lead := profiles[0]
	lead.Profile.RecentGames = nil
	for _, p := range profiles {
		if p.FetchedAt.Before(lead.FetchedAt) {
			lead.FetchedAt = p.FetchedAt
		}
	}
	detail := sbProfileDetailFrom(&lead)
	for _, p := range profiles[1:] {
		detail.Accounts = append(detail.Accounts, sbAccountLink{Name: p.Profile.Name, URL: sbProfileURL(p.Profile.UserID, p.Profile.Name)})
	}

	from := now.Add(-bnetRecentGamesWindow)
	var newest time.Time
	for _, g := range games {
		if g.Canceled {
			continue
		}
		if g.StartTime.After(newest) {
			newest = g.StartTime
		}
		if g.StartTime.Before(from) {
			continue
		}
		detail.RecentGames = append(detail.RecentGames, sbRecentGameRow(g, own))
	}
	if newest.After(parseRFC3339(detail.LastPlayedAt)) {
		detail.LastPlayedAt = newest.UTC().Format(time.RFC3339)
	}
	d.markLocalSBPlayers(d.ctx, detail)
	d.annotateSBDownloads(detail.RecentGames)
	return detail
}

func sbGameHasPlayer(g sbfacade.RecentGame, userID uint32) bool {
	for _, pl := range g.Players {
		if pl.UserID == userID {
			return true
		}
	}
	return false
}

func parseRFC3339(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// refreshFeaturedProSB starts, in the background, fetching the pro's
// ShieldBattery accounts whose cached profile is older than maxAge, and reports
// whether a refresh for this pro is in flight. Like the Battle.net refresh,
// each account is tried at most once per maxAge whatever the outcome, and the
// end is announced as an observation so an open page reloads.
func (d *Dashboard) refreshFeaturedProSB(pro *propack.Pro, maxAge time.Duration) bool {
	if d.sbProfiles == nil || len(pro.ShieldBattery) == 0 {
		return false
	}
	now := time.Now()
	s := &d.featuredSBRefresh
	s.mu.Lock()
	if s.inflight[pro.ID] {
		s.mu.Unlock()
		return true
	}
	var pending []uint32
	for _, account := range pro.ShieldBattery {
		if p, ok := d.sbProfiles.cached(account.ID); ok && now.Sub(p.FetchedAt) < maxAge {
			continue
		}
		if at, ok := s.attempted[account.ID]; ok && now.Sub(at) < maxAge {
			continue
		}
		if d.sbProfiles.recentlyFailed(account.ID, now) {
			continue
		}
		pending = append(pending, account.ID)
	}
	if len(pending) == 0 {
		s.mu.Unlock()
		return false
	}
	if s.inflight == nil {
		s.inflight = map[string]bool{}
		s.attempted = map[uint32]time.Time{}
	}
	for _, id := range pending {
		s.attempted[id] = now
	}
	s.inflight[pro.ID] = true
	s.mu.Unlock()

	go func() {
		defer crashreport.GuardNonFatal(nil)
		defer func() {
			s.mu.Lock()
			delete(s.inflight, pro.ID)
			s.mu.Unlock()
			if d.libraryHub != nil {
				d.libraryHub.publishObservation()
			}
		}()
		for _, id := range pending {
			if _, err := d.sbProfiles.refresh(d.ctx, id); err != nil && d.ctx.Err() != nil {
				return
			}
		}
	}()
	return true
}

func (d *Dashboard) sweepOneFeaturedProSB() bool {
	for _, pro := range d.featuredPros() {
		if d.refreshFeaturedProSB(pro, bnetProfileTTL) {
			return true
		}
	}
	return false
}
