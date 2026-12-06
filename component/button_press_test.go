package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// buttonPixel samples the RGBA value at (x, y) of the headless framebuffer.
func buttonPixel(win ctrlWin, x, y int) [4]byte {
	img := win.hw.Image()
	row := int(img.Width)
	i := (y*row + x) * 4
	return [4]byte{img.Pixels[i], img.Pixels[i+1], img.Pixels[i+2], img.Pixels[i+3]}
}

// TestCtrlButtonClearsPressedStateAfterRelease guards the pressed (: active)
// state: a button must return to its normal surface once the pointer is
// released and moved away. The release listener used to be registered in the
// bubble phase, so the capture-phase branch that cleared the state never ran
// and a clicked button stayed visually pressed until some unrelated redraw.
func TestCtrlButtonClearsPressedStateAfterRelease(t *testing.T) {
	btn := kit.NewButton("Click me")
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(_ *gpui.Window, _ *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
		})
	pos := geometry.PointPixels(50, 32)
	away := geometry.PointPixels(180, 90)

	normal := buttonPixel(win, 50, 32)
	win.hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	pressed := buttonPixel(win, 50, 32)
	if pressed == normal {
		t.Fatalf("button did not change appearance while pressed: %v", pressed)
	}
	win.hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.hw.DispatchInput(platform.MouseMoveEvent{Position: away})
	if got := buttonPixel(win, 50, 32); got != normal {
		t.Fatalf("button stayed pressed after release: got %v, want %v", got, normal)
	}
}

// TestCtrlButtonClearsPressedStateOnReleaseOutside covers the press-drag-off
// gesture: releasing outside must also clear the pressed surface so the
// button does not stay stuck.
func TestCtrlButtonClearsPressedStateOnReleaseOutside(t *testing.T) {
	btn := kit.NewButton("Click me")
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(_ *gpui.Window, _ *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
		})
	pos := geometry.PointPixels(50, 32)
	outside := geometry.PointPixels(170, 80)

	normal := buttonPixel(win, 50, 32)
	win.hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.hw.DispatchInput(platform.MouseMoveEvent{Position: outside})
	win.hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: outside, ClickCount: 1})
	win.hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(10, 90)})
	if got := buttonPixel(win, 50, 32); got != normal {
		t.Fatalf("button stayed pressed after releasing outside: got %v, want %v", got, normal)
	}
}
