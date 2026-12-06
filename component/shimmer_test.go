package component

import (
	"math"
	"testing"
)

// TestShimmerBandStaysInsideCircle guards the circular shimmer: the sweep band
// used to be painted as a full-height quad, so its square top and bottom
// corners poked outside the circle. The clipped polygon must stay inside.
func TestShimmerBandStaysInsideCircle(t *testing.T) {
	const side float32 = 36
	const center float32 = side / 2
	const radius float32 = side / 2

	for _, band := range [][2]float32{{-5, 7}, {4, 18}, {12, 30}, {26, 44}} {
		points := shimmerBandPolygon(band[0], band[1], 0, 0, side, side, radius)
		if len(points) < 3 {
			continue
		}
		for _, p := range points {
			dx := p.X - center
			dy := p.Y - center
			if d := math.Hypot(float64(dx), float64(dy)); d > float64(radius)+0.01 {
				t.Fatalf("band %v: point (%v, %v) is %.3f from the center, outside radius %v",
					band, p.X, p.Y, d, radius)
			}
		}
	}
}

// TestShimmerBandClipsRoundedCorners checks the same clip for a rounded
// rectangle: no point may fall outside the rounded outline.
func TestShimmerBandClipsRoundedCorners(t *testing.T) {
	const w, h, r = 120.0, 16.0, 6.0
	for _, band := range [][2]float32{{-10, 10}, {2, 22}, {100, 130}} {
		points := shimmerBandPolygon(band[0], band[1], 0, 0, w, h, r)
		if len(points) < 3 {
			continue
		}
		for _, p := range points {
			if !insideRoundedRect(p.X, p.Y, 0, 0, w, h, r) {
				t.Fatalf("band %v: point (%v, %v) lies outside the rounded rectangle", band, p.X, p.Y)
			}
		}
	}
}

func insideRoundedRect(x, y, left, top, right, bottom, radius float32) bool {
	const eps = 0.01
	if x < left-eps || x > right+eps || y < top-eps || y > bottom+eps {
		return false
	}
	clamp := func(v, lo, hi float32) float32 {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	cx := clamp(x, left+radius, right-radius)
	cy := clamp(y, top+radius, bottom-radius)
	dx := x - cx
	dy := y - cy
	return dx*dx+dy*dy <= radius*radius+eps
}
