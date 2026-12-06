package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func menuKey(win *gpui.Window, key string) {
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: key}})
}

func menuClick(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

func TestPopupMenuBuilders(t *testing.T) {
	// Separator dedupes like upstream: never first, never doubled.
	m := NewPopupMenu()
	m.Separator()
	if len(m.items) != 0 {
		t.Fatalf("separator on empty menu: %d items, want 0", len(m.items))
	}
	m.Menu("Open", nil)
	m.Separator().Separator()
	if len(m.items) != 2 || m.items[1].kind != popupItemSeparator {
		t.Fatalf("double separator: %d items, want 2 ending in separator", len(m.items))
	}

	// Checked actions are checkable; plain items are not.
	m.MenuWithCheck("Wrap", true, nil)
	m.Menu("Plain", nil)
	if !m.items[2].checkable || !m.items[2].checked {
		t.Fatalf("MenuWithCheck: checkable=%v checked=%v, want both true", m.items[2].checkable, m.items[2].checked)
	}
	if m.items[3].checkable {
		t.Fatal("plain Menu item must not be checkable")
	}

	// Item-level builders and accessible names.
	danger := NewPopupMenuItem("Delete").Danger().Icon("trash-2").Keystroke("del")
	if danger.AccessibilityName() != "Delete" || !danger.danger || danger.icon != "trash-2" {
		t.Fatal("danger item mismatch")
	}
	custom := PopupMenuElementItem(nil).AccessibilityLabel("Custom")
	if custom.AccessibilityName() != "Custom" {
		t.Fatalf("element item name = %q, want Custom", custom.AccessibilityName())
	}
	link := NewPopupMenuLink("Docs", "https://example.com")
	if !link.isLink || link.href == "" {
		t.Fatal("link item missing href")
	}
}

func TestPopupMenuKeyboardNavigationAndActivation(t *testing.T) {
	var ran []string
	menu := NewPopupMenu().
		Item(NewPopupMenuItem("Open").OnSelect(func(w *gpui.Window) { ran = append(ran, "open") })).
		Item(PopupMenuSeparatorItem()).
		Item(NewPopupMenuItem("Disabled").Disabled(true)).
		Item(NewPopupMenuItem("Quit").OnSelect(func(w *gpui.Window) { ran = append(ran, "quit") }))
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return menu })
	win.Focus(menu.FocusHandle())

	menuKey(win, "down")
	if menu.SelectedIndex() != 0 {
		t.Fatalf("after first down: selected=%d, want 0", menu.SelectedIndex())
	}
	menuKey(win, "down")
	if menu.SelectedIndex() != 3 {
		t.Fatalf("after second down: selected=%d, want 3 (skipped separator+disabled)", menu.SelectedIndex())
	}
	// Wrap around in both directions.
	menuKey(win, "down")
	if menu.SelectedIndex() != 0 {
		t.Fatalf("wrap down: selected=%d, want 0", menu.SelectedIndex())
	}
	menuKey(win, "up")
	if menu.SelectedIndex() != 3 {
		t.Fatalf("wrap up: selected=%d, want 3", menu.SelectedIndex())
	}
	menuKey(win, "enter")
	if len(ran) != 1 || ran[0] != "quit" {
		t.Fatalf("ran=%v, want [quit]", ran)
	}
	if menu.IsOpen() {
		t.Fatal("menu still open after activation")
	}
}

func TestPopupMenuEscapeRestoresFocus(t *testing.T) {
	trap := NewFocusTrap(nil)
	menu := NewPopupMenu().Item(NewPopupMenuItem("One"))
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return menu })
	menu.SetPreviousFocus(trap.Focus())
	win.Focus(menu.FocusHandle())
	menuKey(win, "escape")
	if menu.IsOpen() {
		t.Fatal("menu still open after escape")
	}
	if win.Focused() != trap.Focus() {
		t.Fatalf("focus = %v, want restored trap handle %v", win.Focused(), trap.Focus())
	}
}

func TestPopupMenuSubmenuKeyboard(t *testing.T) {
	var ran []string
	sub := NewPopupMenu().Item(NewPopupMenuItem("Child").OnSelect(func(w *gpui.Window) {
		ran = append(ran, "child")
	}))
	menu := NewPopupMenu().
		Item(NewPopupMenuItem("Top").OnSelect(func(w *gpui.Window) { ran = append(ran, "top") })).
		Submenu("More", sub)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return menu })
	win.Focus(menu.FocusHandle())

	menuKey(win, "down") // Top
	menuKey(win, "down") // More
	if menu.SelectedIndex() != 1 {
		t.Fatalf("selected=%d, want 1 (More)", menu.SelectedIndex())
	}
	menuKey(win, "right")
	if win.Focused() != sub.FocusHandle() {
		t.Fatalf("focus after right = %v, want submenu focus", win.Focused())
	}
	if sub.SelectedIndex() != 0 {
		t.Fatalf("submenu selected=%d, want 0", sub.SelectedIndex())
	}
	menuKey(win, "enter")
	if len(ran) != 1 || ran[0] != "child" {
		t.Fatalf("ran=%v, want [child]", ran)
	}
	if menu.IsOpen() || sub.IsOpen() {
		t.Fatal("parent chain still open after submenu activation")
	}
}

func TestPopupMenuScrollableBuilds(t *testing.T) {
	menu := NewPopupMenu().Scrollable(true)
	for i := 0; i < 30; i++ {
		menu.Item(NewPopupMenuItem("Item"))
	}
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return menu })
	win.Focus(menu.FocusHandle())
	for i := 0; i < 25; i++ {
		menuKey(win, "down")
	}
	if menu.SelectedIndex() != 24 {
		t.Fatalf("selected=%d, want 24 after 25 downs", menu.SelectedIndex())
	}
	if menu.scrollHandle == nil {
		t.Fatal("scrollable menu has no scroll handle")
	}
}

func TestPopupMenuMouseActivation(t *testing.T) {
	ran := 0
	menu := NewPopupMenu().
		Item(NewPopupMenuItem("First").OnSelect(func(w *gpui.Window) { ran++ })).
		Item(NewPopupMenuItem("Second").OnSelect(func(w *gpui.Window) { ran += 10 }))
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return menu })
	b := win.ElementBounds(menu)
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		t.Fatalf("menu bounds = %v, want non-zero", b)
	}
	// Second row: top padding 4 + first row 26 + gap 2, center of row 2.
	pos := geometry.PointPixels(b.Origin.X.AsF32()+40, b.Origin.Y.AsF32()+4+26+2+13)
	menuClick(win, pos)
	if ran != 10 {
		t.Fatalf("ran=%d, want 10 (second item)", ran)
	}
	if menu.IsOpen() {
		t.Fatal("menu still open after mouse activation")
	}
}
