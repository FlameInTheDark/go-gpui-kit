package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Collapsible renders a header that toggles the visibility of a body element
// (the kit collapsible). The chevron points right while closed and down
// while open.
type Collapsible struct {
	header   string
	body     gpui.Element
	open     bool
	chevron  bool
	onToggle func(open bool, w *gpui.Window)
	root     *elements.Div
}

// NewCollapsible creates a Collapsible with the given header text and body
// element, initially closed.
func NewCollapsible(header string, body gpui.Element) *Collapsible {
	return &Collapsible{header: header, body: body, chevron: true}
}

// Open sets the initial open state.
func (c *Collapsible) Open(v bool) *Collapsible { c.open = v; return c }

// IsOpen reports whether the body is currently visible.
func (c *Collapsible) IsOpen() bool { return c.open }

// SetOpen opens or closes the collapsible.
func (c *Collapsible) SetOpen(v bool) { c.open = v }

// OnToggle registers the handler fired after the open state flips.
func (c *Collapsible) OnToggle(f func(open bool, w *gpui.Window)) *Collapsible {
	c.onToggle = f
	return c
}

// Chevron explicitly enables the rotating chevron indicator (already the
// default: chevron-right when closed, chevron-down when open).
func (c *Collapsible) Chevron() *Collapsible { c.chevron = true; return c }

// ElementID implements gpui.Element.
func (c *Collapsible) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Collapsible) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Collapsible) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Collapsible) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *Collapsible) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("collapsible", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.TextColor(th.Foreground)

	header := elements.NewDiv()
	header.ID(idFor("collapsible-header", nil))
	hst := header.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.SetGap(def(8))
	hst.H(px(32))
	hst.Px(def(10))
	hst.Rounded(abs(6))
	hst.CursorPointer()
	hst.TextColor(th.Foreground)
	header.Hover(func(hs *style.StyleRefinement) { hs.BgColor(th.MutedBackground) })
	header.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		c.open = !c.open
		if c.onToggle != nil {
			c.onToggle(c.open, w)
		}
		w.Refresh()
	})
	if c.chevron {
		name := icons.IconChevronRight
		if c.open {
			name = icons.IconChevronDown
		}
		header.Child(icons.Svg(name, 14, th.MutedForeground))
	}
	header.Child(navKitText(c.header, th.Foreground, th.FontSizeSm, 500))
	root.Child(header)

	if c.open && c.body != nil {
		wrap := elements.NewDiv()
		wrap.ID(idFor("collapsible-body", nil))
		wst := wrap.StyleRef()
		wst.FlexCol()
		wst.W_Full()
		wst.Px(def(10))
		wst.Pt(def(4))
		wst.Pb(def(8))
		wrap.Child(c.body)
		root.Child(wrap)
	}
	return root
}
