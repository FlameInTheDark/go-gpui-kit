package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Tag is a small status indicator chip: a labeled pill with an optional
// leading icon and an optional removable X (the kit Tag).
type Tag struct {
	label     string
	icon      string
	variant   BadgeVariant
	outline   bool
	color     gc.Hsla
	hasColor  bool
	radius    float32
	hasRadius bool
	size      Size
	disabled  bool
	onRemove  func(w *gpui.Window)
	root      *elements.Div
}

// NewTag creates a Tag with the given label (variant BadgeSecondary).
func NewTag(label string) *Tag {
	return &Tag{label: label, variant: BadgeSecondary, size: SizeSm}
}

// Icon sets a lucide icon rendered before the label.
func (t *Tag) Icon(name string) *Tag { t.icon = name; return t }

// Variant switches the semantic color scheme (BadgeVariant constants).
func (t *Tag) Variant(v BadgeVariant) *Tag { t.variant = v; return t }

// Outline draws the tag on a transparent background with the variant color
// for text and border.
func (t *Tag) Outline() *Tag { t.outline = true; return t }

// Rounded overrides the corner radius in logical pixels.
func (t *Tag) Rounded(r float32) *Tag { t.radius = r; t.hasRadius = true; return t }

// RoundedFull draws a pill-shaped tag.
func (t *Tag) RoundedFull() *Tag { t.radius = 999; t.hasRadius = true; return t }

// Color overrides the pill background (the foreground/border stay themed).
func (t *Tag) Color(c gc.Hsla) *Tag { t.color = c; t.hasColor = true; return t }

// Size switches the size step (Xs/Sm shrink padding and text).
func (t *Tag) Size(s Size) *Tag { t.size = s; return t }

// OnRemove shows a removable X button and fires the handler when clicked;
// the X click never triggers anything else.
func (t *Tag) OnRemove(f func(w *gpui.Window)) *Tag { t.onRemove = f; return t }

// Disabled reports whether the tag ignores interaction.
func (t *Tag) Disabled() bool { return t.disabled }

// SetDisabled enables or disables the tag (a disabled tag grays out and its
// X does nothing).
func (t *Tag) SetDisabled(v bool) { t.disabled = v }

// ElementID implements gpui.Element.
func (t *Tag) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (t *Tag) RequestLayout(w *gpui.Window) {
	t.root = t.build(w)
	if t.root == nil {
		return
	}
	w.RequestLayoutElement(t.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (t *Tag) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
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
func (t *Tag) Paint(w *gpui.Window) {
	if t.root == nil {
		return
	}
	w.PaintElement(t.root)
}

func (t *Tag) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	bg, fg, _ := badgeVariantColors(w, t.variant)
	border := th.Border
	switch t.variant {
	case BadgePrimary:
		border = th.PrimaryBackground
	case BadgeDanger:
		border = th.DangerBackground
	case BadgeSuccess:
		border = th.SuccessBackground
	case BadgeWarning:
		border = th.WarningBackground
	case BadgeInfo:
		border = th.InfoBackground
	}
	if t.outline {
		bg = gc.TransparentBlack()
		switch t.variant {
		case BadgePrimary:
			fg = th.PrimaryBackground
		case BadgeDanger:
			fg = th.DangerBackground
		case BadgeSuccess:
			fg = th.SuccessBackground
		case BadgeWarning:
			fg = th.WarningBackground
		case BadgeInfo:
			fg = th.InfoBackground
		default:
			fg = th.MutedForeground
		}
	}
	if t.hasColor {
		bg = t.color
		border = t.color
	}
	if t.disabled {
		fg = th.MutedForeground
		if !bg.IsTransparent() {
			bg = bg.Opacity(0.5)
		}
	}

	d := elements.NewDiv()
	d.ID(idFor("tag", t.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(4))
	st.BgColor(bg)
	st.TextColor(fg)
	st.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeXs)))
	if t.size == SizeLg {
		st.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeSm)))
	}
	st.SetBorderColor(border)
	st.Border(abs(1))
	if t.hasRadius {
		if t.radius >= 999 {
			st.Rounded_Full()
		} else {
			st.Rounded(abs(t.radius))
		}
	} else if t.size == SizeXs || t.size == SizeSm {
		st.Rounded(abs(th.RadiusMd / 2))
	} else {
		st.Rounded(abs(th.RadiusMd))
	}
	if t.size == SizeXs || t.size == SizeSm {
		st.Px(def(6))
		st.Py(def(2))
	} else {
		st.Px(def(10))
		st.Py(def(4))
	}
	if t.icon != "" {
		d.Child(iconOf(w, t.icon, 12, fg))
	}
	d.Child(elements.NewText(t.label))

	if t.onRemove != nil {
		x := elements.NewDiv()
		x.ID(idFor("tag-remove", t.label))
		xst := x.StyleRef()
		xst.Flex()
		xst.ItemsCenter()
		xst.JustifyCenter()
		xst.Rounded(abs(3))
		xst.SetOpacity(0.7)
		if !t.disabled {
			xst.CursorPointer()
			x.Hover(func(h *style.StyleRefinement) { h.SetOpacity(1) })
			x.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				if t.disabled {
					return
				}
				t.onRemove(w)
				w.Refresh()
			})
		}
		x.Child(iconOf(w, icons.IconX, 11, fg))
		d.Child(x)
	}
	return d
}
