package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// ToggleGroup lays out a set of Toggles (the kit ToggleGroup). In
// single-select mode picking one toggle deselects the others.
type ToggleGroup struct {
	toggles           []*Toggle
	size              Size
	hasSize           bool
	vertical          bool
	single            bool
	onSelectionChange func(selected []bool, w *gpui.Window)

	// wrappers records the observers already installed on each toggle, so
	// wrapping happens once per toggle instead of once per frame.
	wrappers map[*Toggle]func(bool, *gpui.Window)

	root *elements.Div
}

// NewToggleGroup creates a group from the given toggles.
func NewToggleGroup(toggles ...*Toggle) *ToggleGroup {
	g := &ToggleGroup{toggles: toggles}
	g.observeAll()
	return g
}

// Size applies a size step to every toggle of the group.
func (g *ToggleGroup) Size(s Size) *ToggleGroup { g.size = s; g.hasSize = true; return g }

// Vertical stacks the toggles top to bottom instead of left to right.
func (g *ToggleGroup) Vertical() *ToggleGroup { g.vertical = true; return g }

// SingleSelect makes picking one toggle deselect the others.
func (g *ToggleGroup) SingleSelect() *ToggleGroup {
	g.single = true
	g.observeAll()
	return g
}

// OnSelectionChange registers the handler fired with the on/off state of
// every toggle whenever one of them changes.
func (g *ToggleGroup) OnSelectionChange(f func(selected []bool, w *gpui.Window)) *ToggleGroup {
	g.onSelectionChange = f
	g.observeAll()
	return g
}

// observeAll installs the group observer on every toggle exactly once. The
// wrapper forwards to the toggle's own handler, applies the single-select
// rule and reports the new selection. Toggles whose OnChange is replaced
// after the group observed them stop reporting to the group.
func (g *ToggleGroup) observeAll() {
	if g.wrappers == nil {
		g.wrappers = map[*Toggle]func(bool, *gpui.Window){}
	}
	for _, t := range g.toggles {
		if _, ok := g.wrappers[t]; ok {
			continue
		}
		orig := t.onChange
		wrapper := func(on bool, w *gpui.Window) {
			if on && g.single {
				for _, o := range g.toggles {
					if o != t {
						o.SetSelected(false)
					}
				}
			}
			if orig != nil {
				orig(on, w)
			}
			if g.onSelectionChange != nil {
				g.onSelectionChange(g.selection(), w)
			}
			w.Refresh()
		}
		g.wrappers[t] = wrapper
		t.OnChange(wrapper)
	}
}

// selection snapshots the on/off state of every toggle.
func (g *ToggleGroup) selection() []bool {
	out := make([]bool, len(g.toggles))
	for i, t := range g.toggles {
		out[i] = t.Selected()
	}
	return out
}

// ElementID implements gpui.Element.
func (g *ToggleGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (g *ToggleGroup) RequestLayout(w *gpui.Window) {
	g.root = g.build(w)
	if g.root == nil {
		return
	}
	w.RequestLayoutElement(g.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds (a direct Prepaint call
// would leave ElementBounds empty and the div would paint nothing).
func (g *ToggleGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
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
func (g *ToggleGroup) Paint(w *gpui.Window) {
	if g.root == nil {
		return
	}
	w.PaintElement(g.root)
}

func (g *ToggleGroup) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("toggle-group", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	if g.vertical {
		st.FlexCol()
	} else {
		st.SetGap(def(2))
	}
	if g.hasSize {
		for _, t := range g.toggles {
			t.Size(g.size)
		}
	}
	for _, t := range g.toggles {
		d.Child(t)
	}
	return d
}
