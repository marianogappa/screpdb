package dashboard

import (
	"testing"
)

func TestHasValidCenterBaseKind(t *testing.T) {
	for _, kind := range []string{"start", "starting", "natural", "expansion", "expa"} {
		if !hasValidCenterBaseKind(kind) {
			t.Errorf("expected %q to be a valid center base kind", kind)
		}
	}
	for _, kind := range []string{"", "mineral only", "unknown"} {
		if hasValidCenterBaseKind(kind) {
			t.Errorf("expected %q to be invalid", kind)
		}
	}
}
