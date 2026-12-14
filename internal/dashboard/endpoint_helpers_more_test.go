package dashboard

import (
	"testing"
)

func TestAllGameEventFeaturesAndFeaturingOrder(t *testing.T) {
	features := AllGameEventFeatures()
	if len(features) == 0 {
		t.Fatal("expected non-empty game event features")
	}
	for _, f := range features {
		if f.Key == "" {
			t.Fatalf("feature has empty key: %+v", f)
		}
	}

	order := FeaturingOrder()
	if len(order) == 0 {
		t.Fatal("expected non-empty featuring order")
	}
	order[0] = "__mutated__"
	if FeaturingOrder()[0] == "__mutated__" {
		t.Fatal("FeaturingOrder must return a defensive copy")
	}
}
