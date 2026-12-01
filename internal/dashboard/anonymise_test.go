package dashboard

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func newTestAnonymiser(protected []string, names ...string) *anonymiser {
	a := &anonymiser{
		protected: map[string]struct{}{},
		forward:   map[string]string{},
		reverse:   map[string]string{},
		byPrefix:  map[string][]string{},
	}
	for _, p := range protected {
		a.protected[normalizePlayerKey(p)] = struct{}{}
	}
	for _, n := range names {
		a.registerLocked(n)
	}
	return a
}

func TestAnonymiserRewritesNamesButKeepsPros(t *testing.T) {
	a := newTestAnonymiser([]string{"Flash"}, "Phoebus", "main", "Flash")
	fake := a.forward["phoebus"]
	body := []byte(`{"replay_id":48854996843140,"players":[{"name":"Phoebus","player_key":"phoebus"},{"name":"Flash"}],` +
		`"base":{"name":"Phoebus's natural"},"other":"Flash's main base","map":"domain","file_name":"xPhoebusx vs Flash.rep",` +
		`"toon":"NeverSeenBefore","player_name":"Phoebus 🫵"}`)

	var got map[string]any
	if err := json.Unmarshal(a.rewriteJSON(body), &got); err != nil {
		t.Fatal(err)
	}
	players := got["players"].([]any)
	if name := players[0].(map[string]any)["name"]; name != fake {
		t.Errorf("name = %v, want %v", name, fake)
	}
	if key := players[0].(map[string]any)["player_key"]; key != normalizePlayerKey(fake) {
		t.Errorf("player_key = %v, want lowercased fake", key)
	}
	if name := players[1].(map[string]any)["name"]; name != "Flash" {
		t.Errorf("pro renamed to %v", name)
	}
	if base := got["base"].(map[string]any)["name"]; base != fake+"'s natural" {
		t.Errorf("base = %v", base)
	}
	if other := got["other"]; other != "Flash's "+a.forward["main"]+" base" {
		t.Errorf("other = %v", other)
	}
	if m := got["map"]; m != "domain" {
		t.Errorf("a name inside a longer word was replaced: %v", m)
	}
	if f := got["file_name"]; f != "x"+fake+"x vs Flash.rep" {
		t.Errorf("file_name = %v", f)
	}
	if toon := got["toon"]; toon == "NeverSeenBefore" {
		t.Errorf("toon not anonymised")
	}
	if pn := got["player_name"]; pn != fake+" 🫵" {
		t.Errorf("player_name = %v, want the fake with the you marker", pn)
	}
	if id := got["replay_id"].(float64); id != 48854996843140 {
		t.Errorf("replay_id changed: %v", id)
	}
}

func TestAnonymiserMapsFakeNamesBackInRequests(t *testing.T) {
	a := newTestAnonymiser(nil, "Phoebus", "tdm850")
	fake := normalizePlayerKey(a.forward["phoebus"])
	other := a.forward["tdm850"]
	r := httptest.NewRequest("GET", "/api/players/"+fake+"/last-games?player="+other+",flash", nil)
	a.rewriteRequest(r)
	if r.URL.Path != "/api/players/phoebus/last-games" {
		t.Errorf("path = %s", r.URL.Path)
	}
	if got := r.URL.Query().Get("player"); got != "tdm850,flash" {
		t.Errorf("player = %s", got)
	}
}

func TestFakeNicknamesAreStableAndUnique(t *testing.T) {
	if fakeNickname("phoebus") != fakeNickname("phoebus") {
		t.Fatal("nickname not deterministic")
	}
	names := make([]string, 0, 3000)
	for i := range 3000 {
		names = append(names, "player"+string(rune('a'+i%26))+string(rune('a'+i/26%26))+string(rune('a'+i/676)))
	}
	a := newTestAnonymiser(nil, names...)
	if len(a.reverse) != len(a.forward) {
		t.Fatalf("collisions: %d fakes for %d names", len(a.reverse), len(a.forward))
	}
}
