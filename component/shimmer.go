package component

import (
	"math"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
)

// Shimmer is an animated skeleton block (the kit shimmer): a muted block
// with a lighter sweep band moving across it. The sweep position follows
// the Animation progress so it stays in sync with the frame ticker.
type Shimmer struct {
	width       float32 // 0 = full width
	height      float32
	circle      bool
	durationMS  int64
	frameT      float32
	lastPaintMS int64

	root *elements.Div
}

// NewShimmer creates a full-width 16px shimmering block with a 1200ms cycle.
func NewShimmer() *Shimmer { return &Shimmer{height: 16, durationMS: 1200} }

// Width sets an explicit block width (0 stretches to the parent).
func (s *Shimmer) Width(v float32) *Shimmer { s.width = v; return s }

// Height sets the block height (default 16).
func (s *Shimmer) Height(v float32) *Shimmer { s.height = v; return s }

// Circle switches the block to a rounded-full square (side from Width,
// falling back to Height).
func (s *Shimmer) Circle() *Shimmer { s.circle = true; return s }

// Duration sets the sweep cycle length in ms (default 1200).
func (s *Shimmer) Duration(ms int64) *Shimmer { s.durationMS = ms; return s }

// ElementID implements gpui.Element.
func (s *Shimmer) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Shimmer) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Shimmer) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Shimmer) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Shimmer) build(w *gpui.Window) *elements.Div {
	if s.height <= 0 {
		s.height = 16
	}
	if s.durationMS <= 0 {
		s.durationMS = 1200
	}
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("shimmer", nil))
	rst := root.StyleRef()
	rst.BgColor(t.MutedBackground)
	rst.OverflowHidden()
	cornerRadius := t.RadiusMd
	if cornerRadius < 0 {
		cornerRadius = -cornerRadius
	}
	if s.circle {
		side := s.width
		if side <= 0 {
			side = s.height
		}
		rst.SetSizeUniform(px(side))
		rst.Rounded_Full()
		cornerRadius = side / 2
	} else {
		if s.width > 0 {
			rst.W(px(s.width))
		} else {
			rst.W_Full()
		}
		rst.H(px(s.height))
		rst.Rounded(abs(t.RadiusMd))
	}

	canvas := elements.NewCanvas(nil, s.paint(cornerRadius))
	ccSt := canvas.StyleRef()
	ccSt.W_Full()
	ccSt.H_Full()
	anim := elements.NewAnimation(s.durationMS).WithRepeat()
	sh := elements.WithAnimation(idFor("shimmer-anim", nil), anim, canvas, func(child gpui.Element, t float32) gpui.Element {
		s.frameT = t
		return child
	})
	root.Child(sh)
	born := w.NowMilliseconds()
	ovlStartTicker(w, func(nowMS int64) bool {
		if s.lastPaintMS == 0 {
			return nowMS-born < ovlTickStaleMS
		}
		return nowMS-s.lastPaintMS < ovlTickStaleMS
	})
	return root
}

// paint draws the sweeping highlight band clipped to the block's rounded
// corners. A plain quad would let the band's square top and bottom corners
// spill outside a circular or rounded placeholder, so the band is emitted as
// a path that follows the shape's boundary.
func (s *Shimmer) paint(radius float32) func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	return func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
		t := themed(w)
		wpx := bounds.Size.Width.AsF32()
		hpx := bounds.Size.Height.AsF32()
		if wpx <= 0 || hpx <= 0 {
			return
		}
		bandW := wpx * 0.35
		x := (-bandW) + s.frameT*(wpx+bandW)
		left := bounds.Origin.X.AsF32()
		top := bounds.Origin.Y.AsF32()
		right := left + wpx
		bottom := top + hpx
		points := shimmerBandPolygon(left+x, left+x+bandW, left, top, right, bottom, radius)
		if len(points) < 3 {
			s.lastPaintMS = w.NowMilliseconds()
			return
		}
		builder := render.NewPathBuilder()
		builder.MoveTo(points[0])
		for _, p := range points[1:] {
			builder.LineTo(p)
		}
		builder.Close()
		w.PaintPath(builder, bounds, t.Foreground.Opacity(0.08))
		s.lastPaintMS = w.NowMilliseconds()
	}
}

// shimmerBandPolygon returns the vertical band [x0, x1] clipped to the rounded
// rectangle (left, top, right, bottom, radius). The band spans the full height
// of the shape, so the clipped outline follows the top and bottom corner arcs
// where the band overlaps them.
func shimmerBandPolygon(x0, x1, left, top, right, bottom, radius float32) []geometry.Point[float32] {
	width := right - left
	height := bottom - top
	if width <= 0 || height <= 0 {
		return nil
	}
	maxR := width
	if height < maxR {
		maxR = height
	}
	maxR /= 2
	if radius > maxR {
		radius = maxR
	}
	if radius < 0 {
		radius = 0
	}
	if x0 < left {
		x0 = left
	}
	if x1 > right {
		x1 = right
	}
	if x1 <= x0 {
		return nil
	}
	edgeY := func(x float32) float32 {
		if radius <= 0 {
			return 0
		}
		if x < left+radius {
			dx := left + radius - x
			return radius - float32(math.Sqrt(float64(radius*radius-dx*dx)))
		}
		if x > right-radius {
			dx := x - (right - radius)
			return radius - float32(math.Sqrt(float64(radius*radius-dx*dx)))
		}
		return 0
	}
	steps := int((x1 - x0) / 2)
	if steps < 8 {
		steps = 8
	}
	if steps > 64 {
		steps = 64
	}
	points := make([]geometry.Point[float32], 0, 2*(steps+1))
	// Top boundary, left to right.
	for i := 0; i <= steps; i++ {
		x := x0 + (x1-x0)*float32(i)/float32(steps)
		points = append(points, geometry.Point[float32]{X: x, Y: top + edgeY(x)})
	}
	// Bottom boundary, right to left.
	for i := steps; i >= 0; i-- {
		x := x0 + (x1-x0)*float32(i)/float32(steps)
		points = append(points, geometry.Point[float32]{X: x, Y: bottom - edgeY(x)})
	}
	return points
}
