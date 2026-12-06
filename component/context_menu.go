package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// MenuItem is one entry of a ContextMenu (or a separator row). It converts
// to a PopupMenuItem: Children becomes a submenu, Element a custom-element
// item, Action a typed action dispatched on activation (an OnSelect
// handler, when set, runs instead), and ShowCheck/Checked a right-side
// check mark.
type MenuItem struct {
	// Label is the row text (the accessible name for element items).
	Label string
	// Icon is an optional lucide icon name.
	Icon string
	// Keystroke is the optional right-aligned shortcut text.
	Keystroke string
	// Disabled rows render muted and cannot be selected.
	Disabled bool
	// Danger styles the row with the destructive color.
	Danger bool
	// Selected pre-highlights the row when the menu opens.
	Selected bool
	// ShowCheck reserves the right-side check slot; Checked marks it.
	ShowCheck bool
	Checked   bool
	// Children turns the row into a submenu parent.
	Children []MenuItem
	// Element renders custom row content instead of the label.
	Element gpui.Element
	// Href turns the row into a link item opening the URL in the system
	// handler on activation (unless OnSelect/Action takes precedence).
	Href string
	// Action is a typed action dispatched on activation when OnSelect is nil.
	Action any
	// Separator renders a 1px rule instead of a row (other fields ignored).
	Separator bool
	// OnSelect runs when the row is activated; the menu dismisses after.
	OnSelect func(w *gpui.Window)
}

// ContextMenu is a right-click menu (upstream ContextMenu): the wrapped
// content opens a PopupMenu at the mouse position on right-press (or on
// long-press touch, or Shift+F10 while the pointer is over the trigger).
// The menu is keyboard-navigable, dismisses on Escape/outside press
// restoring the pre-open focus, and an empty menu never opens (the press
// falls through to an enclosing trigger). Create it once outside render.
type ContextMenu struct {
	items        []MenuItem
	open         bool
	pos          geometry.Point[geometry.Pixels]
	width        float32
	anchor       style.AnchorCorner
	content      gpui.Element
	extra        []gpui.Element
	focus        gpui.FocusHandle
	popup        *PopupMenu
	popupFP      string
	initialSel   int
	onOpenChange func(open bool, w *gpui.Window)

	root *elements.Div
}

// NewContextMenu creates a closed menu with the given items. Wrap content
// with Content/Children: a right-press on it opens the menu.
func NewContextMenu(items []MenuItem) *ContextMenu {
	return &ContextMenu{
		items:      items,
		width:      200,
		anchor:     style.AnchorCornerTopLeft,
		focus:      gpui.NewFocusHandle(),
		initialSel: -1,
	}
}

// Content sets the wrapped element whose right-press opens the menu.
func (cm *ContextMenu) Content(e gpui.Element) *ContextMenu { cm.content = e; return cm }

// Children appends more wrapped elements (same behavior as Content).
func (cm *ContextMenu) Children(es ...gpui.Element) *ContextMenu {
	cm.extra = append(cm.extra, es...)
	return cm
}

// Open sets the initial open state.
func (cm *ContextMenu) Open(v bool) *ContextMenu { cm.open = v; return cm }

// IsOpen reports whether the menu is currently open.
func (cm *ContextMenu) IsOpen() bool { return cm.open }

// SetOpen opens or closes the menu without firing callbacks (focus is not
// moved; right-click/long-press/Shift+F10 opening captures and restores it).
func (cm *ContextMenu) SetOpen(v bool) {
	cm.open = v
	if !v && cm.popup != nil {
		cm.popup.hide()
	}
}

// OnOpenChange registers the open-state change handler.
func (cm *ContextMenu) OnOpenChange(f func(open bool, w *gpui.Window)) *ContextMenu {
	cm.onOpenChange = f
	return cm
}

// Width sets the menu width in logical pixels (default 200).
func (cm *ContextMenu) Width(v float32) *ContextMenu { cm.width = v; return cm }

// Anchor sets the corner of the menu pinned to the open position (default
// TopLeft, opening toward the end edge; the menu snaps inside the window
// with an 8px margin).
func (cm *ContextMenu) Anchor(corner style.AnchorCorner) *ContextMenu { cm.anchor = corner; return cm }

// Popup returns the cached PopupMenu the items convert to, building it on
// first use. Configure scrollable/check-side/etc. through it; the items
// rebuild only when the MenuItem set changes.
func (cm *ContextMenu) Popup() *PopupMenu { return cm.ensurePopup() }

// ElementID implements gpui.Element.
func (cm *ContextMenu) ElementID() gpui.ElementId {
	if cm.root == nil {
		return gpui.ElementId{}
	}
	return cm.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (cm *ContextMenu) RequestLayout(w *gpui.Window) {
	cm.root = mountRoot(cm.build(w), w)
}

// Prepaint implements gpui.Element. It also registers the Shift+F10
// keyboard opener for this frame: while the pointer is over the trigger
// (or the trigger handle itself holds focus), Shift+F10 opens the menu at
// the trigger's bottom-start corner, as a right-click would.
func (cm *ContextMenu) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(cm.root, w, bounds)
	w.OnKeyEvent("down", "", func(ev any, phase gpui.DispatchPhase, win *gpui.Window) {
		if phase != gpui.BubblePhase || cm.open {
			return
		}
		kd, ok := ev.(platform.KeyDownEvent)
		if !ok {
			return
		}
		ks := kd.Keystroke
		if ks.Key != "f10" || !ks.Modifiers.Shift {
			return
		}
		b := win.ElementBounds(cm)
		if win.Focused() != cm.focus && !ovlPointInBounds(win.MousePosition(), b) {
			return
		}
		pos := geometry.PointPixels(b.Origin.X.AsF32(), maxF32(b.Origin.Y.AsF32(), b.Origin.Y.AsF32()+b.Size.Height.AsF32()-1))
		if cm.openAt(pos, win) {
			win.StopPropagation()
		}
	})
}

// Paint implements gpui.Element.
func (cm *ContextMenu) Paint(w *gpui.Window) { cm.root.Paint(w) }

// setOpen transitions the open state and fires the change handler.
func (cm *ContextMenu) setOpen(v bool, w *gpui.Window) {
	if cm.open == v {
		return
	}
	cm.open = v
	if !v && cm.popup != nil {
		cm.popup.hide()
	}
	if cm.onOpenChange != nil {
		cm.onOpenChange(v, w)
	}
}

// openAt opens the menu at pos, capturing the currently focused handle
// for restoration on dismiss (keeping an earlier capture while focus is
// still in a previous menu). It reports false when the menu is empty, so
// the press can fall through to an enclosing trigger.
func (cm *ContextMenu) openAt(pos geometry.Point[geometry.Pixels], w *gpui.Window) bool {
	popup := cm.ensurePopup()
	if popup.IsEmpty() {
		return false
	}
	cm.pos = pos
	prev := w.Focused()
	if prev == popup.focus && popup.previousFocus.IsValid() {
		prev = popup.previousFocus
	}
	popup.SetPreviousFocus(prev)
	popup.SetTriggerFocus(cm.focus)
	popup.selected = cm.initialSel
	cm.setOpen(true, w)
	popup.show(w)
	w.Refresh()
	return true
}

func (cm *ContextMenu) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("context-menu", nil))
	rst := root.StyleRef()
	rst.Relative()
	rst.Flex()
	if cm.content != nil {
		root.Child(cm.content)
	}
	for _, e := range cm.extra {
		root.Child(e)
	}
	root.OnRightDown(func(ev platform.MouseDownEvent, win *gpui.Window) {
		if cm.openAt(ev.Position, win) {
			win.StopPropagation()
		}
	})
	// A finger has no right button: a long press opens the menu (unless
	// the press was already claimed, e.g. by text selection).
	root.OnLongPress(func(ev platform.LongPressEvent, win *gpui.Window) {
		if ev.Phase != platform.TouchPhaseStarted || win.DefaultPrevented() {
			return
		}
		if cm.openAt(ev.StartPosition, win) {
			win.PreventDefault()
			win.StopPropagation()
		}
	})
	if cm.open {
		popup := cm.ensurePopup()
		if !popup.IsEmpty() {
			if !popup.open {
				// Programmatic Open(true): show without stealing focus
				// (the press-driven paths focus via openAt).
				popup.open = true
				popup.selected = cm.initialSel
			}
			anch := elements.NewAnchored(popup).
				Position(cm.pos).
				AnchorCorner(cm.anchor).
				SnapToWindowWithMargin(geometry.Edges[geometry.Pixels]{
					Top: geometry.Px(8), Left: geometry.Px(8), Bottom: geometry.Px(8), Right: geometry.Px(8),
				})
			root.Child(elements.NewDeferred(anch))
		}
	}
	return root
}

// ensurePopup builds (or rebuilds, when the item set changed) the cached
// PopupMenu backing this context menu.
func (cm *ContextMenu) ensurePopup() *PopupMenu {
	fp := cm.fingerprint()
	if cm.popup != nil && fp == cm.popupFP {
		return cm.popup
	}
	if cm.popup == nil {
		cm.popup = NewPopupMenu()
		cm.popup.CheckSide(SideRight)
		cm.popup.onDismiss = func(w *gpui.Window) { cm.setOpen(false, w) }
	}
	items, initialSel := convertMenuItems(cm.items)
	cm.popup.Rebuild(items...)
	cm.initialSel = initialSel
	if cm.width > 0 {
		cm.popup.MinW(cm.width)
		cm.popup.MaxW(cm.width)
	}
	cm.popupFP = fp
	return cm.popup
}

func (cm *ContextMenu) fingerprint() string {
	var sb strings.Builder
	sb.WriteString(strconvInt(int(cm.width)))
	sb.WriteByte(1)
	writeMenuItemsFP(&sb, cm.items)
	return sb.String()
}

func writeMenuItemsFP(sb *strings.Builder, items []MenuItem) {
	for _, mi := range items {
		sb.WriteString(mi.Label)
		sb.WriteByte(0)
		sb.WriteString(mi.Icon)
		sb.WriteByte(0)
		sb.WriteString(mi.Keystroke)
		sb.WriteByte(0)
		sb.WriteString(mi.Href)
		sb.WriteByte(0)
		for _, b := range []bool{mi.Disabled, mi.Danger, mi.Selected, mi.ShowCheck, mi.Checked, mi.Separator} {
			if b {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		if mi.Action != nil {
			sb.WriteByte('a')
		}
		if mi.OnSelect != nil {
			sb.WriteByte('h')
		}
		if mi.Element != nil {
			sb.WriteByte('e')
		}
		sb.WriteByte(2)
		writeMenuItemsFP(sb, mi.Children)
		sb.WriteByte(3)
	}
}

// convertMenuItems converts legacy MenuItems to PopupMenuItems, dropping
// leading/doubled/trailing separators like the upstream builder, and
// reports the index of the first Selected item (-1 when none).
func convertMenuItems(items []MenuItem) ([]*PopupMenuItem, int) {
	out := make([]*PopupMenuItem, 0, len(items))
	initialSel := -1
	for _, mi := range items {
		if mi.Separator {
			if len(out) == 0 || out[len(out)-1].kind == popupItemSeparator {
				continue
			}
			out = append(out, PopupMenuSeparatorItem())
			continue
		}
		if mi.Selected && initialSel < 0 {
			initialSel = len(out)
		}
		out = append(out, menuItemToPopupMenuItem(mi))
	}
	if len(out) > 0 && out[len(out)-1].kind == popupItemSeparator {
		out = out[:len(out)-1]
	}
	return out, initialSel
}

func menuItemToPopupMenuItem(mi MenuItem) *PopupMenuItem {
	var it *PopupMenuItem
	switch {
	case mi.Element != nil:
		it = PopupMenuElementItem(mi.Element)
		it.AccessibilityLabel(mi.Label)
	case len(mi.Children) > 0:
		sub := NewPopupMenu()
		sub.CheckSide(SideRight)
		children, _ := convertMenuItems(mi.Children)
		sub.Rebuild(children...)
		it = NewPopupMenuSubmenu(mi.Label, sub)
	default:
		if mi.Href != "" {
			it = NewPopupMenuLink(mi.Label, mi.Href)
		} else {
			it = NewPopupMenuItem(mi.Label)
		}
	}
	if mi.Icon != "" {
		it.Icon(mi.Icon)
	}
	if mi.Keystroke != "" {
		it.Keystroke(mi.Keystroke)
	}
	if mi.Disabled {
		it.Disabled(true)
	}
	if mi.Danger {
		it.Danger()
	}
	if mi.Checked {
		it.Checked(true)
	}
	if mi.ShowCheck {
		it.Checkable(true)
	}
	if mi.Action != nil {
		it.Action(mi.Action)
	}
	if mi.OnSelect != nil {
		it.OnSelect(mi.OnSelect)
	}
	return it
}
