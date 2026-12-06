package component_test

import (
	"math"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// TestCtrlResizableDragResizesPanels drags the grip between two fixed panels
// in a headless window and checks the resulting sizes, the min/max clamp and
// that ContentFn (the per-frame panel body builder) runs on every frame.
//
// Geometry: the group fills a 500x240 window under a P_4 (16px) padding, so
// it covers x 16..484. Panel "a" is 100 wide, "b" 220, "c" 80 and the grips
// are 4 wide, so the first grip spans x 116..120.
func TestCtrlResizableDragResizesPanels(t *testing.T) {
	const pad = float32(16)
	builds := 0
	pane := func(w *gpui.Window) gpui.Element {
		builds++
		return elements.NewDiv().Size_Full()
	}
	group := kit.NewResizablePanelGroup(
		kit.ResizablePanel{ID: "a", Size: 100, Min: 60, Max: 160, ContentFn: pane},
		kit.ResizablePanel{ID: "b", Size: 220, Min: 60, ContentFn: pane},
		kit.ResizablePanel{ID: "c", Size: 80, Min: 60, ContentFn: pane},
	).HandleWidth(4).OnResize(func(_ []float32, w *gpui.Window) { w.Refresh() })

	win := ctrlOpenWindow(t, geometry.SizePixels(500, 240),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().Child(group)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if builds < len(group.Sizes()) {
		t.Fatalf("ContentFn builds = %d, want at least %d (one per panel)", builds, len(group.Sizes()))
	}
	if got := group.Sizes(); got[0] != 100 || got[1] != 220 || got[2] != 80 {
		t.Fatalf("initial sizes = %v, want [100 220 80]", got)
	}

	left := platform.ButtonLeft
	press := func(x float32) {
		win.hw.DispatchInput(platform.MouseDownEvent{
			Button: left, Position: geometry.PointPixels(x, 100), ClickCount: 1})
		win.w.Draw() // painting registers the window-level drag listeners
	}
	move := func(x float32) {
		win.hw.DispatchInput(platform.MouseMoveEvent{
			Position: geometry.PointPixels(x, 100), PressedButton: &left})
	}
	release := func(x, y float32) {
		win.hw.DispatchInput(platform.MouseUpEvent{
			Button: left, Position: geometry.PointPixels(x, y), ClickCount: 1})
	}
	drag := func(fromX, toX float32) {
		press(fromX)
		move(toX)
		release(toX, 100)
	}

	// Drag the first grip 40px right: a grows, b shrinks, c is untouched.
	drag(pad+102, pad+142)
	got := group.Sizes()
	if got[0] != 140 || got[1] != 180 {
		t.Fatalf("after drag sizes = %v, want a=140 b=180", got)
	}
	if got[2] != 80 {
		t.Fatalf("third panel changed: %v", got)
	}

	// Releasing outside the group ends the drag: a later button-less move
	// must not keep resizing.
	press(pad + 142)
	move(pad + 152)
	release(2, 2)
	got = group.Sizes()
	if got[0] != 150 || got[1] != 170 {
		t.Fatalf("after partial drag sizes = %v, want a=150 b=170", got)
	}
	win.hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(300, 100)})
	if after := group.Sizes(); after[0] != 150 {
		t.Fatalf("move after release resized the panel: %v, want a=150", after[0])
	}

	// The same grip now sits at x 166..170; dragging far right clamps a to
	// its 160px maximum and b keeps the rest of the pair.
	drag(pad+152, 460)
	got = group.Sizes()
	if got[0] != 160 {
		t.Fatalf("maximum clamp: a = %v, want 160", got[0])
	}
	if math.Abs(float64(got[0]+got[1]-320)) > 0.01 {
		t.Fatalf("panels a+b = %v, want 320 (sizes %v)", got[0]+got[1], got)
	}

	before := builds
	win.w.Draw()
	if builds <= before {
		t.Fatalf("ContentFn did not run on a later frame: %d -> %d", before, builds)
	}
	win.hw.Close()
}

// TestCtrlResizableContentStillWorks verifies the static Content field (the
// pre-existing API) is rendered when no ContentFn is set.
func TestCtrlResizableContentStillWorks(t *testing.T) {
	body := elements.NewDiv().Size_Full()
	body.StyleRef().BgColor(gc.RGB(0x336699).Hsla())
	group := kit.NewResizablePanelGroup(
		kit.ResizablePanel{ID: "only", Content: body},
	)
	win := ctrlOpenWindow(t, geometry.SizePixels(300, 160),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().Size_Full().Child(group)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if win.w.RenderedScene() == nil || len(win.w.RenderedScene().Quads) == 0 {
		t.Fatal("panel content painted no quads")
	}
	win.hw.Close()
}
