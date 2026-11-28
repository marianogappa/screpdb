// Command team-corpus sorts team and money replays (2v2, 3v3, 2v2v2v2 Big Game Hunters, money or not) from
// replay folders into ~/screpdb-corpus/team/<bucket>/ and runs the engine over them into the shared research
// digest cache, so team-game analyses read digests instead of re-running the engine. Reruns resume.
//
//	go run ./scripts/team-corpus -src "$HOME/Library/Application Support/Blizzard/StarCraft/Maps/Replays" \
//	  -bwdata "$HOME/Library/Application Support/screpdb/bwdata"
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/parser"
	"github.com/marianogappa/screpdb/scripts/procorpus"
)

type row struct {
	Bucket     string `json:"bucket"`
	File       string `json:"file"`
	Source     string `json:"source"`
	SHA256     string `json:"sha256"`
	Map        string `json:"map"`
	MapKind    string `json:"map_kind"`
	TeamFormat string `json:"team_format"`
	Matchup    string `json:"matchup"`
	GameSource string `json:"game_source"`
	Duration   int    `json:"duration"`
	Humans     int    `json:"humans"`
}

func main() {
	src := flag.String("src", "", "replay folders to scan, comma separated")
	out := flag.String("out", filepath.Join(filepath.Dir(procorpus.DefaultDigestsPath()), "team"), "corpus dir")
	bwdata := flag.String("bwdata", "", "extracted StarCraft data dir (empty: sort only, no engine pass)")
	digestsPath := flag.String("digests", procorpus.DefaultDigestsPath(), "engine digest cache")
	minDuration := flag.Int("min-duration", 300, "minimum game duration in seconds")
	workers := flag.Int("workers", max(1, runtime.NumCPU()-1), "parallel games")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, d := range append(strings.Split(*src, ","), *out) {
		if err := iofacade.AllowDir(d); err != nil {
			log.Fatal(err)
		}
	}
	manifestPath := filepath.Join(*out, "replays.jsonl")
	known := readManifest(manifestPath)

	var files []string
	for _, d := range strings.Split(*src, ",") {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.EqualFold(filepath.Ext(p), ".rep") {
				files = append(files, p)
			}
			return nil
		})
	}
	log.Printf("scanning %d replays, %d already in corpus", len(files), len(known))

	var mu sync.Mutex
	manifest, err := os.OpenFile(manifestPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(manifest)
	counts := map[string]int{}
	parallel(files, *workers, func(p string) {
		b, err := os.ReadFile(p)
		if err != nil {
			return
		}
		sum := sha256.Sum256(b)
		h := hex.EncodeToString(sum[:])
		mu.Lock()
		dup := known[h]
		known[h] = true
		mu.Unlock()
		if dup {
			return
		}
		r, ok := classify(p, *minDuration)
		if !ok {
			return
		}
		r.SHA256, r.Source = h, p
		r.File = filepath.Join(r.Bucket, h[:16]+".rep")
		if err := os.MkdirAll(filepath.Join(*out, r.Bucket), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(*out, r.File), b, 0o644); err != nil {
			log.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		counts[r.Bucket]++
		if err := enc.Encode(r); err != nil {
			log.Fatal(err)
		}
	})
	manifest.Close()
	log.Printf("new games per bucket: %v", counts)

	if *bwdata == "" {
		return
	}
	warm(manifestPath, *out, *bwdata, *digestsPath, *workers)
}

func classify(path string, minDuration int) (row, bool) {
	data, err := parser.ParseReplay(path, parser.CreateReplayFromFileInfo(path, filepath.Base(path), 0, ""))
	if err != nil || data.Replay.DurationSeconds < minDuration {
		return row{}, false
	}
	humans, computers := 0, 0
	for _, p := range data.Players {
		switch {
		case p.IsObserver:
		case p.Type == "Computer":
			computers++
		default:
			humans++
		}
	}
	rp := data.Replay
	if computers > 0 || rp.MapKind == "UseMapSettings" {
		return row{}, false
	}
	r := row{Map: rp.MapName, MapKind: rp.MapKind, TeamFormat: rp.TeamFormat, Matchup: rp.Matchup, GameSource: rp.GameSource, Duration: rp.DurationSeconds, Humans: humans}
	money := rp.MapKind == "Money"
	switch {
	case rp.TeamFormat == "2v2v2v2" && strings.Contains(strings.ToLower(rp.MapName), "big game hunters"):
		r.Bucket = "bgh_2v2v2v2"
	case rp.TeamFormat == "2v2" && humans == 4:
		r.Bucket = bucket("2v2", money)
	case rp.TeamFormat == "3v3" && humans == 6:
		r.Bucket = bucket("3v3", money)
	default:
		return row{}, false
	}
	return r, true
}

func bucket(format string, money bool) string {
	if money {
		return format + "_money"
	}
	return format
}

func readManifest(path string) map[string]bool {
	known := map[string]bool{}
	for _, r := range manifestRows(path) {
		known[r.SHA256] = true
	}
	return known
}

func manifestRows(path string) []row {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var rows []row
	for _, line := range strings.Split(string(b), "\n") {
		var r row
		if json.Unmarshal([]byte(line), &r) == nil && r.SHA256 != "" {
			rows = append(rows, r)
		}
	}
	return rows
}

func warm(manifestPath, out, bwdata, digestsPath string, workers int) {
	data, err := engine.LoadData(bwdata)
	if err != nil {
		log.Fatalf("game data: %v", err)
	}
	digests, err := procorpus.OpenDigests(digestsPath, data)
	if err != nil {
		log.Fatalf("digests: %v", err)
	}
	defer digests.Close()
	rows := manifestRows(manifestPath)
	sort.Slice(rows, func(i, j int) bool { return rows[i].File < rows[j].File })
	paths := make([]string, len(rows))
	for i, r := range rows {
		paths[i] = filepath.Join(out, r.File)
	}
	var hits, failed, n atomic.Int64
	parallel(paths, workers, func(p string) {
		b, err := os.ReadFile(p)
		if err != nil {
			failed.Add(1)
			return
		}
		_, cached, err := digests.Pass(b)
		switch {
		case cached:
			hits.Add(1)
		case err != nil:
			failed.Add(1)
			log.Printf("%s: %v", p, err)
		}
		if k := n.Add(1); k%100 == 0 {
			log.Printf("engine %d/%d (cached %d, failed %d)", k, len(paths), hits.Load(), failed.Load())
		}
	})
	log.Printf("engine done: %d games, %d already cached, %d failed, %d digests in cache", len(paths), hits.Load(), failed.Load(), digests.Len())
}

func parallel(items []string, workers int, f func(string)) {
	ch := make(chan string)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				f(it)
			}
		}()
	}
	for _, it := range items {
		ch <- it
	}
	close(ch)
	wg.Wait()
}

