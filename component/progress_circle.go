package component

import (
	"math"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
)

// ProgressCircle renders a compact radial progress indicator (the kit
// ProgressCircle). The faint ring is the track; the bright arc sweeps from
// the top clockwise to the current value. A negative value or Loading(true)
// switches to the indeterminate rotating arc.
type ProgressCircle struct {
	value    float32 // < 0 → indeterminate
	loading  bool
	color    gc.Hsla
	hasColor bool
	size     Size
	diameter float32 // 0 = derived from size

	children []gpui.Element

	frameT      float32
	lastPaintMS int64
	root        *elements.Div
}

// NewProgressCircle creates a circular progress indicator at 0%.
func NewProgressCircle() *ProgressCircle {
	return &ProgressCircle{value: 0, size: SizeMd}
}

// Value sets the percentage (0..100). A negative value switches the ring to
// the indeterminate mode.
func (p *ProgressCircle) Value(v float32) *ProgressCircle { p.SetValue(v); return p }

// Number reports the current percentage (negative in indeterminate mode).
func (p *ProgressCircle) Number() float32 { return p.value }

// SetValue sets the percentage (0..100). A negative value switches the ring
// to the indeterminate mode.
func (p *ProgressCircle) SetValue(v float32) { p.value = v }

// Loading enables the indeterminate rotating arc, ignoring Value.
func (p *ProgressCircle) Loading(v bool) *ProgressCircle { p.loading = v; return p }

// Color sets the arc color (default ProgressBarBackground).
func (p *ProgressCircle) Color(c gc.Hsla) *ProgressCircle {
	p.color = c
	p.hasColor = true
	return p
}

// Size switches the size step (8/12/16/20 px diameters).
func (p *ProgressCircle) Size(s Size) *ProgressCircle { p.size = s; return p }

// Diameter overrides the ring diameter in logical pixels.
func (p *ProgressCircle) Diameter(px float32) *ProgressCircle { p.diameter = px; return p }

// Child appends centered content (usually a percentage label) inside the ring.
func (p *ProgressCircle) Child(e gpui.Element) *ProgressCircle {
	if e != nil {
		p.children = append(p.children, e)
	}
	return p
}

// circleDiameter resolves the ring diameter from the size step.
func (p *ProgressCircle) circleDiameter() float32 {
	if p.diameter > 0 {
		return p.diameter
	}
	switch p.size {
	case SizeXs:
		return 8
	case SizeSm:
		return 12
	case SizeLg:
		return 20
	case SizeXl:
		return 24
	default:
		return 16
	}
}

// ElementID implements gpui.Element.
func (p *ProgressCircle) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *ProgressCircle) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *ProgressCircle) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *ProgressCircle) Paint(w *gpui.Window) { p.root.Paint(w) }

func (p *ProgressCircle) indeterminate() bool { return p.loading || p.value < 0 }

func (p *ProgressCircle) fraction() float32 {
	if p.value < 0 {
		return 0
	}
	return clampF(p.value/100, 0, 1)
}

func (p *ProgressCircle) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := p.circleDiameter()
	color := p.color
	if !p.hasColor {
		color = t.ProgressBarBackground
	}

	root := elements.NewDiv()
	root.ID(idFor("progress-circle", nil))
	rst := root.StyleRef()
	rst.Relative()
	rst.Flex()
	rst.ItemsCenter()
	rst.JustifyCenter()
	rst.W(px(d))
	rst.H(px(d))

	canvas := elements.NewCanvas(nil, p.paint(color))
	cst := canvas.StyleRef()
	cst.Absolute()
	cst.Top(px(0))
	cst.Left(px(0))
	cst.W(px(d))
	cst.H(px(d))

	if p.indeterminate() {
		anim := elements.NewAnimation(1000).WithRepeat()
		animated := elements.WithAnimation(
			idFor("progress-circle-loading", nil),
			anim,
			canvas,
			func(child gpui.Element, frame float32) gpui.Element {
				p.frameT = frame
				return child
			},
		)
		root.Child(animated)
		born := w.NowMilliseconds()
		ovlStartTicker(w, func(nowMS int64) bool {
			if p.lastPaintMS == 0 {
				return nowMS-born < ovlTickStaleMS
			}
			return nowMS-p.lastPaintMS < ovlTickStaleMS
		})
	} else {
		root.Child(canvas)
	}

	for _, child := range p.children {
		root.Child(child)
	}
	return root
}

// paint draws the track ring and the progress arc at the canvas bounds.
func (p *ProgressCircle) paint(color gc.Hsla) func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	return func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
		wpx := bounds.Size.Width.AsF32()
		hpx := bounds.Size.Height.AsF32()
		d := minF(wpx, hpx)
		if d <= 0 {
			return
		}
		sw := minF(d*0.15, 5)
		r := (d - sw) / 2
		if r <= 0 {
			return
		}
		cx := bounds.Origin.X.AsF32() + wpx/2
		cy := bounds.Origin.Y.AsF32() + hpx/2

		// Full faint track ring.
		track := render.NewPathBuilder()
		addArc(track, cx, cy, r, -float32(math.Pi)/2, -float32(math.Pi)/2+2*float32(math.Pi))
		w.PaintPath(track.Stroke(sw), bounds, color.Opacity(0.2))

		startV, endV := float32(0), p.fraction()*100
		if p.indeterminate() {
			frame := p.frameT
			if frame < 0 {
				frame = 0
			}
			endV = 8 + easeInOutCircle(frame)*92
			startV = easeInOutCircle(clampF((frame-0.5)/0.5, 0, 1)) * 100
		}
		p.lastPaintMS = w.NowMilliseconds()
		if endV <= 0 || endV <= startV {
			return
		}
		b := render.NewPathBuilder()
		a0 := -float32(math.Pi)/2 + startV/100*2*float32(math.Pi)
		a1 := -float32(math.Pi)/2 + endV/100*2*float32(math.Pi)
		addArc(b, cx, cy, r, a0, a1)
		w.PaintPath(b.Stroke(sw), bounds, color)
	}
}

// addArc appends a clockwise polyline arc to the path builder.
func addArc(b *render.PathBuilder, cx, cy, r, a0, a1 float32) {
	sweep := a1 - a0
	steps := int(math.Ceil(math.Abs(float64(sweep)) / (2 * math.Pi) * 96))
	if steps < 2 {
		steps = 2
	}
	for i := 0; i <= steps; i++ {
		a := a0 + sweep*float32(i)/float32(steps)
		pt := geometry.Point[float32]{
			X: cx + r*float32(math.Cos(float64(a))),
			Y: cy + r*float32(math.Sin(float64(a))),
		}
		if i == 0 {
			b.MoveTo(pt)
		} else {
			b.LineTo(pt)
		}
	}
}

// easeInOutCircle is the smoothstep curve used by the indeterminate arc.
func easeInOutCircle(t float32) float32 {
	t = clampF(t, 0, 1)
	return t * t * (3 - 2*t)
}
