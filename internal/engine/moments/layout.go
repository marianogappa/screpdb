package moments

import (
	"strings"

	"github.com/marianogappa/screpdb/internal/library"
)

// LayoutBases is the bases of a map layout the library analysed.
func LayoutBases(layout *library.MapLayout) []Base {
	if layout == nil {
		return nil
	}
	mains := map[string][]int{}
	for i, b := range layout.Bases {
		if strings.EqualFold(b.Kind, "start") || strings.EqualFold(b.Kind, "starting") {
			mains[b.NaturalExpansion] = append(mains[b.NaturalExpansion], i)
		}
	}
	bases := make([]Base, 0, len(layout.Bases))
	for _, b := range layout.Bases {
		kind := BaseExpansion
		switch {
		case strings.EqualFold(b.Kind, "start") || strings.EqualFold(b.Kind, "starting"):
			kind = BaseStart
		case len(mains[b.Name]) > 0:
			kind = BaseNatural
		}
		poly := make([][2]int32, len(b.Polygon))
		for i, pt := range b.Polygon {
			poly[i] = [2]int32{pt.X, pt.Y}
		}
		var chokes []Choke
		for _, c := range b.Chokes {
			chokes = append(chokes, Choke{X: c.X, Y: c.Y, To: c.To})
		}
		base := Base{Kind: kind, X: b.CenterX, Y: b.CenterY, Polygon: poly, Chokes: chokes}
		if kind == BaseNatural {
			base.Mains = mains[b.Name]
		}
		bases = append(bases, base)
	}
	return bases
}
