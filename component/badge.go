package component

import (
	"fmt"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// BadgeVariant enumerates the semantic colors of Badge and Tag (the kit
// status variants). BadgeOutline draws an outlined neutral pill.
type BadgeVariant int

// Badge/Tag variants.
const (
	BadgePrimary BadgeVariant = iota
	BadgeSecondary
	BadgeDanger
	BadgeSuccess
	BadgeWarning
	BadgeInfo
	BadgeOutline
)

// badgeVariantColors resolves the background/foreground pair of a variant.
func badgeVariantColors(w *gpui.Window, v BadgeVariant) (bg, fg gc.Hsla, bordered bool) {
	t := themed(w)
	switch v {
	case BadgePrimary:
		return t.PrimaryBackground, t.PrimaryForeground, false
	case BadgeDanger:
		return t.DangerBackground, t.DangerForeground, false
	case BadgeSuccess:
		return t.SuccessBackground, t.SuccessForeground, false
	case BadgeWarning:
		return t.WarningBackground, t.WarningForeground, false
	case BadgeInfo:
		return t.InfoBackground, t.InfoForeground, false
	case BadgeOutline:
		return gc.TransparentBlack(), t.MutedForeground, true
	default:
		return t.SecondaryBackground, t.SecondaryForeground, false
	}
}

// OverlayBadge is the kit Badge: a count/dot/icon bubble pinned
// to the top-right corner of a wrapped child (an avatar, bell icon, ...).
// The pill-shaped Badge above is the status chip equivalent of a Tag.
type OverlayBadge struct {
	count    int
	max      int
	dot      bool
	icon     string
	color    gc.Hsla
	hasColor bool
	size     Size
	large    bool
	child    gpui.Element

	root *elements.Div
}

// NewOverlayBadge creates an empty overlay badge (max 99).
func NewOverlayBadge() *OverlayBadge {
	return &OverlayBadge{max: 99, size: SizeMd}
}

// Count shows the given number; values above Max render "Max+".
func (b *OverlayBadge) Count(n int) *OverlayBadge { b.count = n; return b }

// Max caps the displayed count (default 99).
func (b *OverlayBadge) Max(n int) *OverlayBadge { b.max = n; return b }

// Dot shows a small dot instead of a number.
func (b *OverlayBadge) Dot() *OverlayBadge { b.dot = true; return b }

// Icon shows the given lucide icon in a small bubble.
func (b *OverlayBadge) Icon(name string) *OverlayBadge { b.icon = name; return b }

// Color overrides the bubble background (default Red).
func (b *OverlayBadge) Color(c gc.Hsla) *OverlayBadge { b.color = c; b.hasColor = true; return b }

// Size switches the bubble size step.
func (b *OverlayBadge) Size(s Size) *OverlayBadge { b.size = s; return b }

// Large uses the 24px bubble size.
func (b *OverlayBadge) Large() *OverlayBadge { b.large = true; return b }

// Child sets the element the badge is pinned to.
func (b *OverlayBadge) Child(e gpui.Element) *OverlayBadge { b.child = e; return b }

// ElementID implements gpui.Element.
func (b *OverlayBadge) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *OverlayBadge) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *OverlayBadge) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *OverlayBadge) Paint(w *gpui.Window) { b.root.Paint(w) }

func (b *OverlayBadge) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("overlay-badge", nil))
	st := root.StyleRef()
	st.Relative()
	st.Flex()
	if b.child != nil {
		root.Child(b.child)
	}

	visible := b.dot || b.icon != "" || b.count > 0
	if !visible {
		return root
	}
	color := t.Red
	if b.hasColor {
		color = b.color
	}
	bubble := elements.NewDiv()
	bubble.ID(idFor("overlay-badge-bubble", nil))
	bst := bubble.StyleRef()
	bst.Absolute()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.BgColor(color)
	bst.TextColor(gc.RGB(0xffffff).Hsla())
	bst.Rounded_Full()

	switch {
	case b.dot:
		// A 6px dot sits in the top-right corner, flush with the child box.
		bst.Top(px(0))
		bst.Right(px(0))
		bst.SetSizeUniform(px(6))
	case b.icon != "":
		// The icon bubble is pinned to the bottom-right corner and ringed in
		// the surface color, matching the badge.
		size := b.bubbleSize()
		bst.Bottom(px(0))
		bst.Right(px(0))
		bst.SetSizeUniform(px(size))
		bst.Border(abs(1))
		bst.SetBorderColor(t.Background)
		bubble.Child(iconOf(w, b.icon, size*0.65, gc.RGB(0xffffff).Hsla()))
	default:
		text := fmt.Sprintf("%d", b.count)
		if b.count > b.max {
			text = fmt.Sprintf("%d+", b.max)
		}
		bst.Top(px(-4))
		bst.Right(px(-4))
		bst.MinW(px(b.numberMinWidth()))
		bst.H(px(b.numberHeight()))
		bst.Px(def(4))
		bst.TextSize(geometry.PixelsLength(geometry.Px(b.numberFontSize())))
		bubble.Child(elements.NewText(text))
	}
	root.Child(bubble)
	return root
}

// numberHeight resolves the count bubble height for the size step.
func (b *OverlayBadge) numberHeight() float32 {
	if b.large || b.size == SizeLg {
		return 20
	}
	if b.size == SizeXs || b.size == SizeSm {
		return 12
	}
	return 16
}

// numberMinWidth resolves the minimum count bubble width for the size step.
func (b *OverlayBadge) numberMinWidth() float32 {
	if b.large || b.size == SizeLg {
		return 18
	}
	if b.size == SizeXs || b.size == SizeSm {
		return 10
	}
	return 14
}

// numberFontSize resolves the count bubble font size for the size step.
func (b *OverlayBadge) numberFontSize() float32 {
	if b.large || b.size == SizeLg {
		return 11
	}
	if b.size == SizeXs || b.size == SizeSm {
		return 9
	}
	return 10
}

// bubbleSize resolves the icon bubble diameter for the size step.
func (b *OverlayBadge) bubbleSize() float32 {
	if b.large || b.size == SizeLg {
		return 24
	}
	if b.size == SizeXs || b.size == SizeSm {
		return 10
	}
	return 16
}

type Badge struct {
	label   string
	variant BadgeVariant
	size    Size
	icon    string
	onClick func(ev gpui.ClickEvent, w *gpui.Window)
	root    *elements.Div
}

// NewBadge creates a Badge with the given label (variant BadgeSecondary,
// size SizeSm).
func NewBadge(label string) *Badge {
	return &Badge{label: label, variant: BadgeSecondary, size: SizeSm}
}

// Variant switches the semantic color scheme.
func (b *Badge) Variant(v BadgeVariant) *Badge { b.variant = v; return b }

// Size switches the pill height (only the Xs/Sm steps are honored).
func (b *Badge) Size(s Size) *Badge {
	if s == SizeXs {
		b.size = SizeXs
	} else {
		b.size = SizeSm
	}
	return b
}

// Icon sets a lucide icon rendered before the label.
func (b *Badge) Icon(name string) *Badge { b.icon = name; return b }

// OnClick registers an optional click handler (adds a pointer cursor).
func (b *Badge) OnClick(f func(ev gpui.ClickEvent, w *gpui.Window)) *Badge {
	b.onClick = f
	return b
}

// ElementID implements gpui.Element.
func (b *Badge) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (b *Badge) RequestLayout(w *gpui.Window) {
	b.root = b.build(w)
	if b.root == nil {
		return
	}
	w.RequestLayoutElement(b.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (b *Badge) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if b.root == nil {
		return
	}
	if node, ok := w.NodeOf(b.root); ok {
		w.PrepaintElement(b.root, node)
		return
	}
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (b *Badge) Paint(w *gpui.Window) {
	if b.root == nil {
		return
	}
	w.PaintElement(b.root)
}

func (b *Badge) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	bg, fg, bordered := badgeVariantColors(w, b.variant)

	d := elements.NewDiv()
	d.ID(idFor("badge", b.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(4))
	st.Rounded_Full()
	st.BgColor(bg)
	st.TextColor(fg)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
	st.Px(def(7))
	st.Py(def(2))
	if b.size == SizeXs {
		st.H(px(16))
		st.Px(def(5))
	} else {
		st.H(px(20))
	}
	if bordered {
		st.SetBorderColor(t.Border)
		st.Border(abs(1))
	}
	if b.onClick != nil {
		st.CursorPointer()
		d.OnClick(b.onClick)
	}
	if b.icon != "" {
		d.Child(iconOf(w, b.icon, 11, fg))
	}
	d.Child(elements.NewText(b.label))
	return d
}
