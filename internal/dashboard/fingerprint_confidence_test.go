package dashboard

import (
	"testing"

	"github.com/marianogappa/scfingerprint"
)

func TestFingerprintTier(t *testing.T) {
	for _, tc := range []struct {
		name string
		m    scfingerprint.MatchResult
		want string
	}{
		{"confirmed: rare among strangers, 3 games", scfingerprint.MatchResult{SearchFPR: 0.001, EvidenceN: 3}, fingerprintTierConfirmed},
		{"confirmed: exactly at the bar", scfingerprint.MatchResult{SearchFPR: fingerprintMaxSearchFPR, EvidenceN: 5}, fingerprintTierConfirmed},
		{"high: rare among strangers, 2 games", scfingerprint.MatchResult{SearchFPR: 0.001, EvidenceN: 2}, fingerprintTierHigh},
		{"none: too common among strangers", scfingerprint.MatchResult{SearchFPR: 0.004, EvidenceN: 10}, ""},
		{"none: too common to quote", scfingerprint.MatchResult{SearchFPR: 1, EvidenceN: 10}, ""},
		{"none: synthetic model", scfingerprint.MatchResult{SearchFPR: 0.0001, EvidenceN: 5, ModelIsSynthetic: true}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := fingerprintTier(tc.m); got != tc.want {
				t.Fatalf("fingerprintTier = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFingerprintTierPrecedence(t *testing.T) {
	tiers := []string{fingerprintTierConfirmed, fingerprintTierHigh}
	for i := 0; i < len(tiers)-1; i++ {
		if tierRank(tiers[i]) >= tierRank(tiers[i+1]) {
			t.Errorf("tier %q must outrank %q", tiers[i], tiers[i+1])
		}
	}
}

func tierRank(tier string) int {
	switch tier {
	case fingerprintTierConfirmed:
		return 0
	case fingerprintTierHigh:
		return 1
	}
	return 99
}
