package dashboard

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// TestSetupRouter_JSONEndpoints verifies the embedded router wires custom + main API paths
// to handlers that return JSON (not the SPA fallback).
func TestSetupRouter_JSONEndpoints(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	tests := []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{"health", http.MethodGet, "/api/health", nil},
		{"games list", http.MethodGet, "/api/games", nil},
		{"players list", http.MethodGet, "/api/players", nil},
		{"screp colors", http.MethodGet, "/api/screp-colors", nil},
		{"players skill", http.MethodGet, "/api/custom/players/skill", nil},
		{"global replay filter get", http.MethodGet, "/api/custom/global-replay-filter", nil},
		{"ingest settings get", http.MethodGet, "/api/custom/library/settings", nil},
		{"bnet status", http.MethodGet, "/api/custom/bnet/status", nil},
		{"spicy settings", http.MethodGet, "/api/custom/spicy-settings", nil},
		{"engine rerun", http.MethodPost, "/api/custom/engine/rerun", nil},
		{"engine rerun stop", http.MethodPost, "/api/custom/engine/rerun/stop", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody io.Reader
			if len(tt.body) > 0 {
				reqBody = bytes.NewReader(tt.body)
			}
			req := httptest.NewRequest(tt.method, tt.path, reqBody)
			if len(tt.body) > 0 {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
			respBytes := rec.Body.Bytes()
			if len(respBytes) == 0 {
				t.Fatalf("empty body")
			}
			if respBytes[0] != '{' && respBytes[0] != '[' {
				t.Fatalf("expected JSON object or array, got first byte %q body prefix %q", respBytes[0], truncateForLog(respBytes, 120))
			}
			if !json.Valid(respBytes) {
				t.Fatalf("invalid JSON: %s", truncateForLog(respBytes, 200))
			}
		})
	}
}

func TestSetupRouter_PlayerChatSummaryThroughRouter(t *testing.T) {
	d := newTestDashboard(t)
	playerKey := firstPlayerKey(t, d)
	r := d.setupRouter()
	path := "/api/players/" + playerKey + "/chat-summary"
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("invalid JSON: %s", rec.Body.String())
	}
}

func TestSetupRouter_GameDetailThroughRouter(t *testing.T) {
	d := newTestDashboard(t)
	replayID := firstReplayID(t, d)
	r := d.setupRouter()
	path := "/api/games/" + strconv.FormatInt(replayID, 10)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("invalid JSON: %s", rec.Body.String())
	}
}

func TestSetupRouter_GameAssetIconReturnsPNG(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/custom/game-assets/unit?name=marine&v="+gameAssetIconRenderVersion, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.Bytes()
	if len(body) < 24 || string(body[1:4]) != "PNG" {
		t.Fatalf("expected PNG bytes, got len=%d prefix=%q", len(body), truncateForLog(body, 16))
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "image/png") {
		t.Fatalf("expected image/png content-type, got %q", ct)
	}
}

func TestSetupRouter_GameAssetResource(t *testing.T) {
	r := newTestDashboard(t).setupRouter()
	for name, want := range map[string]int{
		"minerals": http.StatusOK, "gas_terran": http.StatusOK, "gas_protoss": http.StatusOK, "gas_zerg": http.StatusOK,
		"gas": http.StatusNotFound, "": http.StatusNotFound,
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/custom/game-assets/resource?name="+name, nil))
		if rec.Code != want {
			t.Errorf("%q: status %d, want %d", name, rec.Code, want)
		}
		if want == http.StatusOK && rec.Header().Get("Content-Type") != "image/png" {
			t.Errorf("%q: content type %q", name, rec.Header().Get("Content-Type"))
		}
	}
}

func TestSetupRouter_GameAssetMapReturnsJPEG(t *testing.T) {
	d := newTestDashboard(t)
	replayID := firstReplayID(t, d)
	r := d.setupRouter()
	path := "/api/custom/game-assets/map?replay_id=" + strconv.FormatInt(replayID, 10)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.Bytes()
	if len(body) < 24 || body[0] != 0xFF || body[1] != 0xD8 {
		t.Fatalf("expected JPEG bytes, got len=%d prefix=%q", len(body), truncateForLog(body, 16))
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "image/jpeg") {
		t.Fatalf("expected image/jpeg content-type, got %q", ct)
	}
}

// TestSetupRouter_LegacyWorkflowPrefixIsSPA proves old /api/workflow/* URLs are no longer API routes.
func TestSetupRouter_LegacyWorkflowPrefixIsSPA(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/workflow/games", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Fatalf("expected SPA text/html for legacy /api/workflow path, got content-type %q", ct)
	}
}

func TestSetupRouter_StrictInputValidation(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	req := httptest.NewRequest(http.MethodPut, "/api/custom/library/settings", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestSetupRouter_StatusWrappedServiceError(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/games/999999999999", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

func TestSetupRouter_BnetStatusEndpoint(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/custom/bnet/status", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var status struct {
		State         string          `json:"state"`
		Disabled      bool            `json:"disabled"`
		RequestsToday int             `json:"requests_today"`
		DailyCap      json.RawMessage `json:"daily_cap"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&status); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if status.State != "not_running" {
		t.Errorf("expected initial state not_running, got %q", status.State)
	}
	// There is no daily quota any more, so the meter reports a count and
	// nothing else; a resurrected cap field would put "x/600" back in the UI.
	if len(status.DailyCap) != 0 {
		t.Errorf("bnet status must not carry a daily_cap, got %s", status.DailyCap)
	}
	if status.RequestsToday < 0 {
		t.Errorf("requests_today must not be negative: %d", status.RequestsToday)
	}
}

func TestSetupRouter_BnetToggle(t *testing.T) {
	d := newTestDashboard(t)
	r := d.setupRouter()

	body := []byte(`{"disabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/custom/bnet/toggle", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var status struct {
		State    string `json:"state"`
		Disabled bool   `json:"disabled"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&status); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !status.Disabled {
		t.Errorf("expected disabled=true after toggle, got false")
	}
}

func truncateForLog(b []byte, max int) string {
	s := string(b)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
