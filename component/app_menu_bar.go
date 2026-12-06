package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// AppMenu is one top-level menu of an AppMenuBar: a heading name plus the
// PopupMenu it opens. Build it with NewAppMenu or NewAppMenuFromItems.
type AppMenu struct {
	// Name is the menu-bar heading.
	Name string
	// Menu is the popup the heading opens.
	Menu *PopupMenu
}

// NewAppMenu creates a menu-bar entry from a heading and its popup.
func NewAppMenu(name string, menu *PopupMenu) AppMenu {
	if menu == nil {
		menu = NewPopupMenu()
	}
	if menu.accessibilityLabel == "" {
		menu.accessibilityLabel = name
	}
	return AppMenu{Name: name, Menu: menu}
}

// NewAppMenuFromItems creates a menu-bar entry from heading + items.
func NewAppMenuFromItems(name string, items ...*PopupMenuItem) AppMenu {
	menu := NewPopupMenu().Items(items...)
	return NewAppMenu(name, menu)
}

// AppMenuBar is the application menu bar for Windows and Linux (upstream
// AppMenuBar): a row of headings, each opening a PopupMenu. With no
// explicit menus it reads the window's application menu
// (Window.SetAppMenu), converting entries to PopupMenuItems; Menus entries
// take precedence. Clicking a heading toggles its menu, hovering another
// heading while a menu is open switches to it, and Left/Right inside an
// open menu move between menus (Escape closes and restores focus).
// Create it once outside render.
type AppMenuBar struct {
	explicit     []AppMenu
	hasExplicit  bool
	cached       []AppMenu
	fingerprint  string
	selected     int
	actionCtx    gpui.FocusHandle
	scrollHandle *elements.ScrollHandle
	anchorID     string
	root         *elements.Div
}

// NewAppMenuBar creates a menu bar reading the window's application menu,
// or showing the given explicit menus when provided.
func NewAppMenuBar(menus ...AppMenu) *AppMenuBar {
	b := &AppMenuBar{
		selected:     -1,
		scrollHandle: elements.NewScrollHandle(),
		anchorID:     ovlNextAnchorID("app-menu-bar"),
	}
	if len(menus) > 0 {
		b.explicit = append([]AppMenu(nil), menus...)
		b.hasExplicit = true
	}
	return b
}

// Menus replaces the explicit menu-bar entries (taking precedence over the
// window's application menu).
func (b *AppMenuBar) Menus(menus ...AppMenu) *AppMenuBar {
	b.explicit = append([]AppMenu(nil), menus...)
	b.hasExplicit = true
	b.Reload()
	return b
}

// Reload drops the cached popups so they rebuild from the current source
// on the next frame (upstream AppMenuBar::reload).
func (b *AppMenuBar) Reload() *AppMenuBar {
	b.cached = nil
	b.fingerprint = ""
	b.selected = -1
	b.actionCtx = gpui.FocusHandle{}
	return b
}

// SelectedIndex returns the open menu index (-1 when none is open).
func (b *AppMenuBar) SelectedIndex() int { return b.selected }

// SyncToWindow installs the bar's menus as the window's application menu
// (Window.SetAppMenu), converting popup items to gpui.Menu entries. Icons,
// checks and submenus have no gpui.Menu equivalent and are dropped; item
// activation (handler/action/link) is preserved.
func (b *AppMenuBar) SyncToWindow(w *gpui.Window) {
	menus := b.resolveMenus(w)
	out := make([]gpui.Menu, 0, len(menus))
	for _, m := range menus {
		gm := gpui.Menu{Name: m.Name}
		if m.Menu != nil {
			for _, it := range m.Menu.items {
				gm.Items = append(gm.Items, popupItemToMenuItem(it))
			}
		}
		out = append(out, gm)
	}
	w.SetAppMenu(out)
}

// ElementID implements gpui.Element.
func (b *AppMenuBar) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *AppMenuBar) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *AppMenuBar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *AppMenuBar) Paint(w *gpui.Window) { b.root.Paint(w) }

// resolveMenus returns the effective menus, rebuilding cached popups from
// the window application menu when the source changed (explicit menus are
// used as-is).
func (b *AppMenuBar) resolveMenus(w *gpui.Window) []AppMenu {
	if b.hasExplicit {
		return b.explicit
	}
	src := w.AppMenu()
	fp := appMenuFingerprint(src)
	if b.cached != nil && fp == b.fingerprint && len(b.cached) == len(src) {
		return b.cached
	}
	menus := make([]AppMenu, 0, len(src))
	for _, gm := range src {
		menu := NewPopupMenu()
		menu.accessibilityLabel = gm.Name
		for _, mi := range gm.Items {
			menu.Item(popupItemFromMenuItem(mi))
		}
		if len(menu.items) > 20 {
			menu.scrollable = true
		}
		menus = append(menus, AppMenu{Name: gm.Name, Menu: menu})
	}
	b.cached = menus
	b.fingerprint = fp
	return menus
}

func appMenuFingerprint(menus []gpui.Menu) string {
	var sb strings.Builder
	for _, m := range menus {
		sb.WriteString(m.Name)
		sb.WriteByte(0)
		for _, it := range m.Items {
			sb.WriteString(it.Label)
			sb.WriteByte(0)
			if it.Separator {
				sb.WriteByte('s')
			}
			if it.Disabled {
				sb.WriteByte('d')
			}
			sb.WriteString(it.Keystroke)
			sb.WriteByte(0)
		}
		sb.WriteByte(1)
	}
	return sb.String()
}

func popupItemFromMenuItem(mi gpui.MenuItem) *PopupMenuItem {
	if mi.Separator {
		return PopupMenuSeparatorItem()
	}
	it := NewPopupMenuItem(mi.Label)
	if mi.Keystroke != "" {
		it.Keystroke(mi.Keystroke)
	}
	if mi.Disabled {
		it.Disabled(true)
	}
	if mi.Action != nil {
		it.Action(mi.Action)
	}
	if mi.Handler != nil {
		h := mi.Handler
		it.OnSelect(h)
	}
	return it
}

func popupItemToMenuItem(it *PopupMenuItem) gpui.MenuItem {
	if it.kind == popupItemSeparator {
		return gpui.MenuSeparator()
	}
	mi := gpui.MenuItem{
		Label:     it.label,
		Keystroke: it.keystroke,
		Disabled:  it.disabled,
		Action:    it.action,
	}
	if it.handler != nil || it.action == nil {
		item := it
		mi.Handler = func(w *gpui.Window) {
			item.run(gpui.ClickEvent{}, w, gpui.FocusHandle{})
		}
		mi.Action = nil
	}
	return mi
}

func (b *AppMenuBar) setSelected(ix int, w *gpui.Window) {
	if b.selected == ix {
		return
	}
	if b.selected < 0 && ix >= 0 {
		// Capture the focus the bar interrupts so closing restores it and
		// menu actions dispatch from it (upstream action_context).
		b.actionCtx = w.Focused()
	}
	if ix < 0 {
		b.selected = -1
		for _, m := range b.cachedMenus(w) {
			if m.Menu != nil {
				m.Menu.hide()
			}
		}
		if b.actionCtx.IsValid() {
			w.Focus(b.actionCtx)
		}
		b.actionCtx = gpui.FocusHandle{}
		w.Refresh()
		return
	}
	menus := b.cachedMenus(w)
	if ix < 0 || ix >= len(menus) {
		return
	}
	for i, m := range menus {
		if m.Menu != nil && i != ix {
			m.Menu.hide()
		}
	}
	b.selected = ix
	menu := menus[ix].Menu
	if menu == nil {
		return
	}
	menu.actionContext = b.actionCtx
	menu.previousFocus = b.actionCtx
	menu.triggerFocus = b.actionCtx
	menu.dismissOnOutside = false
	b.wireMenuDismiss(menu)
	menu.show(w)
	w.Refresh()
}

// cachedMenus returns the resolved menus for dismissal bookkeeping without
// forcing a rebuild query on the window (explicit entries included).
func (b *AppMenuBar) cachedMenus(w *gpui.Window) []AppMenu {
	if b.hasExplicit {
		return b.explicit
	}
	if b.cached != nil {
		return b.cached
	}
	if w != nil {
		return b.resolveMenus(w)
	}
	return nil
}

func (b *AppMenuBar) wireMenuDismiss(menu *PopupMenu) {
	if menu.hostBar == b {
		return
	}
	menu.hostBar = b
	prev := menu.onDismiss
	menu.onDismiss = func(w *gpui.Window) {
		if prev != nil {
			prev(w)
		}
		b.setSelected(-1, w)
	}
	menu.onLeftKey = func(w *gpui.Window) bool {
		b.move(-1, w)
		return true
	}
	menu.onRightKey = func(w *gpui.Window) bool {
		b.move(1, w)
		return true
	}
}

func (b *AppMenuBar) move(dir int, w *gpui.Window) {
	menus := b.cachedMenus(w)
	if len(menus) == 0 || b.selected < 0 {
		return
	}
	ix := b.selected + dir
	if ix < 0 {
		ix = len(menus) - 1
	}
	if ix >= len(menus) {
		ix = 0
	}
	b.setSelected(ix, w)
}

func (b *AppMenuBar) build(w *gpui.Window) *elements.Div {
	menus := b.resolveMenus(w)
	if b.selected >= len(menus) {
		b.selected = -1
	}
	root := elements.NewDiv()
	root.ID(idFor("app-menu-bar", nil))
	st := root.StyleRef()
	st.Relative()
	st.Flex()
	st.W_Full()
	st.MinW(px(0))

	row := elements.NewDiv()
	row.ID(idFor("app-menu-bar-row", nil))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGapX(def(4))
	rst.W_Full()
	rst.MinW(px(0))
	rst.OverflowXScroll()
	row.TrackScroll(b.scrollHandle)
	root.Child(row)

	for i, m := range menus {
		ix := i
		menu := m.Menu
		heading := NewButton(m.Name).
			Variant(ButtonGhost).
			Size(SizeSm).
			Compact().
			Selected(b.selected == ix)
		cell := elements.NewDiv()
		cell.ID(idFor("app-menu", ix))
		cst := cell.StyleRef()
		cst.Relative()
		cst.Flex()
		// Mouse-down (not click) toggles, like upstream, so the press
		// never starts a window drag from a TitleBar ancestor. Capture
		// phase: the heading Button is the innermost clickable and would
		// otherwise stop the press before it reaches this cell.
		cell.OnMouseDownCapture(func(_ platform.MouseDownEvent, win *gpui.Window) {
			win.PreventDefault()
			win.StopPropagation()
			if b.selected == ix {
				b.setSelected(-1, win)
			} else {
				b.setSelected(ix, win)
			}
		})
		cell.OnHover(func(hovered bool, win *gpui.Window) {
			if hovered && b.selected >= 0 && b.selected != ix {
				b.setSelected(ix, win)
			}
		})
		cell.Child(heading)
		if b.selected == ix && menu != nil {
			menu.open = true
			menu.dismissOnOutside = false
			b.wireMenuDismiss(menu)
			// Ghost at the heading's bottom-left corner, like Popover:
			// the Anchored resolves it during prepaint.
			ghostID := b.anchorID + "-" + strconvInt(ix)
			ghost := elements.NewDiv()
			ghost.ID(idFor("ovl-ghost", ghostID))
			gst := ghost.StyleRef()
			gst.Absolute()
			gst.W(px(0))
			gst.H(px(0))
			gst.Bottom(px(0))
			gst.Left(px(0))
			cell.Child(ghost)
			elements.RegisterAnchor(w, ghostID, ghost)
			anchored := elements.NewAnchored(menu).
				Anchor(ghostID).
				AnchorCorner(style.AnchorCornerTopLeft).
				Offset(geometry.PointPixels(0, 4)).
				SnapToWindowWithMargin(geometry.Edges[geometry.Pixels]{
					Top: geometry.Px(8), Left: geometry.Px(8), Bottom: geometry.Px(8), Right: geometry.Px(8),
				})
			cell.Child(elements.NewDeferred(anchored))
		}
		row.Child(cell)
	}

	// Presses outside the bar close the open menu (heading presses toggle
	// through their own handler and are inside this root).
	root.OnMouseDownOut(func(_ platform.MouseDownEvent, win *gpui.Window) {
		if b.selected >= 0 {
			b.setSelected(-1, win)
		}
	})
	return root
}
