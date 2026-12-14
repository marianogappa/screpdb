package procorpus

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/iofacade"
)

// DefaultDigestsPath keeps engine digests of research corpora outside any repo and temp dir, so every research
// session after the first reads a game's digest instead of re-running the engine (an hour per corpus sweep).
func DefaultDigestsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "screpdb-corpus", "engine_digests.bin")
}

// Digests is a get-or-run engine pass backed by the app's digest cache format, keyed by replay checksum,
// EngineVersion and game data hash: an EngineVersion bump re-runs games instead of serving stale digests.
// Other versions' records are kept, not compacted away: a branch on another EngineVersion opening the shared
// cache must not empty hours of another version's engine runs.
type Digests struct {
	cache *digestcache.Cache
	data  *engine.Data
	hash  [32]byte
}

func OpenDigests(path string, data *engine.Data) (*Digests, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := iofacade.AllowDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	var hash [32]byte
	if _, err := hex.Decode(hash[:], []byte(data.FilesHash())); err != nil {
		return nil, fmt.Errorf("game data hash: %w", err)
	}
	cache, err := digestcache.Open(path, func(k digestcache.Key) bool {
		return k.DataHash == hash
	})
	if err != nil {
		return nil, err
	}
	return &Digests{cache: cache, data: data, hash: hash}, nil
}

func (d *Digests) key(replay []byte) digestcache.Key {
	return digestcache.Key{Checksum: sha256.Sum256(replay), EngineVersion: engine.EngineVersion, DataHash: d.hash}
}

func (d *Digests) Has(replay []byte) bool { return d.cache.Has(d.key(replay)) }

func (d *Digests) Len() int { return d.cache.Len() }

// Pass returns the cached digest of replay, running and caching the engine pass on a miss. A failed pass is
// cached too, so a broken replay costs one run, not one per sweep.
func (d *Digests) Pass(replay []byte) (dg *engine.Digest, cached bool, err error) {
	k := d.key(replay)
	if e, ok, err := d.cache.Get(k); err != nil {
		return nil, false, err
	} else if ok {
		if e.Failed != "" {
			return nil, true, errors.New(e.Failed)
		}
		dg, err := engine.Decode(e.Digest)
		return dg, true, err
	}
	dg, err = engine.Pass(context.Background(), replay, d.data)
	if err != nil {
		return nil, false, errors.Join(err, d.cache.Put(k, digestcache.Entry{Failed: err.Error()}))
	}
	b, err := engine.Encode(dg)
	if err != nil {
		return nil, false, err
	}
	return dg, false, d.cache.Put(k, digestcache.Entry{Digest: b})
}

// Readable is Pass, except that a digest an older engine version cached is served when the app still reads
// that version, instead of running the pass again.
func (d *Digests) Readable(replay []byte) (dg *engine.Digest, cached bool, err error) {
	k := d.key(replay)
	if !d.cache.Has(k) {
		for v := int32(engine.EngineVersion) - 1; engine.Readable(v); v-- {
			k.EngineVersion = v
			if e, ok, err := d.cache.Get(k); err == nil && ok && e.Failed == "" {
				dg, err := engine.Decode(e.Digest)
				return dg, true, err
			}
		}
	}
	return d.Pass(replay)
}

func (d *Digests) Close() error { return d.cache.Close() }
