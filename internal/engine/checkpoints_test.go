package engine

import (
	"bytes"
	"cmp"
	"context"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
)

func collect(p CheckpointPolicy, total time.Duration) *checkpointCollector {
	c := newCheckpointCollector(p)
	for e := time.Duration(0); e <= total; e += 100 * time.Millisecond {
		if c.due(e) {
			c.add(int32(e/time.Millisecond), e, time.Millisecond, []byte{byte(e / time.Second)})
		}
	}
	return c
}

func TestALongPassLeavesAFewEvenlySpacedCheckpoints(t *testing.T) {
	set := collect(CheckpointPolicy{Target: 5 * time.Second}, 100*time.Second).set(100 * time.Second)
	if set == nil || len(set.Checkpoints) > MaxStored || len(set.Checkpoints) < MaxStored/2 {
		t.Fatalf("set %+v", set)
	}
	if first := set.Checkpoints[0].Elapsed; first < 2500*time.Millisecond {
		t.Fatalf("first checkpoint at %v, before half the target", first)
	}
	if got := set.LongestJump(); got > 8*time.Second {
		t.Fatalf("a jump may replay %v", got)
	}
	if !slices.IsSortedFunc(set.Checkpoints, func(a, b Checkpoint) int { return cmp.Compare(a.Frame, b.Frame) }) {
		t.Fatal("checkpoints not in frame order")
	}
}

func TestCheckpointsStayFarApartWhenTheyAreSlow(t *testing.T) {
	c := newCheckpointCollector(CheckpointPolicy{Target: 400 * time.Millisecond})
	c.add(1, 200*time.Millisecond, 100*time.Millisecond, nil)
	if c.due(time.Second) || !c.due(2200*time.Millisecond) {
		t.Fatalf("next checkpoint due at %v, want 20 times its cost later", c.next)
	}
}

func TestShortPassesLeaveNoCheckpoints(t *testing.T) {
	p := CheckpointPolicy{Target: 5 * time.Second}
	if c := collect(p, 2*time.Second); len(c.taken) != 0 {
		t.Fatalf("%d checkpoints in a 2 s pass", len(c.taken))
	}
	if set := collect(p, 5*time.Second).set(5 * time.Second); set != nil {
		t.Fatalf("a pass within the target kept %d checkpoints", len(set.Checkpoints))
	}
}

func TestASetOfDenseCheckpointsIsThinnedToFit(t *testing.T) {
	var cps []Checkpoint
	for i := 70; i > 0; i-- {
		cps = append(cps, Checkpoint{Frame: int32(i), Elapsed: time.Duration(i) * time.Second})
	}
	set := FilledSet(cps, []Checkpoint{cps[3]}, time.Second)
	if len(set.Checkpoints) != 17 || set.SimTime != 70*time.Second || set.Checkpoints[0].Frame != 4 {
		t.Fatalf("%d checkpoints from %+v, %v", len(set.Checkpoints), set.Checkpoints[0], set.SimTime)
	}
	if got := set.LongestJump(); got != 4*time.Second {
		t.Fatalf("longest jump %v", got)
	}
	if got := (&CheckpointSet{SimTime: 9 * time.Second}).LongestJump(); got != 9*time.Second {
		t.Fatalf("with none a jump replays it all, not %v", got)
	}
}

func TestAFillOfAGameTimedOnABusyMachineCoversIt(t *testing.T) {
	starts := []Checkpoint{{Frame: 100, Elapsed: 30 * time.Second}, {Frame: 200, Elapsed: 60 * time.Second}}
	var filled []Checkpoint
	for i, base := range []time.Duration{0, 30 * time.Second, 60 * time.Second} {
		for k := 1; k <= 4; k++ {
			filled = append(filled, Checkpoint{Frame: int32(100*i + 20*k), Elapsed: base + time.Duration(k)*1500*time.Millisecond})
		}
	}
	set := FilledSet(filled, starts, 1500*time.Millisecond)
	if len(set.Checkpoints) != 14 || set.LongestJump() != 1500*time.Millisecond || set.SimTime != 21*time.Second {
		t.Fatalf("%d checkpoints, longest jump %v, game %v", len(set.Checkpoints), set.LongestJump(), set.SimTime)
	}
}

func TestAFillStartsWhereTheViewerIs(t *testing.T) {
	starts := []Checkpoint{{Frame: 300}, {Frame: 100}, {Frame: 200}}
	order := func(near int32) (from, until []int32) {
		for _, s := range stretchesFrom(starts, near) {
			from, until = append(from, s.start.Frame), append(until, s.until)
		}
		return from, until
	}
	if from, until := order(250); !slices.Equal(from, []int32{200, 300, 0, 100}) || !slices.Equal(until, []int32{300, math.MaxInt32, 100, 200}) {
		t.Fatalf("from %v until %v", from, until)
	}
	if from, _ := order(0); !slices.Equal(from, []int32{0, 100, 200, 300}) {
		t.Fatalf("from %v", from)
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
	d, set, err := PassWithCheckpoints(context.Background(), replay, data, &CheckpointPolicy{Target: plainTime / 4}, PassHooks{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pass %v, with checkpoints %v", plainTime, time.Since(start))
	if !reflect.DeepEqual(d, plain) {
		t.Fatal("taking checkpoints changed the digest")
	}
	if set == nil || len(set.Checkpoints) < 3 {
		t.Fatalf("checkpoint set %v", set != nil)
	}
	straight, err := openbw.Open(replay, PassOptions(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := straight.AdvanceTo(straight.EndFrame()); err != nil {
		t.Fatal(err)
	}
	want := bwgame.StateHash(straight.Engine().State())
	for _, c := range []Checkpoint{set.Checkpoints[0], set.Checkpoints[len(set.Checkpoints)/2], set.Checkpoints[len(set.Checkpoints)-1]} {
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
	first, err := SnapshotsFrom(context.Background(), replay, data, seconds, nil, &CheckpointPolicy{Target: plainTime / 4})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Snapshots, plain) || first.Refused {
		t.Fatal("taking checkpoints changed the snapshots")
	}
	if first.Checkpoints == nil || len(first.Checkpoints.Checkpoints) < 3 {
		t.Fatalf("checkpoints %v", first.Checkpoints != nil)
	}
	start = time.Now()
	resumed, err := SnapshotsFrom(context.Background(), replay, data, seconds, first.Checkpoints.Checkpoints, &CheckpointPolicy{Target: time.Millisecond})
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
	err = DenseCheckpoints(context.Background(), replay, data, first.Checkpoints.Checkpoints, DenseFill{Every: plainTime / 40, Emit: func(c Checkpoint) {
		mu.Lock()
		defer mu.Unlock()
		dense = append(dense, c)
	}})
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
