package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Toolbar renders a horizontal action bar (the kit toolbar): a transparent
// strip of controls sized by the toolbar's own size step.
type Toolbar struct {
	items        []gpui.Element
	size         Size
	height       float32
	borderBottom bool
	borderTop    bool
	background   gc.Hsla
	bgSet        bool
	justifyEnd   bool
	gap          float32
	root         *elements.Div
}

// NewToolbar creates a toolbar holding the given elements (SizeSmall).
func NewToolbar(items ...gpui.Element) *Toolbar {
	return &Toolbar{items: items, size: SizeSm}
}

// Size sets the toolbar size step (default SizeSm).
func (t *Toolbar) Size(s Size) *Toolbar { t.size = s; return t }

// Height sets an explicit bar height in logical pixels (default: sized
// minimum height).
func (t *Toolbar) Height(v float32) *Toolbar {
	if v > 0 {
		t.height = v
	}
	return t
}

// BorderBottom draws a 1px bottom border.
func (t *Toolbar) BorderBottom() *Toolbar { t.borderBottom = true; return t }

// BorderTop draws a 1px top border.
func (t *Toolbar) BorderTop() *Toolbar { t.borderTop = true; return t }

// Background overrides the default muted background color.
func (t *Toolbar) Background(c gc.Hsla) *Toolbar { t.background = c; t.bgSet = true; return t }

// JustifyEnd pushes the items to the right edge.
func (t *Toolbar) JustifyEnd() *Toolbar { t.justifyEnd = true; return t }

// Gap sets the spacing between items in logical pixels (0 = size-driven).
func (t *Toolbar) Gap(v float32) *Toolbar {
	if v >= 0 {
		t.gap = v
	}
	return t
}

// ElementID implements gpui.Element.
func (t *Toolbar) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *Toolbar) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *Toolbar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element.
func (t *Toolbar) Paint(w *gpui.Window) { t.root.Paint(w) }

func (t *Toolbar) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("toolbar", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.FlexNone()

	pad, gap, minH, text := float32(4), float32(4), float32(32), th.FontSizeSm
	switch t.size {
	case SizeXs:
		minH, text = 28, th.FontSizeXs
	case SizeLg, SizeXl:
		pad, gap, minH, text = 8, 8, 48, th.FontSizeSm
	}
	if t.gap > 0 {
		gap = t.gap
	}
	st.Px(def(pad))
	st.Py(def(pad))
	st.SetGap(def(gap))
	st.TextSize(geometry.PixelsLength(geometry.Px(text)))
	if t.height > 0 {
		st.H(px(t.height))
	} else {
		st.MinH(px(minH))
	}
	if t.bgSet {
		st.BgColor(t.background)
	}
	if t.borderBottom {
		st.SetBorderColor(th.Border)
		st.BorderB(abs(1))
	}
	if t.borderTop {
		st.SetBorderColor(th.Border)
		st.BorderT(abs(1))
	}
	if t.justifyEnd {
		st.JustifyEnd()
	}
	d.Children(t.items...)
	return d
}
