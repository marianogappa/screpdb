package dashboard

import (
	"reflect"
	"testing"
)

func TestFormatClockFromSeconds(t *testing.T) {
	cases := []struct {
		second int64
		want   string
	}{
		{0, "0:00"},
		{5, "0:05"},
		{59, "0:59"},
		{60, "1:00"},
		{125, "2:05"},
		{3600, "60:00"},
		{-30, "0:00"},
	}
	for _, c := range cases {
		if got := formatClockFromSeconds(c.second); got != c.want {
			t.Errorf("formatClockFromSeconds(%d) = %q, want %q", c.second, got, c.want)
		}
	}
}

func TestFormatWorkflowSliceLabel(t *testing.T) {
	cases := []struct {
		start, endExclusive int64
		want                string
	}{
		{240, 300, "4:00-4:59"},
		{300, 360, "5:00-5:59"},
		{600, 600, "10:00-10:00"},
		{600, 500, "10:00-10:00"},
	}
	for _, c := range cases {
		if got := formatWorkflowSliceLabel(c.start, c.endExclusive); got != c.want {
			t.Errorf("formatWorkflowSliceLabel(%d,%d) = %q, want %q", c.start, c.endExclusive, got, c.want)
		}
	}
}

func TestWorkflowSliceBoundaries(t *testing.T) {
	if got := workflowSliceBoundaries(100); len(got) != 0 {
		t.Fatalf("short game should yield no boundaries, got %v", got)
	}
	got := workflowSliceBoundaries(700)
	want := []int64{240, 300, 360, 420, 600}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("workflowSliceBoundaries(700) = %v, want %v", got, want)
	}
	long := workflowSliceBoundaries(5000)
	if long[len(long)-1] != 4800 {
		t.Fatalf("expected trailing 600s step to reach 4800, got %v", long)
	}
	for i := 1; i < len(long); i++ {
		if long[i] <= long[i-1] {
			t.Fatalf("boundaries not strictly increasing: %v", long)
		}
	}
}

func TestSliceStartForSecond(t *testing.T) {
	boundaries := []int64{240, 300, 360, 420, 600}
	cases := []struct {
		second int64
		want   int64
	}{
		{100, 240},
		{240, 240},
		{299, 240},
		{300, 300},
		{450, 420},
		{9999, 600},
	}
	for _, c := range cases {
		if got := sliceStartForSecond(c.second, boundaries); got != c.want {
			t.Errorf("sliceStartForSecond(%d) = %d, want %d", c.second, got, c.want)
		}
	}
	if got := sliceStartForSecond(500, nil); got != 0 {
		t.Errorf("sliceStartForSecond with no boundaries = %d, want 0", got)
	}
}

func TestOrdinalSuffix(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{1, "st"}, {2, "nd"}, {3, "rd"}, {4, "th"},
		{11, "th"}, {12, "th"}, {13, "th"},
		{21, "st"}, {22, "nd"}, {23, "rd"},
		{111, "th"}, {112, "th"}, {113, "th"}, {101, "st"},
	}
	for _, c := range cases {
		if got := ordinalSuffix(c.n); got != c.want {
			t.Errorf("ordinalSuffix(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestNullableString(t *testing.T) {
	if got := nullableString(nil); got != "" {
		t.Errorf("nullableString(nil) = %q, want empty", got)
	}
	v := "x"
	if got := nullableString(&v); got != "x" {
		t.Errorf("nullableString(&\"x\") = %q, want \"x\"", got)
	}
}

func TestBaseLabel(t *testing.T) {
	i := func(v int64) *int64 { return &v }
	s := func(v string) *string { return &v }
	cases := []struct {
		name                  string
		baseType              *string
		baseOclock, naturalOf *int64
		want                  string
	}{
		{"nil type", nil, i(3), nil, ""},
		{"starting center", s("starting"), i(0), nil, "center base"},
		{"starting oclock", s("starting"), i(9), nil, "9"},
		{"starting no oclock", s("starting"), nil, nil, "starting base"},
		{"natural of", s("natural"), i(12), i(12), "12's natural"},
		{"natural near", s("natural"), i(6), i(12), "12's natural near 6"},
		{"natural center of center", s("natural"), i(0), i(0), "center base"},
		{"natural center of known", s("natural"), i(0), i(12), "12's natural (center base)"},
		{"expansion near", s("mineral only"), i(3), nil, "an expansion near 3"},
		{"expansion center", s("mineral only"), i(0), nil, "center base"},
		{"expansion no oclock", s("mineral only"), nil, nil, "expansion"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := baseLabel(c.baseType, c.baseOclock, c.naturalOf); got != c.want {
				t.Fatalf("baseLabel = %q, want %q", got, c.want)
			}
		})
	}
}

func TestParseAttackRelativeLocation(t *testing.T) {
	loc, x, y, ok := parseAttackRelativeLocation(`{"loc":"near 3 o'clock","x":12.5,"y":7}`)
	if !ok || loc != "near 3 o'clock" || x != 12.5 || y != 7 {
		t.Fatalf("unexpected parse: loc=%q x=%v y=%v ok=%v", loc, x, y, ok)
	}
	for _, raw := range []string{"", "   ", "not json", `{"loc":""}`, `{"x":1}`} {
		if _, _, _, ok := parseAttackRelativeLocation(raw); ok {
			t.Errorf("expected ok=false for %q", raw)
		}
	}
}

func TestParseAttackUnitTypes(t *testing.T) {
	if got := parseAttackUnitTypes(nil); got != nil {
		t.Errorf("nil input should yield nil, got %v", got)
	}
	raw := `["Marine"," Marine ","Firebat",""]`
	got := parseAttackUnitTypes(&raw)
	want := []string{"Marine", "Firebat"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseAttackUnitTypes dedup/trim = %v, want %v", got, want)
	}
	empty := `[]`
	if got := parseAttackUnitTypes(&empty); got != nil {
		t.Errorf("empty array should yield nil, got %v", got)
	}
	bad := `{`
	if got := parseAttackUnitTypes(&bad); got != nil {
		t.Errorf("invalid json should yield nil, got %v", got)
	}
}

func TestParseAttackCastCounts(t *testing.T) {
	if got := parseAttackCastCounts(nil); got != nil {
		t.Errorf("nil input should yield nil, got %v", got)
	}
	raw := `{"Psionic Storm":3,"Lockdown":1}`
	got := parseAttackCastCounts(&raw)
	if got["Psionic Storm"] != 3 || got["Lockdown"] != 1 {
		t.Fatalf("parseAttackCastCounts = %v", got)
	}
	empty := `{}`
	if got := parseAttackCastCounts(&empty); got != nil {
		t.Errorf("empty object should yield nil, got %v", got)
	}
}

func TestBuildWorkflowPatternValue(t *testing.T) {
	pv := buildWorkflowPatternValue("bo_9_pool", "", 150, `{"pool":9}`)
	if pv.EventType != "bo_9_pool" || pv.DetectedSecond != 150 {
		t.Fatalf("unexpected pattern value: %+v", pv)
	}
	if string(pv.Payload) != `{"pool":9}` {
		t.Fatalf("expected payload preserved, got %q", string(pv.Payload))
	}

	bare := buildWorkflowPatternValue("k", "", 10, "true")
	if bare.Payload != nil {
		t.Fatalf(`"true" payload should be dropped, got %q`, string(bare.Payload))
	}
	empty := buildWorkflowPatternValue("k", "", 10, "")
	if empty.Payload != nil {
		t.Fatalf("empty payload should be dropped, got %q", string(empty.Payload))
	}
}

func TestMatchupConfidenceForGames(t *testing.T) {
	cases := []struct {
		games int64
		want  string
	}{
		{0, "low"}, {4, "low"}, {5, "medium"}, {14, "medium"}, {15, "high"}, {100, "high"},
	}
	for _, c := range cases {
		if got := matchupConfidenceForGames(c.games); got != c.want {
			t.Errorf("matchupConfidenceForGames(%d) = %q, want %q", c.games, got, c.want)
		}
	}
}

func TestNormalizeUnitName(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Siege Tank (Tank Mode)", "siegetanktankmode"},
		{"  Marine  ", "marine"},
		{"", ""},
		{"Zerg Zergling", "zergzergling"},
	}
	for _, c := range cases {
		if got := normalizeUnitName(c.in); got != c.want {
			t.Errorf("normalizeUnitName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseCommandUnitNames(t *testing.T) {
	one := "Marine"
	list := `["Marine","Firebat"," Marine "]`
	got := parseCommandUnitNames(&one, &list)
	want := []string{"Marine", "Firebat"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseCommandUnitNames = %v, want %v (dedup by normalized name)", got, want)
	}
}

func TestSplitSequence(t *testing.T) {
	if got := splitSequence(""); len(got) != 0 {
		t.Fatalf("empty sequence should yield empty slice, got %v", got)
	}
	got := splitSequence("Gateway -> Cybernetics Core -> Gateway")
	want := []string{"Gateway", "Cybernetics Core", "Gateway"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitSequence = %v, want %v", got, want)
	}
}

func TestBestSequence(t *testing.T) {
	if got := bestSequence(map[string]int64{}); got != "" {
		t.Fatalf("empty map should yield empty, got %q", got)
	}
	got := bestSequence(map[string]int64{"a": 3, "b": 3, "c": 1})
	if got != "a" {
		t.Fatalf("ties broken lexicographically, want a, got %q", got)
	}
	if got := bestSequence(map[string]int64{"z": 5, "a": 1}); got != "z" {
		t.Fatalf("highest count should win, want z, got %q", got)
	}
}

func TestSummarizeChatTokens(t *testing.T) {
	got := summarizeChatTokens("gg wp the Zerg is strong gg")
	want := []string{"gg", "zerg", "strong", "gg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("summarizeChatTokens = %v, want %v (stopwords + <3 dropped, gg kept)", got, want)
	}
}

func TestSummarizeChatCounts(t *testing.T) {
	counts := map[string]int64{"zerg": 5, "rush": 5, "gg": 10, "zero": 0}
	got := summarizeChatCounts(counts, 2)
	if len(got) != 2 {
		t.Fatalf("expected cap of 2, got %d: %v", len(got), got)
	}
	if got[0].Term != "gg" || got[0].Count != 10 {
		t.Fatalf("expected gg first, got %+v", got[0])
	}
	if got[1].Term != "rush" {
		t.Fatalf("tie should sort by term asc, got %+v", got[1])
	}
}

func TestSummarizeChatExamples(t *testing.T) {
	if got := summarizeChatExamples(nil, 5); len(got) != 0 {
		t.Fatalf("nil should yield empty slice, got %v", got)
	}
	long := ""
	for i := 0; i < 200; i++ {
		long += "x"
	}
	got := summarizeChatExamples([]string{"  hi   there  ", "", long}, 5)
	if got[0] != "hi there" {
		t.Fatalf("expected whitespace collapse, got %q", got[0])
	}
	if len(got[1]) != 160 || got[1][157:] != "..." {
		t.Fatalf("expected truncation to 160 with ellipsis, got len=%d", len(got[1]))
	}
}

func TestFormatWorkflowPlayersLabelFromList(t *testing.T) {
	if got := formatWorkflowPlayersLabelFromList(nil); got != "" {
		t.Fatalf("empty players should yield empty label, got %q", got)
	}
	oneTeam := []workflowGameListPlayer{
		{Name: "A", Team: 1},
		{Name: "B", Team: 1},
	}
	if got := formatWorkflowPlayersLabelFromList(oneTeam); got != "A, B" {
		t.Fatalf("single team = %q, want \"A, B\"", got)
	}
	twoTeams := []workflowGameListPlayer{
		{Name: "A", Team: 1},
		{Name: "B", Team: 2},
	}
	if got := formatWorkflowPlayersLabelFromList(twoTeams); got != "A vs B" {
		t.Fatalf("1v1 = %q, want \"A vs B\"", got)
	}
	teamGame := []workflowGameListPlayer{
		{Name: "A", Team: 1},
		{Name: "B", Team: 1},
		{Name: "C", Team: 2},
		{Name: "D", Team: 2},
	}
	if got := formatWorkflowPlayersLabelFromList(teamGame); got != "A, B vs C, D" {
		t.Fatalf("2v2 = %q, want \"A, B vs C, D\"", got)
	}
}

func TestParseCSVQueryValues(t *testing.T) {
	got := parseCSVQueryValues([]string{"a,B", "b", " c ,a"}, true)
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseCSVQueryValues lower+dedup = %v, want %v", got, want)
	}
	got = parseCSVQueryValues([]string{"Foo,Bar"}, false)
	want = []string{"Foo", "Bar"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseCSVQueryValues preserve-case = %v, want %v", got, want)
	}
	if got := parseCSVQueryValues(nil, true); len(got) != 0 {
		t.Fatalf("nil should yield empty, got %v", got)
	}
}

func TestNormalizePlayerKey(t *testing.T) {
	if got := normalizePlayerKey("  BiSu  "); got != "bisu" {
		t.Errorf("normalizePlayerKey = %q, want bisu", got)
	}
}

func TestSamePath(t *testing.T) {
	if !samePath("/a/b/../b/c", "/a/b/c") {
		t.Error("cleaned equivalent paths should match")
	}
	if samePath("/a/b", "/a/c") {
		t.Error("different paths should not match")
	}
	if !samePath("  /x  ", "/x") {
		t.Error("whitespace should be trimmed before comparison")
	}
}

func TestResolveWorkflowMapVisual(t *testing.T) {
	d := &Dashboard{}
	if v := d.resolveWorkflowMapVisual(1, "", "/path.rep", "ck"); v.Available || v.ResolutionNote == "" {
		t.Fatalf("empty map name should be unavailable with note, got %+v", v)
	}
	if v := d.resolveWorkflowMapVisual(0, "Fighting Spirit", "/path.rep", "ck"); v.Available {
		t.Fatalf("missing replay id should be unavailable, got %+v", v)
	}
	if v := d.resolveWorkflowMapVisual(5, "Fighting Spirit", "", "ck"); v.Available {
		t.Fatalf("missing file path should be unavailable, got %+v", v)
	}
	v := d.resolveWorkflowMapVisual(5, "Fighting Spirit", "/path.rep", "abc")
	if !v.Available || v.URL == "" || v.MatchedImage != "rendered" {
		t.Fatalf("expected available rendered visual, got %+v", v)
	}
	if v.URL != v.ThumbnailURL {
		t.Fatalf("url and thumbnail should match, got %q vs %q", v.URL, v.ThumbnailURL)
	}
}

func TestLegacyGlobalReplayFilterGameTypeValue(t *testing.T) {
	single := globalReplayFilterConfig{GameTypes: []string{globalReplayFilterGameTypeMelee}}
	if got := legacyGlobalReplayFilterGameTypeValue(single); got != globalReplayFilterGameTypeMelee {
		t.Errorf("single game type = %q, want melee", got)
	}
	multi := globalReplayFilterConfig{GameTypes: []string{globalReplayFilterGameTypeMelee, globalReplayFilterGameTypeOneOnOne}}
	if got := legacyGlobalReplayFilterGameTypeValue(multi); got != "all" {
		t.Errorf("multi game type = %q, want all", got)
	}
	if got := legacyGlobalReplayFilterGameTypeValue(globalReplayFilterConfig{}); got != "all" {
		t.Errorf("empty = %q, want all", got)
	}
}

func TestNormalizeGlobalReplayFilterConfigRejectsInvalid(t *testing.T) {
	if _, err := normalizeGlobalReplayFilterConfig(globalReplayFilterConfig{GameTypes: []string{"bogus"}}); err == nil {
		t.Error("invalid game type should error")
	}
	if _, err := normalizeGlobalReplayFilterConfig(globalReplayFilterConfig{MapKinds: []string{"lava"}}); err == nil {
		t.Error("invalid map kind should error")
	}
	got, err := normalizeGlobalReplayFilterConfig(globalReplayFilterConfig{
		GameTypes: []string{"MELEE", " melee ", "one_on_one"},
	})
	if err != nil {
		t.Fatalf("valid config errored: %v", err)
	}
	if !reflect.DeepEqual(got.GameTypes, []string{"melee", "one_on_one"}) {
		t.Fatalf("expected dedup+lower+sort, got %v", got.GameTypes)
	}
}

func TestUnmarshalStringSlice(t *testing.T) {
	if got, err := unmarshalStringSlice(""); err != nil || len(got) != 0 {
		t.Fatalf("empty = %v err=%v", got, err)
	}
	if got, err := unmarshalStringSlice("null"); err != nil || len(got) != 0 {
		t.Fatalf("null should yield empty slice, got %v err=%v", got, err)
	}
	got, err := unmarshalStringSlice(`["a","b"]`)
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("unmarshal = %v err=%v", got, err)
	}
	if _, err := unmarshalStringSlice("not json"); err == nil {
		t.Error("invalid json should error")
	}
}
