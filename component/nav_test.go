package component_test

import (
	"bytes"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// navHarness is the root view state for nav test windows.
type navHarness struct{}

// navOpen opens a headless window of the given size whose root view is built
// by build, draws one frame and returns both the gpui window and the headless
// window for input dispatch and pixel checks.
func navOpen(t *testing.T, width, height int, build func(w *gpui.Window) gpui.Element) (*gpui.Window, *headless.Window) {
	t.Helper()
	hp := headless.New(geometry.SizePixels(float32(width), float32(height)))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[navHarness](appl, platform.WindowOptions{Title: "nav"},
		func(w *gpui.Window, cx *app.Context[navHarness]) navHarness { return navHarness{} })
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, cx *app.App) gpui.Element {
		return build(w)
	})
	handle.Window.Draw()
	hw := hp.LastWindow()
	if hw == nil {
		t.Fatal("no headless window")
	}
	return handle.Window, hw
}

// navClick dispatches a left click at the given window position.
func navClick(hw *headless.Window, x, y float32) {
	pos := geometry.PointPixels(x, y)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

// navBox is the bounding box of matching pixels.
type navBox struct {
	minX, minY, maxX, maxY int
	found                  bool
}

func navAbs8(v, want uint8) int {
	d := int(v) - int(want)
	if d < 0 {
		d = -d
	}
	return d
}

// navScanColor finds the bounding box of pixels matching the theme color
// (small tolerance for blending and rounding).
func navScanColor(hw *headless.Window, target gc.Hsla) navBox {
	img := hw.Image()
	rgb := target.ToRgb()
	tr := uint8(rgb.R*255 + 0.5)
	tg := uint8(rgb.G*255 + 0.5)
	tb := uint8(rgb.B*255 + 0.5)
	const tol = 6
	var box navBox
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			i := (y*img.Width + x) * 4
			if img.Pixels[i+3] < 200 {
				continue
			}
			if navAbs8(img.Pixels[i], tr) > tol || navAbs8(img.Pixels[i+1], tg) > tol || navAbs8(img.Pixels[i+2], tb) > tol {
				continue
			}
			if !box.found {
				box.minX, box.minY, box.maxX, box.maxY = x, y, x, y
				box.found = true
				continue
			}
			if x < box.minX {
				box.minX = x
			}
			if x > box.maxX {
				box.maxX = x
			}
			if y < box.minY {
				box.minY = y
			}
			if y > box.maxY {
				box.maxY = y
			}
		}
	}
	return box
}

// navSnapshot copies the current framebuffer for later comparisons.
func navSnapshot(hw *headless.Window) []byte {
	return append([]byte(nil), hw.Image().Pixels...)
}

func TestNavTabsSwitchActive(t *testing.T) {
	contentColors := map[string]gc.Hsla{
		"one":   gc.RGB(0xcc2222).Hsla(),
		"two":   gc.RGB(0x22cc44).Hsla(),
		"three": gc.RGB(0x2244cc).Hsla(),
	}
	var changed []string
	tabs := kit.NewTabs([]kit.Tab{
		{ID: "one", Label: "One"},
		{ID: "two", Label: "Two"},
		{ID: "three", Label: "Three"},
	}).OnChange(func(id string, w *gpui.Window) { changed = append(changed, id) }).
		Content(func(id string) gpui.Element {
			d := elements.NewDiv()
			st := d.StyleRef()
			st.W(geometry.LengthFromPixels(geometry.Px(200)))
			st.H(geometry.LengthFromPixels(geometry.Px(60)))
			st.BgColor(contentColors[id])
			return d
		})
	win, hw := navOpen(t, 240, 120, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(tabs)
	})
	defer hw.Close()
	th := theme.Active(win)

	if tabs.Active() != "one" {
		t.Fatalf("initial active = %q, want \"one\"", tabs.Active())
	}
	if !navScanColor(hw, contentColors["one"]).found {
		t.Fatal("tab one content (red) not rendered")
	}

	// The active tab underline (TabActiveForeground) marks tab one's extent;
	// the second tab follows after the underline bar's 16px gap.
	underline := navScanColor(hw, th.TabActiveForeground)
	if !underline.found {
		t.Fatal("active tab underline not found")
	}
	before := navSnapshot(hw)
	navClick(hw, float32(underline.maxX)+16+8, 16)
	win.Draw()

	if tabs.Active() != "two" {
		t.Fatalf("active after click = %q, want \"two\"", tabs.Active())
	}
	if len(changed) != 1 || changed[0] != "two" {
		t.Fatalf("onChange = %v, want [two]", changed)
	}
	if bytes.Equal(before, hw.Image().Pixels) {
		t.Fatal("frame did not change after switching tabs")
	}
	if !navScanColor(hw, contentColors["two"]).found {
		t.Fatal("tab two content (green) not rendered after switch")
	}
}

func TestNavPaginationPageChange(t *testing.T) {
	var pages []int
	p := kit.NewPagination(9).OnChange(func(page int, w *gpui.Window) { pages = append(pages, page) })
	win, hw := navOpen(t, 320, 80, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(p)
	})
	defer hw.Close()
	th := theme.Active(win)

	if p.Current() != 1 {
		t.Fatalf("initial page = %d, want 1", p.Current())
	}

	active := navScanColor(hw, th.InputBorder)
	if !active.found {
		t.Fatal("active page button (outline) not found")
	}
	btnH := float32(active.maxY - active.minY)
	// The next numbered button sits right of the active one, after a 4px gap.
	nextX := float32(active.maxX) + 4 + float32(active.maxX-active.minX)/2
	navClick(hw, nextX, float32(active.minY)+btnH/2)
	win.Draw()

	if p.Current() != 2 {
		t.Fatalf("page after click = %d, want 2", p.Current())
	}
	if len(pages) != 1 || pages[0] != 2 {
		t.Fatalf("onChange pages = %v, want [2]", pages)
	}

	active2 := navScanColor(hw, th.InputBorder)
	if !active2.found || active2.minX <= active.minX {
		t.Fatal("active page styling did not move to the clicked page")
	}
	navClick(hw, float32(active2.maxX)+4+float32(active2.maxX-active2.minX)/2, float32(active2.minY)+btnH/2)
	win.Draw()

	if p.Current() != 3 {
		t.Fatalf("page after second click = %d, want 3", p.Current())
	}
	if len(pages) != 2 || pages[1] != 3 {
		t.Fatalf("onChange pages = %v, want [2 3]", pages)
	}
}

func TestNavCollapsibleToggle(t *testing.T) {
	var states []bool
	body := elements.NewDiv()
	bst := body.StyleRef()
	bst.W(geometry.LengthFromPixels(geometry.Px(150)))
	bst.H(geometry.LengthFromPixels(geometry.Px(40)))
	bodyColor := gc.RGB(0x22aa66).Hsla()
	bst.BgColor(bodyColor)
	c := kit.NewCollapsible("Details", body).
		OnToggle(func(open bool, w *gpui.Window) { states = append(states, open) })
	win, hw := navOpen(t, 200, 120, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(c)
	})
	defer hw.Close()

	if c.IsOpen() {
		t.Fatal("collapsible should start closed")
	}
	if navScanColor(hw, bodyColor).found {
		t.Fatal("body should be hidden while closed")
	}

	navClick(hw, 100, 16)
	win.Draw()
	if !c.IsOpen() {
		t.Fatal("collapsible should be open after header click")
	}
	if len(states) != 1 || states[0] != true {
		t.Fatalf("onToggle = %v, want [true]", states)
	}
	if !navScanColor(hw, bodyColor).found {
		t.Fatal("body should be visible while open")
	}

	navClick(hw, 100, 16)
	win.Draw()
	if c.IsOpen() {
		t.Fatal("collapsible should be closed after second header click")
	}
	if len(states) != 2 || states[1] != false {
		t.Fatalf("onToggle = %v, want [true false]", states)
	}
	if navScanColor(hw, bodyColor).found {
		t.Fatal("body should be hidden while closed again")
	}
}

func TestNavTreeSelect(t *testing.T) {
	var selected []string
	var expanded []string
	rootA := &kit.TreeNode{ID: "a", Label: "Root A"}
	childA1 := &kit.TreeNode{ID: "a1", Label: "Child A1"}
	rootA.Children = []*kit.TreeNode{childA1}
	rootB := &kit.TreeNode{ID: "b", Label: "Root B"}
	tr := kit.NewTree([]*kit.TreeNode{rootA, rootB}).
		OnChange(func(id string, w *gpui.Window) { selected = append(selected, id) }).
		OnExpand(func(id string, isOpen bool, w *gpui.Window) {
			if isOpen {
				expanded = append(expanded, id)
			}
		})
	win, hw := navOpen(t, 200, 120, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Size_Full().Child(tr)
	})
	defer hw.Close()

	before := navSnapshot(hw)

	// Rows are 26px tall: row "a" spans y 0..26, row "b" y 26..52.
	// A full click on the row body (not the chevron) selects "a" AND
	// expands it, like upstream's entry click.
	navClick(hw, 60, 13)
	win.Draw()
	if len(selected) != 1 || selected[0] != "a" {
		t.Fatalf("selected = %v, want [a]", selected)
	}
	if !rootA.Expanded {
		t.Fatal("clicking the folder row body did not expand it")
	}
	if len(expanded) != 1 || expanded[0] != "a" {
		t.Fatalf("expanded = %v, want [a]", expanded)
	}

	// Child row "a1" now occupies y 26..52.
	navClick(hw, 60, 39)
	win.Draw()
	if len(selected) != 2 || selected[1] != "a1" {
		t.Fatalf("selected = %v, want [a a1]", selected)
	}

	// Clicking the row body again collapses the folder.
	navClick(hw, 60, 13)
	win.Draw()
	if rootA.Expanded {
		t.Fatal("clicking the expanded folder row did not collapse it")
	}
	if len(selected) != 3 || selected[2] != "a" {
		t.Fatalf("selected = %v, want [a a1 a]", selected)
	}

	// The chevron (centered in its 16px cell) is part of the same full-row
	// click: it selects and toggles exactly once (no double toggle from the
	// row handler underneath).
	navClick(hw, 8, 13)
	win.Draw()
	if !rootA.Expanded {
		t.Fatal("chevron click did not expand the folder exactly once")
	}
	if len(selected) != 4 || selected[3] != "a" {
		t.Fatalf("selected = %v, want last selection a from the chevron click", selected)
	}
	if len(expanded) != 2 || expanded[1] != "a" {
		t.Fatalf("expanded = %v, want [a a]", expanded)
	}
	if bytes.Equal(before, hw.Image().Pixels) {
		t.Fatal("frame did not change after expanding the tree")
	}

	// The child row is visible again and selectable.
	navClick(hw, 60, 39)
	win.Draw()
	if len(selected) != 5 || selected[4] != "a1" {
		t.Fatalf("selected = %v, want last selection a1", selected)
	}
}

func TestNavShellRenders(t *testing.T) {
	_, hw := navOpen(t, 320, 240, func(w *gpui.Window) gpui.Element {
		title := kit.NewTitleBar("Window").Draggable().BorderBottom().
			Left(kit.NewBreadcrumb("Home", "Projects", "go-gpui-kit").Separator("chevron"))
		status := kit.NewStatusBar().
			Item(elements.NewText("ready")).
			RightItem(elements.NewText("v0.1"))
		nav := kit.NewNavList([]kit.NavItem{
			{ID: "files", Label: "Files", Icon: icons.IconFolderOpen, Badge: "12"},
			{ID: "search", Label: "Search"},
			{ID: "settings", Label: "Settings", Disabled: true},
		}).ActiveID("files")
		empty := kit.NewEmpty("Nothing here").Description("Try adding an item")
		group := kit.NewGroupBox("Group").Description("Meta").
			Content(elements.NewText("body content"))
		list := kit.NewDescriptionList().
			Item("Name", "go-gpui-kit").
			ItemElement("Icon", icons.Svg(icons.IconInbox, 14, gc.RGB(0x444444).Hsla())).
			Bordered()
		accordion := kit.NewAccordion(
			kit.AccordionItem{ID: "one", Title: "First", Content: elements.NewText("first body")},
			kit.AccordionItem{ID: "two", Title: "Second", Content: elements.NewText("second body")},
			kit.AccordionItem{ID: "three", Title: "Disabled", Disabled: true},
		).OpenID("one").Bordered()
		toolbar := kit.NewToolbar(
			elements.NewText("Save"),
			elements.NewText("hint"),
		).BorderBottom()
		_ = kit.NewTree([]*kit.TreeNode{{ID: "x", Label: "X"}}).ShowGuides().Indent(20)

		col := elements.NewDiv()
		st := col.StyleRef()
		st.FlexCol()
		st.Size_Full()
		col.Children(
			title,
			kit.NewSidebar(nav).Width(160).Scrollable(),
			toolbar,
			group,
			list,
			accordion,
			empty,
			status,
		)
		return col
	})
	defer hw.Close()

	img := hw.Image()
	if img == nil || len(img.Pixels) == 0 {
		t.Fatal("shell rendered an empty frame")
	}
	if img.Width != 320 || img.Height != 240 {
		t.Fatalf("frame size = %dx%d, want 320x240", img.Width, img.Height)
	}
}
