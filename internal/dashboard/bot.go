package dashboard

// botGamesByPlayerKey degrades to no badges rather than failing the page.
func (d *Dashboard) botGamesByPlayerKey() map[string]int64 {
	m, _ := d.dbStore.BotGamesByPlayerKey(d.ctx)
	return m
}

// playerIsBot treats an account as a bot when most of its games are flagged, so one odd game never
// labels a human and a humanising bot's unflagged games still don't earn it a skill level.
func (d *Dashboard) playerIsBot(playerKey string) bool {
	if d.library == nil {
		return false
	}
	var games, flagged int
	for _, ref := range d.library.lib.View().PlayerGames(playerKey) {
		if ref.Player().IsObserver() {
			continue
		}
		games++
		if ref.Player().IsBot() {
			flagged++
		}
	}
	return games > 0 && flagged*2 >= games
}
