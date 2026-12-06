package main

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

type sidebarTestView struct{}

// openSidebarExample renders the example on a headless window.
func openSidebarExample(t *testing.T, e *example) *core.Window {
	t.Helper()
	hp := headless.New(geometry.SizePixels(900, 620))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[sidebarTestView](appl,
		platform.WindowOptions{Title: "sidebar-example"},
		func(*core.Window, *app.Context[sidebarTestView]) sidebarTestView {
			return sidebarTestView{}
		})
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *core.Window, _ *app.App) core.Element {
		return e.render(w)
	})
	handle.Window.Draw()
	return handle.Window
}

// itemByLabel finds a menu row in the example.
func itemByLabel(e *example, label string) *component.SidebarMenuItem {
	for _, item := range e.items {
		if item.Label() == label {
			return item
		}
	}
	return nil
}

// clickItem presses and releases on the centre of a menu row.
func clickItem(t *testing.T, win *core.Window, item *component.SidebarMenuItem) {
	t.Helper()
	b := win.ElementBounds(item)
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		t.Fatalf("%q has no bounds", item.Label())
	}
	pos := geometry.PointPixels(
		b.Origin.X.AsF32()+b.Size.Width.AsF32()/2,
		b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2,
	)
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

// TestSidebarSelectionSwitchesView guards the menu wiring: clicking a row
// changes the selected view and moves the active highlight, including rows
// inside the open Projects submenu.
func TestSidebarSelectionSwitchesView(t *testing.T) {
	e := newExample()
	win := openSidebarExample(t, e)

	inbox := itemByLabel(e, "Inbox")
	if inbox == nil {
		t.Fatal("missing Inbox row")
	}
	clickItem(t, win, inbox)
	win.Draw()
	if e.active != "Inbox" {
		t.Fatalf("active view = %q, want Inbox", e.active)
	}
	if !inbox.IsActive() {
		t.Fatal("Inbox row is not highlighted")
	}
	if dashboard := itemByLabel(e, "Dashboard"); dashboard == nil || dashboard.IsActive() {
		t.Fatal("Dashboard stayed active after selecting Inbox")
	}

	design := itemByLabel(e, "Design")
	if design == nil {
		t.Fatal("missing Design row")
	}
	if !e.sidebarMenuOpen("Projects") {
		t.Fatal("Projects submenu is not open before clicking Design")
	}
	clickItem(t, win, design)
	win.Draw()
	if e.active != "Design" {
		t.Fatalf("active view = %q, want Design", e.active)
	}
	if !design.IsActive() || inbox.IsActive() {
		t.Fatal("submenu selection did not move the active highlight")
	}
}

// sidebarMenuOpen reports whether the named submenu row is open.
func (e *example) sidebarMenuOpen(label string) bool {
	for _, item := range e.items {
		if item.Label() == label {
			return item.IsOpen()
		}
	}
	return false
}
