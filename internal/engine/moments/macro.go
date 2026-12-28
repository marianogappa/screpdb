package moments

import "github.com/marianogappa/screpdb/internal/engine"

const maxedSupply = 400

// MaxedOut is a player reaching 200 supply for the first time.
type MaxedOut struct {
	Owner int8
	Frame int32
}

// MaxedOuts lists each player's first moment at 200 supply, in order.
func MaxedOuts(d *engine.Digest) []MaxedOut {
	var out []MaxedOut
	seen := map[int8]bool{}
	for _, e := range d.Economy {
		if seen[e.Owner] || e.SupplyUsed < maxedSupply {
			continue
		}
		seen[e.Owner] = true
		out = append(out, MaxedOut{Owner: e.Owner, Frame: e.Frame})
	}
	return out
}
