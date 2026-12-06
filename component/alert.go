package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// AlertVariant enumerates the semantic kinds of Alert and Notification.
type AlertVariant int

// Alert variants.
const (
	AlertDefault AlertVariant = iota
	AlertInfo
	AlertSuccess
	AlertWarning
	AlertDanger
	// AlertError is the name for the danger/error variant.
	AlertError = AlertDanger
)

// alertAccent returns the semantic accent color of the variant.
func alertAccent(w *gpui.Window, v AlertVariant) gc.Hsla {
	t := themed(w)
	switch v {
	case AlertInfo:
		return t.InfoBackground
	case AlertSuccess:
		return t.SuccessBackground
	case AlertWarning:
		return t.WarningBackground
	case AlertDanger:
		return t.DangerBackground
	default:
		return t.Foreground
	}
}

// alertDefaultIcon returns the variant's default lucide icon name.
func alertDefaultIcon(v AlertVariant) string {
	switch v {
	case AlertInfo:
		return icons.IconInfo
	case AlertSuccess:
		return icons.IconCircleCheck
	case AlertWarning:
		return icons.IconTriangleAlert
	case AlertDanger:
		return icons.IconCircleX
	default:
		return icons.IconInfo
	}
}

// Alert is an inline callout (the kit alert): icon, message and optional
// title/content/action rendered on a tinted semantic background with a
// semantic border.
type Alert struct {
	message string
	variant AlertVariant
	title   string
	icon    string
	content gpui.Element
	action  gpui.Element
	onClose func(w *gpui.Window)
	size    Size
	banner  bool
	visible bool

	root *elements.Div
}

// NewAlert creates a default-variant alert with the given message.
func NewAlert(message string) *Alert {
	return &Alert{message: message, size: SizeMd, visible: true}
}

// NewAlertInfo creates an info-variant alert.
func NewAlertInfo(message string) *Alert {
	return &Alert{message: message, variant: AlertInfo, size: SizeMd, visible: true}
}

// NewAlertSuccess creates a success-variant alert.
func NewAlertSuccess(message string) *Alert {
	return &Alert{message: message, variant: AlertSuccess, size: SizeMd, visible: true}
}

// NewAlertWarning creates a warning-variant alert.
func NewAlertWarning(message string) *Alert {
	return &Alert{message: message, variant: AlertWarning, size: SizeMd, visible: true}
}

// NewAlertError creates an error-variant alert.
func NewAlertError(message string) *Alert {
	return &Alert{message: message, variant: AlertError, size: SizeMd, visible: true}
}

// Size sets the alert size step (default SizeMd).
func (a *Alert) Size(s Size) *Alert { a.size = s; return a }

// Variant switches the semantic variant (default AlertDefault).
func (a *Alert) Variant(v AlertVariant) *Alert { a.variant = v; return a }

// Banner renders a full-width, square-cornered strip and hides the title.
func (a *Alert) Banner() *Alert { a.banner = true; return a }

// Visible(false) hides the alert entirely (default true).
func (a *Alert) Visible(v bool) *Alert { a.visible = v; return a }

// Title sets the bold heading above the message.
func (a *Alert) Title(s string) *Alert { a.title = s; return a }

// Icon overrides the variant's default lucide icon name.
func (a *Alert) Icon(name string) *Alert { a.icon = name; return a }

// Content sets an extra element rendered below the message.
func (a *Alert) Content(e gpui.Element) *Alert { a.content = e; return a }

// Action sets an inline action element rendered on the right edge.
func (a *Alert) Action(e gpui.Element) *Alert { a.action = e; return a }

// OnClose registers the close handler; setting it adds the X button.
func (a *Alert) OnClose(f func(w *gpui.Window)) *Alert { a.onClose = f; return a }

// ElementID implements gpui.Element.
func (a *Alert) ElementID() gpui.ElementId {
	if a.root == nil {
		return gpui.ElementId{}
	}
	return a.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (a *Alert) RequestLayout(w *gpui.Window) { a.root = mountRoot(a.build(w), w) }

// Prepaint implements gpui.Element.
func (a *Alert) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(a.root, w, bounds)
}

// Paint implements gpui.Element.
func (a *Alert) Paint(w *gpui.Window) { a.root.Paint(w) }

func (a *Alert) build(w *gpui.Window) *elements.Div {
	if !a.visible {
		return elements.NewDiv()
	}
	t := themed(w)

	var fg, bg, border gc.Hsla
	switch a.variant {
	case AlertInfo:
		fg, bg, border = t.InfoBackground, t.InfoBackground.Opacity(0.04), t.InfoBackground.Opacity(0.3)
	case AlertSuccess:
		fg, bg, border = t.SuccessBackground, t.SuccessBackground.Opacity(0.04), t.SuccessBackground.Opacity(0.3)
	case AlertWarning:
		fg, bg, border = t.WarningBackground, t.WarningBackground.Opacity(0.04), t.WarningBackground.Opacity(0.3)
	case AlertDanger:
		fg, bg, border = t.DangerBackground, t.DangerBackground.Opacity(0.04), t.DangerBackground.Opacity(0.3)
	default:
		fg, bg, border = t.Foreground, t.Background, t.Border
	}

	radius, paddingX, paddingY, gap := t.Radius, float32(16), float32(10), float32(12)
	switch a.size {
	case SizeXs:
		radius, paddingX, paddingY, gap = t.Radius, 12, 6, 6
	case SizeSm:
		radius, paddingX, paddingY, gap = t.Radius, 12, 8, 6
	case SizeLg, SizeXl:
		radius, paddingX, paddingY, gap = t.RadiusLg, 20, 14, 12
	}

	root := elements.NewDiv()
	root.ID(idFor("alert", a.message))
	st := root.StyleRef()
	st.Flex()
	st.JustifyBetween()
	st.SetGap(def(gap))
	st.W_Full()
	st.Px(def(paddingX))
	st.Py(def(paddingY))
	st.TextColor(fg)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	st.BgColor(bg)
	st.SetBorderColor(border)
	st.Border(abs(1))
	if a.banner {
		st.ItemsCenter()
	} else {
		st.ItemsStart()
		st.Rounded(abs(radius))
	}

	inner := elements.NewDiv()
	ist := inner.StyleRef()
	ist.Flex()
	ist.Flex1()
	ist.SetGap(def(gap))
	ist.OverflowHidden()
	if a.banner {
		ist.ItemsCenter()
	}

	iconName := a.icon
	if iconName == "" {
		iconName = alertDefaultIcon(a.variant)
	}
	iconBox := elements.NewDiv()
	ibst := iconBox.StyleRef()
	if !a.banner {
		ibst.Mt(px(5))
	}
	iconBox.Child(icons.Svg(iconName, a.size.iconSize(), fg))
	inner.Child(iconBox)

	textCol := elements.NewDiv()
	tcSt := textCol.StyleRef()
	tcSt.FlexCol()
	tcSt.Flex1()
	tcSt.SetGap(def(12))
	tcSt.OverflowHidden()
	if a.title != "" && !a.banner {
		titleBox := elements.NewDiv()
		tSt := titleBox.StyleRef()
		tSt.W_Full()
		tSt.Truncate()
		tSt.FontWeight(font.FontWeight(600))
		titleBox.Child(elements.NewText(a.title))
		textCol.Child(titleBox)
	}
	textCol.Child(labelText(a.message, fg, t.FontSizeSm))
	if a.content != nil {
		textCol.Child(a.content)
	}
	inner.Child(textCol)
	root.Child(inner)

	if a.action != nil {
		root.Child(a.action)
	}
	if a.onClose != nil {
		close := elements.NewDiv()
		close.ID(idFor("alert-close", a.message))
		cst := close.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.P(def(2))
		cst.Rounded(abs(t.Radius))
		cst.CursorPointer()
		close.Hover(func(hs *style.StyleRefinement) { hs.BgColor(bg.Opacity(0.8)) })
		close.Active(func(as *style.StyleRefinement) { as.BgColor(bg.Opacity(0.9)) })
		closeSize := a.size.iconSize()
		if closeSize < 16 {
			closeSize = 16
		}
		close.Child(icons.Svg(icons.IconX, closeSize, fg))
		close.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			a.onClose(w)
			w.Refresh()
		})
		root.Child(close)
	}
	return root
}
