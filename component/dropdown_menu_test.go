package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func TestDropdownMenuToggleAndActivate(t *testing.T) {
	ran := ""
	menu := NewPopupMenu().
		Item(NewPopupMenuItem("Cut").OnSelect(func(w *gpui.Window) { ran = "cut" })).
		Item(NewPopupMenuItem("Copy").OnSelect(func(w *gpui.Window) { ran = "copy" }))
	trigger := NewButton("Edit")
	dm := NewDropdownMenu(trigger, menu)
	// Hug-content column: as the bare window root the dropdown stretches
	// to the full window and every press counts as inside it.
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		return elements.NewDiv().FlexCol().ItemsStart().Child(dm)
	})

	if dm.IsOpen() {
		t.Fatal("dropdown open before any click")
	}
	tb := win.ElementBounds(trigger)
	if tb.Size.Width.AsF32() <= 0 {
		t.Fatalf("trigger bounds = %v, want non-zero", tb)
	}
	center := geometry.PointPixels(tb.Origin.X.AsF32()+tb.Size.Width.AsF32()/2, tb.Origin.Y.AsF32()+tb.Size.Height.AsF32()/2)
	menuClick(win, center)
	if !dm.IsOpen() {
		t.Fatal("dropdown not open after trigger click")
	}
	if win.Focused() != menu.FocusHandle() {
		t.Fatalf("focus = %v, want menu focus %v", win.Focused(), menu.FocusHandle())
	}
	// The popup must hang below the trigger (ghost-anchor placement), not
	// at its origin.
	win.Draw()
	mb := win.ElementBounds(menu)
	triggerBottom := tb.Origin.Y.AsF32() + tb.Size.Height.AsF32()
	if mb.Origin.Y.AsF32() < triggerBottom-1 {
		t.Fatalf("menu origin y=%v, want >= trigger bottom %v (menu bounds %v)", mb.Origin.Y.AsF32(), triggerBottom, mb)
	}

	// Keyboard: down selects Cut, enter activates and closes.
	menuKey(win, "down")
	menuKey(win, "enter")
	if ran != "cut" {
		t.Fatalf("ran=%q, want cut", ran)
	}
	if dm.IsOpen() {
		t.Fatal("dropdown still open after activation")
	}

	// Reopen and close via the trigger (toggle must not be undone by the
	// outside-press dismissal).
	menuClick(win, center)
	if !dm.IsOpen() {
		t.Fatal("dropdown did not reopen")
	}
	menuClick(win, center)
	if dm.IsOpen() {
		t.Fatal("dropdown did not close on second trigger click")
	}

	// Reopen and close via outside press.
	menuClick(win, center)
	if !dm.IsOpen() {
		t.Fatal("dropdown did not reopen for outside-press check")
	}
	menuClick(win, geometry.PointPixels(700, 500))
	if dm.IsOpen() {
		t.Fatal("dropdown still open after outside press")
	}
}

func TestButtonDropdownMenuHelper(t *testing.T) {
	menu := NewPopupMenu().Item(NewPopupMenuItem("One"))
	btn := NewButton("Menu")
	dm := btn.DropdownMenu(menu)
	if dm == nil || dm.Menu() != menu || dm.Trigger() != gpui.Element(btn) {
		t.Fatal("Button.DropdownMenu did not wire trigger+menu")
	}
	if dm.anchor != 0 { // AnchorCornerTopLeft is the zero value
		t.Fatalf("anchor = %v, want TopLeft default", dm.anchor)
	}
	dm.Anchor(2) // AnchorCornerBottomLeft: opens above the trigger
	if got := dm.anchor; got != 2 {
		t.Fatalf("anchor after Anchor(2) = %v, want 2", got)
	}
}
