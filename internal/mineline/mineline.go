// Package mineline tells whether a building stands in a base's mining paths.
package mineline

import "math"

// Reach bounds the resources a town hall mines from; the nearest other base is always farther.
const Reach = 12 * 32

// workerHalfWidth widens the building, because a worker brushing past its edge is blocked too.
const workerHalfWidth = 8

type Point struct{ X, Y float64 }

// Blocks reports whether a building centred at b, halfW by halfH pixels either side, crosses a worker
// path: the straight line from the town hall's centre to a mineral field or geyser within Reach of it.
func Blocks(hall, b Point, halfW, halfH float64, resources []Point) bool {
	minX, maxX := b.X-halfW-workerHalfWidth, b.X+halfW+workerHalfWidth
	minY, maxY := b.Y-halfH-workerHalfWidth, b.Y+halfH+workerHalfWidth
	for _, r := range resources {
		if math.Hypot(r.X-hall.X, r.Y-hall.Y) > Reach {
			continue
		}
		if segmentHitsRect(hall, r, minX, minY, maxX, maxY) {
			return true
		}
	}
	return false
}

func segmentHitsRect(a, b Point, minX, minY, maxX, maxY float64) bool {
	t0, t1 := 0.0, 1.0
	dx, dy := b.X-a.X, b.Y-a.Y
	clip := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		t := q / p
		if p < 0 {
			if t > t1 {
				return false
			}
			t0 = max(t0, t)
		} else {
			if t < t0 {
				return false
			}
			t1 = min(t1, t)
		}
		return true
	}
	return clip(-dx, a.X-minX) && clip(dx, maxX-a.X) && clip(-dy, a.Y-minY) && clip(dy, maxY-a.Y)
}
