package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

type dockScrollView struct{}

// TestDockTabStripWheelScrollsHorizontally checks that a plain vertical wheel
// over a full tab strip pans it sideways, like the upstream tab bar's scroll
// mask. The strip's offset lives on the per-group scroll handle.
func TestDockTabStripWheelScrollsHorizontally(t *testing.T) {
	hp := headless.New(geometry.SizePixels(400, 300))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[dockScrollView](appl, platform.WindowOptions{Title: "dock-tabs"},
		func(_ *gpui.Window, _ *app.Context[dockScrollView]) dockScrollView {
			return dockScrollView{}
		})
	if err != nil {
		t.Fatal(err)
	}
	hw := hp.LastWindow()
	if hw == nil {
		t.Fatal("no headless window")
	}

	dock := NewDockArea().Width(400).Height(300)
	layout := TabsLayout()
	for i := 0; i < 10; i++ {
		panel := dock.RegisterPanel(&DockPanel{Title: "A fairly long panel title"})
		layout.Panel(panel)
	}
	dock.SetCenter(VSplit().Child(layout, 0).Tree(RootKindSplit))

	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, _ *app.App) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})
	handle.Window.Draw()

	tabs := dock.Center().FirstTabs()
	if tabs == nil {
		t.Fatal("no tab group")
	}
	scroll := dock.tabScroll[tabs.ID]
	if scroll == nil {
		t.Fatal("tab strip has no scroll handle")
	}

	for i := 0; i < 4; i++ {
		hw.DispatchInput(platform.ScrollEvent{
			Position: geometry.PointPixels(200, 18),
			Delta:    platform.ScrollDeltaLines(0, -3),
		})
	}
	handle.Window.Draw()
	if scroll.Left().AsF32() <= 0 {
		t.Fatalf("tab strip did not scroll: left offset %v", scroll.Left())
	}
}
