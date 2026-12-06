package component_test

import (
	"strings"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// dockTestView is the empty root view used by the dock test windows.
type dockTestView struct{}

// dockOpenWindow opens a headless test window of the given size.
func dockOpenWindow(t *testing.T, w, h int) (*headless.Platform, *gpui.WindowHandle[dockTestView], *headless.Window) {
	t.Helper()
	hp := headless.New(geometry.SizePixels(float32(w), float32(h)))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[dockTestView](appl, platform.WindowOptions{Title: "dock-test"},
		func(_ *gpui.Window, _ *app.Context[dockTestView]) dockTestView { return dockTestView{} })
	if err != nil {
		t.Fatal(err)
	}
	hw := hp.LastWindow()
	if hw == nil {
		t.Fatal("no headless window")
	}
	return hp, &handle, hw
}

// dockSetRoot mounts the element as the window content and draws a frame.
func dockSetRoot(handle *gpui.WindowHandle[dockTestView], hw *headless.Window, build func(w *gpui.Window) gpui.Element) {
	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, _ *app.App) gpui.Element {
		return build(w)
	})
	handle.Window.Draw()
}

// dockPixelAt reads the RGBA pixel at (x, y) from the rendered framebuffer.
func dockPixelAt(hw *headless.Window, x, y int) (uint8, uint8, uint8) {
	img := hw.Image()
	if img == nil {
		return 0, 0, 0
	}
	ix := (y*img.Width + x) * 4
	if ix+2 >= len(img.Pixels) {
		return 0, 0, 0
	}
	return img.Pixels[ix], img.Pixels[ix+1], img.Pixels[ix+2]
}

// TestDockRendersPanelAndSwitchesTabs renders a single-panel dock, verifies
// the active tab content is painted, clicks the second tab header and checks
// the ActiveTab getter and the OnTabChange callback.
func TestDockRendersPanelAndSwitchesTabs(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	red := color.RGB(0xE23A3A).Hsla()
	blue := color.RGB(0x3A5FE2).Hsla()
	dswatch := func(c color.Hsla) gpui.Element {
		d := elements.NewDiv()
		d.StyleRef().W_Full()
		d.StyleRef().H_Full()
		d.StyleRef().BgColor(c)
		return d
	}

	dock := kit.NewDockArea().Width(400).Height(300)
	alpha := dock.RegisterPanel(&kit.DockPanel{Title: "", Content: func(*gpui.Window) gpui.Element { return dswatch(red) }})
	beta := dock.RegisterPanel(&kit.DockPanel{Title: "B", Content: func(*gpui.Window) gpui.Element { return dswatch(blue) }})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(alpha).Panel(beta), 0).
		Tree(kit.RootKindSplit))

	activated := ""
	dock.Panel(beta).OnActivate = func(*gpui.Window) { activated = "beta" }

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	tabs := dock.Center().FirstTabs()
	if tabs == nil || tabs.ActiveIx != 0 {
		t.Fatalf("initial active index = %v, want 0", tabs)
	}
	// Content area below the 36px tab bar shows the alpha watch.
	if r, g, b := dockPixelAt(hw, 200, 150); !(r > 150 && g < 120 && b < 120) {
		t.Fatalf("alpha content not painted at (200,150): rgb(%d,%d,%d)", r, g, b)
	}

	// Click the second tab header: the empty-titled first tab is narrow, so
	// the second header starts near x=22.
	pos := geometry.PointPixels(40, 18)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	handle.Window.Draw()

	tabs = dock.Center().FirstTabs()
	if tabs == nil || tabs.ActiveIx != 1 {
		t.Fatalf("active index after click = %v, want 1", tabs)
	}
	if activated != "beta" {
		t.Fatalf("OnActivate = %q, want beta", activated)
	}
	// The content area now shows the beta watch.
	if r, g, b := dockPixelAt(hw, 200, 150); !(b > 150 && r < 120) {
		t.Fatalf("beta content not painted after switch: rgb(%d,%d,%d)", r, g, b)
	}
	hw.Close()
}

// TestDockTabClose clicks the close button of a closable tab and checks that
// the tab is removed and OnTabClose fired.
func TestDockTabClose(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	closed := ""
	dock := kit.NewDockArea().Width(400).Height(300)
	solo := dock.RegisterPanel(&kit.DockPanel{Title: "", Closable: true})
	keep := dock.RegisterPanel(&kit.DockPanel{Title: "K"})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(solo).Panel(keep), 0).
		Tree(kit.RootKindSplit))
	dock.OnPanelRemoved(func(panel kit.PanelID, _ *gpui.Window) {
		if panel == solo {
			closed = "solo"
		}
	})

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	// The close button sits at the end of the first (untitled) header.
	pos := geometry.PointPixels(24, 18)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	handle.Window.Draw()

	if closed != "solo" {
		t.Fatalf("OnPanelRemoved = %q, want solo", closed)
	}
	tabs := dock.Center().FirstTabs()
	if tabs == nil || len(tabs.Panels) != 1 || tabs.Panels[0] != keep {
		t.Fatalf("tabs after close = %v, want [%v]", tabs, keep)
	}
	if tabs.ActiveIx != 0 {
		t.Fatalf("active index after close = %d, want 0", tabs.ActiveIx)
	}
	hw.Close()
}

// TestDockTabCloseLastTabInLoneGroup: a single closable panel alone in
// the center group renders its tab close button only when the host
// opted in via SetCloseLoneTab (hosts can close the last panel into an
// empty state); clicking it removes the panel.
func TestDockTabCloseLastTabInLoneGroup(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	closed := ""
	dock := kit.NewDockArea().Width(400).Height(300)
	solo := dock.RegisterPanel(&kit.DockPanel{Title: "Solo", Closable: true})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(solo), 0).
		Tree(kit.RootKindSplit))
	dock.OnPanelRemoved(func(panel kit.PanelID, _ *gpui.Window) {
		if panel == solo {
			closed = "solo"
		}
	})

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(dock)
	})

	// Opt-in off by default: no close button on the lone tab.
	for _, hb := range handle.Window.RenderedHitboxes() {
		if strings.Contains(hb.Key, "dock-tab-close") {
			t.Fatal("close button rendered for lone tab without SetCloseLoneTab(true)")
		}
	}
	dock.SetCloseLoneTab(true)
	handle.Window.Draw()

	var pos geometry.Point[geometry.Pixels]
	found := false
	for _, hb := range handle.Window.RenderedHitboxes() {
		if strings.Contains(hb.Key, "dock-tab-close") {
			pos = geometry.PointPixels(
				hb.Bounds.Origin.X.AsF32()+hb.Bounds.Size.Width.AsF32()/2,
				hb.Bounds.Origin.Y.AsF32()+hb.Bounds.Size.Height.AsF32()/2)
			found = true
			break
		}
	}
	if !found {
		t.Fatal("close button not rendered for the lone tab")
	}
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	handle.Window.Draw()

	if closed != "solo" {
		t.Fatalf("OnPanelRemoved = %q, want solo", closed)
	}
	if panels := dock.Center().Panels(); len(panels) != 0 {
		t.Fatalf("panels after close = %v, want []", panels)
	}
	hw.Close()
}

// TestHistoryUndoRedo exercises the generic History model.
func TestHistoryUndoRedo(t *testing.T) {
	h := kit.NewHistory[string]()
	if h.CanUndo() || h.CanRedo() {
		t.Fatal("fresh history should have empty stacks")
	}
	h.Push("a")
	h.Push("b")
	h.Push("c")
	if h.Len() != 3 {
		t.Fatalf("Len = %d, want 3", h.Len())
	}
	if !h.CanUndo() || h.CanRedo() {
		t.Fatal("after pushes: CanUndo, !CanRedo expected")
	}
	if s, ok := h.Undo(); !ok || s != "b" {
		t.Fatalf("Undo = %q, %v; want b, true", s, ok)
	}
	if s, ok := h.Undo(); !ok || s != "a" {
		t.Fatalf("Undo = %q, %v; want a, true", s, ok)
	}
	if !h.CanRedo() {
		t.Fatal("CanRedo after two undos")
	}
	if s, ok := h.Redo(); !ok || s != "b" {
		t.Fatalf("Redo = %q, %v; want b, true", s, ok)
	}
	// A new push discards the redo branch.
	h.Push("z")
	if h.CanRedo() {
		t.Fatal("push must clear the redo stack")
	}
	if h.Len() != 3 {
		t.Fatalf("Len = %d, want 3 (a, b, z)", h.Len())
	}
	if s, ok := h.Undo(); !ok || s != "b" {
		t.Fatalf("Undo = %q, %v; want b, true", s, ok)
	}

	// Limit trims the oldest states.
	h2 := kit.NewHistory[int]()
	h2.Limit(2)
	for i := 0; i < 5; i++ {
		h2.Push(i)
	}
	if h2.Len() > 3 {
		t.Fatalf("Len = %d, want <= 3 with limit 2 (2 undo states + current)", h2.Len())
	}
	if s, ok := h2.Undo(); !ok || s != 3 {
		t.Fatalf("Undo = %d, %v; want 3 (state 0..1 trimmed)", s, ok)
	}
	h2.Clear()
	if h2.CanUndo() || h2.CanRedo() || h2.Len() != 0 {
		t.Fatal("Clear must empty the history")
	}
}

// TestVirtualListScrolls renders a virtual list, checks the OnScroll report
// after an initial frame and after ScrollTo.
func TestVirtualListScrolls(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 400, 300)

	rendered := map[int]bool{}
	vl := kit.NewVirtualList(50, 20, func(ix int, w *gpui.Window) gpui.Element {
		rendered[ix] = true
		d := elements.NewDiv()
		d.StyleRef().W_Full()
		d.StyleRef().BgColor(color.RGB(0x333333).Hsla())
		return d.Child(elements.NewText("row"))
	})
	vl.Height(120)

	var lastTop, lastVisible, lastTotal int
	called := false
	vl.OnScroll(func(top int, visible int, total int) {
		called = true
		lastTop, lastVisible, lastTotal = top, visible, total
	})

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(vl)
	})

	if !called {
		t.Fatal("OnScroll was not fired on the first frame")
	}
	if lastTop != 0 || lastTotal != 50 || lastVisible <= 0 {
		t.Fatalf("first OnScroll = (%d, %d, %d), want (0, >0, 50)", lastTop, lastVisible, lastTotal)
	}
	if len(rendered) == 0 {
		t.Fatal("no rows were rendered")
	}

	// ScrollTo(10) applies on the next frame.
	vl.ScrollTo(10)
	handle.Window.Draw()
	if lastTop != 10 {
		t.Fatalf("OnScroll top after ScrollTo = %d, want 10", lastTop)
	}
	hw.Close()
}

// TestGridLayoutRendersCells paints four colored cells and samples the
// framebuffer for each quadrant.
func TestGridLayoutRendersCells(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 200, 200)

	cell := func(c color.Hsla) gpui.Element {
		d := elements.NewDiv()
		d.StyleRef().W_Full()
		d.StyleRef().H_Full()
		d.StyleRef().BgColor(c)
		return d
	}
	grid := kit.NewGridLayout(2).
		Rows(2).
		RowHeights([]float32{100, 100}).
		Gap(0)
	grid.Cell(0, 0, cell(color.RGB(0xFF0000).Hsla()))
	grid.Cell(0, 1, cell(color.RGB(0x0000FF).Hsla()))
	grid.Cell(1, 0, cell(color.RGB(0x00CC00).Hsla()))
	grid.Cell(1, 1, cell(color.RGB(0xFFCC00).Hsla()))

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(grid)
	})

	checks := []struct {
		x, y    int
		r, g, b uint8
		name    string
	}{
		{50, 50, 0xFF, 0x00, 0x00, "cell(0,0) red"},
		{150, 50, 0x00, 0x00, 0xFF, "cell(0,1) blue"},
		{50, 150, 0x00, 0xCC, 0x00, "cell(1,0) green"},
		{150, 150, 0xFF, 0xCC, 0x00, "cell(1,1) yellow"},
	}
	for _, c := range checks {
		r, g, b := dockPixelAt(hw, c.x, c.y)
		if r != c.r || g != c.g || b != c.b {
			t.Fatalf("%s at (%d,%d): rgb(%d,%d,%d), want rgb(%d,%d,%d)",
				c.name, c.x, c.y, r, g, b, c.r, c.g, c.b)
		}
	}
	hw.Close()
}

// TestDockKeepsExplicitHeightInFlexColumn reproduces the case where a dock
// with an explicit height sits above a sibling in a flex column: the dock
// must keep its height instead of collapsing to flex-basis zero.
func TestDockKeepsExplicitHeightInFlexColumn(t *testing.T) {
	_, handle, hw := dockOpenWindow(t, 300, 300)

	red := color.RGB(0xE23A3A).Hsla()
	blue := color.RGB(0x3A5FE2).Hsla()
	swatch := func(c color.Hsla) gpui.Element {
		d := elements.NewDiv()
		d.StyleRef().W_Full()
		d.StyleRef().H_Full()
		d.StyleRef().BgColor(c)
		return d
	}
	dock := kit.NewDockArea().Width(300).Height(120)
	one := dock.RegisterPanel(&kit.DockPanel{Title: "One", Content: func(*gpui.Window) gpui.Element { return swatch(red) }})
	dock.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(one), 0).
		Tree(kit.RootKindSplit))

	sibling := elements.NewDiv()
	sibling.StyleRef().W_Full()
	sibling.StyleRef().H(geometry.LengthFromPixels(geometry.Px(40)))
	sibling.StyleRef().BgColor(blue)

	dockSetRoot(handle, hw, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().FlexCol().Child(dock).Child(sibling)
	})

	if r, g, b := dockPixelAt(hw, 150, 80); !(r > 150 && g < 120 && b < 120) {
		t.Fatalf("dock content not painted at its explicit height: rgb(%d,%d,%d)", r, g, b)
	}
	if r, g, b := dockPixelAt(hw, 150, 130); !(b > 150 && r < 120) {
		t.Fatalf("sibling not painted below the dock: rgb(%d,%d,%d)", r, g, b)
	}
	hw.Close()
}
