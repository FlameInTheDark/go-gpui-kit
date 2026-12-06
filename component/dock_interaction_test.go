package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// dockDragTo performs a tab drag from (x0,y0) to (x1,y1) at the tab-bar height.
func dockDragTo(t *testing.T, handle *gpui.WindowHandle[dockTestView], hw interface {
	DispatchInput(platform.Input) platform.DispatchEventResult
}, x0, y0, x1, y1 float32) {
	t.Helper()
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(x0, y0), ClickCount: 1})
	hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(x0+10, y0)})
	hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(x1, y1)})
	if !handle.Window.HasActiveDrag() {
		t.Fatalf("drag from (%g,%g) did not start", x0, y0)
	}
	handle.Window.Draw()
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(x1, y1), ClickCount: 1})
	handle.Window.Draw()
}

// TestDockDragTabAcrossGroups moves a tab from one tab group onto another
// group's tab header: the tab must move, never duplicate.
func TestDockDragTabAcrossGroups(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	dock := kit.NewDockArea().Width(400).Height(300)
	a := dock.RegisterPanel(&kit.DockPanel{Title: "A"})
	b := dock.RegisterPanel(&kit.DockPanel{Title: "B"})
	c := dock.RegisterPanel(&kit.DockPanel{Title: "C"})
	d := dock.RegisterPanel(&kit.DockPanel{Title: "D"})
	dock.SetCenter(kit.HSplit().
		Child(kit.TabsLayout().Panel(a, b), 200).
		Child(kit.TabsLayout().Panel(c, d), 200).
		Tree(kit.RootKindSplit))
	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	// Drop A on the third tab (C) of the right group.
	dockDragTo(t, handle, hw, 18, 18, 260, 18)

	panels := dock.Center().Panels()
	if len(panels) != 4 {
		t.Fatalf("panel count after move = %d (%v), want 4", len(panels), panels)
	}
	first := dock.Center().FindPanelNode(a)
	second := dock.Center().FindPanelNode(c)
	if first == nil || second == nil || first.ID != second.ID {
		t.Fatalf("A did not move into the right group: %v", dock.Center().NodeIDs())
	}
	if first.Panels[0] != c || first.Panels[1] != a {
		t.Fatalf("right group after drop = %v, want [C A D]", first.Panels)
	}
}

// TestDockDragTabToEmptyTabBar drops a tab on the empty space after another
// group's last tab: it must append to that bar.
func TestDockDragTabToEmptyTabBar(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	dock := kit.NewDockArea().Width(400).Height(300)
	a := dock.RegisterPanel(&kit.DockPanel{Title: "A"})
	b := dock.RegisterPanel(&kit.DockPanel{Title: "B"})
	c := dock.RegisterPanel(&kit.DockPanel{Title: "C"})
	d := dock.RegisterPanel(&kit.DockPanel{Title: "D"})
	dock.SetCenter(kit.HSplit().
		Child(kit.TabsLayout().Panel(a, b), 200).
		Child(kit.TabsLayout().Panel(c, d), 200).
		Tree(kit.RootKindSplit))
	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	// Past the last tab of the right group.
	dockDragTo(t, handle, hw, 18, 18, 370, 18)

	right := dock.Center().FindPanelNode(d)
	if right == nil {
		t.Fatal("right group disappeared")
	}
	want := []kit.PanelID{c, d, a}
	if len(right.Panels) != len(want) {
		t.Fatalf("right group after empty-space drop = %v, want %v", right.Panels, want)
	}
	for i := range want {
		if right.Panels[i] != want[i] {
			t.Fatalf("right group after empty-space drop = %v, want %v", right.Panels, want)
		}
	}
	if left := dock.Center().FindPanelNode(b); left == nil || len(left.Panels) != 1 || left.Panels[0] != b {
		t.Fatalf("left group after move = %v, want [B]", left)
	}
	if len(dock.Center().Panels()) != 4 {
		t.Fatalf("panel count after move = %v, want 4 unique", dock.Center().Panels())
	}
}

// TestDockDragTabToOwnEmptySpace moves a tab to the end of its own bar.
func TestDockDragTabToOwnEmptySpace(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	dock := kit.NewDockArea().Width(400).Height(300)
	a := dock.RegisterPanel(&kit.DockPanel{Title: "A"})
	b := dock.RegisterPanel(&kit.DockPanel{Title: "B"})
	c := dock.RegisterPanel(&kit.DockPanel{Title: "C"})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(a, b, c), 0).
		Tree(kit.RootKindSplit))
	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	dockDragTo(t, handle, hw, 18, 18, 350, 18)

	tabs := dock.Center().FirstTabs()
	want := []kit.PanelID{b, c, a}
	if tabs == nil || len(tabs.Panels) != len(want) {
		t.Fatalf("tabs after own-bar drop = %v, want %v", tabs, want)
	}
	for i := range want {
		if tabs.Panels[i] != want[i] {
			t.Fatalf("tabs after own-bar drop = %v, want %v", tabs.Panels, want)
		}
	}
}

// TestDockDragTabBetweenDocks drops a center tab on a side dock's empty tab
// strip: it leaves the center and appends to the dock without duplicating.
func TestDockDragTabBetweenDocks(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	dock := kit.NewDockArea().Width(400).Height(300)
	a := dock.RegisterPanel(&kit.DockPanel{Title: "A"})
	b := dock.RegisterPanel(&kit.DockPanel{Title: "B"})
	c := dock.RegisterPanel(&kit.DockPanel{Title: "C"})
	d := dock.RegisterPanel(&kit.DockPanel{Title: "D"})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(a, b), 0).
		Tree(kit.RootKindSplit))
	dock.SetDock(kit.DockRight, kit.VSplit().
		Child(kit.TabsLayout().Panel(c, d), 0).
		Tree(kit.RootKindAny), 120)
	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	dockDragTo(t, handle, hw, 18, 18, 362, 18)

	center := dock.Center().Panels()
	if len(center) != 1 || center[0] != b {
		t.Fatalf("center after dock move = %v, want [B]", center)
	}
	right := dock.DockTree(kit.DockRight)
	if right == nil {
		t.Fatal("right dock disappeared")
	}
	panels := right.Panels()
	if len(panels) != 3 || panels[0] != c || panels[1] != d || panels[2] != a {
		t.Fatalf("right dock after move = %v, want [C D A]", panels)
	}
}

// TestDockScrollablePanelScrolls checks that a Scrollable panel body receives
// wheel input inside the dock.
func TestDockScrollablePanelScrolls(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	var rows []gpui.Element
	for i := 0; i < 50; i++ {
		rows = append(rows, elements.NewDiv().W_Full().H(geometry.LengthFromPixels(geometry.Px(24))))
	}
	scroll := kit.NewScrollable(elements.NewDiv().FlexCol().W_Full().Children(rows...))

	dock := kit.NewDockArea().Width(400).Height(300)
	p := dock.RegisterPanel(&kit.DockPanel{Title: "P", Content: func(*gpui.Window) gpui.Element { return scroll }})
	dock.SetCenter(kit.VSplit().Child(kit.TabsLayout().Panel(p), 0).Tree(kit.RootKindSplit))

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	for i := 0; i < 5; i++ {
		hw.DispatchInput(platform.ScrollEvent{Position: geometry.PointPixels(200, 150), Delta: platform.ScrollDeltaLines(0, -3)})
	}
	handle.Window.Draw()
	if scroll.ScrollOffset().Y >= 0 {
		t.Fatalf("panel content did not scroll: offset %v", scroll.ScrollOffset())
	}
}

// TestScrollableOnScrollDrivesOffset checks the custom listener keeps the
// default wheel translation: the callback and the offset both advance.
func TestScrollableOnScrollDrivesOffset(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	var rows []gpui.Element
	for i := 0; i < 50; i++ {
		rows = append(rows, elements.NewDiv().W_Full().H(geometry.LengthFromPixels(geometry.Px(24))))
	}
	scroll := kit.NewScrollable(elements.NewDiv().FlexCol().W_Full().Children(rows...))
	fired := 0
	scroll.OnScroll(func(_ geometry.Point[geometry.Pixels], _ *gpui.Window) { fired++ })
	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(scroll)
	})
	for i := 0; i < 5; i++ {
		hw.DispatchInput(platform.ScrollEvent{Position: geometry.PointPixels(200, 150), Delta: platform.ScrollDeltaLines(0, -3)})
	}
	handle.Window.Draw()
	if fired != 5 {
		t.Fatalf("OnScroll fired %d times, want 5", fired)
	}
	if scroll.ScrollOffset().Y >= 0 {
		t.Fatalf("scrollable with OnScroll did not move: offset %v", scroll.ScrollOffset())
	}
}
