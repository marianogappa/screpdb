package enginepass

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/engine/digestcache"
	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestDigestsOfGamesThatLeftTheLibraryAreDropped(t *testing.T) {
	sum := func(n byte) [32]byte { return [32]byte{n} }
	const starred = 9
	for _, tc := range []struct {
		name    string
		library []byte
		kept    []byte
	}{
		{"the library's and the starred stay", []byte{1, 2, 3}, []byte{1, 2, 3, starred}},
		{"a few games still without one", []byte{1, 2, 20}, []byte{1, 2, starred}},
		{"another folder", []byte{1, 20, 21}, []byte{1, 2, 3, 4, 5, starred}},
		{"an empty folder", nil, []byte{1, 2, 3, 4, 5, starred}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache, err := digestcache.Open(filepath.Join(t.TempDir(), "digests.bin"), func(digestcache.Key) bool { return true })
			if err != nil {
				t.Fatal(err)
			}
			defer cache.Close()
			r := New(Options{Logf: t.Logf, Keep: func(c [32]byte) bool { return c == sum(starred) }})
			r.cache = cache
			for _, n := range []byte{1, 2, 3, 4, 5, starred} {
				if err := cache.Put(r.key(sum(n)), digestcache.Entry{Digest: []byte{n}}); err != nil {
					t.Fatal(err)
				}
			}
			var records []*library.Replay
			for _, n := range tc.library {
				records = append(records, librarytest.Replay(librarytest.WithPath(string('a'+rune(n))+".rep", time.Now()), librarytest.WithRawChecksum(sum(n))))
			}
			r.pruneDigests(records)
			for _, n := range tc.kept {
				if !r.hasDigest(sum(n)) {
					t.Errorf("digest %d is gone", n)
				}
			}
			if cache.Len() != len(tc.kept) {
				t.Errorf("%d digests left, want %d", cache.Len(), len(tc.kept))
			}
		})
	}
}
