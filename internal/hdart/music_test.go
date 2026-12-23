package hdart

import (
	"errors"
	"testing"
)

func TestMusic(t *testing.T) {
	l := &Library{src: fakeSource{"music/zerg1.ogg": []byte("ogg"), "sd/music/terran2.wav": []byte("wav"), "music/radiofreezerg.ogg": []byte("ogg")}}
	for _, c := range []struct {
		track, want, kind string
		err               error
	}{
		{"zerg1", "ogg", "audio/ogg", nil},
		{"terran2", "wav", "audio/wav", nil},
		{"protoss3", "", "", ErrNoMusic},
		{"../stars", "", "", ErrNoMusic},
		{"radiofreezerg", "", "", ErrNoMusic},
	} {
		b, kind, err := l.Music(c.track)
		if !errors.Is(err, c.err) || string(b) != c.want || kind != c.kind {
			t.Errorf("%s: got %q %q %v", c.track, b, kind, err)
		}
	}
}
