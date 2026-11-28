package library_test

import (
	"testing"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

// TestMemoRetriesAfterAPanickingBuild pins that a build which panics does not
// poison the key. Marking it built would hand every later caller a nil
// aggregate for the life of the view, turning one crash into silently wrong
// numbers on every subsequent request.
func TestMemoRetriesAfterAPanickingBuild(t *testing.T) {
	lib := library.New(library.Options{CoalesceRecords: 1})
	defer lib.Close()
	lib.Reset(1)
	lib.Add(1, librarytest.Replay(librarytest.WithPlayer("a"), librarytest.WithPlayer("b")))
	lib.Flush()

	v := lib.View()

	calls := 0
	build := func() any {
		calls++
		if calls == 1 {
			panic("aggregate blew up")
		}
		return "second try"
	}

	func() {
		defer func() {
			if rec := recover(); rec == nil {
				t.Fatal("the panic should reach the caller that triggered the build")
			}
		}()
		v.Memo("k", build)
	}()

	if got := v.Memo("k", build); got != "second try" {
		t.Fatalf("memo did not retry after a panicking build: got %v", got)
	}
	if got := v.Memo("k", build); got != "second try" {
		t.Fatalf("memo did not cache the successful build: got %v", got)
	}
	if calls != 2 {
		t.Fatalf("expected exactly one retry, got %d builds", calls)
	}
}

// TestSnapshotViewCacheIsBounded pins the eviction bound. A view retains a
// filtered replay slice and every aggregate memoised on top of it, so caching
// one per filter the user has ever tried would grow without bound for as long
// as the corpus sits still.
func TestSnapshotViewCacheIsBounded(t *testing.T) {
	lib := library.New(library.Options{CoalesceRecords: 1})
	defer lib.Close()
	lib.Reset(1)
	lib.Add(1, librarytest.Replay(librarytest.WithPlayer("a"), librarytest.WithPlayer("b")))
	lib.Flush()

	snap := lib.Snapshot()
	configs := []library.FilterConfig{
		{GameTypes: []string{library.GameTypeMelee}},
		{GameTypes: []string{library.GameTypeOneOnOne}},
		{GameTypes: []string{library.GameTypeFreeForAll}},
		{GameTypes: []string{library.GameTypeTopVsBottom}},
		{MapKinds: []string{library.MapKindFilterMoney}},
		{MapKinds: []string{library.MapKindFilterRegular}},
		{ExcludeShortGames: true},
		{ExcludeComputers: true},
	}
	for _, config := range configs {
		if err := lib.SetFilter(config); err != nil {
			t.Fatalf("SetFilter: %v", err)
		}
		if got := lib.View().Snapshot(); got != snap {
			t.Fatal("the filter change should not have rebuilt the snapshot")
		}
	}

	if got := snap.CachedViews(); got > 4 {
		t.Fatalf("view cache grew to %d entries for %d filters; it must stay bounded", got, len(configs))
	}
}
