package moments

const maxedSupply = 400

// maxedOut is each player's first moment at 200 supply.
func (g *game) maxedOut() []Event {
	var out []Event
	seen := map[int8]bool{}
	for _, e := range g.d.Economy {
		if seen[e.Owner] || e.SupplyUsed < maxedSupply {
			continue
		}
		seen[e.Owner] = true
		main, ok := g.mains[e.Owner]
		if !ok {
			continue
		}
		b := g.bases[main]
		ev := g.event("maxed_out", second(e.Frame), e.Owner, NoPlayer, main, b.X, b.Y, nil)
		ev.Count = int(e.Workers)
		out = append(out, ev)
	}
	return out
}
