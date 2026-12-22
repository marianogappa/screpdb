package hdart

import (
	"errors"
	"os"
	"testing"
)

func TestReadFromInstall(t *testing.T) {
	dir := os.Getenv("SCREPDB_STARCRAFT_DIR")
	if dir == "" {
		t.Skip("SCREPDB_STARCRAFT_DIR is not set; this test reads a real StarCraft: Remastered install")
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	missing := 0
	for id := range imageCount {
		b, err := l.Encoded(id)
		if errors.Is(err, ErrNoArt) {
			missing++
			continue
		}
		if err != nil {
			t.Fatalf("image %d: %v", id, err)
		}
		if string(b[:4]) != wireMagic {
			t.Fatalf("image %d: bad magic", id)
		}
	}
	// 933 (Dark Templar) and 921 (burrowed Lurker) have no anim of their own; their grp siblings do.
	for _, id := range []int{933, 921} {
		if _, err := l.Encoded(id); err != nil {
			t.Fatalf("image %d: %v", id, err)
		}
	}
	t.Logf("%d of %d images have no HD2 art", missing, imageCount)
}
