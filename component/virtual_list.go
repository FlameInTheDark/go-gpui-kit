package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// defaultVirtualListHeight is the viewport height when Height was never set.
const defaultVirtualListHeight float32 = 300

// VirtualList renders a fixed-height virtualized window over count rows
// (the kit virtual_list): only the rows in the viewport are built, with a
// uniform row height.
type VirtualList struct {
	count     int
	rowHeight float32
	render    func(ix int, w *gpui.Window) gpui.Element
	height    float32
	onScroll  func(top int, visible int, total int)

	pendingScroll  int
	hasPending     bool
	follow         bool
	showScrollbar  bool
	lastCount      int
	lastFirst      int
	lastLast       int
	scrollReported bool

	ul   *elements.UniformList
	root *elements.Div
}

// NewVirtualList creates a virtual list of count rows with the given row
// height and row renderer.
func NewVirtualList(count int, rowHeight float32, render func(ix int, w *gpui.Window) gpui.Element) *VirtualList {
	if count < 0 {
		count = 0
	}
	return &VirtualList{
		count:     count,
		rowHeight: rowHeight,
		render:    render,
		height:    defaultVirtualListHeight,
		lastCount: count,
	}
}

// SetCount replaces the row count; the next frame renders the new window.
func (v *VirtualList) SetCount(n int) *VirtualList {
	if n < 0 {
		n = 0
	}
	v.count = n
	return v
}

// ScrollTo scrolls row ix to the top of the viewport on the next frame.
func (v *VirtualList) ScrollTo(ix int) *VirtualList {
	v.pendingScroll = ix
	v.hasPending = true
	return v
}

// WithScrollbar paints a thin overlay scrollbar reflecting the visible row
// range (paint-only; it does not intercept the mouse).
func (v *VirtualList) WithScrollbar() *VirtualList { v.showScrollbar = true; return v }

// Height sets the viewport height in logical pixels (default 300).
func (v *VirtualList) Height(h float32) *VirtualList {
	if h > 0 {
		v.height = h
	}
	return v
}

// OnScroll registers a handler fired each frame with the first visible row,
// the number of visible rows and the total count.
func (v *VirtualList) OnScroll(f func(top int, visible int, total int)) *VirtualList {
	v.onScroll = f
	return v
}

// FollowBottom keeps the viewport pinned to the newest rows: when the count
// grows, the list scrolls the last row into view on the next frame.
func (v *VirtualList) FollowBottom() *VirtualList { v.follow = true; return v }

// ElementID implements gpui.Element.
func (v *VirtualList) ElementID() gpui.ElementId {
	if v.root == nil {
		return gpui.ElementId{}
	}
	return v.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (v *VirtualList) RequestLayout(w *gpui.Window) {
	v.root = mountRoot(v.build(w), w)
}

// Prepaint implements gpui.Element.
func (v *VirtualList) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(v.root, w, bounds)
	v.reportScroll()
}

// Paint implements gpui.Element.
func (v *VirtualList) Paint(w *gpui.Window) {
	v.root.Paint(w)
	if v.showScrollbar {
		v.paintScrollbar(w)
	}
}

// reportScroll fires OnScroll when the visible row range changed.
func (v *VirtualList) reportScroll() {
	if v.ul == nil || v.onScroll == nil {
		return
	}
	first, last := v.ul.VisibleRange()
	if v.scrollReported && first == v.lastFirst && last == v.lastLast {
		return
	}
	v.scrollReported = true
	v.lastFirst = first
	v.lastLast = last
	v.onScroll(first, last-first, v.count)
}

// scrollbarQuadStyle builds a solid quad style for the painted scrollbar.
func scrollbarQuadStyle(c gc.Hsla) style.Style {
	st := style.DefaultStyle()
	st.Background = &gc.Background{Tag: gc.BackgroundTagSolid, Solid: c}
	return st
}

// paintScrollbar paints the track and thumb for the current visible range.
func (v *VirtualList) paintScrollbar(w *gpui.Window) {
	if v.ul == nil || v.count <= 0 || v.rowHeight <= 0 {
		return
	}
	first, last := v.ul.VisibleRange()
	if last <= first {
		return
	}
	bounds := w.ElementBounds(v)
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		return
	}
	t := themed(w)
	width := geometry.Px(6)
	visible := last - first
	if visible >= v.count {
		return
	}
	track := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{
			X: bounds.Origin.X.Add(bounds.Size.Width.Sub(width)),
			Y: bounds.Origin.Y,
		},
		Size: geometry.Size[geometry.Pixels]{Width: width, Height: bounds.Size.Height},
	}
	w.PaintQuad(scrollbarQuadStyle(t.ScrollbarBackground.Opacity(0.5)), track)

	trackH := bounds.Size.Height.AsF32()
	thumbH := trackH * (float32(visible) / float32(v.count))
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	travel := trackH - thumbH
	progress := float32(first) / float32(v.count-visible)
	thumb := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{
			X: track.Origin.X,
			Y: bounds.Origin.Y.Add(geometry.Px(progress * travel)),
		},
		Size: geometry.Size[geometry.Pixels]{Width: width, Height: geometry.Px(thumbH)},
	}
	w.PaintQuad(scrollbarQuadStyle(t.ScrollbarThumbBackground.Opacity(0.6)), thumb)
}

func (v *VirtualList) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("virtual-list", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.H(px(v.height))
	st.OverflowHidden()

	render := v.render
	if render == nil {
		render = func(ix int, w *gpui.Window) gpui.Element { return elements.NewDiv() }
	}
	ul := elements.NewUniformList(v.count, func(ix int, win *gpui.Window) gpui.Element {
		if ix < 0 || ix >= v.count {
			return elements.NewDiv()
		}
		return render(ix, win)
	})
	ust := ul.StyleRef()
	ust.W_Full()
	ust.H_Full()

	if v.hasPending && v.count > 0 {
		ix := v.pendingScroll
		if ix < 0 {
			ix = 0
		}
		if ix > v.count-1 {
			ix = v.count - 1
		}
		ul.ScrollTo(ix)
		v.hasPending = false
	}
	if v.follow && v.count > v.lastCount && v.count > 0 {
		ul.ScrollToStrategy(v.count-1, elements.ScrollBottom)
	}
	v.lastCount = v.count
	v.ul = ul
	root.Child(ul)
	return root
}
