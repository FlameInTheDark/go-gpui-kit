package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func bigScrollable() *Scrollable {
	content := elements.NewDiv()
	content.StyleRef().W(px(2000))
	content.StyleRef().H(px(1200))
	return NewScrollable(content).Both()
}

func dragScrollbar(t *testing.T, win *gpui.Window, from, to geometry.Point[geometry.Pixels]) {
	t.Helper()
	left := platform.ButtonLeft
	win.HandleInput(platform.MouseMoveEvent{Position: from})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: from, ClickCount: 1})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: to, PressedButton: &left})
	win.Draw()
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: to, ClickCount: 1})
	win.Draw()
}

// TestHorizontalScrollbarThumbDrags checks that the painted horizontal thumb
// is interactive: pressing it and dragging pans the viewport sideways.
func TestHorizontalScrollbarThumbDrags(t *testing.T) {
	s := bigScrollable()
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return s })
	win.Draw()

	b := win.ElementBounds(s)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("scrollable has no bounds")
	}
	if s.Handle().MaxLeft().AsF32() <= 0 {
		t.Fatalf("expected a horizontal scroll extent: content=%v viewport=%v maxLeft=%v bounds=%v",
			s.Handle().ContentSize(), s.Handle().ViewportSize(), s.Handle().MaxLeft(), b)
	}
	// The thumb hugs the bottom track; grab it near its left end and drag
	// right.
	from := geometry.PointPixels(b.Origin.X.AsF32()+100, b.Origin.Y.AsF32()+b.Size.Height.AsF32()-4)
	to := geometry.PointPixels(from.X.AsF32()+200, from.Y.AsF32())
	dragScrollbar(t, win, from, to)

	if got := s.Handle().Left().AsF32(); got <= 0 {
		t.Fatalf("horizontal thumb drag: Left = %v, want a positive pan", got)
	}
}

// TestHorizontalScrollbarTrackJumps presses the horizontal track beyond the
// thumb and checks that the viewport jumps toward the press.
func TestHorizontalScrollbarTrackJumps(t *testing.T) {
	s := bigScrollable()
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return s })
	win.Draw()

	b := win.ElementBounds(s)
	pos := geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()-40, b.Origin.Y.AsF32()+b.Size.Height.AsF32()-4)
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.Draw()
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.Draw()

	max := s.Handle().MaxLeft().AsF32()
	if got := s.Handle().Left().AsF32(); got < max*0.8 {
		t.Fatalf("track press near the right end: Left = %v, want at least 80%% of MaxLeft %v", got, max)
	}
}

// TestVerticalScrollbarThumbDrags checks the vertical twin of the thumb drag.
func TestVerticalScrollbarThumbDrags(t *testing.T) {
	s := bigScrollable()
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return s })
	win.Draw()

	b := win.ElementBounds(s)
	from := geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()-4, b.Origin.Y.AsF32()+100)
	to := geometry.PointPixels(from.X.AsF32(), from.Y.AsF32()+200)
	dragScrollbar(t, win, from, to)

	if got := s.Handle().Top().AsF32(); got <= 0 {
		t.Fatalf("vertical thumb drag: Top = %v, want a positive pan", got)
	}
}
