package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// ctrlKey dispatches one key press with the given key name.
func ctrlKey(hw *headless.Window, key string) {
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: key}})
}

// TestCtrlSidebarMenuRowTogglesSubmenu guards ClickToToggle: clicking the row
// opens and closes its submenu, and the submenu items only take layout space
// while open.
func TestCtrlSidebarMenuRowTogglesSubmenu(t *testing.T) {
	designItem := kit.NewSidebarMenuItem("Design")
	projects := kit.NewSidebarMenuItem("Projects").
		Icon(icons.IconFolder).
		ClickToToggle(true).
		Child(designItem)
	menu := kit.NewSidebarMenu().Child(projects)
	sidebar := kit.NewSidebar(kit.NewSidebarGroup("Application").Child(menu)).Width(220)
	win := ctrlOpenWindow(t, geometry.SizePixels(500, 400), func(_ *gpui.Window, _ *app.App) gpui.Element {
		return sidebar
	})

	if projects.IsOpen() {
		t.Fatal("submenu starts closed")
	}
	if b := win.w.ElementBounds(designItem); b.Size.Height.AsF32() != 0 {
		t.Fatalf("closed submenu item occupies %v height, want 0", b.Size.Height.AsF32())
	}

	b := win.w.ElementBounds(projects)
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+40, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2))
	win.w.Draw()

	if !projects.IsOpen() {
		t.Fatal("clicking the row did not open the submenu")
	}
	if b := win.w.ElementBounds(designItem); b.Size.Height.AsF32() <= 0 {
		t.Fatal("open submenu item has no layout height")
	}

	b = win.w.ElementBounds(projects)
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+40, b.Origin.Y.AsF32()+14))
	win.w.Draw()
	if projects.IsOpen() {
		t.Fatal("clicking the row again did not close the submenu")
	}
}

// TestCtrlSidebarMenuKeyboardNavigation guards the upstream menu keyboard
// model: clicking a row remembers it, Right opens/descends, Left closes or
// returns to the parent, and Enter activates the focused row.
func TestCtrlSidebarMenuKeyboardNavigation(t *testing.T) {
	projects := kit.NewSidebarMenuItem("Projects").
		DefaultOpen(true).
		ClickToToggle(true).
		Children(
			kit.NewSidebarMenuItem("Design"),
			kit.NewSidebarMenuItem("Engineering"),
		)
	menu := kit.NewSidebarMenu().Children(
		kit.NewSidebarMenuItem("Dashboard").Active(true),
		projects,
	)
	sidebar := kit.NewSidebar(kit.NewSidebarGroup("Application").Child(menu)).Width(220)
	win := ctrlOpenWindow(t, geometry.SizePixels(500, 400), func(_ *gpui.Window, _ *app.App) gpui.Element {
		return sidebar
	})

	// Clicking the row focuses the menu and closes the submenu.
	b := win.w.ElementBounds(projects)
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+60, b.Origin.Y.AsF32()+14))
	win.w.Draw()
	if projects.IsOpen() {
		t.Fatal("click did not close the submenu")
	}

	// Right reopens the focused row's submenu.
	ctrlKey(win.hw, "right")
	win.w.Draw()
	if !projects.IsOpen() {
		t.Fatal("right did not open the focused submenu")
	}

	// Right again descends to the first child, Left climbs back, Left closes.
	ctrlKey(win.hw, "right")
	ctrlKey(win.hw, "left")
	win.w.Draw()
	if !projects.IsOpen() {
		t.Fatal("moving to the parent row closed the submenu")
	}
	ctrlKey(win.hw, "left")
	win.w.Draw()
	if projects.IsOpen() {
		t.Fatal("left on the expanded parent did not close the submenu")
	}

	// Enter activates the focused row (toggles it open again).
	ctrlKey(win.hw, "enter")
	win.w.Draw()
	if !projects.IsOpen() {
		t.Fatal("enter did not activate the focused row")
	}

	// Down from the focused parent reaches the open submenu's first child;
	// Enter on it must not close the parent (the child has no submenu).
	ctrlKey(win.hw, "down")
	ctrlKey(win.hw, "enter")
	win.w.Draw()
	if !projects.IsOpen() {
		t.Fatal("enter on a child row closed the parent submenu")
	}
}

func TestCtrlSidebarMenuCaretDoesNotActivateRow(t *testing.T) {
	rowClicks := 0
	projects := kit.NewSidebarMenuItem("Projects").
		Icon(icons.IconFolder).
		Open(true).
		OnClick(func(_ gpui.ClickEvent, _ *gpui.Window) { rowClicks++ }).
		Children(kit.NewSidebarMenuItem("Design"))
	menu := kit.NewSidebarMenu().Child(projects)
	sidebar := kit.NewSidebar(kit.NewSidebarGroup("Application").Child(menu)).Width(220)
	win := ctrlOpenWindow(t, geometry.SizePixels(500, 400), func(_ *gpui.Window, _ *app.App) gpui.Element {
		return sidebar
	})

	b := win.w.ElementBounds(projects)
	ctrlClick(win.hw, geometry.PointPixels(
		b.Origin.X.AsF32()+b.Size.Width.AsF32()-18,
		b.Origin.Y.AsF32()+14,
	))
	win.w.Draw()

	if projects.IsOpen() {
		t.Fatal("caret click did not close the submenu")
	}
	if rowClicks != 0 {
		t.Fatalf("row click handler fired %d times on the caret, want 0", rowClicks)
	}
}

// TestCtrlSidebarIconCollapseHidesLabelAndSubmenu keeps the icon rail: open
// submenus disappear while the header, footer and icons stay laid out.
func TestCtrlSidebarIconCollapseHidesLabelAndSubmenu(t *testing.T) {
	designItem := kit.NewSidebarMenuItem("Design")
	projects := kit.NewSidebarMenuItem("Projects").
		Icon(icons.IconFolder).
		Open(true).
		Child(designItem)
	menu := kit.NewSidebarMenu().Child(projects)
	header := kit.NewSidebarHeader().Child(elements.NewText("Acme Inc"))
	footer := kit.NewSidebarFooter().Child(elements.NewText("Jason Lee"))
	sidebar := kit.NewSidebar(kit.NewSidebarGroup("Application").Child(menu)).
		Header(header).
		Footer(footer).
		Width(220).
		Collapsed(true)
	win := ctrlOpenWindow(t, geometry.SizePixels(500, 400), func(_ *gpui.Window, _ *app.App) gpui.Element {
		return sidebar
	})

	if b := win.w.ElementBounds(sidebar); b.Size.Width.AsF32() != 48 {
		t.Fatalf("icon-collapsed sidebar width = %v, want 48", b.Size.Width.AsF32())
	}
	if b := win.w.ElementBounds(designItem); b.Size.Width.AsF32() != 0 {
		t.Fatalf("submenu stayed visible while collapsed (%v wide)", b.Size.Width.AsF32())
	}
	if b := win.w.ElementBounds(header); b.Size.Width.AsF32() <= 0 {
		t.Fatal("header disappeared while icon-collapsed")
	}
	if b := win.w.ElementBounds(footer); b.Size.Width.AsF32() <= 0 {
		t.Fatal("footer disappeared while icon-collapsed")
	}
	b := win.w.ElementBounds(projects)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("menu item disappeared while icon-collapsed")
	}
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()/2, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2))
	win.w.Draw()
	if !projects.IsOpen() {
		t.Fatal("collapsed icon row should not close the remembered submenu state")
	}
}
