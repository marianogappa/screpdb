package mineline

import "testing"

// Fighting Spirit, replay 247280688482099: two pylons in a Protoss main.
var (
	rightHall      = Point{3808, 272}
	rightResources = []Point{{4000, 368}, {4000, 400}, {3968, 432}, {4032, 336}, {4032, 272}, {4000, 240}, {4000, 176}, {4000, 304}, {4032, 208}, {3808, 96}}
	leftHall       = Point{288, 240}
	leftResources  = []Point{{192, 400}, {128, 400}, {96, 368}, {96, 336}, {64, 304}, {96, 272}, {96, 240}, {64, 208}, {96, 176}, {288, 64}}
)

func TestBlocks(t *testing.T) {
	if !Blocks(rightHall, Point{3936, 288}, 32, 32, rightResources) {
		t.Error("the Pylon between the Nexus and its minerals blocks mining")
	}
	if Blocks(leftHall, Point{96, 128}, 32, 32, leftResources) {
		t.Error("the Pylon in the corner above the mineral line blocks nothing")
	}
	if !Blocks(leftHall, Point{288, 144}, 32, 32, leftResources) {
		t.Error("a Pylon between the Nexus and its geyser blocks gas")
	}
	if Blocks(leftHall, Point{288, 144}, 32, 32, []Point{{288, 240 - Reach - 10}}) {
		t.Error("resources beyond Reach belong to another base")
	}
	if Blocks(leftHall, Point{288, 144}, 32, 32, nil) {
		t.Error("no resources, nothing to block")
	}
}
