package dashboard

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/marianogappa/screpdb/internal/appdata"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
)

const (
	reviewGamesDefault = 300
	reviewGamesMost    = 2000
	reviewPerGame      = 3
	reviewShown        = 500
)

// playsReviewPath is the file a reviewer's verdicts on the plays ranking go to, one JSON object a line.
var playsReviewPath = func() (string, error) {
	dir, err := appdata.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "plays-review.jsonl"), nil
}

type reviewPlay struct {
	play
	Key     string `json:"key"`
	Rank    int    `json:"rank"`
	Verdict string `json:"verdict,omitempty"`
}

func reviewKey(p play) string {
	return fmt.Sprintf("%d:%s:%d:%d", p.Game.ReplayID, p.Event.Type, p.Event.Second, p.Event.Actor.PlayerID)
}

// reviewQueue is the plays of every player in the newest games of the library that have their engine data,
// ranked as the Highlight video tab ranks a player's, or, by "random", in an order that mixes every rank but
// stays the same between visits, or, by "kinds", every play of each game taking turns by kind. Each carries the verdict it was last given.
func (d *Dashboard) reviewQueue(games int, order string) []reviewPlay {
	view := d.corpusView()
	if view == nil {
		return nil
	}
	var replays []*library.Replay
	for _, r := range view.Replays() {
		if !engineReady(r) {
			continue
		}
		replays = append(replays, r)
		if len(replays) == games {
			break
		}
	}
	perGame := reviewPerGame
	if order == "kinds" {
		perGame = 0
	}
	var all []play
	for _, found := range d.scanPlays(replays) {
		all = append(all, bestOf(found, 0, perGame)...)
	}
	ranked := rankPlays(all, len(all))
	verdicts := readReviewVerdicts()
	out := make([]reviewPlay, len(ranked))
	for i, p := range ranked {
		key := reviewKey(p)
		out[i] = reviewPlay{play: p, Key: key, Rank: i + 1, Verdict: verdicts[key]}
	}
	switch order {
	case "random":
		sort.SliceStable(out, func(i, j int) bool { return keyHash(out[i].Key) < keyHash(out[j].Key) })
	case "kinds":
		out = byKind(out)
	}
	if len(out) > reviewShown {
		out = out[:reviewShown]
	}
	return out
}

func keyHash(key string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return h.Sum64()
}

// readReviewVerdicts is the last verdict given to each play, by its key.
func readReviewVerdicts() map[string]string {
	out := map[string]string{}
	path, err := playsReviewPath()
	if err != nil {
		return out
	}
	data, err := iofacade.ReadFile(path)
	if err != nil {
		return out
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64<<10), maxAutoCamNoteBytes*2)
	for scanner.Scan() {
		var note struct {
			Key     string `json:"key"`
			Verdict string `json:"verdict"`
		}
		if json.Unmarshal(scanner.Bytes(), &note) == nil && note.Key != "" {
			out[note.Key] = note.Verdict
		}
	}
	return out
}

func (d *Dashboard) handlerPlaysReview(w http.ResponseWriter, r *http.Request) {
	games := reviewGamesDefault
	if n, err := strconv.Atoi(r.URL.Query().Get("games")); err == nil && n > 0 {
		games = min(n, reviewGamesMost)
	}
	queue := d.reviewQueue(games, r.URL.Query().Get("order"))
	if queue == nil {
		queue = []reviewPlay{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"plays": queue})
}

func (d *Dashboard) handlerPlaysReviewVerdict(w http.ResponseWriter, r *http.Request) {
	appendReviewNote(w, r, playsReviewPath)
}

// byKind takes the best play of each kind in turn, so every kind comes up early whatever its weight.
func byKind(ps []reviewPlay) []reviewPlay {
	var kinds []string
	queues := map[string][]reviewPlay{}
	for _, p := range ps {
		t := p.Event.Type
		if _, ok := queues[t]; !ok {
			kinds = append(kinds, t)
		}
		queues[t] = append(queues[t], p)
	}
	out := make([]reviewPlay, 0, len(ps))
	for len(out) < len(ps) {
		for _, t := range kinds {
			if q := queues[t]; len(q) > 0 {
				out = append(out, q[0])
				queues[t] = q[1:]
			}
		}
	}
	return out
}
