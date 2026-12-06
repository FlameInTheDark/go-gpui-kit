package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func titleBarPoint(x, y float32) geometry.Point[geometry.Pixels] {
	return geometry.PointPixels(x, y)
}

func titleBarDown(win *gpui.Window, pos geometry.Point[geometry.Pixels], count int) {
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: count})
}

func titleBarUp(win *gpui.Window, pos geometry.Point[geometry.Pixels], count int) {
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: count})
}

func titleBarMove(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	left := platform.ButtonLeft
	win.HandleInput(platform.MouseMoveEvent{Position: pos, PressedButton: &left})
}

func titleBarBounds(t *testing.T, win *gpui.Window, bar *TitleBar) geometry.Bounds[geometry.Pixels] {
	t.Helper()
	b := win.ElementBounds(bar)
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		t.Fatalf("title bar bounds = %v, want non-zero", b)
	}
	return b
}

// TestTitleBarDragArmsOnPressAndStartsOnMove mirrors upstream: a press
// on the bar arms the move, and the first move with the button held
// starts the native drag — including a move that lands far outside
// the 34px bar (pointer capture keeps the events coming).
func TestTitleBarDragArmsOnPressAndStartsOnMove(t *testing.T) {
	bar := NewTitleBar("Test")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })
	b := titleBarBounds(t, win, bar)
	if h := b.Size.Height.AsF32(); h != TitleBarHeight {
		t.Fatalf("bar height = %v, want %v", h, TitleBarHeight)
	}

	press := titleBarPoint(b.Origin.X.AsF32()+30, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	titleBarDown(win, press, 1)
	if !bar.shouldMove || !bar.pressed {
		t.Fatalf("after press: shouldMove=%v pressed=%v, want both true", bar.shouldMove, bar.pressed)
	}

	// Drift far outside the bar: with capture the move still reaches
	// the bar handler and starts (and clears) the drag.
	titleBarMove(win, titleBarPoint(press.X.AsF32()+200, press.Y.AsF32()+120))
	if bar.shouldMove || bar.pressed {
		t.Fatalf("after move: shouldMove=%v pressed=%v, want drag started and cleared", bar.shouldMove, bar.pressed)
	}
	titleBarUp(win, press, 1)
}

// TestTitleBarControlPressDoesNotArmDrag: pressing a caption control
// keeps its click and never arms a window drag (upstream:
// controls prevent the default on mouse-down).
func TestTitleBarControlPressDoesNotArmDrag(t *testing.T) {
	closed := false
	bar := NewTitleBar("Test").OnClose(func(*gpui.Window) { closed = true })
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })
	b := titleBarBounds(t, win, bar)

	// Close button is the last 34px cell at the end edge.
	closeCenter := titleBarPoint(b.Origin.X.AsF32()+b.Size.Width.AsF32()-17, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	titleBarDown(win, closeCenter, 1)
	if bar.shouldMove {
		t.Fatal("press on close button armed a window drag")
	}
	titleBarUp(win, closeCenter, 1)
	if !closed {
		t.Fatal("close handler not called after clicking the close button")
	}
}

// TestTitleBarDoubleClickTogglesMaximize: a double-click on the bar
// toggles maximize; a single click does not. After maximizing, the
// maximize caption button becomes restore (same cell activates the
// maximize/restore handler).
func TestTitleBarDoubleClickTogglesMaximize(t *testing.T) {
	maxToggled := 0
	bar := NewTitleBar("Test").OnMaximize(func(*gpui.Window) { maxToggled++ })
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })
	b := titleBarBounds(t, win, bar)
	pw := win.PlatformWindow()
	if pw.IsMaximized() {
		t.Fatal("headless window starts maximized, want not")
	}

	pos := titleBarPoint(b.Origin.X.AsF32()+30, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	// Single click: no toggle.
	titleBarDown(win, pos, 1)
	titleBarUp(win, pos, 1)
	if pw.IsMaximized() {
		t.Fatal("single click toggled maximize")
	}
	// Double-click: toggle.
	titleBarDown(win, pos, 1)
	titleBarUp(win, pos, 1)
	titleBarDown(win, pos, 2)
	titleBarUp(win, pos, 2)
	if !pw.IsMaximized() {
		t.Fatal("double-click did not toggle maximize")
	}

	// The restore button (same cell as maximize was) now drives the
	// maximize handler.
	win.Draw()
	restoreCenter := titleBarPoint(b.Origin.X.AsF32()+b.Size.Width.AsF32()-51, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	titleBarDown(win, restoreCenter, 1)
	titleBarUp(win, restoreCenter, 1)
	if maxToggled != 1 {
		t.Fatalf("restore button activations = %d, want 1", maxToggled)
	}
}

func TestTitleBarChildrenMode(t *testing.T) {
	left := NewLabel("LeftChild")
	right := NewLabel("RightChild")
	bar := NewTitleBar("ignored").Children(left, right)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })
	win.Draw()

	lb := win.ElementBounds(left)
	rb := win.ElementBounds(right)
	if lb.Size.Width.AsF32() <= 0 || rb.Size.Width.AsF32() <= 0 {
		t.Fatalf("child bounds = %v / %v, want non-zero", lb, rb)
	}
	if !(lb.Origin.X.AsF32() < rb.Origin.X.AsF32()) {
		t.Fatalf("children not laid out start-to-end: left=%v right=%v", lb, rb)
	}
	// Children mode replaces the legacy centered-title slot.
	if cb := win.ElementBounds(bar); cb.Size.Height.AsF32() != TitleBarHeight {
		t.Fatalf("bar height = %v, want %v", cb.Size.Height.AsF32(), TitleBarHeight)
	}
}

func TestTitleBarStyleRefHeightOverride(t *testing.T) {
	bar := NewTitleBar("Test")
	bar.StyleRef().H(px(40))
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })
	b := titleBarBounds(t, win, bar)
	if h := b.Size.Height.AsF32(); h != 40 {
		t.Fatalf("bar height with StyleRef H(40) = %v, want 40", h)
	}
}

func TestTitleBarWindowOptionsHelpers(t *testing.T) {
	tb := TitleBarOptions()
	if !tb.AppearsTransparent {
		t.Fatal("TitleBarOptions().AppearsTransparent = false, want true")
	}
	if tb.Title != nil {
		t.Fatalf("TitleBarOptions().Title = %v, want nil", *tb.Title)
	}
	opts := TitleBarWindowOptions()
	if opts.Titlebar == nil {
		t.Fatal("TitleBarWindowOptions().Titlebar = nil, want transparent titlebar options")
	}
	if opts.WindowDecorations == nil || *opts.WindowDecorations != platform.DecorationsClient {
		t.Fatalf("TitleBarWindowOptions().WindowDecorations = %v, want client", opts.WindowDecorations)
	}
}
