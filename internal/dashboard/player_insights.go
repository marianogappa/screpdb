package dashboard

import "github.com/marianogappa/screpdb/internal/skill"

// Insights are advice drawn from the viewer's own games (trait_cards.go), never shown to a progamer or a bot.
type workflowPlayerInsight struct {
	Key      string                   `json:"key"`
	Games    int                      `json:"games"`
	Params   map[string]any           `json:"params"`
	Examples []workflowInsightExample `json:"examples"`
}

// workflowInsightExample is a recent game that shows an insight, opened on Tab.
type workflowInsightExample struct {
	ReplayID int64  `json:"replay_id"`
	Opponent string `json:"opponent"`
	Map      string `json:"map"`
	Won      bool   `json:"won"`
	Date     string `json:"date"`
	Tab      string `json:"tab,omitempty"`
}

const insightExamples = 3

func (d *Dashboard) playerInsights(playerKey string, s *workflowPlayerSkillSummary) (shown, improved, strengths []workflowPlayerInsight) {
	if d.playerIsBot(playerKey) || d.library == nil || s == nil || s.Combined.Tier >= skill.TierPro {
		return nil, nil, nil
	}
	if !d.isYouKey(playerKey) {
		return nil, nil, nil
	}
	if in := d.traitInsight(playerKey); in != nil {
		return []workflowPlayerInsight{*in}, nil, nil
	}
	return nil, nil, nil
}
