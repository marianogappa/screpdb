package winsandbox

import "testing"

func TestValidSeeReplayDestName(t *testing.T) {
	for _, name := range []string{"", SeeReplayDefaultName, SeeReplayCompleteName} {
		if !validSeeReplayDestName(name) {
			t.Errorf("%q rejected", name)
		}
	}
	for _, name := range []string{"other.rep", "../watch_me.rep", `..\watch_me.rep`, "watch_me.rep.exe"} {
		if validSeeReplayDestName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestValidPlaceReplayDestName(t *testing.T) {
	for _, name := range []string{"bgh-complete.rep", "ShieldBatteryReplays/SB-1v1-Marigold_0.86-1796820878.rep"} {
		if !validPlaceReplayDestName(name) {
			t.Errorf("%q rejected", name)
		}
	}
	for _, name := range []string{
		"",
		"-complete.rep",
		"bgh.rep",
		"sub/bgh-complete.rep",
		`sub\bgh-complete.rep`,
		"..-complete.rep",
		"../bgh-complete.rep",
		"ShieldBatteryReplays/",
		"ShieldBatteryReplays/.rep",
		"ShieldBatteryReplays/a.exe",
		"ShieldBatteryReplays/sub/a.rep",
		`ShieldBatteryReplays/sub\a.rep`,
		"ShieldBatteryReplays/../a.rep",
		"ShieldBatteryReplays/a..rep",
		`ShieldBatteryReplays\a.rep`,
		"Other/a.rep",
	} {
		if validPlaceReplayDestName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
