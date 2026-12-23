package engine

import (
	"image"
	"testing"
)

func TestFollowSubjectFramesTheSubjectAndKeepsTheFightWithoutOne(t *testing.T) {
	fight := image.Rect(0, 0, 50, 50)
	c := &Clip{View: image.Rect(0, 0, 4000, 4000), Action: []image.Rectangle{fight, fight, fight, fight}, subjects: []subjectFrame{
		{named: []image.Point{{100, 100}, {3900, 3900}}, typed: []image.Point{{200, 150}, {2000, 2000}}},
		{typed: []image.Point{{3000, 3000}, {500, 500}, {520, 540}}},
		{},
		{typed: []image.Point{{1300, 1300}, {1310, 1310}}},
	}}
	c.FollowSubject(image.Rect(0, 0, 768, 768))
	if c.Action[0] != image.Rect(100, 100, 201, 151) {
		t.Fatalf("a named unit and the typed one beside it, not one out of the zone: %v", c.Action[0])
	}
	if c.Action[1] != image.Rect(500, 500, 521, 541) {
		t.Fatalf("the typed units' densest group: %v", c.Action[1])
	}
	if c.Action[2] != fight {
		t.Fatalf("no subject in view keeps the fight: %v", c.Action[2])
	}
	if c.Action[3] != fight {
		t.Fatalf("typed units far from where the subject was do not take the camera: %v", c.Action[3])
	}
}

func TestFollowSubjectFollowsNamedUnitsAcrossTheirZone(t *testing.T) {
	c := &Clip{View: image.Rect(0, 0, 4000, 4000), Action: []image.Rectangle{{}, {}}, subjects: []subjectFrame{
		{named: []image.Point{{1000, 1000}}},
		{named: []image.Point{{2500, 1000}}},
	}}
	c.FollowSubject(image.Rect(800, 800, 2700, 1200))
	if c.Action[1] != image.Rect(2500, 1000, 2501, 1001) {
		t.Fatalf("an irradiated Vessel flown across a path-wide focus stays framed: %v", c.Action[1])
	}
}
