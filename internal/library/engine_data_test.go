package library_test

import (
	"slices"
	"testing"
	"time"

	"github.com/marianogappa/screpdb/internal/library"
	"github.com/marianogappa/screpdb/internal/library/librarytest"
)

func TestSetEngineDataUpgradesInPlace(t *testing.T) {
	lib := newTestLibrary(t, library.Options{})
	r := librarytest.Replay(librarytest.WithPath("/r/a.rep", time.Now()))
	other := librarytest.Replay(librarytest.WithPath("/r/b.rep", time.Now()))
	lib.Add(0, r, other)
	lib.Flush()
	before := lib.Snapshot()
	_, events, cancel := lib.Subscribe()
	defer cancel()

	data := &library.EngineData{EngineVersion: 1, TrustedUntil: 9000}
	lib.SetEngineData(r.Checksum, data)
	lib.SetEngineData([32]byte{9}, data)
	lib.Flush()

	got, ok := lib.Snapshot().ByChecksum(r.Checksum)
	if !ok || got.EngineData != data {
		t.Fatalf("engine data not attached: %+v", got)
	}
	if old, _ := before.ByChecksum(r.Checksum); old.EngineData != nil {
		t.Fatal("the previous snapshot changed")
	}
	if o, _ := lib.Snapshot().ByChecksum(other.Checksum); o.EngineData != nil {
		t.Fatal("another replay was upgraded")
	}
	ev := <-events
	if ev.Kind != library.EventCorpus || !slices.Equal(ev.Upgraded, []int64{got.ID}) || len(ev.Added) != 0 {
		t.Fatalf("event %+v", ev)
	}

	lib.Alias(0, library.FileRef{Path: "/r/copy.rep"}, r.Checksum)
	lib.Flush()
	if kept, _ := lib.Snapshot().ByChecksum(r.Checksum); kept.EngineData != data || len(kept.Paths) != 2 {
		t.Fatal("a new path dropped the engine data")
	}
}

func TestSetEngineDataReachesStagedCorpus(t *testing.T) {
	lib := newTestLibrary(t, library.Options{})
	r := librarytest.Replay(librarytest.WithPath("/r/a.rep", time.Now()))
	lib.Stage(1)
	lib.Add(1, r)
	lib.SetEngineData(r.Checksum, &library.EngineData{EngineVersion: 1})
	lib.Promote(1)
	lib.Flush()
	if got, ok := lib.Snapshot().ByChecksum(r.Checksum); !ok || got.EngineData == nil {
		t.Fatal("staged replay lost its engine data on promote")
	}
}

func TestClearEngineData(t *testing.T) {
	lib := newTestLibrary(t, library.Options{})
	a := librarytest.Replay(librarytest.WithPath("/r/a.rep", time.Now()))
	b := librarytest.Replay(librarytest.WithPath("/r/b.rep", time.Now()))
	lib.Add(0, a, b)
	lib.SetEngineData(a.Checksum, &library.EngineData{EngineVersion: 1})
	lib.Flush()
	_, events, cancel := lib.Subscribe()
	defer cancel()
	lib.ClearEngineData()
	lib.Flush()
	for _, r := range lib.Snapshot().Replays {
		if r.EngineData != nil {
			t.Fatalf("%s kept its engine data", r.Path())
		}
	}
	ev := <-events
	if got, _ := lib.Snapshot().ByChecksum(a.Checksum); !slices.Equal(ev.Upgraded, []int64{got.ID}) {
		t.Fatalf("event %+v", ev)
	}
}

func TestEngineMarkersReplaceTheFastOnesUntilCleared(t *testing.T) {
	lib := newTestLibrary(t, library.Options{})
	r := librarytest.Replay(librarytest.WithPlayer("a"), librarytest.WithMarker("bo_t_2fact", 0, 100, ""))
	lib.Add(0, r)
	feature := func() string {
		lib.Flush()
		got, _ := lib.Snapshot().ByChecksum(r.Checksum)
		if len(got.Markers) != 1 {
			t.Fatalf("markers %+v", got.Markers)
		}
		return library.Features.Name(got.Markers[0].Feature)
	}
	engineSays := func(name string) *library.EngineData {
		return &library.EngineData{EngineVersion: 1, Markers: []library.Marker{{Feature: library.Features.Intern(name)}}}
	}
	for _, step := range []struct {
		data *library.EngineData
		want string
	}{
		{&library.EngineData{EngineVersion: 1}, "bo_t_2fact"},
		{engineSays("bo_cc_first"), "bo_cc_first"},
		{engineSays("bo_t_1fact"), "bo_t_1fact"},
		{&library.EngineData{EngineVersion: 1}, "bo_t_2fact"},
		{engineSays("bo_cc_first"), "bo_cc_first"},
		{nil, "bo_t_2fact"},
	} {
		if step.data == nil {
			lib.ClearEngineData()
		} else {
			lib.SetEngineData(r.Checksum, step.data)
		}
		if got := feature(); got != step.want {
			t.Fatalf("got %s, want %s", got, step.want)
		}
	}
}
