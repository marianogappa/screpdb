package fileops

import "testing"

func TestInStarCraftReplays(t *testing.T) {
	for dir, want := range map[string]bool{
		"/Users/me/Library/Application Support/Blizzard/StarCraft/Maps/Replays":          true,
		"/Users/me/Library/Application Support/Blizzard/StarCraft/Maps/Replays/AutoSave": true,
		`C:\Users\me\OneDrive\Documents\StarCraft\Maps\Replays`:                          true,
		`D:\Games\starcraft\maps\replays\ladder`:                                         true,
		"/tmp/preview/replays":                                                           false,
		"/Users/me/Downloads/reps":                                                       false,
		"":                                                                               false,
	} {
		if got := InStarCraftReplays(dir); got != want {
			t.Errorf("InStarCraftReplays(%q) = %v, want %v", dir, got, want)
		}
	}
}
