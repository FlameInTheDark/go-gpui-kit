package component

import (
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ---------------------------------------------------------------------------
// Overlay-batch shared helpers. All helpers are prefixed "ovl" so they
// cannot collide with helpers written for other component batches.
// ---------------------------------------------------------------------------

// ovlApplySurface applies the popover/dialog surface tokens (PopoverBackground,
// border, large radius) to d in place. The styled.go surface helper returns a
// standalone refinement which cannot be merged into a live Div refinement, so
// the same theme tokens are applied here.
func ovlApplySurface(w *gpui.Window, d *elements.Div) {
	t := themed(w)
	st := d.StyleRef()
	st.BgColor(t.PopoverBackground)
	st.SetBorderColor(t.Border)
	st.Border(abs(1))
	st.Rounded(abs(t.RadiusLg))
}

// ovlCloseIconButton renders the small X button used by dialog, sheet and
// notification headers.
func ovlCloseIconButton(w *gpui.Window, onClick func(w *gpui.Window)) *elements.Div {
	t := themed(w)
	b := elements.NewDiv()
	b.ID(idFor("ovl-close", nil))
	bst := b.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.SetSizeUniform(px(24))
	bst.Rounded(abs(6))
	bst.CursorPointer()
	b.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
	b.Child(icons.Svg(icons.IconX, 16, t.MutedForeground))
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { onClick(w) })
	return b
}

// ovlTextButton renders a filled inline push button (used by the alert
// dialog confirm/cancel footer; buttons are rendered here directly with
// theme colors so the overlay batch has no dependency on button.go).
func ovlTextButton(w *gpui.Window, label string, bg, fg, hover gc.Hsla, size float32, onClick func(w *gpui.Window)) *elements.Div {
	b := elements.NewDiv()
	b.ID(idFor("ovl-btn", label))
	bst := b.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.Px(def(12))
	bst.Py(def(6))
	bst.Rounded(abs(6))
	bst.BgColor(bg)
	bst.CursorPointer()
	b.Hover(func(h *style.StyleRefinement) { h.BgColor(hover) })
	b.Child(labelText(label, fg, size))
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { onClick(w) })
	return b
}

// ovlPointInBounds reports whether p lies inside b (inclusive edges).
func ovlPointInBounds(p geometry.Point[geometry.Pixels], b geometry.Bounds[geometry.Pixels]) bool {
	x, y := p.X.AsF32(), p.Y.AsF32()
	return x >= b.Origin.X.AsF32() && x <= b.Origin.X.AsF32()+b.Size.Width.AsF32() &&
		y >= b.Origin.Y.AsF32() && y <= b.Origin.Y.AsF32()+b.Size.Height.AsF32()
}

// ovlScheduleRefresh arms a one-shot refresh after d so delayed state
// transitions (hover-card delays, notification expiry) become visible even
// when the application is idle. Timers are only armed when the host can
// deliver them on the UI thread; single-threaded hosts drive the repaint
// through their own frame loop instead.
func ovlScheduleRefresh(w *gpui.Window, d time.Duration) {
	if w.CanScheduleTimers() {
		w.ScheduleAfter(d, func(w *gpui.Window) { w.Refresh() })
	}
}

// ovlAnchorCorner maps a placement name ("bottom", "top", "left", "right")
// to the Anchored corner plus offset that put the floating surface on that
// side of the anchor point.
func ovlAnchorCorner(placement string, gap float32) (style.AnchorCorner, geometry.Point[geometry.Pixels]) {
	switch placement {
	case "top":
		return style.AnchorCornerBottomLeft, geometry.PointPixels(0, -gap)
	case "top-center":
		return style.AnchorCornerBottomCenter, geometry.PointPixels(0, -gap)
	case "bottom-center":
		return style.AnchorCornerTopCenter, geometry.PointPixels(0, gap)
	case "left":
		return style.AnchorCornerTopRight, geometry.PointPixels(-gap, 0)
	case "right":
		return style.AnchorCornerTopLeft, geometry.PointPixels(gap, 0)
	default: // bottom
		return style.AnchorCornerTopLeft, geometry.PointPixels(0, gap)
	}
}

// ovlAnchorGhost builds the invisible zero-size anchor element that sits on
// the requested edge of the trigger (the Anchored element pins the floating
// surface's corner to this ghost's origin, which yields classic
// below/above/left/right placement without covering the trigger).
func ovlAnchorGhost(id string, placement string) *elements.Div {
	ghost := elements.NewDiv()
	ghost.ID(idFor("ovl-ghost", id))
	gst := ghost.StyleRef()
	gst.Absolute()
	gst.W(px(0))
	gst.H(px(0))
	switch placement {
	case "top":
		gst.Top(px(0))
		gst.Left(px(0))
	case "top-center":
		gst.Top(px(0))
		gst.Left(px(0))
		gst.Right(px(0))
	case "bottom-center":
		gst.Bottom(px(0))
		gst.Left(px(0))
		gst.Right(px(0))
	case "right":
		gst.Top(px(0))
		gst.Right(px(0))
	case "left":
		gst.Top(px(0))
		gst.Left(px(0))
	default: // bottom
		gst.Bottom(px(0))
		gst.Left(px(0))
	}
	return ghost
}

// Dialog is a modal dialog overlay (the kit dialog): a centered surface
// over a dimming layer with a title, optional description, custom content
// and a footer. It closes through the X button and, when modal, through a
// click on the dimming layer.
type Dialog struct {
	title        string
	description  string
	content      gpui.Element
	footer       gpui.Element
	open         bool
	modal        bool
	keyboard     bool
	overlayClose bool
	width        float32
	marginTop    *float32
	centered     bool
	closeButton  bool
	onOpenChange func(open bool, w *gpui.Window)
	onClose      func(w *gpui.Window)

	trapFocused bool
	root        *elements.Div
}

// NewDialog creates a closed modal dialog with the given title.
func NewDialog(title string) *Dialog {
	return &Dialog{title: title, modal: true, keyboard: true, closeButton: true, overlayClose: true, width: 448}
}

// Content sets the body element rendered between description and footer.
func (d *Dialog) Content(e gpui.Element) *Dialog { d.content = e; return d }

// Footer sets the footer element (typically a row of buttons).
func (d *Dialog) Footer(e gpui.Element) *Dialog { d.footer = e; return d }

// Description sets the muted helper text under the title.
func (d *Dialog) Description(s string) *Dialog { d.description = s; return d }

// Open sets the initial open state.
func (d *Dialog) Open(v bool) *Dialog { d.open = v; return d }

// IsOpen reports whether the dialog is currently open.
func (d *Dialog) IsOpen() bool { return d.open }

// SetOpen opens or closes the dialog without firing callbacks (callers
// refresh the window themselves).
func (d *Dialog) SetOpen(v bool) { d.open = v }

// Size sets the dialog width (default 448).
func (d *Dialog) Size(width float32) *Dialog { d.width = width; return d }

// MarginTop sets the distance between the window's top edge and the dialog
// (default: a tenth of the viewport height).
func (d *Dialog) MarginTop(v float32) *Dialog { d.marginTop = &v; return d }

// Centered centers the dialog vertically instead of using the top margin.
func (d *Dialog) Centered(v bool) *Dialog { d.centered = v; return d }

// Keyboard controls whether Escape closes the dialog (default true).
func (d *Dialog) Keyboard(v bool) *Dialog { d.keyboard = v; return d }

// CloseButton controls whether the built-in X button is rendered (default
// true).
func (d *Dialog) CloseButton(v bool) *Dialog { d.closeButton = v; return d }

// Modal controls whether a click on the dimming layer closes the dialog
// (default true).
func (d *Dialog) Modal(v bool) *Dialog { d.modal = v; return d }

// OverlayClosable sets whether a press on the dimming layer closes the
// dialog. Alert dialogs keep the layer as a blocker but ignore those presses.
func (d *Dialog) OverlayClosable(v bool) *Dialog { d.overlayClose = v; return d }

// OnOpenChange registers the open-state change handler (fires for every
// open/close, including the built-in X button and overlay dismissal).
func (d *Dialog) OnOpenChange(f func(open bool, w *gpui.Window)) *Dialog {
	d.onOpenChange = f
	return d
}

// OnClose registers the close handler (fires when the dialog closes).
func (d *Dialog) OnClose(f func(w *gpui.Window)) *Dialog { d.onClose = f; return d }

// ElementID implements gpui.Element.
func (d *Dialog) ElementID() gpui.ElementId {
	if d.root == nil {
		return gpui.ElementId{}
	}
	return d.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (d *Dialog) RequestLayout(w *gpui.Window) { d.root = mountRoot(d.build(w), w) }

// Prepaint implements gpui.Element.
func (d *Dialog) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(d.root, w, bounds)
}

// Paint implements gpui.Element.
func (d *Dialog) Paint(w *gpui.Window) { d.root.Paint(w) }

// setOpen transitions the open state and fires the change/close handlers.
func (d *Dialog) setOpen(v bool, w *gpui.Window) {
	if d.open == v {
		return
	}
	d.open = v
	d.trapFocused = false
	if d.onOpenChange != nil {
		d.onOpenChange(v, w)
	}
	if !v && d.onClose != nil {
		d.onClose(w)
	}
}

func (d *Dialog) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("dialog", d.title))
	if !d.open {
		return root
	}
	t := themed(w)

	overlay := overlayDim(w)
	centerModalPanel(w, overlay, d.centered, d.marginTop)
	if d.modal {
		overlay.Occlude()
		if d.overlayClose {
			overlay.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
				d.setOpen(false, w)
				w.Refresh()
			})
		}
	}
	root.Child(fullWindowOverlay(w, overlay))

	panel := elements.NewDiv()
	panel.ID(idFor("dialog-panel", d.title))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowMd()
	pst.FlexCol()
	pst.SetGap(def(8))
	pst.P(def(16))
	// Clamp the surface to the viewport minus a 16px margin (
	// max_w/max_h against window bounds).
	if vp := w.LogicalContentSize(); vp.Width.AsF32() > 0 && vp.Height.AsF32() > 0 {
		maxW := vp.Width.AsF32() - 32
		maxH := vp.Height.AsF32() - 32
		if maxW < 120 {
			maxW = 120
		}
		if maxH < 120 {
			maxH = 120
		}
		pst.MaxW(px(maxW))
		pst.MaxH(px(maxH))
		pst.OverflowYScroll()
	}
	width := d.width
	if vp := w.LogicalContentSize(); width > vp.Width.AsF32()-32 && vp.Width.AsF32() > 0 {
		width = vp.Width.AsF32() - 32
	}
	if width < 120 {
		width = 120
	}
	pst.W(px(width))
	// Presses on the surface must not reach the overlay's dismiss handler.
	panel.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) { w.StopPropagation() })

	trap := NewFocusTrap(panel)
	if d.keyboard {
		trap.OnEscape(func(w *gpui.Window) {
			d.setOpen(false, w)
			w.Refresh()
		})
	}
	if !d.trapFocused {
		w.Focus(trap.Focus())
		d.trapFocused = true
	}
	overlay.Child(trap)

	header := elements.NewDiv()
	hst := header.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.SetGap(def(8))
	hst.Pr(def(32))
	titleBox := elements.NewDiv()
	tbSt := titleBox.StyleRef()
	tbSt.Flex1()
	tbSt.TextColor(t.Foreground)
	tbSt.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase)))
	tbSt.LineHeight(geometry.RelativeDefinite(1.25))
	tbSt.FontWeight(font.FontWeight(600))
	titleBox.Child(elements.NewText(d.title))
	header.Child(titleBox)
	panel.Child(header)

	if d.closeButton {
		closeBtn := ovlCloseIconButton(w, func(w *gpui.Window) {
			d.setOpen(false, w)
			w.Refresh()
		})
		cst := closeBtn.StyleRef()
		cst.Absolute()
		cst.Top(px(8))
		cst.Right(px(8))
		panel.Child(closeBtn)
	}

	if d.description != "" {
		panel.Child(labelText(d.description, t.MutedForeground, t.FontSizeSm))
	}
	if d.content != nil {
		panel.Child(d.content)
	}
	if d.footer != nil {
		footer := elements.NewDiv()
		fst := footer.StyleRef()
		fst.Flex()
		fst.JustifyEnd()
		fst.SetGap(def(8))
		footer.Child(d.footer)
		panel.Child(footer)
	}
	return root
}
