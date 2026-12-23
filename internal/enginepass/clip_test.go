package enginepass

import (
	"context"
	"crypto/sha256"
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/marianogappa/screpdb/internal/engine"
)

func TestClipRefusesWhatItCannotRun(t *testing.T) {
	r := New(Options{})
	view := image.Rect(0, 0, 640, 480)
	if _, err := r.Clip(context.Background(), [32]byte{}, "x.rep", 0, 10, view, nil); !errors.Is(err, ErrNotReady) {
		t.Fatalf("no game data: %v", err)
	}
	r.data = &engine.Data{}
	dir := t.TempDir()
	if _, err := r.Clip(context.Background(), [32]byte{}, filepath.Join(dir, "missing.rep"), 0, 10, view, nil); err == nil {
		t.Fatal("a missing replay played")
	}
	path := filepath.Join(dir, "game.rep")
	if err := os.WriteFile(path, []byte("replay"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Clip(context.Background(), [32]byte{1}, path, 0, 10, view, nil); err == nil {
		t.Fatal("a replay that changed played")
	}
	if _, err := r.Clip(context.Background(), sha256.Sum256([]byte("replay")), path, 10, 0, view, nil); err == nil {
		t.Fatal("a backwards range played")
	}
}
