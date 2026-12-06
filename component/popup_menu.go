package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// popupItemKind selects how a PopupMenuItem renders (upstream PopupMenuItem
// variants: Item, ElementItem, Submenu, Label, Separator).
type popupItemKind int

const (
	popupItemStandard popupItemKind = iota
	popupItemElement
	popupItemSubmenu
	popupItemLabel
	popupItemSeparator
)

// PopupMenuItem is one entry of a PopupMenu (upstream PopupMenuItem). Create
// it with NewPopupMenuItem, NewPopupMenuLink, PopupMenuElementItem,
// NewPopupMenuSubmenu, NewPopupMenuLabel or PopupMenuSeparatorItem, then
// refine it with the fluent setters. A PopupMenuItem carries its own state
// (checked, disabled, ...); reuse the same item across frames if the app
// mutates it.
type PopupMenuItem struct {
	kind               popupItemKind
	label              string
	icon               string
	keystroke          string
	disabled           bool
	checked            bool
	checkable          bool
	danger             bool
	isLink             bool
	href               string
	action             any
	handler            func(ev gpui.ClickEvent, w *gpui.Window)
	element            gpui.Element
	accessibilityLabel string
	submenu            *PopupMenu
}

// NewPopupMenuItem creates a standard menu item with the given label.
func NewPopupMenuItem(label string) *PopupMenuItem {
	return &PopupMenuItem{kind: popupItemStandard, label: label}
}

// PopupMenuSeparatorItem creates a separator entry (a horizontal rule).
func PopupMenuSeparatorItem() *PopupMenuItem {
	return &PopupMenuItem{kind: popupItemSeparator}
}

// NewPopupMenuLabel creates a non-interactive label entry.
func NewPopupMenuLabel(label string) *PopupMenuItem {
	return &PopupMenuItem{kind: popupItemLabel, label: label}
}

// NewPopupMenuLink creates a link entry: activating it opens href with the
// system handler (Window.OpenURL) unless a handler/action replaces it, and
// it shows the external-link affordance unless the menu hides it.
func NewPopupMenuLink(label, href string) *PopupMenuItem {
	return &PopupMenuItem{kind: popupItemStandard, label: label, isLink: true, href: href}
}

// PopupMenuElementItem creates an entry rendered by a custom element.
func PopupMenuElementItem(el gpui.Element) *PopupMenuItem {
	return &PopupMenuItem{kind: popupItemElement, element: el}
}

// NewPopupMenuSubmenu creates an entry that opens submenu when selected.
// The submenu's parent is wired when the item joins a PopupMenu.
func NewPopupMenuSubmenu(label string, menu *PopupMenu) *PopupMenuItem {
	it := &PopupMenuItem{kind: popupItemSubmenu, label: label, submenu: menu}
	if menu != nil && menu.accessibilityLabel == "" {
		menu.accessibilityLabel = label
	}
	return it
}

// Icon sets the leading lucide icon (works for standard, element and
// submenu items). With check_side left, a checked item without an icon
// shows a check in this slot instead.
func (it *PopupMenuItem) Icon(name string) *PopupMenuItem { it.icon = name; return it }

// Keystroke sets the right-aligned shortcut hint text.
func (it *PopupMenuItem) Keystroke(s string) *PopupMenuItem { it.keystroke = s; return it }

// Disabled sets whether the item ignores activation and draws muted.
func (it *PopupMenuItem) Disabled(v bool) *PopupMenuItem { it.disabled = v; return it }

// Checked sets the checked state shown by the check mark.
func (it *PopupMenuItem) Checked(v bool) *PopupMenuItem { it.checked = v; return it }

// Checkable marks the item as a checkable option (assistive technologies
// report its toggled state even while unchecked).
func (it *PopupMenuItem) Checkable(v bool) *PopupMenuItem { it.checkable = v; return it }

// Danger marks the item destructive: label, icon and highlight use the
// theme danger color (a disabled destructive item falls back to muted).
func (it *PopupMenuItem) Danger() *PopupMenuItem { it.danger = true; return it }

// SetDanger sets the destructive flag.
func (it *PopupMenuItem) SetDanger(v bool) *PopupMenuItem { it.danger = v; return it }

// Action sets the typed action dispatched on activation (standard and
// element items). A click handler, when set, takes precedence.
func (it *PopupMenuItem) Action(act any) *PopupMenuItem { it.action = act; return it }

// OnClick registers the activation handler receiving the click event.
func (it *PopupMenuItem) OnClick(f func(ev gpui.ClickEvent, w *gpui.Window)) *PopupMenuItem {
	it.handler = f
	return it
}

// OnSelect registers the activation handler without the event.
func (it *PopupMenuItem) OnSelect(f func(w *gpui.Window)) *PopupMenuItem {
	it.handler = func(_ gpui.ClickEvent, w *gpui.Window) { f(w) }
	return it
}

// AccessibilityLabel overrides the name assistive technology reads (element
// items have no text of their own, so this is their only name).
func (it *PopupMenuItem) AccessibilityLabel(s string) *PopupMenuItem {
	it.accessibilityLabel = s
	return it
}

// Element turns the item into a custom-element item.
func (it *PopupMenuItem) Element(el gpui.Element) *PopupMenuItem {
	it.kind = popupItemElement
	it.element = el
	return it
}

// Submenu turns the item into a submenu parent opening menu.
func (it *PopupMenuItem) Submenu(menu *PopupMenu) *PopupMenuItem {
	it.kind = popupItemSubmenu
	it.submenu = menu
	if menu != nil && menu.accessibilityLabel == "" {
		menu.accessibilityLabel = it.label
	}
	return it
}

// LabelText returns the item's visible label ("" for element items).
func (it *PopupMenuItem) LabelText() string { return it.label }

// IsDisabled reports whether the item is disabled.
func (it *PopupMenuItem) IsDisabled() bool { return it.disabled }

// IsChecked reports whether the item is checked.
func (it *PopupMenuItem) IsChecked() bool { return it.checked }

// IsSeparator reports whether the item is a separator.
func (it *PopupMenuItem) IsSeparator() bool { return it.kind == popupItemSeparator }

// AccessibilityName returns the accessible name: the visible label, or the
// explicit accessibility label for element items.
func (it *PopupMenuItem) AccessibilityName() string {
	if it.kind == popupItemElement {
		return it.accessibilityLabel
	}
	return it.label
}

func (it *PopupMenuItem) isClickable() bool {
	if it.disabled {
		return false
	}
	switch it.kind {
	case popupItemStandard, popupItemElement, popupItemSubmenu:
		return true
	}
	return false
}

func (it *PopupMenuItem) hasLeftIcon(checkSide Side) bool {
	if it.kind == popupItemSubmenu {
		return it.icon != ""
	}
	if it.kind != popupItemStandard && it.kind != popupItemElement {
		return false
	}
	return it.icon != "" || (checkSide == SideLeft && it.checked)
}

func (it *PopupMenuItem) isChecked() bool {
	return (it.kind == popupItemStandard || it.kind == popupItemElement) && it.checked
}

// run activates a standard/element item: handler first, then the typed
// action (dispatched from the resolved action context), then the link
// target. It does not dismiss the menu; the owning PopupMenu does.
func (it *PopupMenuItem) run(ev gpui.ClickEvent, w *gpui.Window, actionCtx gpui.FocusHandle) {
	if it.handler != nil {
		it.handler(ev, w)
		return
	}
	if it.action != nil {
		if actionCtx.IsValid() {
			w.Focus(actionCtx)
		}
		w.DispatchAction(it.action)
		return
	}
	if it.isLink && it.href != "" {
		_ = w.OpenURL(it.href)
	}
}

// PopupMenu is a floating menu surface with keyboard navigation (upstream
// PopupMenu): items with icons, check marks, shortcut hints, danger
// styling, links, custom elements and nested submenus. It renders in place
// while open, dismisses on Escape or a press outside (restoring focus),
// and is normally hosted by DropdownMenu, AppMenuBar or Popover. Create it
// once and reuse it: selection, focus and submenus live on the instance.
type PopupMenu struct {
	items              []*PopupMenuItem
	focus              gpui.FocusHandle
	actionContext      gpui.FocusHandle
	previousFocus      gpui.FocusHandle
	triggerFocus       gpui.FocusHandle
	accessibilityLabel string
	selected           int
	minWidth           float32
	maxWidth           float32
	maxHeight          float32
	scrollable         bool
	checkSide          Side
	externalLinkIcon   bool
	size               Size
	open               bool
	parent             *PopupMenu
	scrollHandle       *elements.ScrollHandle
	dismissOnOutside   bool
	onDismiss          func(w *gpui.Window)
	hostBar            *AppMenuBar
	onLeftKey          func(w *gpui.Window) bool
	onRightKey         func(w *gpui.Window) bool
	customStyle        *style.StyleRefinement
	lastBounds         geometry.Bounds[geometry.Pixels]
	root               *elements.Div
}

// NewPopupMenu creates an empty, open PopupMenu. Add items with Item/Items
// or the Menu/Link/Submenu builders.
func NewPopupMenu() *PopupMenu {
	return &PopupMenu{
		focus:            gpui.NewFocusHandle(),
		selected:         -1,
		checkSide:        SideLeft,
		externalLinkIcon: true,
		size:             SizeMd,
		open:             true,
		scrollHandle:     elements.NewScrollHandle(),
		dismissOnOutside: true,
		customStyle:      style.NewStyleRefinement(),
	}
}

// Items replaces the menu entries (nil entries are skipped).
func (m *PopupMenu) Items(items ...*PopupMenuItem) *PopupMenu {
	m.items = m.items[:0]
	for _, it := range items {
		m.Item(it)
	}
	return m
}

// Item appends one entry, wiring submenu parents.
func (m *PopupMenu) Item(it *PopupMenuItem) *PopupMenu {
	if it == nil {
		return m
	}
	if it.kind == popupItemSubmenu && it.submenu != nil {
		it.submenu.parent = m
		if it.submenu.accessibilityLabel == "" {
			it.submenu.accessibilityLabel = it.label
		}
	}
	m.items = append(m.items, it)
	return m
}

// Rebuild replaces all entries in place, keeping this menu's identity,
// configuration and focus (upstream PopupMenu::rebuild).
func (m *PopupMenu) Rebuild(items ...*PopupMenuItem) *PopupMenu {
	m.selected = -1
	return m.Items(items...)
}

// Menu appends an action item (upstream PopupMenu::menu).
func (m *PopupMenu) Menu(label string, action any) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Action(action))
}

// MenuWithDisabled appends an action item with an explicit disabled state.
func (m *PopupMenu) MenuWithDisabled(label string, action any, disabled bool) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Action(action).Disabled(disabled))
}

// MenuWithEnable appends an action item enabled or disabled by enable.
func (m *PopupMenu) MenuWithEnable(label string, action any, enable bool) *PopupMenu {
	return m.MenuWithDisabled(label, action, !enable)
}

// MenuWithIcon appends an action item with a leading icon.
func (m *PopupMenu) MenuWithIcon(label, icon string, action any) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Icon(icon).Action(action))
}

// MenuWithIconAndDisabled appends an icon action item with disabled state.
func (m *PopupMenu) MenuWithIconAndDisabled(label, icon string, action any, disabled bool) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Icon(icon).Action(action).Disabled(disabled))
}

// MenuWithCheck appends a checkable action item (checkable even unchecked).
func (m *PopupMenu) MenuWithCheck(label string, checked bool, action any) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Checked(checked).Checkable(true).Action(action))
}

// MenuWithCheckAndDisabled appends a checkable action item with disabled state.
func (m *PopupMenu) MenuWithCheckAndDisabled(label string, checked bool, action any, disabled bool) *PopupMenu {
	return m.Item(NewPopupMenuItem(label).Checked(checked).Checkable(true).Action(action).Disabled(disabled))
}

// Label appends a non-interactive label entry.
func (m *PopupMenu) Label(s string) *PopupMenu { return m.Item(NewPopupMenuLabel(s)) }

// Link appends a link entry opening href in the system handler.
func (m *PopupMenu) Link(label, href string) *PopupMenu {
	return m.Item(NewPopupMenuLink(label, href))
}

// LinkWithDisabled appends a link entry with an explicit disabled state.
func (m *PopupMenu) LinkWithDisabled(label, href string, disabled bool) *PopupMenu {
	return m.Item(NewPopupMenuLink(label, href).Disabled(disabled))
}

// LinkWithIcon appends a link entry with a leading icon.
func (m *PopupMenu) LinkWithIcon(label, icon, href string) *PopupMenu {
	return m.Item(NewPopupMenuLink(label, href).Icon(icon))
}

// Separator appends a separator, unless the menu is empty or already ends
// with one (upstream PopupMenu::separator).
func (m *PopupMenu) Separator() *PopupMenu {
	if len(m.items) == 0 {
		return m
	}
	if m.items[len(m.items)-1].kind == popupItemSeparator {
		return m
	}
	return m.Item(PopupMenuSeparatorItem())
}

// Submenu appends a submenu parent opening menu.
func (m *PopupMenu) Submenu(label string, menu *PopupMenu) *PopupMenu {
	return m.Item(NewPopupMenuSubmenu(label, menu))
}

// SubmenuWithIcon appends a submenu parent with a leading icon.
func (m *PopupMenu) SubmenuWithIcon(label, icon string, menu *PopupMenu) *PopupMenu {
	return m.Item(NewPopupMenuSubmenu(label, menu).Icon(icon))
}

// MenuElement appends a custom-element item running action on activation.
func (m *PopupMenu) MenuElement(action any, el gpui.Element) *PopupMenu {
	return m.Item(PopupMenuElementItem(el).Action(action))
}

// MenuElementWithDisabled appends a custom-element item with disabled state.
func (m *PopupMenu) MenuElementWithDisabled(action any, disabled bool, el gpui.Element) *PopupMenu {
	return m.Item(PopupMenuElementItem(el).Action(action).Disabled(disabled))
}

// MenuElementWithIcon appends a custom-element item with a leading icon.
func (m *PopupMenu) MenuElementWithIcon(icon string, action any, el gpui.Element) *PopupMenu {
	return m.Item(PopupMenuElementItem(el).Icon(icon).Action(action))
}

// MenuElementWithCheck appends a checkable custom-element item.
func (m *PopupMenu) MenuElementWithCheck(checked bool, action any, el gpui.Element) *PopupMenu {
	return m.Item(PopupMenuElementItem(el).Checked(checked).Checkable(true).Action(action))
}

// MinW sets the minimum menu width in logical pixels (default 128).
func (m *PopupMenu) MinW(v float32) *PopupMenu { m.minWidth = v; return m }

// MaxW sets the maximum menu width in logical pixels (default 500).
func (m *PopupMenu) MaxW(v float32) *PopupMenu { m.maxWidth = v; return m }

// MaxH sets the maximum menu height in logical pixels (used when
// scrollable; default: half the window height, at most 450).
func (m *PopupMenu) MaxH(v float32) *PopupMenu { m.maxHeight = v; return m }

// Scrollable makes the menu scroll vertically past MaxH.
func (m *PopupMenu) Scrollable(v bool) *PopupMenu { m.scrollable = v; return m }

// CheckSide sets which side shows the check mark (default SideLeft; on the
// left a checked item's check replaces its icon slot).
func (m *PopupMenu) CheckSide(side Side) *PopupMenu { m.checkSide = side; return m }

// ExternalLinkIcon toggles the external-link affordance on link items
// (default shown).
func (m *PopupMenu) ExternalLinkIcon(v bool) *PopupMenu { m.externalLinkIcon = v; return m }

// AccessibilityLabel sets the menu's accessible name.
func (m *PopupMenu) AccessibilityLabel(s string) *PopupMenu { m.accessibilityLabel = s; return m }

// ActionContext sets the focus handle actions dispatch from: on activation
// the action is dispatched after focusing it, and dismissing restores it.
// Submenus without their own context resolve the nearest parent's.
func (m *PopupMenu) ActionContext(h gpui.FocusHandle) *PopupMenu { m.actionContext = h; return m }

// SetPreviousFocus sets the focus restored on dismiss, without changing
// where actions dispatch.
func (m *PopupMenu) SetPreviousFocus(h gpui.FocusHandle) *PopupMenu { m.previousFocus = h; return m }

// SetTriggerFocus records a focus handle on the trigger's dispatch path
// (hint resolution parity with upstream; stored, not focused).
func (m *PopupMenu) SetTriggerFocus(h gpui.FocusHandle) *PopupMenu { m.triggerFocus = h; return m }

// Size sets the menu size step (Small rows are shorter, upstream Size).
func (m *PopupMenu) Size(s Size) *PopupMenu { m.size = s; return m }

// Open sets the initial visibility (a closed menu renders nothing).
func (m *PopupMenu) Open(v bool) *PopupMenu { m.open = v; return m }

// IsOpen reports whether the menu is currently shown.
func (m *PopupMenu) IsOpen() bool { return m.open }

// SetOpen shows or hides the menu silently (no focus change, no callbacks).
// Hosts that manage focus use their own open/close paths.
func (m *PopupMenu) SetOpen(v bool) {
	m.open = v
	if !v {
		m.selected = -1
	}
}

// OnDismiss registers the dismissal handler (activation, Escape, outside
// press). Hosts such as DropdownMenu/AppMenuBar install their own and chain
// any handler registered earlier.
func (m *PopupMenu) OnDismiss(f func(w *gpui.Window)) *PopupMenu { m.onDismiss = f; return m }

// FocusHandle returns the menu's focus handle.
func (m *PopupMenu) FocusHandle() gpui.FocusHandle { return m.focus }

// Focus moves keyboard focus to the menu.
func (m *PopupMenu) Focus(w *gpui.Window) { w.Focus(m.focus) }

// SelectedIndex returns the highlighted item index (-1 when none).
func (m *PopupMenu) SelectedIndex() int { return m.selected }

// IsEmpty reports whether the menu has no entries.
func (m *PopupMenu) IsEmpty() bool { return len(m.items) == 0 }

// StyleRef returns the style refinement applied to the menu surface after
// the popover tokens.
func (m *PopupMenu) StyleRef() *style.StyleRefinement {
	if m.customStyle == nil {
		m.customStyle = style.NewStyleRefinement()
	}
	return m.customStyle
}

// Dismiss closes the menu and its parent chain, restores focus (unless the
// activation handler already moved it), and fires dismissal handlers.
func (m *PopupMenu) Dismiss(w *gpui.Window) { m.dismiss(w) }

// ElementID implements gpui.Element.
func (m *PopupMenu) ElementID() gpui.ElementId {
	if m.root == nil {
		return gpui.ElementId{}
	}
	return m.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (m *PopupMenu) RequestLayout(w *gpui.Window) { m.root = mountRoot(m.build(w), w) }

// Prepaint implements gpui.Element. The painted bounds are remembered
// (upstream PopupMenu.bounds) because the bounds table is cleared before
// the next frame's build phase, when submenu anchoring needs them.
func (m *PopupMenu) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	m.lastBounds = bounds
	prepaintRoot(m.root, w, bounds)
}

// Paint implements gpui.Element.
func (m *PopupMenu) Paint(w *gpui.Window) { m.root.Paint(w) }

func (m *PopupMenu) itemHeight() float32 {
	if m.size == SizeXs || m.size == SizeSm {
		return 20
	}
	return 26
}

func (m *PopupMenu) resolvedActionContext() gpui.FocusHandle {
	if m.actionContext.IsValid() {
		return m.actionContext
	}
	if m.parent != nil {
		return m.parent.resolvedActionContext()
	}
	return gpui.FocusHandle{}
}

func (m *PopupMenu) restoreTarget() gpui.FocusHandle {
	if m.previousFocus.IsValid() {
		return m.previousFocus
	}
	return m.resolvedActionContext()
}

// show opens the menu and focuses it (host-driven path).
func (m *PopupMenu) show(w *gpui.Window) {
	m.open = true
	if w != nil {
		w.Focus(m.focus)
	}
}

// hide closes the menu silently (host-driven path).
func (m *PopupMenu) hide() {
	m.open = false
	m.selected = -1
}

func (m *PopupMenu) dismiss(w *gpui.Window) {
	wasOpen := m.open
	m.open = false
	m.selected = -1
	// Restore focus unless the activation handler already moved it away
	// (e.g. opened a dialog and focused its input).
	if w != nil && w.Focused() == m.focus {
		if target := m.restoreTarget(); target.IsValid() {
			w.Focus(target)
		}
	}
	if m.parent != nil {
		// Dismissing a submenu dismisses the whole chain (macOS menus).
		m.parent.dismiss(w)
	} else if wasOpen && m.onDismiss != nil {
		m.onDismiss(w)
	}
}

func (m *PopupMenu) outsideDown(ev platform.MouseDownEvent, w *gpui.Window) {
	// Presses inside this menu's painted bounds are handled by its rows;
	// never dismiss for them even if a hitbox recorded during the deferred
	// prepaint disagrees.
	if m.lastBounds.Size.Width.AsF32() > 0 && ovlPointInBounds(ev.Position, m.lastBounds) {
		return
	}
	// Presses inside the active submenu belong to it, not to the outside.
	if sub := m.activeSubmenu(); sub != nil {
		sb := sub.lastBounds
		if sb.Size.Width.AsF32() <= 0 {
			sb = w.ElementBounds(sub)
		}
		if sb.Size.Width.AsF32() > 0 && ovlPointInBounds(ev.Position, sb) {
			return
		}
	}
	// A submenu stays open for presses on its parent menu.
	if m.parent != nil {
		pb := m.parent.lastBounds
		if pb.Size.Width.AsF32() <= 0 {
			pb = w.ElementBounds(m.parent)
		}
		if pb.Size.Width.AsF32() > 0 && ovlPointInBounds(ev.Position, pb) {
			return
		}
	}
	m.dismiss(w)
}

func (m *PopupMenu) activeSubmenu() *PopupMenu {
	if m.selected < 0 || m.selected >= len(m.items) {
		return nil
	}
	it := m.items[m.selected]
	if it.kind == popupItemSubmenu {
		return it.submenu
	}
	return nil
}

func (m *PopupMenu) firstClickable() int {
	for i, it := range m.items {
		if it.isClickable() {
			return i
		}
	}
	return -1
}

func (m *PopupMenu) setSelected(ix int, w *gpui.Window) {
	if m.selected == ix {
		return
	}
	m.selected = ix
	if m.scrollable && ix >= 0 {
		m.scrollToSelected(w)
	}
	w.Refresh()
}

func (m *PopupMenu) scrollToSelected(_ *gpui.Window) {
	if m.scrollHandle == nil || m.selected < 0 {
		return
	}
	viewport := m.scrollHandle.ViewportSize().Height.AsF32()
	if viewport <= 0 {
		viewport = m.maxHeightOr(450)
	}
	target := float32(m.selected)*m.itemHeight() - viewport/2
	if target < 0 {
		target = 0
	}
	m.scrollHandle.SetTop(geometry.Px(target))
}

func (m *PopupMenu) moveSelection(dir int, w *gpui.Window) {
	if len(m.items) == 0 {
		return
	}
	if m.selected < 0 {
		if dir > 0 {
			m.setSelected(m.firstClickable(), w)
		} else {
			// Wrap from no selection to the last clickable item.
			for i := len(m.items) - 1; i >= 0; i-- {
				if m.items[i].isClickable() {
					m.setSelected(i, w)
					return
				}
			}
		}
		return
	}
	n := len(m.items)
	for step := 1; step <= n; step++ {
		cand := (m.selected + dir*step) % n
		if cand < 0 {
			cand += n
		}
		if m.items[cand].isClickable() {
			m.setSelected(cand, w)
			return
		}
	}
}

func (m *PopupMenu) focusSubmenu(w *gpui.Window, sub *PopupMenu) {
	if sub == nil {
		return
	}
	sub.open = true
	sub.selected = sub.firstClickable()
	if sub.scrollable && sub.selected >= 0 {
		sub.scrollToSelected(w)
	}
	w.Focus(sub.focus)
	w.Refresh()
}

func (m *PopupMenu) activateSelected(ev gpui.ClickEvent, w *gpui.Window) {
	if m.selected < 0 || m.selected >= len(m.items) {
		return
	}
	m.activate(m.selected, ev, w)
}

func (m *PopupMenu) activate(ix int, ev gpui.ClickEvent, w *gpui.Window) {
	if ix < 0 || ix >= len(m.items) {
		return
	}
	it := m.items[ix]
	if !it.isClickable() {
		return
	}
	m.selected = ix
	if it.kind == popupItemSubmenu {
		m.focusSubmenu(w, it.submenu)
		return
	}
	it.run(ev, w, m.resolvedActionContext())
	m.dismiss(w)
}

func (m *PopupMenu) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	switch ev.Keystroke.Key {
	case "up":
		m.moveSelection(-1, w)
		w.StopPropagation()
	case "down":
		m.moveSelection(1, w)
		w.StopPropagation()
	case "left":
		if m.parent != nil {
			parent := m.parent
			m.selected = -1
			w.Focus(parent.focus)
			w.Refresh()
			w.StopPropagation()
			return
		}
		if m.onLeftKey != nil && m.onLeftKey(w) {
			w.StopPropagation()
		}
	case "right":
		if sub := m.activeSubmenu(); sub != nil {
			m.focusSubmenu(w, sub)
			w.StopPropagation()
			return
		}
		if m.parent == nil && m.onRightKey != nil && m.onRightKey(w) {
			w.StopPropagation()
		}
	case "enter", "return":
		m.activateSelected(gpui.ClickEvent{}, w)
		w.StopPropagation()
	case "escape":
		m.dismiss(w)
		w.StopPropagation()
	}
}

func (m *PopupMenu) maxHeightOr(fallback float32) float32 {
	if m.maxHeight > 0 {
		return m.maxHeight
	}
	return fallback
}

func (m *PopupMenu) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("popup-menu", m.accessibilityLabel))
	rst := root.StyleRef()
	ovlApplySurface(w, root)
	rst.ShadowMd()
	rst.Relative()
	rst.FlexCol()
	rst.TextColor(t.PopoverForeground)
	if m.customStyle != nil && !m.customStyle.IsEmpty() {
		merged := rst.Merge(m.customStyle)
		*rst = *merged
	}
	if !m.open {
		return root
	}

	root.TrackFocus(m.focus)
	root.KeyContext("PopupMenu")
	root.Occlude()
	root.A11y(gpui.AccessibilityMenu, m.accessibilityLabel)
	root.OnKeyDown(m.keyDown)
	// Wheel input over the menu never scrolls the content behind it
	// (upstream's full-window deferred layer stops scroll propagation;
	// a scrollable menu's own container still scrolls, innermost first).
	root.OnScroll(func(_ platform.ScrollEvent, win *gpui.Window) { win.StopPropagation() })
	if m.dismissOnOutside {
		root.OnMouseDownOut(m.outsideDown)
	}

	items := elements.NewDiv()
	items.ID(idFor("popup-menu-items", nil))
	ist := items.StyleRef()
	ist.FlexCol()
	ist.P(def(4))
	ist.SetGapY(def(2))
	minW := m.minWidth
	if minW <= 0 {
		minW = 128
	}
	ist.MinW(px(minW))
	maxW := m.maxWidth
	if maxW <= 0 {
		maxW = 500
	}
	ist.MaxW(px(maxW))
	if m.scrollable {
		maxH := m.maxHeight
		if maxH <= 0 {
			maxH = w.LogicalContentSize().Height.AsF32() * 0.5
			if maxH > 450 {
				maxH = 450
			}
			if maxH <= 0 {
				maxH = 450
			}
		}
		ist.MaxH(px(maxH))
		ist.OverflowYScroll()
		items.TrackScroll(m.scrollHandle)
	}
	root.Child(items)

	hasLeftIcon := false
	for _, it := range m.items {
		if it.hasLeftIcon(m.checkSide) {
			hasLeftIcon = true
			break
		}
	}

	visible := m.items
	if len(visible) > 0 && visible[len(visible)-1].kind == popupItemSeparator {
		visible = visible[:len(visible)-1]
	}

	rowH := m.itemHeight()
	rowY := float32(4) // container top padding
	subY := float32(0)
	for i, it := range visible {
		if it.kind == popupItemSeparator {
			items.Child(m.buildSeparator(w))
			rowY += 5 + 2 // rule height + gap
			continue
		}
		if i == m.selected && it.kind == popupItemSubmenu {
			subY = rowY
		}
		items.Child(m.buildRow(w, i, it, hasLeftIcon))
		rowY += rowH + 2 // row height + gap
	}
	if sub := m.activeSubmenu(); sub != nil {
		items.Child(m.buildSubmenuPanel(w, sub, subY))
	}
	return root
}

func (m *PopupMenu) buildSeparator(w *gpui.Window) *elements.Div {
	t := themed(w)
	wrap := elements.NewDiv()
	wst := wrap.StyleRef()
	wst.Px(def(4))
	wst.Py(def(2))
	wst.W_Full()
	line := elements.NewDiv()
	lst := line.StyleRef()
	lst.W_Full()
	lst.H(px(1))
	lst.BgColor(t.Border)
	wrap.Child(line)
	return wrap
}

// buildSubmenuPanel renders the active submenu as a window-level deferred
// anchored layer pinned beside the selected row (upstream renders submenus
// in their own anchored popover layer). An absolutely positioned child of
// the items container would get its width clamped by the remaining inset
// space, squeezing the submenu surface while its text overflows.
func (m *PopupMenu) buildSubmenuPanel(w *gpui.Window, sub *PopupMenu, subY float32) *elements.Deferred {
	// The bounds table is empty during build (cleared per frame), so the
	// painted bounds remembered at prepaint are the reliable source.
	bounds := m.lastBounds
	if bounds.Size.Width.AsF32() <= 0 {
		bounds = w.ElementBounds(m)
	}
	menuW := bounds.Size.Width.AsF32()
	if menuW <= 0 {
		menuW = m.minWidth
		if menuW <= 0 {
			menuW = 160
		}
	}
	subW := sub.lastBounds.Size.Width.AsF32()
	if subW <= 0 {
		subW = w.ElementBounds(sub).Size.Width.AsF32()
	}
	if subW <= 0 {
		subW = sub.minWidth
		if subW <= 0 {
			subW = 160
		}
	}
	originX := bounds.Origin.X.AsF32()
	originY := bounds.Origin.Y.AsF32()
	// Flip to the left side when the submenu would leave the window.
	winW := w.LogicalContentSize().Width.AsF32()
	flip := winW > 0 && originX+menuW-8+subW > winW
	var point geometry.Point[geometry.Pixels]
	var corner style.AnchorCorner
	if flip {
		point = geometry.PointPixels(originX+8, originY+subY-4)
		corner = style.AnchorCornerTopRight
	} else {
		point = geometry.PointPixels(originX+menuW-8, originY+subY-4)
		corner = style.AnchorCornerTopLeft
	}
	anchored := elements.NewAnchored(sub).
		Position(point).
		AnchorCorner(corner).
		SnapToWindowWithMargin(geometry.Edges[geometry.Pixels]{
			Top: geometry.Px(8), Left: geometry.Px(8), Bottom: geometry.Px(8), Right: geometry.Px(8),
		})
	return elements.NewDeferred(anchored)
}

func (m *PopupMenu) buildRow(w *gpui.Window, ix int, it *PopupMenuItem, hasLeftIcon bool) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("popup-menu-item", ix))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(8))
	rst.Px(def(8))
	rst.H(px(m.itemHeight()))
	radius := t.RadiusLg
	if radius > 8 {
		radius = 8
	}
	if radius < 0 {
		radius = 0
	}
	rst.Rounded(abs(radius))

	fg := t.PopoverForeground
	if it.danger && !it.disabled {
		fg = t.DangerBackground
	}
	if it.disabled || it.kind == popupItemLabel {
		fg = t.MutedForeground
	}
	selected := ix == m.selected
	if selected && it.isClickable() {
		if it.danger {
			rst.BgColor(t.DangerBackground.Opacity(0.12))
		} else {
			rst.BgColor(t.AccentBackground)
			fg = t.AccentForeground
			if it.danger {
				fg = t.DangerBackground
			}
		}
	}
	if it.isClickable() {
		rst.CursorPointer()
		hoverBg := t.ListHoverBackground
		hoverFg := t.AccentForeground
		if it.danger {
			hoverBg = t.DangerBackground.Opacity(0.12)
			hoverFg = t.DangerBackground
		}
		row.Hover(func(h *style.StyleRefinement) {
			h.BgColor(hoverBg)
			h.TextColor(hoverFg)
		})
		row.OnHover(func(hovered bool, win *gpui.Window) {
			if hovered {
				if m.selected != ix {
					m.selected = ix
					win.Refresh()
				}
			} else if m.selected == ix && it.kind != popupItemSubmenu {
				m.selected = -1
				win.Refresh()
			}
		})
		row.OnMouseDown(func(_ platform.MouseDownEvent, win *gpui.Window) { win.StopPropagation() })
		row.OnClick(func(ev gpui.ClickEvent, win *gpui.Window) {
			m.activate(ix, ev, win)
		})
	}
	row.A11y(gpui.AccessibilityMenuItem, it.AccessibilityName())

	// Left icon/check slot (reserved for every row when any item has one).
	if hasLeftIcon {
		slot := elements.NewDiv()
		sst := slot.StyleRef()
		sst.Flex()
		sst.ItemsCenter()
		sst.JustifyCenter()
		sst.W(px(14))
		sst.H(px(14))
		sst.SetFlexShrink0()
		iconName := it.icon
		if iconName == "" && m.checkSide == SideLeft && it.isChecked() {
			iconName = string(icons.IconCheck)
		}
		if iconName != "" {
			slot.Child(icons.Svg(iconName, 14, fg))
		}
		row.Child(slot)
	}

	switch it.kind {
	case popupItemElement:
		content := elements.NewDiv()
		cst := content.StyleRef()
		cst.Flex1()
		cst.MinW(px(0))
		if it.element != nil {
			content.Child(it.element)
		}
		row.Child(content)
	case popupItemLabel:
		label := labelText(it.label, fg, t.FontSizeSm)
		lst := label.StyleRef()
		lst.Flex1()
		lst.MinW(px(0))
		row.Child(label)
	default:
		label := labelText(it.label, fg, t.FontSizeSm)
		lst := label.StyleRef()
		lst.Flex1()
		lst.MinW(px(0))
		lst.Truncate()
		row.Child(label)
	}

	// Right check (check_side right, standard/element items). Unchecked
	// checkable items reserve the slot so trailing hints stay aligned
	// (the legacy ContextMenu ShowCheck behavior).
	if m.checkSide == SideRight && !it.isLink {
		if it.isChecked() {
			row.Child(icons.Svg(icons.IconCheck, 12, fg))
		} else if it.checkable {
			spacer := elements.NewDiv()
			sst := spacer.StyleRef()
			sst.W(px(12))
			sst.H(px(12))
			sst.SetFlexShrink0()
			row.Child(spacer)
		}
	}
	if it.isLink && m.externalLinkIcon && it.kind == popupItemStandard {
		row.Child(icons.Svg(icons.IconSquareArrowOutUpRight, 12, t.MutedForeground))
	}
	if it.keystroke != "" {
		row.Child(labelText(it.keystroke, t.MutedForeground, t.FontSizeXs))
	}
	if it.kind == popupItemSubmenu {
		row.Child(icons.Svg(icons.IconChevronRight, 12, t.MutedForeground))
	}
	return row
}
