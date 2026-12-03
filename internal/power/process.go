//go:build darwin || windows

package power

import "strings"

// ShieldBattery runs the game as StarCraft.exe too, but its client counts as well: someone with it open is
// about to play, and backing off a moment early costs nothing.
var starCraftProcesses = []string{"StarCraft", "StarCraft.exe", "ShieldBattery", "ShieldBattery.exe"}

func isStarCraftProcess(name string) bool {
	for _, p := range starCraftProcesses {
		if strings.EqualFold(name, p) {
			return true
		}
	}
	return false
}
