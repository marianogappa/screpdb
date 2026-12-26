package engine

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

func TestChunks(t *testing.T) {
	p := CheckpointPolicy{Target: 5 * time.Second, Cores: 8}
	for _, c := range []struct {
		total time.Duration
		want  int
	}{
		{time.Second, 1},
		{5 * time.Second, 1},
		{8 * time.Second, 2},
		{10 * time.Second, 3},
		{100 * time.Second, 3},
	} {
		if got := p.Chunks(c.total); got != c.want {
			t.Errorf("Chunks(%v) = %d, want %d", c.total, got, c.want)
		}
	}
	if got := (CheckpointPolicy{Target: time.Second, Cores: 2}).Chunks(time.Minute); got != 2 {
		t.Errorf("two cores: %d chunks", got)
	}
	if got := (CheckpointPolicy{Target: time.Second}).Chunks(time.Minute); got != 1 {
		t.Errorf("no cores: %d chunks", got)
	}
}

func collect(p CheckpointPolicy, total time.Duration) *checkpointCollector {
	c := newCheckpointCollector(p)
	for e := time.Duration(0); e <= total; e += 100 * time.Millisecond {
		if c.due(e) {
			c.add(int32(e/time.Millisecond), e, time.Millisecond, []byte{byte(e / time.Second)})
		}
	}
	return c
}

func TestCollectorKeepsFewEvenlySpacedCandidates(t *testing.T) {
	p := CheckpointPolicy{Target: 4 * time.Second, Cores: 8}
	c := collect(p, 100*time.Second)
	if len(c.taken) > maxProvisional || len(c.taken) < maxProvisional/2 {
		t.Fatalf("%d candidates held", len(c.taken))
	}
	if c.taken[0].elapsed < p.Target/2 {
		t.Fatalf("first candidate at %v, before half the target", c.taken[0].elapsed)
	}
	set := c.pick(100 * time.Second)
	if set == nil || len(set.Checkpoints) != 2 {
		t.Fatalf("set %+v", set)
	}
	spacing := c.every
	for i, cut := range []time.Duration{100 * time.Second / 3, 200 * time.Second / 3} {
		if got := set.Checkpoints[i].Elapsed; absDuration(got-cut) > spacing {
			t.Errorf("checkpoint %d at %v, cut at %v (spacing %v)", i, got, cut, spacing)
		}
	}
	if set.Checkpoints[0].Frame >= set.Checkpoints[1].Frame {
		t.Fatal("checkpoints not in frame order")
	}
}

func TestCheckpointsStayFarApartWhenTheyAreSlow(t *testing.T) {
	c := newCheckpointCollector(CheckpointPolicy{Target: 400 * time.Millisecond, Cores: 3})
	c.add(1, 200*time.Millisecond, 100*time.Millisecond, nil)
	if c.due(time.Second) || !c.due(2200*time.Millisecond) {
		t.Fatalf("next checkpoint due at %v, want 20 times its cost later", c.next)
	}
}

func TestShortPassesLeaveNoCheckpoints(t *testing.T) {
	p := CheckpointPolicy{Target: 5 * time.Second, Cores: 8}
	if c := collect(p, 2*time.Second); len(c.taken) != 0 {
		t.Fatalf("%d checkpoints taken in a pass shorter than half the target", len(c.taken))
	}
	if set := collect(p, 5*time.Second).pick(5 * time.Second); set != nil {
		t.Fatalf("a pass within the target kept %d checkpoints", len(set.Checkpoints))
	}
}

func TestCheckpointSetRoundTrip(t *testing.T) {
	s := &CheckpointSet{SimTime: 90 * time.Second, Checkpoints: []Checkpoint{
		{Frame: 100, Elapsed: 30 * time.Second, Data: []byte("one")},
		{Frame: 200, Elapsed: 60 * time.Second, Data: []byte{}},
	}}
	b := s.Encode()
	back, err := DecodeCheckpointSet(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("round trip: %+v", back)
	}
	for _, bad := range [][]byte{nil, []byte("CKS1"), b[:len(b)-1], append(bytes.Clone(b), 0)} {
		if _, err := DecodeCheckpointSet(bad); err == nil {
			t.Fatalf("corrupt set of %d bytes decoded", len(bad))
		}
	}
}

func TestSimHashFollowsTheGameData(t *testing.T) {
	if SimHash([32]byte{1}) == SimHash([32]byte{2}) {
		t.Fatal("other game data, same sim hash")
	}
	if SimHash([32]byte{1}) != SimHash([32]byte{1}) {
		t.Fatal("sim hash not stable")
	}
}

// bgh.rep: an 8-player game. With a tiny target the pass keeps checkpoints, leaves the digest as it is, and
// each checkpoint resumes to the end state of playing straight through.
func TestPassCheckpointsResumeToTheSameEnd(t *testing.T) {
	if os.Getenv("OPENBW_DATA") == "" {
		t.Skip("OPENBW_DATA is not set; the engine needs the StarCraft game data files")
	}
	data, err := testData()
	if err != nil {
		t.Fatal(err)
	}
	replay, err := os.ReadFile(filepath.Join("..", "testdata", "replays", "bgh.rep"))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	plain, err := Pass(context.Background(), replay, data)
	if err != nil {
		t.Fatal(err)
	}
	plainTime := time.Since(start)
	start = time.Now()
	d, set, err := PassWithCheckpoints(context.Background(), replay, data, &CheckpointPolicy{Target: plainTime / 4, Cores: 3}, PassHooks{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pass %v, with checkpoints %v", plainTime, time.Since(start))
	if !reflect.DeepEqual(d, plain) {
		t.Fatal("taking checkpoints changed the digest")
	}
	if set == nil || len(set.Checkpoints) != 2 {
		t.Fatalf("checkpoint set %+v", set)
	}
	straight, err := openbw.Open(replay, PassOptions(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := straight.AdvanceTo(straight.EndFrame()); err != nil {
		t.Fatal(err)
	}
	want := bwgame.StateHash(straight.Engine().State())
	for _, c := range set.Checkpoints {
		g, err := openbw.Resume(replay, PassOptions(data), c.Data)
		if err != nil {
			t.Fatal(err)
		}
		if g.Frame() != c.Frame {
			t.Fatalf("resumed at frame %d, checkpoint says %d", g.Frame(), c.Frame)
		}
		if err := g.AdvanceTo(g.EndFrame()); err != nil {
			t.Fatal(err)
		}
		if got := bwgame.StateHash(g.Engine().State()); got != want {
			t.Fatalf("resumed from frame %d: end state differs", c.Frame)
		}
	}
}

// bgh.rep: snapshots read from checkpoints, at once, equal the ones read playing from the start, and a
// checkpoint that does not resume falls back to the start and says so.
func TestSnapshotsFromCheckpointsMatchPlayingThrough(t *testing.T) {
	if os.Getenv("OPENBW_DATA") == "" {
		t.Skip("OPENBW_DATA is not set; the engine needs the StarCraft game data files")
	}
	data, err := testData()
	if err != nil {
		t.Fatal(err)
	}
	replay, err := os.ReadFile(filepath.Join("..", "testdata", "replays", "bgh.rep"))
	if err != nil {
		t.Fatal(err)
	}
	var seconds []int
	for s := 30; s < 60*60; s += 45 {
		seconds = append(seconds, s)
	}
	start := time.Now()
	plain, err := Snapshots(context.Background(), replay, data, seconds)
	if err != nil {
		t.Fatal(err)
	}
	plainTime := time.Since(start)
	first, err := SnapshotsFrom(context.Background(), replay, data, seconds, nil, &CheckpointPolicy{Target: plainTime / 4, Cores: 3})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Snapshots, plain) || first.Refused {
		t.Fatal("taking checkpoints changed the snapshots")
	}
	if first.Checkpoints == nil || len(first.Checkpoints.Checkpoints) != 2 {
		t.Fatalf("checkpoints %+v", first.Checkpoints)
	}
	start = time.Now()
	resumed, err := SnapshotsFrom(context.Background(), replay, data, seconds, first.Checkpoints.Checkpoints, &CheckpointPolicy{Target: time.Millisecond, Cores: 3})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d snapshots: from the start %v, from checkpoints %v", len(plain), plainTime, time.Since(start))
	if !reflect.DeepEqual(resumed.Snapshots, plain) || resumed.Refused || resumed.Checkpoints != nil {
		t.Fatal("snapshots from checkpoints differ")
	}
	var mu sync.Mutex
	var dense []Checkpoint
	start = time.Now()
	err = DenseCheckpoints(context.Background(), replay, data, first.Checkpoints.Checkpoints, plainTime/40, func(c Checkpoint) {
		mu.Lock()
		defer mu.Unlock()
		dense = append(dense, c)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d dense checkpoints in %v", len(dense), time.Since(start))
	if len(dense) < 10 {
		t.Fatalf("only %d dense checkpoints", len(dense))
	}
	for _, c := range dense {
		for _, s := range first.Checkpoints.Checkpoints {
			if c.Frame == s.Frame {
				t.Fatalf("dense checkpoint repeats the stored one at frame %d", c.Frame)
			}
		}
	}
	fromDense, err := SnapshotsFrom(context.Background(), replay, data, seconds, dense, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromDense.Snapshots, plain) || fromDense.Refused {
		t.Fatal("snapshots from dense checkpoints differ")
	}
	last := first.Checkpoints.Checkpoints[1]
	late := []int{seconds[len(seconds)-1]}
	broken := []Checkpoint{{Frame: last.Frame, Data: []byte("not a checkpoint")}}
	fallback, err := SnapshotsFrom(context.Background(), replay, data, late, broken, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fallback.Refused || !reflect.DeepEqual(fallback.Snapshots[late[0]], plain[late[0]]) {
		t.Fatal("a broken checkpoint was not refused and replayed from the start")
	}
}
