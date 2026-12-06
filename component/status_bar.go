package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// StatusBar renders a bottom bar (the kit status bar): a themed strip split
// into left, center and right regions. The center aligns by which ends are
// pinned: centered with both, end-aligned with only left, start-aligned
// otherwise.
type StatusBar struct {
	leftItems   []gpui.Element
	centerItems []gpui.Element
	rightItems  []gpui.Element
	height      float32
	background  gc.Hsla
	bgSet       bool
	root        *elements.Div
}

// NewStatusBar creates an empty StatusBar (content height, 28px-ish).
func NewStatusBar() *StatusBar { return &StatusBar{} }

// Left appends an element to the left region.
func (s *StatusBar) Left(e gpui.Element) *StatusBar { s.leftItems = append(s.leftItems, e); return s }

// Right appends an element to the right region.
func (s *StatusBar) Right(e gpui.Element) *StatusBar {
	s.rightItems = append(s.rightItems, e)
	return s
}

// Center appends an element to the center region.
func (s *StatusBar) Center(e gpui.Element) *StatusBar {
	s.centerItems = append(s.centerItems, e)
	return s
}

// Item appends an element to the left role (alias of Left).
func (s *StatusBar) Item(e gpui.Element) *StatusBar { return s.Left(e) }

// RightItem appends an element to the right region (alias of Right).
func (s *StatusBar) RightItem(e gpui.Element) *StatusBar { return s.Right(e) }

// Height sets a fixed bar height in logical pixels; 0 lets it size to the
// content.
func (s *StatusBar) Height(v float32) *StatusBar {
	if v > 0 {
		s.height = v
	}
	return s
}

// Background overrides the default status bar background color.
func (s *StatusBar) Background(c gc.Hsla) *StatusBar { s.background = c; s.bgSet = true; return s }

// ElementID implements gpui.Element.
func (s *StatusBar) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *StatusBar) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *StatusBar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *StatusBar) Paint(w *gpui.Window) { s.root.Paint(w) }

// region builds one flex row of the bar: hidden overflow, centered, gap 8.
// MinW_0 lets a region shrink below its content when the bar narrows; the
// region's OverflowHidden then clips trailing items instead of squeezing
// them into overlap.
func statusBarRegion() *elements.Div {
	d := elements.NewDiv()
	st := d.StyleRef()
	st.Flex()
	st.MinW_0()
	st.ItemsCenter()
	st.OverflowHidden()
	st.SetGap(def(8))
	return d
}

func (s *StatusBar) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("status-bar", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.OverflowHidden()
	st.SetGap(def(8))
	st.Py(def(4))
	st.Px(def(8))
	st.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeXs)))
	if s.height > 0 {
		st.H(px(s.height))
	}
	if s.bgSet {
		st.BgColor(s.background)
	} else {
		st.BgColor(th.StatusBarBackground)
	}
	st.SetBorderColor(th.StatusBarBorder)
	st.BorderT(abs(1))
	st.TextColor(th.MutedForeground)

	hasLeft := len(s.leftItems) > 0
	hasRight := len(s.rightItems) > 0

	if hasLeft {
		left := statusBarRegion()
		left.ID(idFor("status-bar-left", nil))
		left.Children(s.leftItems...)
		d.Child(left)
	}

	center := statusBarRegion()
	center.ID(idFor("status-bar-center", nil))
	cst := center.StyleRef()
	cst.Flex1()
	switch {
	case hasLeft && hasRight:
		cst.JustifyCenter()
	case hasLeft && !hasRight:
		cst.JustifyEnd()
	}
	center.Children(s.centerItems...)
	d.Child(center)

	if hasRight {
		right := statusBarRegion()
		right.ID(idFor("status-bar-right", nil))
		// The pinned right region keeps its natural width; the left region
		// absorbs shrinkage (and clips) so right-aligned status stays visible.
		right.StyleRef().SetFlexShrink0()
		right.Children(s.rightItems...)
		d.Child(right)
	}
	return d
}
