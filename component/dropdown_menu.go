package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// DropdownMenu is a trigger plus an anchored PopupMenu (upstream
// DropdownMenu / DropdownMenuPopover): clicking the trigger toggles the
// menu, a press outside closes it, and Escape/activation dismiss through
// the PopupMenu (focus returns to whatever held it before opening).
// Create it once outside render; the menu instance is reused across opens.
type DropdownMenu struct {
	trigger      gpui.Element
	menu         *PopupMenu
	anchor       style.AnchorCorner
	controlled   bool
	open         bool
	internalOpen bool
	onOpenChange func(open bool, w *gpui.Window)
	anchorID     string

	root *elements.Div
}

// NewDropdownMenu wraps trigger with a popup showing menu below it
// (anchored TopLeft, like upstream's default). The menu's own
// outside-dismiss is handed to the wrapper, and its dismissal handler is
// chained to close this dropdown.
func NewDropdownMenu(trigger gpui.Element, menu *PopupMenu) *DropdownMenu {
	if menu == nil {
		menu = NewPopupMenu()
	}
	dm := &DropdownMenu{
		trigger:  trigger,
		menu:     menu,
		anchor:   style.AnchorCornerTopLeft,
		anchorID: ovlNextAnchorID("dropdown-menu"),
	}
	menu.dismissOnOutside = false
	// A Button trigger toggles through its own click handler (chained
	// once): the framework delivers clicks to the innermost clickable and
	// stops propagation, so an ancestor wrapper handler would never fire
	// for a Button (the upstream Button::dropdown_menu path). Set the
	// button's OnClick before wrapping if it must run too — the chain
	// preserves an earlier handler.
	if btn, ok := trigger.(*Button); ok && btn.dropdownMenu == nil {
		btn.dropdownMenu = dm
		userClick := btn.onClick
		btn.onClick = func(ev gpui.ClickEvent, win *gpui.Window) {
			if userClick != nil {
				userClick(ev, win)
			}
			dm.setOpen(!dm.IsOpen(), win)
		}
	}
	prev := menu.onDismiss
	menu.onDismiss = func(w *gpui.Window) {
		if prev != nil {
			prev(w)
		}
		dm.setOpen(false, w)
	}
	menu.hide()
	return dm
}

// DropdownMenu wraps the button with a popup showing menu (upstream
// Button::dropdown_menu).
func (b *Button) DropdownMenu(menu *PopupMenu) *DropdownMenu {
	return NewDropdownMenu(b, menu)
}

// Menu returns the hosted PopupMenu.
func (dm *DropdownMenu) Menu() *PopupMenu { return dm.menu }

// Trigger returns the trigger element.
func (dm *DropdownMenu) Trigger() gpui.Element { return dm.trigger }

// Anchor sets the corner of the menu pinned to the trigger (default
// TopLeft: the menu opens below the trigger, left-aligned).
func (dm *DropdownMenu) Anchor(corner style.AnchorCorner) *DropdownMenu {
	dm.anchor = corner
	return dm
}

// Open controls the popup state: when called the popup shows/hides
// according to v instead of the internal toggle state.
func (dm *DropdownMenu) Open(v bool) *DropdownMenu {
	dm.controlled = true
	dm.open = v
	return dm
}

// IsOpen reports whether the popup is currently shown.
func (dm *DropdownMenu) IsOpen() bool {
	if dm.controlled {
		return dm.open
	}
	return dm.internalOpen
}

// OnOpenChange registers the handler fired whenever the popup opens or
// closes (the bool is the new open state).
func (dm *DropdownMenu) OnOpenChange(f func(open bool, w *gpui.Window)) *DropdownMenu {
	dm.onOpenChange = f
	return dm
}

// ElementID implements gpui.Element.
func (dm *DropdownMenu) ElementID() gpui.ElementId {
	if dm.root == nil {
		return gpui.ElementId{}
	}
	return dm.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (dm *DropdownMenu) RequestLayout(w *gpui.Window) { dm.root = mountRoot(dm.build(w), w) }

// Prepaint implements gpui.Element.
func (dm *DropdownMenu) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(dm.root, w, bounds)
}

// Paint implements gpui.Element.
func (dm *DropdownMenu) Paint(w *gpui.Window) { dm.root.Paint(w) }

func (dm *DropdownMenu) setOpen(open bool, w *gpui.Window) {
	changed := dm.IsOpen() != open
	if dm.controlled {
		dm.open = open
	} else {
		dm.internalOpen = open
	}
	if open {
		if changed {
			// Remember where focus was so dismissing the menu returns
			// there; show() then moves focus into the menu.
			dm.menu.previousFocus = w.Focused()
			dm.menu.triggerFocus = w.Focused()
		}
		dm.menu.open = true
		w.Focus(dm.menu.focus)
	} else {
		dm.menu.hide()
	}
	if changed && dm.onOpenChange != nil {
		dm.onOpenChange(open, w)
	}
	w.Refresh()
}

func (dm *DropdownMenu) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("dropdown-menu", dm.anchorID))
	st := root.StyleRef()
	st.Flex()
	st.Relative()

	wrap := elements.NewDiv()
	wrap.ID(idFor("dropdown-menu-trigger", dm.anchorID))
	wst := wrap.StyleRef()
	wst.Relative()
	wst.Flex()
	wrap.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
		dm.setOpen(!dm.IsOpen(), win)
	})
	if dm.trigger != nil {
		wrap.Child(dm.trigger)
	}
	ghost := dropdownAnchorGhost(dm.anchorID, dm.anchor)
	wrap.Child(ghost)
	root.Child(wrap)

	open := dm.IsOpen()
	if open {
		// A controlled Open(true) reaches the first frame without a
		// setOpen transition; make sure the hosted menu renders.
		dm.menu.open = true
		dm.menu.dismissOnOutside = false
		elements.RegisterAnchor(w, dm.anchorID, ghost)
		corner, off := dropdownAnchorPlacement(dm.anchor)
		anchored := elements.NewAnchored(dm.menu).
			Anchor(dm.anchorID).
			AnchorCorner(corner).
			Offset(off).
			SnapToWindow(true)
		root.Child(elements.NewDeferred(anchored))
	}

	// Presses outside the wrapper (and outside the trigger, handled by the
	// toggle) close the popup.
	root.OnMouseDownOut(func(ev platform.MouseDownEvent, win *gpui.Window) {
		if !open {
			return
		}
		if dm.trigger != nil {
			if tb := win.ElementBounds(dm.trigger); ovlPointInBounds(ev.Position, tb) {
				return
			}
		}
		dm.setOpen(false, win)
	})
	return root
}

// dropdownAnchorGhost builds the zero-size anchor ghost on the trigger
// edge the menu hangs from for the given anchor corner.
func dropdownAnchorGhost(id string, corner style.AnchorCorner) *elements.Div {
	ghost := elements.NewDiv()
	ghost.ID(idFor("ovl-ghost", id))
	gst := ghost.StyleRef()
	gst.Absolute()
	gst.W(px(0))
	gst.H(px(0))
	switch corner {
	case style.AnchorCornerTopRight:
		gst.Bottom(px(0))
		gst.Right(px(0))
	case style.AnchorCornerBottomLeft:
		gst.Top(px(0))
		gst.Left(px(0))
	case style.AnchorCornerBottomRight:
		gst.Top(px(0))
		gst.Right(px(0))
	case style.AnchorCornerTopCenter:
		gst.Bottom(px(0))
		gst.Left(px(0))
		gst.Right(px(0))
	case style.AnchorCornerBottomCenter:
		gst.Top(px(0))
		gst.Left(px(0))
		gst.Right(px(0))
	default: // TopLeft
		gst.Bottom(px(0))
		gst.Left(px(0))
	}
	return ghost
}

// dropdownAnchorPlacement maps the public anchor corner to the Anchored
// corner plus the small gap away from the trigger.
func dropdownAnchorPlacement(corner style.AnchorCorner) (style.AnchorCorner, geometry.Point[geometry.Pixels]) {
	switch corner {
	case style.AnchorCornerBottomLeft, style.AnchorCornerBottomRight, style.AnchorCornerBottomCenter:
		return corner, geometry.PointPixels(0, -4)
	default:
		return corner, geometry.PointPixels(0, 4)
	}
}
