package dashboard

import (
	"math"
	"testing"

	"github.com/marianogappa/scfingerprint"
	db "github.com/marianogappa/screpdb/internal/dashboard/db"
)

func TestFingerprintTier(t *testing.T) {
	for _, tc := range []struct {
		name string
		m    scfingerprint.MatchResult
		want string
	}{
		{
			name: "confirmed: strict + identity bar + 3 evidence",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": true},
				ClearsIdentityBar: true,
				EvidenceN:         3,
			},
			want: fingerprintTierConfirmed,
		},
		{
			name: "high: strict + identity bar but only 2 evidence",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": true},
				ClearsIdentityBar: true,
				EvidenceN:         2,
			},
			want: fingerprintTierHigh,
		},
		{
			name: "high: moderate + identity bar",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": false},
				ClearsIdentityBar: true,
				EvidenceN:         5,
			},
			want: fingerprintTierHigh,
		},
		{
			// Missing its own identity bar means the probe sits in a crowded
			// corner of style space, not that it is this person.
			name: "none: strict but no identity bar",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": true},
				ClearsIdentityBar: false,
				EvidenceN:         5,
			},
			want: "",
		},
		{
			// Family-wise across a catalog this size, fpr_1e2 alone is roughly
			// a coin flip.
			name: "none: loose only",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": false, "fpr_1e4": false},
				ClearsIdentityBar: true,
				EvidenceN:         5,
			},
			want: "",
		},
		{
			name: "none: no points",
			m:    scfingerprint.MatchResult{OperatingPoints: map[string]bool{}},
			want: "",
		},
		{
			name: "none: synthetic model",
			m: scfingerprint.MatchResult{
				OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": true},
				ClearsIdentityBar: true,
				EvidenceN:         5,
				ModelIsSynthetic:  true,
			},
			want: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.m
			m.Z = 10
			got := fingerprintTier([]scfingerprint.MatchResult{m})
			if got != tc.want {
				t.Fatalf("fingerprintTier = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFingerprintTierNeedsAClearLead(t *testing.T) {
	strong := scfingerprint.MatchResult{
		OperatingPoints:   map[string]bool{"fpr_1e2": true, "fpr_1e3": true, "fpr_1e4": true},
		ClearsIdentityBar: true,
		EvidenceN:         5,
	}
	at := func(z float64) scfingerprint.MatchResult {
		m := strong
		m.Z = z
		return m
	}
	for _, tc := range []struct {
		name    string
		results []scfingerprint.MatchResult
		want    string
	}{
		{"clear lead over the runner up", []scfingerprint.MatchResult{at(6), at(4.4)}, fingerprintTierConfirmed},
		{"runner up too close", []scfingerprint.MatchResult{at(6), at(4.6)}, ""},
		{"alone and well above the floor", []scfingerprint.MatchResult{at(3.6)}, fingerprintTierConfirmed},
		{"alone but near the floor", []scfingerprint.MatchResult{at(3.4)}, ""},
		{"no results", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := fingerprintTier(tc.results); got != tc.want {
				t.Fatalf("fingerprintTier = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFingerprintGamesOfOneEra(t *testing.T) {
	row := func(archive bool) db.PlayerFingerprintVectorRow {
		return db.PlayerFingerprintVectorRow{Vector: []float64{1}, Archive: archive}
	}
	games, archive := fingerprintGamesOfOneEra([]db.PlayerFingerprintVectorRow{row(false), row(true), row(true), {}})
	if !archive || len(games) != 2 {
		t.Fatalf("got %d games, archive=%v; want the 2 archive games", len(games), archive)
	}
	games, archive = fingerprintGamesOfOneEra([]db.PlayerFingerprintVectorRow{row(false), row(true)})
	if archive || len(games) != 1 {
		t.Fatalf("got %d games, archive=%v; a tie keeps the modern game", len(games), archive)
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

func TestFingerprintConfidenceTiersAreReachable(t *testing.T) {
	ds, err := scfingerprint.BuiltinDataset(scfingerprint.ConfidenceHigh)
	if err != nil {
		t.Skipf("builtin dataset unavailable: %v", err)
	}

	n := ds.Len()
	strict := familyWiseRate(1e-4, n)
	moderate := familyWiseRate(1e-3, n)
	loose := familyWiseRate(1e-2, n)
	if !(strict < moderate && moderate < loose) {
		t.Fatalf("family-wise rates out of order at catalog size %d: %g %g %g", n, strict, moderate, loose)
	}
	if moderate > 0.25 {
		t.Errorf("catalog size %d pushes the moderate tier to a family-wise rate of %.3f; "+
			"tier label no longer defensible at that rate", n, moderate)
	}
}

func familyWiseRate(alpha float64, catalogSize int) float64 {
	if catalogSize < 1 {
		catalogSize = 1
	}
	return 1 - math.Pow(1-alpha, float64(catalogSize))
}
