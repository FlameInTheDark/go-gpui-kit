package component

import (
	"fmt"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Progress renders a horizontal progress bar (the kit progress). Values
// in 0..100 render a determinate fill; a negative value renders an
// indeterminate sliding animation. The bar is painted through an
// elements.Canvas; the indeterminate mode slides the fill with an
// elements.Animation.
type Progress struct {
	value      float32 // < 0 → indeterminate
	loading    bool
	label      string
	showLabel  bool
	showPct    bool
	color      gc.Hsla
	hasColor   bool
	trackColor gc.Hsla
	hasTrack   bool
	size       Size
	width      float32 // 0 = full width

	bounds    geometry.Bounds[geometry.Pixels]
	hasBounds bool

	root *elements.Div
}

// NewProgress creates a determinate progress bar at 0%.
func NewProgress() *Progress { return &Progress{value: 0, size: SizeMd} }

// Value sets the percentage (0..100). A negative value switches the bar to
// the indeterminate mode.
func (p *Progress) Value(v float32) *Progress { p.SetValue(v); return p }

// Number reports the current percentage (negative in indeterminate mode).
func (p *Progress) Number() float32 { return p.value }

// SetValue sets the percentage (0..100). A negative value switches the bar
// to the indeterminate mode.
func (p *Progress) SetValue(v float32) { p.value = v }

// Loading(true) shows the indeterminate sliding bar regardless of the value,
// matching the progress loading flag.
func (p *Progress) Loading(v bool) *Progress {
	p.loading = v
	return p
}

// IsLoading reports whether the bar is in the indeterminate loading mode.
func (p *Progress) IsLoading() bool { return p.loading || p.value < 0 }

// Label sets an optional label rendered under the bar.
func (p *Progress) Label(s string) *Progress { p.label = s; p.showLabel = s != ""; return p }

// ShowPercent renders the current percentage as text next to the label.
func (p *Progress) ShowPercent() *Progress { p.showPct = true; return p }

// Color sets the bar fill color (default ProgressBarBackground).
func (p *Progress) Color(c gc.Hsla) *Progress { p.color = c; p.hasColor = true; return p }

// TrackColor sets the background track color (default MutedBackground).
func (p *Progress) TrackColor(c gc.Hsla) *Progress { p.trackColor = c; p.hasTrack = true; return p }

// Size switches the size step (bar heights 4/6/8 and up).
func (p *Progress) Size(s Size) *Progress { p.size = s; return p }

// Width sets a fixed bar width in logical pixels (default: full width).
func (p *Progress) Width(v float32) *Progress { p.width = v; return p }

// selProgressHeight returns the bar height for the size step.
func (p *Progress) selProgressHeight() float32 {
	switch p.size {
	case SizeXs:
		return 4
	case SizeSm:
		return 6
	case SizeLg:
		return 10
	case SizeXl:
		return 12
	default:
		return 8
	}
}

// ElementID implements gpui.Element.
func (p *Progress) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *Progress) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *Progress) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *Progress) Paint(w *gpui.Window) { p.root.Paint(w) }

// selFraction reports the determinate fill fraction in 0..1.
func (p *Progress) selFraction() float32 {
	if p.value < 0 {
		return 0
	}
	f := p.value / 100
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

func (p *Progress) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	h := p.selProgressHeight()

	root := elements.NewDiv()
	root.ID(idFor("progress", nil))
	rst := root.StyleRef()
	rst.FlexCol()
	rst.SetGapY(def(4))
	if p.width > 0 {
		rst.W(px(p.width))
	} else {
		rst.W_Full()
	}

	bar := elements.NewDiv()
	bar.ID(idFor("progress-bar", nil))
	bst := bar.StyleRef()
	bst.Relative()
	bst.W_Full()
	bst.H(px(h))
	bst.Rounded(abs(h / 2))
	bst.OverflowHidden()

	trackColor := p.trackColor
	fillColor := p.color
	if !p.hasColor {
		fillColor = t.ProgressBarBackground
	}
	if !p.hasTrack {
		// The implementation paints the track as the fill color at 20% opacity.
		trackColor = fillColor.Opacity(0.2)
	}

	// Corner rounding: half the bar height, squared when the theme has no
	// rounding (progress radius logic).
	radius := h / 2
	if t.Radius == 0 {
		radius = 0
	}
	bst.Rounded(abs(radius))

	indeterminate := p.IsLoading()
	canvas := elements.NewCanvas(
		func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			p.bounds = bounds
			p.hasBounds = true
		},
		func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			w.PaintQuad(selQuadStyle(trackColor, radius), bounds)
			if indeterminate {
				return
			}
			fw := bounds.Size.Width.AsF32() * p.selFraction()
			if fw > 0 {
				w.PaintQuad(selQuadStyle(fillColor, radius), geometry.Bounds[geometry.Pixels]{
					Origin: bounds.Origin,
					Size:   geometry.SizePixels(fw, bounds.Size.Height.AsF32()),
				})
			}
		},
	)
	cst := canvas.StyleRef()
	cst.Size_Full()
	bar.Child(canvas)

	if indeterminate {
		slideW := float32(56)
		if width := p.bounds.Size.Width.AsF32(); p.hasBounds && width > 0 && width < slideW*2.5 {
			slideW = width * 0.4
		}
		slider := elements.NewDiv()
		sst := slider.StyleRef()
		sst.Absolute()
		sst.Top(px(0))
		sst.H(px(h))
		sst.W(px(slideW))
		sst.Rounded(abs(radius))
		sst.BgColor(fillColor)
		travel := float32(0)
		if width := p.bounds.Size.Width.AsF32(); p.hasBounds && width > slideW {
			travel = width - slideW
		}
		animated := elements.WithAnimation(
			idFor("progress-indeterminate", nil),
			elements.NewAnimation(1000).WithRepeat().WithAutoreverse().WithEasing(elements.EaseInOutCubic()),
			slider,
			func(child gpui.Element, t float32) gpui.Element {
				if d, ok := child.(*elements.Div); ok {
					d.StyleRef().Left(px(travel * t))
				}
				return child
			},
		)
		bar.Child(animated)
	}

	root.Child(bar)

	if p.showLabel || p.showPct {
		meta := elements.NewDiv()
		mst := meta.StyleRef()
		mst.Flex()
		mst.JustifyBetween()
		mst.ItemsCenter()
		if p.showLabel {
			meta.Child(labelText(p.label, t.MutedForeground, t.FontSizeXs))
		} else {
			meta.Child(elements.NewDiv())
		}
		if p.showPct {
			text := "—"
			if !indeterminate {
				text = fmt.Sprintf("%.0f%%", p.value)
			}
			meta.Child(labelText(text, t.MutedForeground, t.FontSizeXs))
		}
		root.Child(meta)
	}
	return root
}
