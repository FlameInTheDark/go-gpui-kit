package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// AlertDialog is the confirmation-dialog variant of Dialog (the kit
// alert-dialog): title, description and built-in buttons. It mirrors the
// this implementation defaults: an OK-only footer centered under the content, no close
// button, and no dismissal when the backdrop is pressed.
type AlertDialog struct {
	title        string
	description  string
	confirmLabel string
	cancelLabel  string
	showCancel   bool
	icon         string
	showIcon     bool
	variant      string // "danger" or "default"
	open         bool
	modal        bool
	keyboard     bool
	width        float32
	marginTop    *float32
	centered     bool
	onOpenChange func(open bool, w *gpui.Window)
	onConfirm    func(w *gpui.Window)
	onCancel     func(w *gpui.Window)

	trapFocused bool
	root        *elements.Div
}

// NewAlertDialog creates a closed confirmation dialog with the given title.
func NewAlertDialog(title string) *AlertDialog {
	return &AlertDialog{
		title:        title,
		confirmLabel: "OK",
		cancelLabel:  "Cancel",
		variant:      "default",
		modal:        true,
		keyboard:     true,
		width:        448,
	}
}

// Description sets the muted helper text under the title.
func (a *AlertDialog) Description(s string) *AlertDialog { a.description = s; return a }

// ConfirmLabel replaces the confirm button label (default "OK").
func (a *AlertDialog) ConfirmLabel(s string) *AlertDialog { a.confirmLabel = s; return a }

// CancelLabel replaces the cancel button label (default "Cancel").
func (a *AlertDialog) CancelLabel(s string) *AlertDialog { a.cancelLabel = s; return a }

// Confirm shows both the Cancel and confirm buttons (the kit
// AlertDialog.confirm). Without it the footer is OK-only.
func (a *AlertDialog) Confirm() *AlertDialog { a.showCancel = true; return a }

// ShowCancel controls the Cancel button (default false).
func (a *AlertDialog) ShowCancel(v bool) *AlertDialog { a.showCancel = v; return a }

// Icon overrides the leading status icon (a lucide icon name).
func (a *AlertDialog) Icon(name string) *AlertDialog { a.icon = name; return a }

// ShowIcon enables the leading icon slot (default false).
func (a *AlertDialog) ShowIcon(v bool) *AlertDialog { a.showIcon = v; return a }

// Variant selects the confirm button emphasis: "danger" colors it with the
// danger tokens, anything else uses the primary tokens.
func (a *AlertDialog) Variant(v string) *AlertDialog { a.variant = v; return a }

// Open sets the initial open state.
func (a *AlertDialog) Open(v bool) *AlertDialog { a.open = v; return a }

// IsOpen reports whether the dialog is currently open.
func (a *AlertDialog) IsOpen() bool { return a.open }

// SetOpen opens or closes the dialog without firing callbacks.
func (a *AlertDialog) SetOpen(v bool) { a.open = v; a.trapFocused = false }

// Size sets the dialog width (default 448).
func (a *AlertDialog) Size(width float32) *AlertDialog { a.width = width; return a }

// MarginTop sets the distance between the window's top edge and the dialog
// (default: a tenth of the viewport height).
func (a *AlertDialog) MarginTop(v float32) *AlertDialog { a.marginTop = &v; return a }

// Centered centers the dialog vertically instead of using the top margin.
func (a *AlertDialog) Centered(v bool) *AlertDialog { a.centered = v; return a }

// Modal controls whether the backdrop occludes the page (default true).
// Alert dialogs never close when the backdrop is pressed.
func (a *AlertDialog) Modal(v bool) *AlertDialog { a.modal = v; return a }

// Keyboard controls whether Escape closes the dialog (default true).
func (a *AlertDialog) Keyboard(v bool) *AlertDialog { a.keyboard = v; return a }

// OnOpenChange registers the open-state change handler.
func (a *AlertDialog) OnOpenChange(f func(open bool, w *gpui.Window)) *AlertDialog {
	a.onOpenChange = f
	return a
}

// OnConfirm registers the confirm handler (runs before the dialog closes).
func (a *AlertDialog) OnConfirm(f func(w *gpui.Window)) *AlertDialog { a.onConfirm = f; return a }

// OnCancel registers the cancel handler (runs before the dialog closes).
func (a *AlertDialog) OnCancel(f func(w *gpui.Window)) *AlertDialog { a.onCancel = f; return a }

// ElementID implements gpui.Element.
func (a *AlertDialog) ElementID() gpui.ElementId {
	if a.root == nil {
		return gpui.ElementId{}
	}
	return a.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (a *AlertDialog) RequestLayout(w *gpui.Window) {
	a.root = mountRoot(a.build(w), w)
}

// Prepaint implements gpui.Element.
func (a *AlertDialog) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(a.root, w, bounds)
}

// Paint implements gpui.Element.
func (a *AlertDialog) Paint(w *gpui.Window) { a.root.Paint(w) }

// setOpen transitions the open state and fires the change handler.
func (a *AlertDialog) setOpen(v bool, w *gpui.Window) {
	if a.open == v {
		return
	}
	a.open = v
	a.trapFocused = false
	if a.onOpenChange != nil {
		a.onOpenChange(v, w)
	}
}

// confirmColors resolves the confirm button colors for the variant.
func (a *AlertDialog) confirmColors(w *gpui.Window) (bg, fg, hover gc.Hsla) {
	t := themed(w)
	if a.variant == "danger" {
		return t.DangerBackground, t.DangerForeground, t.DangerHover
	}
	return t.PrimaryBackground, t.PrimaryForeground, t.PrimaryHover
}

func (a *AlertDialog) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("alert-dialog", a.title))
	if !a.open {
		return root
	}
	t := themed(w)

	overlay := overlayDim(w)
	centerModalPanel(w, overlay, a.centered, a.marginTop)
	if a.modal {
		// Alert dialogs deliberately do not close on a backdrop press
		// (close_on_backdrop_press(false)); the layer only
		// occludes the page behind it.
		overlay.Occlude()
	}
	root.Child(fullWindowOverlay(w, overlay))

	panel := elements.NewDiv()
	panel.ID(idFor("alert-dialog-panel", a.title))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowMd()
	pst.FlexCol()
	pst.SetGap(def(16))
	pst.P(def(16))
	width := a.width
	if vp := w.LogicalContentSize(); vp.Width.AsF32() > 0 && width > vp.Width.AsF32()-32 {
		width = vp.Width.AsF32() - 32
	}
	if width < 120 {
		width = 120
	}
	pst.W(px(width))
	if vp := w.LogicalContentSize(); vp.Height.AsF32() > 0 {
		pst.MaxH(px(vp.Height.AsF32() - 32))
		pst.OverflowYScroll()
	}
	panel.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) { w.StopPropagation() })

	trap := NewFocusTrap(panel)
	if a.keyboard {
		trap.OnEscape(func(w *gpui.Window) {
			a.setOpen(false, w)
			w.Refresh()
		})
	}
	if !a.trapFocused {
		w.Focus(trap.Focus())
		a.trapFocused = true
	}
	overlay.Child(trap)

	header := elements.NewDiv()
	hst := header.StyleRef()
	hst.Flex()
	hst.ItemsStart()
	hst.SetGap(def(12))
	if a.showIcon {
		iconName := a.icon
		if iconName == "" {
			iconName = alertDefaultIcon(alertVariantForDialog(a.variant))
		}
		header.Child(icons.Svg(iconName, 20, alertAccent(w, alertVariantForDialog(a.variant))))
	}
	textCol := elements.NewDiv()
	tst := textCol.StyleRef()
	tst.FlexCol()
	tst.Flex1()
	tst.SetGap(def(4))
	if a.title != "" {
		titleBox := elements.NewDiv()
		titleSt := titleBox.StyleRef()
		titleSt.TextColor(t.Foreground)
		titleSt.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase)))
		titleSt.LineHeight(geometry.RelativeDefinite(1.25))
		titleSt.FontWeight(font.FontWeight(600))
		titleBox.Child(elements.NewText(a.title))
		textCol.Child(titleBox)
	}
	if a.description != "" {
		textCol.Child(labelText(a.description, t.MutedForeground, t.FontSizeSm))
	}
	header.Child(textCol)
	panel.Child(header)

	footer := elements.NewDiv()
	fst := footer.StyleRef()
	fst.Flex()
	fst.JustifyCenter()
	fst.SetGap(def(8))
	if a.showCancel {
		footer.Child(ovlTextButton(w, a.cancelLabel, t.ButtonBackground, t.ButtonForeground, t.ButtonHover, t.FontSizeSm, func(w *gpui.Window) {
			if a.onCancel != nil {
				a.onCancel(w)
			}
			a.setOpen(false, w)
			w.Refresh()
		}))
	}
	bg, fg, hover := a.confirmColors(w)
	footer.Child(ovlTextButton(w, a.confirmLabel, bg, fg, hover, t.FontSizeSm, func(w *gpui.Window) {
		if a.onConfirm != nil {
			a.onConfirm(w)
		}
		a.setOpen(false, w)
		w.Refresh()
	}))
	panel.Child(footer)
	return root
}

// alertVariantForDialog maps the AlertDialog variant string to an AlertVariant
// for icon/color selection.
func alertVariantForDialog(v string) AlertVariant {
	if v == "danger" {
		return AlertError
	}
	return AlertDefault
}
