package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func TestSidebarClicksAfterManyFrames(t *testing.T) {
	clicks := 0
	design := kit.NewSidebarMenuItem("Design")
	projects := kit.NewSidebarMenuItem("Projects").
		Icon(icons.IconFolder).
		ClickToToggle(true).
		OnClick(func(_ gpui.ClickEvent, _ *gpui.Window) { clicks++ }).
		Child(design)
	dashboard := kit.NewSidebarMenuItem("Dashboard").Icon(icons.IconLayoutDashboard).Active(true)
	menu := kit.NewSidebarMenu().Children(dashboard, projects)
	sidebar := kit.NewSidebar(kit.NewSidebarGroup("Application").Child(menu)).
		ID("frames").
		Header(kit.NewSidebarHeader().Child(elements.NewText("Acme Inc"))).
		Footer(kit.NewSidebarFooter().Child(elements.NewText("Jason Lee"))).
		Width(240)
	win := ctrlOpenWindow(t, geometry.SizePixels(600, 500), func(_ *gpui.Window, _ *app.App) gpui.Element {
		root := elements.NewDiv().Flex().Size_Full()
		root.Children(sidebar, elements.NewDiv().Flex1())
		return root
	})
	for i := 0; i < 30; i++ {
		win.w.Draw()
	}
	b := win.w.ElementBounds(projects)
	t.Logf("projects bounds %v %v %v %v", b.Origin.X, b.Origin.Y, b.Size.Width, b.Size.Height)
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+80, b.Origin.Y.AsF32()+14))
	win.w.Draw()
	if clicks != 1 {
		t.Fatalf("clicks after 30 frames = %d, want 1", clicks)
	}
	if !projects.IsOpen() {
		t.Fatal("projects did not open after click")
	}
	for i := 0; i < 30; i++ {
		win.w.Draw()
	}
	b = win.w.ElementBounds(projects)
	ctrlClick(win.hw, geometry.PointPixels(b.Origin.X.AsF32()+80, b.Origin.Y.AsF32()+14))
	win.w.Draw()
	if clicks != 2 {
		t.Fatalf("second click not registered: %d", clicks)
	}
}
