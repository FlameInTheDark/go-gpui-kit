package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// ButtonGroup joins multiple Buttons into a single segmented control
// (the kit ButtonGroup): the first button keeps only its leading corners,
// the last only its trailing corners, so the row reads as one control.
type ButtonGroup struct {
	buttons    []*Button
	vertical   bool
	size       Size
	hasSize    bool
	variant    ButtonVariant
	hasVariant bool
	disabled   bool
	root       *elements.Div
}

// NewButtonGroup creates a group from the given buttons.
func NewButtonGroup(buttons ...*Button) *ButtonGroup {
	return &ButtonGroup{buttons: buttons}
}

// Size applies a size step to every button of the group.
func (g *ButtonGroup) Size(s Size) *ButtonGroup { g.size = s; g.hasSize = true; return g }

// Variant applies a variant to every button of the group.
func (g *ButtonGroup) Variant(v ButtonVariant) *ButtonGroup {
	g.variant = v
	g.hasVariant = true
	return g
}

// Vertical stacks the buttons top to bottom instead of left to right.
func (g *ButtonGroup) Vertical() *ButtonGroup { g.vertical = true; return g }

// Disabled reports whether the group ignores interaction.
func (g *ButtonGroup) Disabled() bool { return g.disabled }

// SetDisabled enables or disables the whole group (a disabled group
// disables every child).
func (g *ButtonGroup) SetDisabled(v bool) { g.disabled = v }

// ElementID implements gpui.Element.
func (g *ButtonGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (g *ButtonGroup) RequestLayout(w *gpui.Window) {
	g.root = g.build(w)
	if g.root == nil {
		return
	}
	w.RequestLayoutElement(g.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (g *ButtonGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if g.root == nil {
		return
	}
	if node, ok := w.NodeOf(g.root); ok {
		w.PrepaintElement(g.root, node)
		return
	}
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (g *ButtonGroup) Paint(w *gpui.Window) {
	if g.root == nil {
		return
	}
	w.PaintElement(g.root)
}

func (g *ButtonGroup) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("button-group", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	if g.vertical {
		st.FlexCol()
		st.JustifyCenter()
	}
	st.OverflowHidden()

	n := len(g.buttons)
	for i, b := range g.buttons {
		if g.hasSize {
			b.Size(g.size)
		}
		if g.hasVariant {
			b.Variant(g.variant)
		}
		if g.disabled {
			b.SetDisabled(true)
		}
		if n > 1 {
			b.setGroupCorners(i == 0, i == n-1, g.vertical)
		}
		d.Child(b)
	}
	return d
}
