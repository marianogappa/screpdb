package propack

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/marianogappa/screpdb/internal/patterns/core"
)

func TestLoadPack(t *testing.T) {
	pack, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if pack.DetectorVersion != core.DetectorVersion {
		t.Fatalf("pack was generated at DetectorVersion %d but the code is at %d: regenerate it with scripts/pro-pack so built-in profiles stay comparable with local players", pack.DetectorVersion, core.DetectorVersion)
	}
	for _, pro := range pack.Pros {
		if pro.Label == "" {
			t.Errorf("%s: empty label", pro.ID)
		}
		if pro.GamesSampled <= 0 {
			t.Errorf("%s: no sampled games", pro.ID)
		}
		if pro.Photo != "" {
			if _, _, ok := Photo(&pro); !ok {
				t.Errorf("%s: photo %q is referenced but not embedded", pro.ID, pro.Photo)
			}
		}
		if got := pack.ByID(pro.ID); got == nil || got.ID != pro.ID {
			t.Errorf("%s: ByID lookup failed", pro.ID)
		}
		if got := pack.ByLabel(pro.Label); got == nil {
			t.Errorf("%s: ByLabel(%q) lookup failed", pro.ID, pro.Label)
		}
		if got := pack.ByID(pro.ID); got.Key() != KeyPrefix+pro.ID {
			t.Errorf("%s: key %q", pro.ID, got.Key())
		}
	}
}

func TestKeyRoundTrip(t *testing.T) {
	id, ok := IDFromKey(Key("Bisu"))
	if !ok || id != "bisu" {
		t.Fatalf("IDFromKey(Key(Bisu)) = %q, %v", id, ok)
	}
	if _, ok := IDFromKey("bisu"); ok {
		t.Fatal("plain key must not be a pro key")
	}
	if _, ok := IDFromKey("pro:"); ok {
		t.Fatal("empty id must not be a pro key")
	}
}

func TestShieldBatteryAccounts(t *testing.T) {
	pack, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	raw, err := dataFS.ReadFile("data/shieldbattery.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Pros map[string][]SBAccount `json:"pros"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Pros) == 0 {
		t.Fatal("no ShieldBattery accounts embedded")
	}
	owner := map[uint32]string{}
	for id, accounts := range file.Pros {
		pro := pack.ByID(id)
		if pro == nil {
			t.Errorf("shieldbattery.json lists unknown pro %q", id)
			continue
		}
		if len(pro.ShieldBattery) != len(accounts) {
			t.Errorf("%s: %d accounts attached, want %d", id, len(pro.ShieldBattery), len(accounts))
		}
		for _, a := range accounts {
			if prev, dup := owner[a.ID]; dup {
				t.Errorf("ShieldBattery user %d listed for both %s and %s", a.ID, prev, id)
			}
			owner[a.ID] = id
			if got, ok := pack.ProBySBUserID(a.ID); !ok || got.ID != id {
				t.Errorf("ProBySBUserID(%d) = %v, %v; want %s", a.ID, got, ok, id)
			}
		}
	}

	bishop, ok := pack.ProBySBUserID(17185)
	if !ok || bishop.ID != "bishop" {
		t.Fatalf("ProBySBUserID(17185) = %v, %v; want bishop", bishop, ok)
	}
	if len(bishop.ShieldBattery) != 1 || bishop.ShieldBattery[0].Name != "K_BishOp" {
		t.Fatalf("bishop accounts = %+v", bishop.ShieldBattery)
	}
	if _, ok := pack.ProBySBUserID(0); ok {
		t.Fatal("user 0 must not resolve")
	}
	var nilPack *Pack
	if _, ok := nilPack.ProBySBUserID(17185); ok {
		t.Fatal("nil pack must not resolve")
	}
}

func TestHotkeyOdditiesAttach(t *testing.T) {
	pack, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	found := 0
	for _, pro := range pack.Pros {
		for race, oddities := range pro.HotkeyOddities {
			if pro.Races[race] == 0 {
				t.Errorf("%s: oddities for %s, a race the pack never sampled", pro.ID, race)
			}
			found += len(oddities)
		}
	}
	if found == 0 {
		t.Fatal("no hotkey oddities attached; is data/hotkey_oddities.json embedded?")
	}
	if pack.ByID("rich").OdditiesFor("protoss") == nil {
		t.Error("rich: expected Protoss oddities")
	}
}

// Every habit line of a race says "of N built-in players"; they must all count the same players.
func TestHotkeyOdditiesShareOnePoolPerRace(t *testing.T) {
	pack, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	populations := map[string]map[int][]string{}
	for _, pro := range pack.Pros {
		for race, oddities := range pro.HotkeyOddities {
			for _, o := range oddities {
				if populations[race] == nil {
					populations[race] = map[int][]string{}
				}
				populations[race][o.Population] = append(populations[race][o.Population], pro.ID+" "+o.Kind)
			}
		}
	}
	for race, byPopulation := range populations {
		if len(byPopulation) > 1 {
			t.Errorf("%s habit lines count different players: %v", race, byPopulation)
		}
	}
}

func TestKoreanNames(t *testing.T) {
	pack, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	hangul := regexp.MustCompile(`^[\x{AC00}-\x{D7A3}]{2,5}$`)
	for key, name := range pack.koreanNames {
		if key != strings.ToLower(key) {
			t.Errorf("korean_names.json key %q must be lowercase", key)
		}
		if !hangul.MatchString(name) {
			t.Errorf("%s: %q is not a plain Hangul name", key, name)
		}
	}
	// Liquipedia's Sky page gives only 하늘, which is the handle translated, not a name.
	noKoreanName := map[string]bool{"sky": true}
	for _, pro := range pack.Pros {
		if pro.Country == "KR" && pro.Liquipedia != "" && !noKoreanName[pro.ID] && pro.KoreanName == "" {
			t.Errorf("%s: Korean pro with a Liquipedia page has no Korean name", pro.ID)
		}
	}
	if got := pack.KoreanName("Bisu"); got != "김택용" {
		t.Errorf("KoreanName(Bisu) = %q", got)
	}
	if got := pack.KoreanName("FlaSh"); got != "이영호" {
		t.Errorf("KoreanName(FlaSh) = %q, want the name of a recognised pro outside the pack", got)
	}
	if got := pack.KoreanName("Artosis"); got != "" {
		t.Errorf("KoreanName(Artosis) = %q, want none", got)
	}
}
