package component_test

import (
	"sync"
	"testing"
	"time"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// frameLoop emulates a native event loop: ScheduleAfter posts continuations
// through the window's main-thread dispatcher, and the test drains them
// without sending any input, which is exactly the idle case where a bare
// ScheduleFrame from inside Draw used to be dropped.
type frameLoop struct {
	mu    sync.Mutex
	queue []func()
}

func (l *frameLoop) post(f func()) {
	l.mu.Lock()
	l.queue = append(l.queue, f)
	l.mu.Unlock()
}

func (l *frameLoop) drain() int {
	l.mu.Lock()
	q := l.queue
	l.queue = nil
	l.mu.Unlock()
	for _, f := range q {
		f()
	}
	return len(q)
}

// waitForFrame ticks the fake loop once after giving armed timers time to
// elapse, so one 16-30ms animation step runs without pointer input.
func (l *frameLoop) waitForFrame() {
	time.Sleep(25 * time.Millisecond)
	l.drain()
	time.Sleep(5 * time.Millisecond)
	l.drain()
}

// animationWindow opens a headless window with a working main-thread
// dispatcher so component animation timers are exercised.
func animationWindow(t *testing.T, build func(w *gpui.Window) gpui.Element) (*gpui.Window, *frameLoop) {
	t.Helper()
	hp := headless.New(geometry.SizePixels(600, 500))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[ctrlView](appl, platform.WindowOptions{Title: "anim"},
		func(w *gpui.Window, cx *app.Context[ctrlView]) ctrlView { return ctrlView{} })
	if err != nil {
		t.Fatal(err)
	}
	loop := &frameLoop{}
	handle.Window.SetMainThreadDispatch(loop.post)
	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, _ *app.App) gpui.Element {
		return build(w)
	})
	handle.Window.Draw()
	return handle.Window, loop
}

// TestSidebarAnimationAdvancesWithoutInput guards the idle frame scheduling:
// after the collapse state changes, the 200ms width transition must finish on
// its own, with frames delivered only by the scheduled timers.
func TestSidebarAnimationAdvancesWithoutInput(t *testing.T) {
	sidebar := kit.NewSidebar().ID("anim-sidebar").Width(240)
	win, loop := animationWindow(t, func(w *gpui.Window) gpui.Element {
		root := elements.NewDiv().Flex().Size_Full()
		root.Children(sidebar, elements.NewDiv().Flex1())
		return root
	})

	if got := win.ElementBounds(sidebar).Size.Width.AsF32(); got != 240 {
		t.Fatalf("initial width = %v, want 240", got)
	}

	sidebar.Collapsed(true)
	win.Refresh()
	loop.waitForFrame()
	if got := win.ElementBounds(sidebar).Size.Width.AsF32(); got != 240 {
		t.Fatalf("width on the retarget frame = %v, want 240", got)
	}

	widths := []float32{}
	for i := 0; i < 20; i++ {
		loop.waitForFrame()
		width := win.ElementBounds(sidebar).Size.Width.AsF32()
		widths = append(widths, width)
		if width <= 48 {
			break
		}
	}
	if len(widths) == 0 {
		t.Fatal("no frames ran")
	}
	intermediate := 0
	for _, width := range widths {
		if width > 48.5 && width < 239.5 {
			intermediate++
		}
	}
	if intermediate < 3 {
		t.Fatalf("transition widths %v: want at least 3 intermediate frames", widths)
	}
	if got := widths[len(widths)-1]; got != 48 {
		t.Fatalf("final width = %v, want 48 (widths %v)", got, widths)
	}
}

// TestSwitchAnimationAdvancesWithoutInput covers the other component that
// drives its own motion value.
func TestSwitchAnimationAdvancesWithoutInput(t *testing.T) {
	toggle := kit.NewSwitch()
	win, loop := animationWindow(t, func(w *gpui.Window) gpui.Element {
		root := elements.NewDiv()
		root.Child(toggle)
		return root
	})
	b := win.ElementBounds(toggle)
	ctrlClickOn(win, geometry.PointPixels(b.Origin.X.AsF32()+4, b.Origin.Y.AsF32()+8))
	win.Draw()
	if !toggle.IsChecked() {
		t.Fatal("click did not check the switch")
	}
	for i := 0; i < 20; i++ {
		loop.waitForFrame()
	}
	// The thumb animation is internal; a finished transition arms no more
	// timer ticks, so the fake loop must go quiet.
	time.Sleep(30 * time.Millisecond)
	if pending := loop.drain(); pending != 0 {
		t.Fatalf("animation kept scheduling frames after it settled (%d pending)", pending)
	}
}

// TestSidebarClickStartsIdleAnimation guards the whole user path: a click
// flips the collapse flag and calls Refresh; the posted frame must run without
// pointer movement and the width transition must then finish on its own.
func TestSidebarClickStartsIdleAnimation(t *testing.T) {
	collapsed := false
	toggle := kit.NewSidebarToggleButton().OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		collapsed = !collapsed
		w.Refresh()
	})
	sidebar := kit.NewSidebar().ID("click-anim").Width(240)
	win, loop := animationWindow(t, func(w *gpui.Window) gpui.Element {
		sidebar.Collapsed(collapsed)
		root := elements.NewDiv().Flex().Size_Full()
		root.Children(sidebar, elements.NewDiv().Flex1(), toggle)
		return root
	})

	b := win.ElementBounds(toggle)
	ctrlClickOn(win, geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()/2,
		b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2))
	if !collapsed {
		t.Fatal("click did not reach the toggle")
	}
	widths := []float32{}
	for i := 0; i < 20; i++ {
		loop.waitForFrame()
		width := win.ElementBounds(sidebar).Size.Width.AsF32()
		widths = append(widths, width)
		if width <= 48 {
			break
		}
	}
	if got := widths[len(widths)-1]; got != 48 {
		t.Fatalf("width after the click-driven transition = %v, want 48 (widths %v)", got, widths)
	}
}

func ctrlClickOn(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}
