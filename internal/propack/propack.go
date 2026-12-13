// Package propack embeds the precomputed profiles of progamers and other
// popular, high-level players so the dashboard can show them next to the
// user's own players without shipping their replays.
//
// Nothing here is computed at runtime: the pack is generated offline by
// scripts/pro-pack from the aurora-ID-labelled ladder corpus (see
// internal/patterns/markers/MEASUREMENT.md for the labelling procedure) with
// the very same aggregators the dashboard runs on local players, and committed
// as data/pros.json plus the Liquipedia portraits under data/photos. The app
// never queries cwal.gg or Liquipedia; it only reads this embedded snapshot.
package propack

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/marianogappa/screpdb/internal/hotkeystream"
	"github.com/marianogappa/screpdb/internal/skill"
)

//go:embed data
var dataFS embed.FS

// KeyPrefix marks a player key as a built-in profile. Pro keys live in their
// own namespace ("pro:bisu") so no local replay name can collide with them.
const KeyPrefix = "pro:"

// Key returns the player key of a pro ID.
func Key(id string) string { return KeyPrefix + strings.ToLower(strings.TrimSpace(id)) }

// IDFromKey returns the pro ID a player key names, or false when the key is a
// regular local player.
func IDFromKey(key string) (string, bool) {
	key = strings.ToLower(strings.TrimSpace(key))
	if !strings.HasPrefix(key, KeyPrefix) {
		return "", false
	}
	id := strings.TrimPrefix(key, KeyPrefix)
	return id, id != ""
}

// Metric is one aggregate baked from a pro's sampled games.
type Metric struct {
	Value float64 `json:"value"`
	Games int     `json:"games"`
}

// Toon is one Battle.net account the pro is known to play on. The dashboard
// uses these to fetch their live profile through the SC:R bridge when it is
// connected; nothing else in the app depends on them.
type Toon struct {
	Toon    string `json:"toon"`
	Gateway int    `json:"gateway"`
}

// Pro is one built-in profile.
type Pro struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	Liquipedia string  `json:"liquipedia,omitempty"`
	Country    string  `json:"country,omitempty"`
	Confidence string  `json:"confidence,omitempty"`
	AuroraIDs  []int64 `json:"aurora_ids,omitempty"`
	Toons      []Toon  `json:"toons,omitempty"`
	// Photo is the file name under data/photos, empty when Liquipedia had no
	// portrait for the player.
	Photo string `json:"photo,omitempty"`
	// Rank orders the featured strip by popularity (1 = first). It is curated
	// once from recent ASL results and carried over by the generator; zero
	// means unranked, which sorts after every ranked pro.
	Rank         int            `json:"rank,omitempty"`
	PhotoLicense string         `json:"photo_license,omitempty"`
	MainRace     string         `json:"main_race,omitempty"`
	Races        map[string]int `json:"races,omitempty"`
	GamesSampled int            `json:"games_sampled"`

	APM     *Metric                   `json:"apm,omitempty"`
	Hotkeys []*hotkeystream.Signature `json:"hotkeys,omitempty"`
	// Skill is the pro's average place on the skill tiers over their rated games, measured as the dashboard
	// measures a local player.
	Skill *Skill `json:"skill,omitempty"`
	// HotkeyOddities come from data/hotkey_oddities.json, keyed by race name.
	HotkeyOddities map[string][]HotkeyOddity `json:"-"`
	// HotkeyRates come from the same file: the pro's median hotkey tempo, keyed by race name.
	HotkeyRates map[string]hotkeystream.Rates `json:"-"`
	// ProductionStyles come from data/production_styles.json, keyed by race name.
	ProductionStyles map[string]ProductionStyle `json:"-"`
	// ShieldBattery is attached from data/shieldbattery.json at load time,
	// kept out of pros.json because scripts/sb-pros maintains it separately.
	ShieldBattery []SBAccount `json:"-"`
	// KoreanName comes from data/korean_names.json: the name Korean fans know
	// the pro by, empty when the pro has none.
	KoreanName string `json:"-"`
}

// SBAccount is one confirmed ShieldBattery account of a pro.
type SBAccount struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
}

type Skill struct {
	Games    int                        `json:"games"`
	Combined skill.Placement            `json:"combined"`
	Metrics  map[string]skill.Placement `json:"metrics"`
}

// Key returns the pro's player key.
func (p *Pro) Key() string { return Key(p.ID) }

// Pack is the embedded snapshot.
type Pack struct {
	GeneratedAt     string `json:"generated_at"`
	DetectorVersion int    `json:"detector_version"`
	Source          string `json:"source,omitempty"`
	Pros            []Pro  `json:"pros"`

	byID        map[string]*Pro
	byLabel     map[string]*Pro
	bySBUser    map[uint32]*Pro
	koreanNames map[string]string
}

var (
	loadOnce sync.Once
	loaded   *Pack
	loadErr  error
)

// Load returns the embedded pack, parsed once.
func Load() (*Pack, error) {
	loadOnce.Do(func() {
		loaded, loadErr = parse()
	})
	return loaded, loadErr
}

func parse() (*Pack, error) {
	raw, err := dataFS.ReadFile("data/pros.json")
	if err != nil {
		return nil, fmt.Errorf("propack: reading embedded pack: %w", err)
	}
	var pack Pack
	if err := json.Unmarshal(raw, &pack); err != nil {
		return nil, fmt.Errorf("propack: parsing embedded pack: %w", err)
	}
	pack.byID = make(map[string]*Pro, len(pack.Pros))
	pack.byLabel = make(map[string]*Pro, len(pack.Pros))
	for i := range pack.Pros {
		p := &pack.Pros[i]
		p.ID = strings.ToLower(strings.TrimSpace(p.ID))
		if p.ID == "" {
			return nil, fmt.Errorf("propack: entry %d has no id", i)
		}
		if _, dup := pack.byID[p.ID]; dup {
			return nil, fmt.Errorf("propack: duplicate id %q", p.ID)
		}
		pack.byID[p.ID] = p
		pack.byLabel[strings.ToLower(strings.TrimSpace(p.Label))] = p
	}
	if err := attachOddities(&pack); err != nil {
		return nil, err
	}
	if err := attachProductionStyles(&pack); err != nil {
		return nil, err
	}
	if err := pack.attachShieldBattery(); err != nil {
		return nil, err
	}
	if err := pack.attachKoreanNames(); err != nil {
		return nil, err
	}
	return &pack, nil
}

func (p *Pack) attachShieldBattery() error {
	raw, err := dataFS.ReadFile("data/shieldbattery.json")
	if err != nil {
		return fmt.Errorf("propack: reading embedded ShieldBattery accounts: %w", err)
	}
	var file struct {
		Pros map[string][]SBAccount `json:"pros"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return fmt.Errorf("propack: parsing embedded ShieldBattery accounts: %w", err)
	}
	p.bySBUser = make(map[uint32]*Pro)
	for id, accounts := range file.Pros {
		pro := p.byID[strings.ToLower(strings.TrimSpace(id))]
		if pro == nil {
			continue
		}
		pro.ShieldBattery = accounts
		for _, a := range accounts {
			p.bySBUser[a.ID] = pro
		}
	}
	return nil
}

// KoreanNamesFile is data/korean_names.json. Names are keyed by pro ID or,
// for recognised pros outside the pack, by the lowercased label scfingerprint
// reports for them.
type KoreanNamesFile struct {
	Source string            `json:"source"`
	Names  map[string]string `json:"names"`
}

func (p *Pack) attachKoreanNames() error {
	raw, err := dataFS.ReadFile("data/korean_names.json")
	if err != nil {
		return fmt.Errorf("propack: reading embedded Korean names: %w", err)
	}
	var file KoreanNamesFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return fmt.Errorf("propack: parsing embedded Korean names: %w", err)
	}
	p.koreanNames = make(map[string]string, len(file.Names))
	for key, name := range file.Names {
		p.koreanNames[strings.ToLower(strings.TrimSpace(key))] = name
	}
	for i := range p.Pros {
		p.Pros[i].KoreanName = p.koreanNames[p.Pros[i].ID]
	}
	return nil
}

// KoreanName returns the Korean name of the pro a label or ID names, or "".
// It also knows recognised pros that have no built-in profile.
func (p *Pack) KoreanName(label string) string {
	if p == nil {
		return ""
	}
	key := strings.ToLower(strings.TrimSpace(label))
	if pro := p.byLabel[key]; pro != nil && pro.KoreanName != "" {
		return pro.KoreanName
	}
	return p.koreanNames[key]
}

// ByID returns the pro with this ID, or nil.
func (p *Pack) ByID(id string) *Pro {
	if p == nil {
		return nil
	}
	return p.byID[strings.ToLower(strings.TrimSpace(id))]
}

// ByLabel returns the pro with this display label (case-insensitive), or nil.
// Labels are what the scfingerprint dataset reports on a fingerprint match.
func (p *Pack) ByLabel(label string) *Pro {
	if p == nil {
		return nil
	}
	return p.byLabel[strings.ToLower(strings.TrimSpace(label))]
}

// ProBySBUserID returns the pro who owns this ShieldBattery user id.
func (p *Pack) ProBySBUserID(id uint32) (*Pro, bool) {
	if p == nil {
		return nil, false
	}
	pro, ok := p.bySBUser[id]
	return pro, ok
}

// Photo returns the embedded portrait bytes and their MIME type.
func Photo(pro *Pro) ([]byte, string, bool) {
	if pro == nil || pro.Photo == "" || strings.ContainsAny(pro.Photo, `/\`) {
		return nil, "", false
	}
	data, err := fs.ReadFile(dataFS, path.Join("data/photos", pro.Photo))
	if err != nil || len(data) == 0 {
		return nil, "", false
	}
	mime := "image/jpeg"
	if strings.HasSuffix(strings.ToLower(pro.Photo), ".png") {
		mime = "image/png"
	}
	return data, mime, true
}
