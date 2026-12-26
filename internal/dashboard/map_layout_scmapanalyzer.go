package dashboard

import (
	"github.com/marianogappa/scmapanalyzer/lib/scmapanalyzer"
	"github.com/marianogappa/scmapanalyzer/replaymap"
	"github.com/marianogappa/screpdb/internal/models"
	"github.com/marianogappa/screpdb/internal/screp"
)

func buildDashboardMapContextLayoutFromReplay(replayPath string) (*models.MapContextLayout, error) {
	client, err := scmapanalyzer.NewClient()
	if err != nil {
		return nil, err
	}

	result, err := client.Analyze(replayPath)
	if err != nil {
		return nil, err
	}

	bases := make([]models.MapContextBase, 0, len(result.Starts)+len(result.Expas))
	for _, base := range result.Starts {
		bases = append(bases, dashboardContextBaseFromAnalyzer(base))
	}
	for _, base := range result.Expas {
		bases = append(bases, dashboardContextBaseFromAnalyzer(base))
	}
	if len(bases) == 0 {
		return nil, nil
	}
	layout := &models.MapContextLayout{Bases: bases}
	if rep, repErr := screp.ParseFile(replayPath); repErr == nil && rep != nil {
		layout.WidthTiles = int(rep.Header.MapWidth)
		layout.HeightTiles = int(rep.Header.MapHeight)
		if rep.MapData != nil {
			for _, m := range rep.MapData.MineralFields {
				layout.Resources = append(layout.Resources, models.MapResourcePosition{X: int(m.X), Y: int(m.Y)})
			}
			for _, g := range rep.MapData.Geysers {
				layout.Resources = append(layout.Resources, models.MapResourcePosition{X: int(g.X), Y: int(g.Y)})
			}
		}
	}
	return layout, nil
}

func dashboardContextBaseFromAnalyzer(base replaymap.BasePolygon) models.MapContextBase {
	polygon := make([]models.MapPolygonPoint, 0, len(base.PolygonVertices))
	for _, vertex := range base.PolygonVertices {
		polygon = append(polygon, models.MapPolygonPoint{
			X: minitileToPixelDashboard(vertex.X),
			Y: minitileToPixelDashboard(vertex.Y),
		})
	}
	return models.MapContextBase{
		Name:  base.Name,
		Kind:  base.Kind,
		Clock: base.Clock,
		Center: models.MapResourcePosition{
			X: minitileToPixelDashboard(base.CenterTile.X),
			Y: minitileToPixelDashboard(base.CenterTile.Y),
		},
		Polygon:          polygon,
		MineralOnly:      base.MineralOnly,
		NaturalExpansion: base.NaturalExpansion,
		Chokes:           dashboardContextChokes(base.Chokes),
	}
}

// scmapanalyzer replaymap.TilePoint values are in minitiles (8x8 px cells).
func minitileToPixelDashboard(minitileValue int) int {
	return minitileValue*8 + 4
}

func dashboardContextChokes(chokes []replaymap.Choke) []models.MapContextChoke {
	out := make([]models.MapContextChoke, 0, len(chokes))
	for _, c := range chokes {
		out = append(out, models.MapContextChoke{X: minitileToPixelDashboard(c.Center.X), Y: minitileToPixelDashboard(c.Center.Y), ConnectsTo: c.ConnectsTo})
	}
	return out
}
