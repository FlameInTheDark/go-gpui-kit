package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Empty renders an empty-state placeholder (the kit empty): a centered icon,
// message, optional description and optional action element.
type Empty struct {
	message     string
	icon        string
	description string
	action      gpui.Element
	height      float32
	root        *elements.Div
}

// NewEmpty creates an Empty placeholder with the given message and the
// default inbox icon.
func NewEmpty(message string) *Empty {
	return &Empty{message: message, icon: icons.IconInbox}
}

// Icon overrides the lucide icon name (default inbox); an empty string hides
// the icon.
func (e *Empty) Icon(name string) *Empty { e.icon = name; return e }

// Description sets a smaller secondary line under the message.
func (e *Empty) Description(s string) *Empty { e.description = s; return e }

// Action sets an element (e.g. a Button) rendered under the text.
func (e *Empty) Action(el gpui.Element) *Empty { e.action = el; return e }

// Height fixes the placeholder height in logical pixels; without it the
// container sizes to its content plus vertical padding.
func (e *Empty) Height(v float32) *Empty { e.height = v; return e }

// ElementID implements gpui.Element.
func (e *Empty) ElementID() gpui.ElementId {
	if e.root == nil {
		return gpui.ElementId{}
	}
	return e.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (e *Empty) RequestLayout(w *gpui.Window) { e.root = mountRoot(e.build(w), w) }

// Prepaint implements gpui.Element.
func (e *Empty) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(e.root, w, bounds)
}

// Paint implements gpui.Element.
func (e *Empty) Paint(w *gpui.Window) { e.root.Paint(w) }

func (e *Empty) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("empty", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.ItemsCenter()
	st.JustifyCenter()
	st.W_Full()
	st.MinW(px(0))
	st.Flex1()
	st.SetGap(def(16))
	st.P(def(24))
	st.Rounded(abs(th.RadiusXl))
	// the kit only sets the dashed border style; with no width it is
	// invisible, so the empty state has no default frame.
	st.BorderDashed()
	st.SetBorderColor(th.Border)
	st.TextAlignCenter()
	st.TextColor(th.Foreground)
	if e.height > 0 {
		st.H(px(e.height))
	}

	if e.icon != "" {
		frame := elements.NewDiv()
		fst := frame.StyleRef()
		fst.Flex()
		fst.ItemsCenter()
		fst.JustifyCenter()
		fst.W(px(32))
		fst.H(px(32))
		fst.Mb(px(8))
		fst.Rounded(abs(th.RadiusLg))
		fst.BgColor(th.MutedBackground)
		frame.Child(icons.Svg(icons.IconName(e.icon), 16, th.Foreground))
		root.Child(frame)
	}
	if e.message != "" {
		root.Child(navKitText(e.message, th.Foreground, th.FontSizeSm, 500))
	}
	if e.description != "" {
		root.Child(navKitText(e.description, th.MutedForeground, th.FontSizeSm, 0))
	}
	if e.action != nil {
		root.Child(e.action)
	}
	return root
}
