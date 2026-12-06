package dashboard

import (
	"bytes"
	"encoding/json"
	"hash/fnv"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/marianogappa/screpdb/internal/library"
)

// anonymiser swaps every non-pro player name in API traffic for a stable fake
// nickname, for screenshots and recordings. It works on the wire rather than in
// the views because names reach the browser through hundreds of fields; a
// rewrite at the edge cannot miss one.
type anonymiser struct {
	d *Dashboard

	mu        sync.Mutex
	snap      *library.Snapshot
	protected map[string]struct{}
	forward   map[string]string
	reverse   map[string]string
	// byPrefix finds names inside free text without trying every name at every
	// offset: candidates are looked up by their first three bytes.
	byPrefix map[string][]string
}

// Keys whose values may embed a name with no word boundary around it, like
// a replay file name.
var anonymiseSubstringKeys = map[string]bool{
	"file": true, "file_name": true, "file_path": true, "own_copy_file_name": true,
	"players_label": true, "path": true,
}

// Keys that only ever hold a player name, so their values are anonymised even
// when the name never appears in a loaded replay (Battle.net accounts, say).
var anonymiseNameKeys = map[string]bool{
	"toon": true, "toons": true, "battle_tag": true, "player_name": true,
}

// Streams must not be buffered.
var anonymiseSkipPaths = []string{"/api/custom/library/events", "/engine-snapshot"}

func (d *Dashboard) withAnonymiser(next http.Handler) http.Handler {
	if !d.anonymise {
		return next
	}
	a := &anonymiser{d: d}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		a.refresh()
		a.rewriteRequest(r)
		for _, skip := range anonymiseSkipPaths {
			if strings.Contains(r.URL.Path, skip) {
				next.ServeHTTP(w, r)
				return
			}
		}
		buf := &bufferedResponse{header: http.Header{}, status: http.StatusOK}
		next.ServeHTTP(buf, r)
		body := buf.body.Bytes()
		if strings.Contains(buf.header.Get("Content-Type"), "json") {
			body = a.rewriteJSON(body)
		}
		for k, v := range buf.header {
			w.Header()[k] = v
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(buf.status)
		_, _ = w.Write(body)
	})
}

type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedResponse) Header() http.Header         { return b.header }
func (b *bufferedResponse) WriteHeader(status int)      { b.status = status }
func (b *bufferedResponse) Write(p []byte) (int, error) { return b.body.Write(p) }

func (a *anonymiser) refresh() {
	if a.d.library == nil {
		return
	}
	snap := a.d.library.lib.Snapshot()
	a.mu.Lock()
	defer a.mu.Unlock()
	if snap == a.snap && a.forward != nil {
		return
	}
	a.snap = snap
	if a.protected == nil {
		a.protected = a.proNames()
		a.forward = map[string]string{}
		a.reverse = map[string]string{}
		a.byPrefix = map[string][]string{}
	}
	for _, r := range a.d.library.lib.View().Replays() {
		for i := range r.Players {
			a.registerLocked(r.Players[i].Name)
		}
	}
}

func (a *anonymiser) proNames() map[string]struct{} {
	out := map[string]struct{}{}
	pack := a.d.loadProPack()
	if pack == nil {
		return out
	}
	for _, pro := range pack.Pros {
		out[normalizePlayerKey(pro.Label)] = struct{}{}
		for _, toon := range pro.Toons {
			out[normalizePlayerKey(toon.Toon)] = struct{}{}
		}
	}
	return out
}

func (a *anonymiser) registerLocked(name string) (string, bool) {
	key := normalizePlayerKey(name)
	if key == "" {
		return "", false
	}
	if _, ok := a.protected[key]; ok {
		return "", false
	}
	if fake, ok := a.forward[key]; ok {
		return fake, true
	}
	fake := fakeNickname(key)
	for salt := 2; ; salt++ {
		fk := normalizePlayerKey(fake)
		_, taken := a.reverse[fk]
		_, real := a.forward[fk]
		if !taken && !real {
			break
		}
		fake = fakeNickname(key + strconv.Itoa(salt))
	}
	a.forward[key] = fake
	a.reverse[normalizePlayerKey(fake)] = key
	if len(key) >= minEmbeddedNameLen {
		prefix := key[:minEmbeddedNameLen]
		candidates := append(a.byPrefix[prefix], key)
		sort.Slice(candidates, func(i, j int) bool { return len(candidates[i]) > len(candidates[j]) })
		a.byPrefix[prefix] = candidates
	}
	return fake, true
}

func (a *anonymiser) rewriteRequest(r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	segments := strings.Split(r.URL.Path, "/")
	changed := false
	for i, seg := range segments {
		if real, ok := a.reverse[normalizePlayerKey(seg)]; ok {
			segments[i] = real
			changed = true
		}
	}
	if changed {
		r.URL.Path = strings.Join(segments, "/")
		r.URL.RawPath = ""
	}
	query := r.URL.Query()
	queryChanged := false
	for k, values := range query {
		for i, v := range values {
			parts := strings.Split(v, ",")
			for j, part := range parts {
				if real, ok := a.reverse[normalizePlayerKey(part)]; ok {
					parts[j] = real
					queryChanged = true
				}
			}
			values[i] = strings.Join(parts, ",")
		}
		query[k] = values
	}
	if queryChanged {
		r.URL.RawQuery = query.Encode()
	}
	if changed || queryChanged {
		r.RequestURI = r.URL.RequestURI()
	}
}

func (a *anonymiser) rewriteJSON(body []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return body
	}
	a.mu.Lock()
	v = a.walkLocked(v, "")
	a.mu.Unlock()
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return body
	}
	return out.Bytes()
}

func (a *anonymiser) walkLocked(v any, key string) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, child := range t {
			out[a.exactLocked(k, false)] = a.walkLocked(child, k)
		}
		return out
	case []any:
		for i, child := range t {
			t[i] = a.walkLocked(child, key)
		}
		return t
	case string:
		return a.stringLocked(t, key)
	}
	return v
}

func (a *anonymiser) stringLocked(s, key string) string {
	if base, ok := strings.CutSuffix(s, " "+youMarker); ok {
		return a.stringLocked(base, key) + " " + youMarker
	}
	if replaced := a.exactLocked(s, anonymiseNameKeys[key]); replaced != s {
		return replaced
	}
	return a.embeddedLocked(s, !anonymiseSubstringKeys[key])
}

func (a *anonymiser) exactLocked(s string, alwaysName bool) string {
	key := normalizePlayerKey(s)
	fake, ok := a.forward[key]
	if !ok && alwaysName {
		fake, ok = a.registerLocked(s)
	}
	if !ok {
		return s
	}
	if s == key {
		return normalizePlayerKey(fake)
	}
	return fake
}

const minEmbeddedNameLen = 3

// embeddedLocked replaces names inside free text such as "Flash's natural".
// With bounded set, a match must not sit inside a longer word, so a player
// called "main" leaves "domain" alone.
func (a *anonymiser) embeddedLocked(s string, bounded bool) string {
	lower := strings.ToLower(s)
	if len(lower) != len(s) || len(s) < minEmbeddedNameLen {
		return s
	}
	var out strings.Builder
	last := 0
	for i := 0; i+minEmbeddedNameLen <= len(lower); {
		name := a.matchAtLocked(lower, i, bounded)
		if name == "" {
			i++
			continue
		}
		out.WriteString(s[last:i])
		out.WriteString(a.forward[name])
		i += len(name)
		last = i
	}
	if last == 0 {
		return s
	}
	out.WriteString(s[last:])
	return out.String()
}

func (a *anonymiser) matchAtLocked(lower string, i int, bounded bool) string {
	candidates := a.byPrefix[lower[i:i+minEmbeddedNameLen]]
	if len(candidates) == 0 {
		return ""
	}
	if bounded && i > 0 {
		if prev, _ := utf8.DecodeLastRuneInString(lower[:i]); isWordRune(prev) {
			first, _ := utf8.DecodeRuneInString(lower[i:])
			if isWordRune(first) {
				return ""
			}
		}
	}
	for _, name := range candidates {
		if !strings.HasPrefix(lower[i:], name) {
			continue
		}
		end := i + len(name)
		if bounded && end < len(lower) {
			next, _ := utf8.DecodeRuneInString(lower[end:])
			lastRune, _ := utf8.DecodeLastRuneInString(name)
			if isWordRune(next) && isWordRune(lastRune) {
				continue
			}
		}
		return name
	}
	return ""
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

var (
	nickPrefixes = []string{
		"Silent", "Iron", "Frost", "Night", "Crimson", "Void", "Storm", "Shadow", "Rusty", "Lucky",
		"Feral", "Hollow", "Ember", "Static", "Cobalt", "Ashen", "Swift", "Grim", "Neon", "Dusk",
		"Brave", "Lone", "Wild", "Calm", "Sly", "Bold", "Pale", "Dark", "Quiet", "Rapid",
		"Polar", "Solar", "Lunar", "Toxic", "Mellow", "Spicy", "Sneaky", "Gloomy", "Tiny", "Mega",
	}
	nickNouns = []string{
		"Probe", "Drone", "Ghost", "Lurker", "Reaver", "Vulture", "Wraith", "Zealot", "Hydra", "Goliath",
		"Arbiter", "Corsair", "Scourge", "Medic", "Firebat", "Archon", "Defiler", "Valkyrie", "Shuttle", "Carrier",
		"Fox", "Wolf", "Raven", "Viper", "Falcon", "Badger", "Otter", "Mantis", "Hornet", "Lynx",
		"Comet", "Pebble", "Anvil", "Lantern", "Kettle", "Biscuit", "Pickle", "Noodle", "Walrus", "Moose",
	}
	nickStyles = []func(adj, noun string, n uint64) string{
		func(adj, noun string, _ uint64) string { return adj + noun },
		func(adj, noun string, n uint64) string { return adj + noun + strconv.FormatUint(n%90+10, 10) },
		func(adj, noun string, _ uint64) string { return strings.ToLower(adj + noun) },
		func(_, noun string, n uint64) string { return noun + strconv.FormatUint(n%900+100, 10) },
		func(adj, noun string, _ uint64) string { return adj + "_" + noun },
		func(adj, noun string, _ uint64) string { return "x" + adj + noun + "x" },
	}
)

func fakeNickname(seed string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed))
	n := h.Sum64()
	adj := nickPrefixes[n%uint64(len(nickPrefixes))]
	noun := nickNouns[(n/64)%uint64(len(nickNouns))]
	style := nickStyles[(n/4096)%uint64(len(nickStyles))]
	return style(adj, noun, n/262144)
}
