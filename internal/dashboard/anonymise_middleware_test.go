package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnonymiserMiddlewareRewritesAPIResponses(t *testing.T) {
	dash := newTestDashboard(t)
	real := dash.library.lib.View().Replays()[0].Players[0].Name
	var seenPath string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTeapot)
		_ = json.NewEncoder(w).Encode(map[string]string{"player_name": real, "pro": "Bisu"})
	})

	if dash.withAnonymiser(inner) == nil {
		t.Fatal("no handler")
	}
	dash.anonymise = true
	h := dash.withAnonymiser(inner)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/players", nil))
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	fake := body["player_name"]
	if fake == "" || strings.EqualFold(fake, real) {
		t.Fatalf("a corpus player's name must be swapped, got %q for %q", fake, real)
	}
	if body["pro"] != "Bisu" {
		t.Errorf("pro names stay: %q", body["pro"])
	}
	if rec.Code != http.StatusTeapot || rec.Header().Get("Content-Length") != itoa(rec.Body.Len()) {
		t.Errorf("status and length carry over: %d, %q", rec.Code, rec.Header().Get("Content-Length"))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/players/"+fake, nil))
	if !strings.HasSuffix(seenPath, "/"+normalizePlayerKey(real)) {
		t.Errorf("a fake name in the path reaches the handler as the real one: %q", seenPath)
	}

	for _, path := range []string{"/index.html", "/api/custom/library/events"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if !strings.Contains(rec.Body.String(), real) {
			t.Errorf("%s passes through untouched", path)
		}
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
