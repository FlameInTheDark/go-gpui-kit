package component_test

import (
	"testing"
	"time"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// sidebarShell builds a row with a sidebar and a flexible sibling so the test
// can observe how much layout width the collapsed sidebar releases.
func sidebarShell(sidebar *kit.Sidebar, sibling *elements.Div) func(*gpui.Window, *app.App) gpui.Element {
	return func(_ *gpui.Window, _ *app.App) gpui.Element {
		root := elements.NewDiv().Flex().Size_Full()
		root.Child(sidebar)
		root.Child(sibling)
		return root
	}
}

// TestCtrlSidebarOffcanvasReleasesLayout guards the offcanvas collapse: the
// offcanvas mode must remove the sidebar (and its divider) from the layout so
// the main panel can take the freed width, instead of clipping the nav list
// into a narrow strip.
func TestCtrlSidebarOffcanvasReleasesLayout(t *testing.T) {
	nav := kit.NewNavList([]kit.NavItem{
		{ID: "a", Label: "Overview", Icon: "layout-dashboard"},
		{ID: "b", Label: "Activity", Icon: "activity"},
	}).ActiveID("a")
	sidebar := kit.NewSidebar(nav).Width(200).
		Collapsible(kit.SidebarCollapseOffcanvas)
	sibling := elements.NewDiv().Flex1()
	win := ctrlOpenWindow(t, geometry.SizePixels(600, 300), sidebarShell(sidebar, sibling))

	if b := win.w.ElementBounds(sidebar); b.Size.Width.AsF32() != 200 {
		t.Fatalf("expanded sidebar width = %v, want 200", b.Size.Width.AsF32())
	}

	sidebar.Collapsed(true)
	win.w.Draw()
	// The offcanvas close transition keeps the content mounted for 200ms.
	time.Sleep(250 * time.Millisecond)
	win.w.Draw()
	if b := win.w.ElementBounds(sidebar); b.Size.Width.AsF32() != 0 {
		t.Fatalf("collapsed offcanvas sidebar width = %v, want 0", b.Size.Width.AsF32())
	}
	if b := win.w.ElementBounds(sibling); b.Origin.X.AsF32() != 0 {
		t.Fatalf("sibling origin x = %v, want 0 after offcanvas collapse", b.Origin.X.AsF32())
	}
}

// TestCtrlSidebarIconCollapseNarrowsRail keeps the default collapsed mode.
func TestCtrlSidebarIconCollapseNarrowsRail(t *testing.T) {
	sidebar := kit.NewSidebar(kit.NewNavList(nil)).Width(200).Collapsed(true)
	sibling := elements.NewDiv().Flex1()
	win := ctrlOpenWindow(t, geometry.SizePixels(600, 300), sidebarShell(sidebar, sibling))
	if b := win.w.ElementBounds(sidebar); b.Size.Width.AsF32() != 48 {
		t.Fatalf("icon-collapsed sidebar width = %v, want 48", b.Size.Width.AsF32())
	}
}

// TestCtrlNavListCollapsedIconsClickable guards the icon rail: the collapsed
// NavList drops labels but keeps each icon row interactive.
func TestCtrlNavListCollapsedIconsClickable(t *testing.T) {
	nav := kit.NewNavList([]kit.NavItem{
		{ID: "a", Label: "Overview", Icon: "layout-dashboard"},
		{ID: "b", Label: "Activity", Icon: "activity"},
	}).ActiveID("a")
	sidebar := kit.NewSidebar(nav).Width(200).Collapsed(true)
	sibling := elements.NewDiv().Flex1()
	win := ctrlOpenWindow(t, geometry.SizePixels(600, 300), sidebarShell(sidebar, sibling))

	b := win.w.ElementBounds(nav)
	first := geometry.PointPixels(b.Origin.X.AsF32()+24, b.Origin.Y.AsF32()+16)
	ctrlClick(win.hw, first)
	if got := nav.Active(); got != "a" {
		t.Fatalf("active id after clicking the active icon = %q, want a", got)
	}

	second := geometry.PointPixels(b.Origin.X.AsF32()+24, b.Origin.Y.AsF32()+16+34)
	ctrlClick(win.hw, second)
	if got := nav.Active(); got != "b" {
		t.Fatalf("active id after clicking the second icon = %q, want b", got)
	}
}

// TestCtrlSidebarNoneIgnoresCollapsed matches SidebarCollapsible.None.
func TestCtrlSidebarNoneIgnoresCollapsed(t *testing.T) {
	sidebar := kit.NewSidebar(kit.NewNavList(nil)).Width(200).
		Collapsible(kit.SidebarCollapseNone).Collapsed(true)
	sibling := elements.NewDiv().Flex1()
	win := ctrlOpenWindow(t, geometry.SizePixels(600, 300), sidebarShell(sidebar, sibling))
	if b := win.w.ElementBounds(sidebar); b.Size.Width.AsF32() != 200 {
		t.Fatalf("non-collapsible sidebar width = %v, want 200", b.Size.Width.AsF32())
	}
}
