// Command sb-team-harvest downloads ShieldBattery team games (every game with four or more human players) from
// the public anonymous API, seeding from the 2v2 and fastest ladders and widening through co-players of the
// team games it finds. Output feeds scripts/team-corpus. Reruns resume: finished users and downloaded
// replays are skipped.
//
//	go run ./scripts/sb-team-harvest -out ~/screpdb-corpus/sb-raw -max-users 2000
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const api = "https://shieldbattery.net/api/1"

type history struct {
	Games []struct {
		ID     string `json:"id"`
		MapID  string `json:"mapId"`
		Config struct {
			GameSource string `json:"gameSource"`
			GameType   string `json:"gameType"`
			Teams      [][]struct {
				ID         int  `json:"id"`
				IsComputer bool `json:"isComputer"`
			} `json:"teams"`
		} `json:"config"`
		GameLength int `json:"gameLength"`
	} `json:"games"`
	Maps []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"maps"`
	Replays []struct {
		GameID string `json:"gameId"`
		URL    string `json:"url"`
	} `json:"replays"`
	HasMoreGames bool `json:"hasMoreGames"`
}

type gameRow struct {
	GameID     string `json:"game_id"`
	Map        string `json:"map"`
	GameSource string `json:"game_source"`
	GameType   string `json:"game_type"`
	Format     string `json:"format"`
	Humans     int    `json:"humans"`
	LengthMS   int    `json:"length_ms"`
	File       string `json:"file"`
}

var (
	client  = &http.Client{Timeout: 60 * time.Second}
	lastAPI time.Time
	apiGap  = 1600 * time.Millisecond
)

func main() {
	out := flag.String("out", filepath.Join(os.Getenv("HOME"), "screpdb-corpus", "sb-raw"), "output dir")
	maxUsers := flag.Int("max-users", 1500, "stop after crawling this many users")
	maxPages := flag.Int("max-pages", 10, "match-history pages (40 games each) per user")
	flag.Parse()

	must(os.MkdirAll(filepath.Join(*out, "replays"), 0o755))
	done := readLines(filepath.Join(*out, "users_done.txt"))
	games := map[string]bool{}
	for _, l := range readLines(filepath.Join(*out, "games.jsonl")) {
		var g gameRow
		if json.Unmarshal([]byte(l), &g) == nil {
			games[g.GameID] = true
		}
	}
	doneSet := map[int]bool{}
	for _, l := range done {
		id, _ := strconv.Atoi(l)
		doneSet[id] = true
	}

	queue := seeds()
	queued := map[int]bool{}
	for _, u := range queue {
		queued[u] = true
	}
	gamesF := appendFile(filepath.Join(*out, "games.jsonl"))
	doneF := appendFile(filepath.Join(*out, "users_done.txt"))
	enc := json.NewEncoder(gamesF)
	crawled := 0
	for len(queue) > 0 && crawled < *maxUsers {
		u := queue[0]
		queue = queue[1:]
		if doneSet[u] {
			continue
		}
		crawled++
		kept := 0
		for page := 0; page < *maxPages; page++ {
			var h history
			if err := getJSON(fmt.Sprintf("%s/users/%d/match-history?offset=%d", api, u, page*40), &h); err != nil {
				log.Printf("user %d: %v", u, err)
				break
			}
			maps := map[string]string{}
			for _, m := range h.Maps {
				maps[m.ID] = m.Name
			}
			urls := map[string]string{}
			for _, r := range h.Replays {
				urls[r.GameID] = r.URL
			}
			for _, g := range h.Games {
				humans, sizes := 0, []string{}
				for _, t := range g.Config.Teams {
					sizes = append(sizes, strconv.Itoa(len(t)))
					for _, p := range t {
						if !p.IsComputer {
							humans++
							if !queued[p.ID] {
								queued[p.ID] = true
								queue = append(queue, p.ID)
							}
						}
					}
				}
				if humans < 4 || games[g.ID] || urls[g.ID] == "" {
					continue
				}
				file := filepath.Join("replays", g.ID+".rep")
				if err := download(urls[g.ID], filepath.Join(*out, file)); err != nil {
					log.Printf("game %s: %v", g.ID, err)
					continue
				}
				games[g.ID] = true
				kept++
				must(enc.Encode(gameRow{GameID: g.ID, Map: maps[g.MapID], GameSource: g.Config.GameSource, GameType: g.Config.GameType,
					Format: strings.Join(sizes, "v"), Humans: humans, LengthMS: g.GameLength, File: file}))
			}
			if !h.HasMoreGames {
				break
			}
		}
		fmt.Fprintln(doneF, u)
		doneSet[u] = true
		log.Printf("user %d: +%d team games (crawled %d, queue %d, total games %d)", u, kept, crawled, len(queue), len(games))
	}
}

func seeds() []int {
	var out []int
	for _, mode := range []string{"2v2", "1v1fastest", "1v1"} {
		var l struct {
			Players []struct {
				UserID        int `json:"userId"`
				LifetimeGames int `json:"lifetimeGames"`
			} `json:"players"`
		}
		if err := getJSON(api+"/ladder/"+mode, &l); err != nil {
			log.Fatalf("ladder %s: %v", mode, err)
		}
		sort.SliceStable(l.Players, func(i, j int) bool { return l.Players[i].LifetimeGames > l.Players[j].LifetimeGames })
		for _, p := range l.Players {
			out = append(out, p.UserID)
		}
	}
	return out
}

func getJSON(url string, v any) error {
	for attempt := 0; ; attempt++ {
		if wait := apiGap - time.Since(lastAPI); wait > 0 {
			time.Sleep(wait)
		}
		lastAPI = time.Now()
		resp, err := get(url)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return json.NewDecoder(resp.Body).Decode(v)
			}
			err = fmt.Errorf("status %d", resp.StatusCode)
			if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
				return err
			}
		}
		if attempt == 5 {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 30 * time.Second)
	}
}

func download(url, path string) error {
	resp, err := get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return errors.New("empty replay")
	}
	time.Sleep(300 * time.Millisecond)
	return os.WriteFile(path, b, 0o644)
}

func get(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/130 Safari/537.36")
	return client.Do(req)
}

func readLines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		out = append(out, s.Text())
	}
	return out
}

func appendFile(path string) *os.File {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	return f
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
