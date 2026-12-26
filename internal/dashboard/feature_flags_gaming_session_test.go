package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/marianogappa/screpdb/internal/hdart"
)

func getFeatureFlags(t *testing.T, r http.Handler) map[string]bool {
	t.Helper()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/custom/feature-flags", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get feature flags: %d %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		FeatureFlags map[string]bool `json:"feature_flags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("feature flags json: %v", err)
	}
	return payload.FeatureFlags
}

func putFeatureFlag(t *testing.T, r http.Handler, key string, enabled bool) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"key": key, "enabled": enabled})
	req := httptest.NewRequest(http.MethodPut, "/api/custom/feature-flags", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestFeatureFlagsRoundTrip(t *testing.T) {
	d := newTestDashboard(t)
	d.hdArt.open = noInstalledArt
	r := d.setupRouter()

	flags := getFeatureFlags(t, r)
	if _, ok := flags[featureFlagDisableCompleteReplays]; !ok {
		t.Fatalf("known flag missing from payload: %v", flags)
	}

	if rec := putFeatureFlag(t, r, featureFlagDisableCompleteReplays, true); rec.Code != http.StatusOK {
		t.Fatalf("enable flag: %d %s", rec.Code, rec.Body.String())
	}
	t.Cleanup(func() { putFeatureFlag(t, r, featureFlagDisableCompleteReplays, false) })
	if flags := getFeatureFlags(t, r); !flags[featureFlagDisableCompleteReplays] {
		t.Fatalf("flag did not persist: %v", flags)
	}

	if rec := putFeatureFlag(t, r, "not_a_flag", true); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown flag must 400, got %d", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/custom/feature-flags", bytes.NewReader([]byte("{")))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed body must 400, got %d", rec.Code)
	}
}

func TestGamingSessionEndpointAlwaysAvailable(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/custom/gaming-session", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("gaming session: %d %s", rec.Code, rec.Body.String())
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("gaming session returned invalid JSON: %s", rec.Body.String())
	}
}

func noInstalledArt() (*hdart.Library, error) { return nil, errors.New("no install") }

func TestFeatureFlagsSayWhetherGameArtIsInstalled(t *testing.T) {
	installed := func() (*hdart.Library, error) {
		return hdart.New(fakeArt{"arr/images.dat": make([]byte, 999*10), "arr/images.tbl": {0, 0}}, "b")
	}
	for _, c := range []struct {
		open func() (*hdart.Library, error)
		want bool
	}{{installed, true}, {noInstalledArt, false}} {
		d := newTestDashboard(t)
		d.hdArt.open = c.open
		rec := httptest.NewRecorder()
		d.setupRouter().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/custom/feature-flags", nil))
		var payload struct {
			GameArt bool `json:"game_art"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.GameArt != c.want {
			t.Errorf("game_art = %v, want %v", payload.GameArt, c.want)
		}
	}
}
