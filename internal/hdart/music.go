package hdart

import (
	"errors"
	"slices"

	"github.com/marianogappa/screpdb/internal/casc"
)

// MusicTracks are the in-game tracks the Replay Viewer and highlight videos may play under the game's sounds.
var MusicTracks = []string{
	"terran1", "terran2", "terran3", "terran4",
	"protoss1", "protoss2", "protoss3", "protoss4",
	"zerg1", "zerg2", "zerg3", "zerg4",
}

// ErrNoMusic is a track that is not one of MusicTracks or that the install lacks.
var ErrNoMusic = errors.New("hdart: no such music track")

// Music is a track as the install has it: Ogg Vorbis, or the WAV of the SD files when that is all there is.
func (l *Library) Music(track string) (data []byte, contentType string, err error) {
	if !slices.Contains(MusicTracks, track) {
		return nil, "", ErrNoMusic
	}
	for _, f := range []struct{ name, kind string }{{"music/" + track + ".ogg", "audio/ogg"}, {"sd/music/" + track + ".wav", "audio/wav"}} {
		b, err := l.src.ReadFile(f.name)
		if errors.Is(err, casc.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		return b, f.kind, nil
	}
	return nil, "", ErrNoMusic
}
