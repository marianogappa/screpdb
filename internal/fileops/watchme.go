package fileops

import "strings"

// WatchMeDirName is the folder inside the user's replay directory where the
// dashboard stages a replay for the user to open in StarCraft. It starts with
// "000_" so it sorts above other folders (and folders sort above files) in
// StarCraft's replay browser. Replays under it are never part of the corpus.
const WatchMeDirName = "000_screpdb_watch_me"

// InStarCraftReplays says StarCraft's replay browser can see dir: it is a Maps/Replays folder, or inside one.
// StarCraft only lists replays under its Maps/Replays, so a replay staged anywhere else never shows up in game.
func InStarCraftReplays(dir string) bool {
	parts := strings.FieldsFunc(strings.ToLower(dir), func(r rune) bool { return r == '/' || r == '\\' })
	for i := 1; i < len(parts); i++ {
		if parts[i-1] == "maps" && parts[i] == "replays" {
			return true
		}
	}
	return false
}

// SBDownloadsDirName is the folder inside the user's replay directory where
// replays downloaded from ShieldBattery land. Unlike the watch folder it is
// part of the corpus: the point of a download is to analyse the game.
const SBDownloadsDirName = "ShieldBatteryReplays"
