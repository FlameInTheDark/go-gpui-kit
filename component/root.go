package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Root wraps application content with the theme background (the kit Root):
// every window should mount its content inside a Root so theming and window
// borders apply uniformly.
type Root struct {
	content gpui.Element
	rounded bool
	windows bool
	root    *elements.Div
}

// NewRoot creates a Root for the given content element.
func NewRoot(content gpui.Element) *Root { return &Root{content: content} }

// WindowBorder draws the themed window border around the content (for
// custom-decoration windows).
func (r *Root) WindowBorder() *Root { r.windows = true; return r }

// Rounded clips the content with the theme large radius.
func (r *Root) Rounded() *Root { r.rounded = true; return r }

// ElementID implements gpui.Element.
func (r *Root) ElementID() gpui.ElementId {
	if r.root == nil {
		return gpui.ElementId{}
	}
	return r.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (r *Root) RequestLayout(w *gpui.Window) { r.root = mountRoot(r.build(w), w) }

// Prepaint implements gpui.Element.
func (r *Root) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(r.root, w, bounds)
}

// Paint implements gpui.Element.
func (r *Root) Paint(w *gpui.Window) { r.root.Paint(w) }

func (r *Root) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv().Size_Full()
	st := d.StyleRef()
	st.FlexCol()
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase)))
	if r.windows {
		st.SetBorderColor(t.WindowBorder)
		st.Border(abs(1))
	}
	if r.rounded {
		st.Rounded(abs(t.RadiusLg))
		st.OverflowHidden()
	}
	if r.content != nil {
		d.Child(r.content)
	}
	return d
}
