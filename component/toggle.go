package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Toggle is an icon-or-label button with an on/off state (the kit Toggle):
// it renders like a ghost button at rest and takes the primary fill while on.
type Toggle struct {
	label    string
	icon     string
	on       bool
	disabled bool
	size     Size
	onChange func(on bool, w *gpui.Window)
	root     *elements.Div
}

// NewToggle creates a Toggle with the given label.
func NewToggle(label string) *Toggle {
	return &Toggle{label: label, size: SizeMd}
}

// Icon sets a leading lucide icon by name.
func (t *Toggle) Icon(name string) *Toggle { t.icon = name; return t }

// Size switches the size step.
func (t *Toggle) Size(s Size) *Toggle { t.size = s; return t }

// OnChange registers the handler fired with the new on state on click.
func (t *Toggle) OnChange(f func(on bool, w *gpui.Window)) *Toggle {
	t.onChange = f
	return t
}

// Selected reports the current on state (implements Selectable).
func (t *Toggle) Selected() bool { return t.on }

// SetSelected sets the on state (implements Selectable).
func (t *Toggle) SetSelected(v bool) { t.on = v }

// Disabled reports whether the toggle ignores interaction.
func (t *Toggle) Disabled() bool { return t.disabled }

// SetDisabled enables or disables the toggle.
func (t *Toggle) SetDisabled(v bool) { t.disabled = v }

// ElementID implements gpui.Element.
func (t *Toggle) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (t *Toggle) RequestLayout(w *gpui.Window) {
	t.root = t.build(w)
	if t.root == nil {
		return
	}
	w.RequestLayoutElement(t.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (t *Toggle) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if t.root == nil {
		return
	}
	if node, ok := w.NodeOf(t.root); ok {
		w.PrepaintElement(t.root, node)
		return
	}
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (t *Toggle) Paint(w *gpui.Window) {
	if t.root == nil {
		return
	}
	w.PaintElement(t.root)
}

func (t *Toggle) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	fg := th.Foreground
	bg := gc.TransparentBlack()
	if t.on {
		bg, fg = th.PrimaryBackground, th.PrimaryForeground
	}

	d := elements.NewDiv()
	d.ID(idFor("toggle", t.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.SetGap(def(6))
	st.H(px(t.size.height()))
	st.Px(def(t.size.padding()))
	st.Rounded(abs(t.size.radius()))
	st.TextColor(fg)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.size.fontSize())))
	st.FontWeight(font.FontWeight(500))
	st.BgColor(bg)

	if t.disabled {
		st.TextColor(th.MutedForeground)
		if t.on && !bg.IsTransparent() {
			st.BgColor(bg.Opacity(0.5))
		}
		st.CursorNotAllowed()
	} else {
		st.CursorPointer()
		if t.on {
			d.Hover(func(h *style.StyleRefinement) { h.BgColor(th.PrimaryHover) })
		} else {
			d.Hover(func(h *style.StyleRefinement) { h.BgColor(th.MutedBackground) })
		}
		d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			if t.disabled {
				return
			}
			t.on = !t.on
			if t.onChange != nil {
				t.onChange(t.on, w)
			}
			w.Refresh()
		})
	}

	if t.icon != "" {
		d.Child(iconOf(w, t.icon, t.size.iconSize(), fg))
	}
	if t.label != "" {
		d.Child(elements.NewText(t.label))
	}
	return d
}
