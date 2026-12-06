package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// InputGroup composes an Input (or TextArea) with attached addon elements
// in one joined bordered surface (the kit input-group): the addons share
// the container background and are separated from the field by hairline
// borders instead of carrying their own boxes.
type InputGroup struct {
	leading  gpui.Element
	trailing gpui.Element
	field    gpui.Element
	disabled bool

	root *elements.Div
}

// NewInputGroup creates an empty group; attach the editable field with
// Field and the addons with Leading/Trailing.
func NewInputGroup() *InputGroup { return &InputGroup{} }

// Leading sets the addon rendered before the field (e.g. a protocol chip).
func (g *InputGroup) Leading(e gpui.Element) *InputGroup { g.leading = e; return g }

// Trailing sets the addon rendered after the field (e.g. a unit label).
func (g *InputGroup) Trailing(e gpui.Element) *InputGroup { g.trailing = e; return g }

// Field sets the editable element, typically a *Input or *TextArea. The
// field is flattened (no border of its own) and grows horizontally inside
// the group.
func (g *InputGroup) Field(e gpui.Element) *InputGroup { g.field = e; return g }

// Disabled implements Disableable.
func (g *InputGroup) Disabled() bool { return g.disabled }

// SetDisabled implements Disableable: the disabled state is forwarded to
// the field when it supports it.
func (g *InputGroup) SetDisabled(v bool) {
	g.disabled = v
	if d, ok := g.field.(Disableable); ok {
		d.SetDisabled(v)
	}
}

// ElementID implements gpui.Element.
func (g *InputGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *InputGroup) RequestLayout(w *gpui.Window) { g.root = mountRoot(g.build(w), w) }

// Prepaint implements gpui.Element.
func (g *InputGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *InputGroup) Paint(w *gpui.Window) { g.root.Paint(w) }

func (g *InputGroup) build(w *gpui.Window) *elements.Div {
	t := themed(w)

	// Flatten fill-mode fields so they join the surface seamlessly.
	switch f := g.field.(type) {
	case *Input:
		f.Flat().FillWidth()
	case *TextArea:
		f.Flat().FillWidth()
	}

	d := elements.NewDiv()
	d.ID(idFor("input-group", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.BgColor(t.Background)
	st.SetBorderColor(t.InputBorder)
	st.Border(abs(1))
	st.Rounded(abs(t.RadiusMd))
	st.OverflowHidden()

	if g.leading != nil {
		d.Child(g.addon(w, "leading"))
	}
	if g.field != nil {
		d.Child(g.field)
	}
	if g.trailing != nil {
		d.Child(g.addon(w, "trailing"))
	}
	return d
}

// addon wraps an addon element in the muted separator cell: the leading
// cell carries the hairline on its right edge (before the field), the
// trailing cell on its left edge.
func (g *InputGroup) addon(w *gpui.Window, key string) *elements.Div {
	t := themed(w)
	cell := elements.NewDiv()
	cell.ID(idFor("input-group-addon", key))
	st := cell.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.Px(def(10))
	st.Py(def(4))
	st.BgColor(t.MutedBackground)
	if key == "leading" {
		st.BorderR(abs(1))
	} else {
		st.BorderL(abs(1))
	}
	st.SetBorderColor(t.Border)
	return cell
}
