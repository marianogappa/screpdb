package engine

import "testing"

func TestSecondMatchesReplayClock(t *testing.T) {
	cases := map[int32]int{0: 0, 23: 0, 24: 1, 1428: 59, 1429: 60, 14400: 604, 28572: 1200}
	for frame, want := range cases {
		if got := Second(frame); got != want {
			t.Errorf("Second(%d) = %d, want %d", frame, got, want)
		}
	}
}

func TestFrameAtIsFirstFrameOfSecond(t *testing.T) {
	for s := range 3600 {
		f := FrameAt(s)
		if Second(f) != s || (f > 0 && Second(f-1) == s) {
			t.Fatalf("FrameAt(%d) = %d is not the first frame of that second", s, f)
		}
	}
}
