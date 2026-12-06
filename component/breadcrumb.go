package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// breadcrumbChevron passed to Breadcrumb.Separator renders a small
// chevron-right icon instead of a text separator.
const breadcrumbChevron = "chevron"

// Breadcrumb renders a navigation path with separators (the kit breadcrumb).
type Breadcrumb struct {
	parts     []string
	onPart    func(index int, w *gpui.Window)
	separator string
	size      Size
	root      *elements.Div
}

// NewBreadcrumb creates a Breadcrumb from the given path parts. The last part
// is emphasized as the current location.
func NewBreadcrumb(parts ...string) *Breadcrumb {
	return &Breadcrumb{parts: parts, separator: breadcrumbChevron, size: SizeMd}
}

// OnPart registers the handler fired when a part is clicked; it receives the
// part index.
func (b *Breadcrumb) OnPart(f func(index int, w *gpui.Window)) *Breadcrumb {
	b.onPart = f
	return b
}

// Separator sets the separator between parts. The default is a
// chevron-right icon; the special value breadcrumbChevron ("chevron") keeps
// it, any other string is rendered as text.
func (b *Breadcrumb) Separator(s string) *Breadcrumb { b.separator = s; return b }

// Size sets the text size step.
func (b *Breadcrumb) Size(s Size) *Breadcrumb { b.size = s; return b }

// ElementID implements gpui.Element.
func (b *Breadcrumb) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *Breadcrumb) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *Breadcrumb) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *Breadcrumb) Paint(w *gpui.Window) { b.root.Paint(w) }

func (b *Breadcrumb) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("breadcrumb", nil))
	st := root.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(6))
	st.TextColor(th.MutedForeground)

	last := len(b.parts) - 1
	for i, part := range b.parts {
		if i > 0 {
			root.Child(b.buildSeparator(th))
		}
		root.Child(b.buildPart(part, i, i == last, th))
	}
	return root
}

func (b *Breadcrumb) buildSeparator(th *theme.Theme) gpui.Element {
	if b.separator == breadcrumbChevron {
		return icons.Svg(icons.IconChevronRight, b.size.iconSize()-2, th.MutedForeground)
	}
	return navKitText(b.separator, th.MutedForeground, b.size.fontSize(), 0)
}

func (b *Breadcrumb) buildPart(part string, index int, last bool, th *theme.Theme) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("breadcrumb-part", index))
	st := d.StyleRef()
	st.Flex()
	st.TextColor(th.MutedForeground)
	st.TextSize(geometry.PixelsLength(geometry.Px(b.size.fontSize())))
	if last {
		st.TextColor(th.Foreground)
	}
	d.Child(elements.NewText(part))
	if b.onPart != nil {
		st.CursorPointer()
		idx := index
		d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			b.onPart(idx, w)
			w.Refresh()
		})
	}
	return d
}
