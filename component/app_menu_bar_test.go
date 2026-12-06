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

func TestAppMenuBarExplicitMenus(t *testing.T) {
	ran := ""
	file := NewAppMenuFromItems("File",
		NewPopupMenuItem("New").OnSelect(func(w *gpui.Window) { ran = "new" }),
		NewPopupMenuItem("Open").OnSelect(func(w *gpui.Window) { ran = "open" }),
	)
	edit := NewAppMenuFromItems("Edit",
		NewPopupMenuItem("Undo").OnSelect(func(w *gpui.Window) { ran = "undo" }),
	)
	bar := NewAppMenuBar(file, edit)
	// Hug-content column so the bar sits at the top like in a real page
	// (as bare window root it would stretch and center the headings).
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		return elements.NewDiv().FlexCol().ItemsStart().Child(bar)
	})

	if bar.SelectedIndex() != -1 {
		t.Fatalf("selected=%d, want -1 initially", bar.SelectedIndex())
	}
	b := win.ElementBounds(bar)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatalf("menu bar bounds = %v, want non-zero", b)
	}
	// Click the File heading (leftmost cell).
	head := geometry.PointPixels(b.Origin.X.AsF32()+16, b.Origin.Y.AsF32()+12)
	menuClick(win, head)
	if bar.SelectedIndex() != 0 {
		t.Fatalf("selected=%d after File click, want 0", bar.SelectedIndex())
	}
	if win.Focused() != file.Menu.FocusHandle() {
		t.Fatalf("focus = %v, want File menu focus", win.Focused())
	}
	// The popup must hang below the heading row, not over the headings.
	win.Draw()
	mb := win.ElementBounds(file.Menu)
	barBottom := b.Origin.Y.AsF32() + b.Size.Height.AsF32()
	if mb.Origin.Y.AsF32() < barBottom-1 {
		t.Fatalf("menu origin y=%v, want >= bar bottom %v (menu bounds %v)", mb.Origin.Y.AsF32(), barBottom, mb)
	}

	// Right arrow moves to the Edit menu.
	menuKey(win, "right")
	if bar.SelectedIndex() != 1 {
		t.Fatalf("selected=%d after right, want 1 (Edit)", bar.SelectedIndex())
	}
	if win.Focused() != edit.Menu.FocusHandle() {
		t.Fatalf("focus = %v, want Edit menu focus", win.Focused())
	}

	// Activate Undo from Edit.
	menuKey(win, "down")
	menuKey(win, "enter")
	if ran != "undo" {
		t.Fatalf("ran=%q, want undo", ran)
	}
	if bar.SelectedIndex() != -1 {
		t.Fatalf("selected=%d after activation, want -1 (closed)", bar.SelectedIndex())
	}

	// Click File again, then click it again to toggle closed.
	menuClick(win, head)
	if bar.SelectedIndex() != 0 {
		t.Fatalf("selected=%d after reopen, want 0", bar.SelectedIndex())
	}
	menuClick(win, head)
	if bar.SelectedIndex() != -1 {
		t.Fatalf("selected=%d after toggle, want -1", bar.SelectedIndex())
	}

	// Outside press closes an open menu.
	menuClick(win, head)
	if bar.SelectedIndex() != 0 {
		t.Fatalf("selected=%d, want 0 (open)", bar.SelectedIndex())
	}
	menuClick(win, geometry.PointPixels(700, 500))
	if bar.SelectedIndex() != -1 {
		t.Fatalf("selected=%d after outside press, want -1", bar.SelectedIndex())
	}
}

func TestAppMenuBarReadsWindowAppMenu(t *testing.T) {
	ran := ""
	bar := NewAppMenuBar()
	installed := false
	win2 := openEditorWindow(t, func(w *gpui.Window) gpui.Element {
		if !installed {
			installed = true
			w.SetAppMenu([]gpui.Menu{
				gpui.NewMenu("File",
					gpui.MenuHandler("Quit", func(w *gpui.Window) { ran = "quit" }),
					gpui.MenuSeparator(),
					gpui.MenuAction("About", nil).MenuKeystroke("ctrl+a").MenuDisabled(),
				),
			})
		}
		return elements.NewDiv().FlexCol().ItemsStart().Child(bar)
	})
	b := win2.ElementBounds(bar)
	head := geometry.PointPixels(b.Origin.X.AsF32()+16, b.Origin.Y.AsF32()+12)
	menuClick(win2, head)
	if bar.SelectedIndex() != 0 {
		t.Fatalf("selected=%d, want 0 (File from window app menu)", bar.SelectedIndex())
	}
	menuKey(win2, "down")
	menuKey(win2, "enter")
	if ran != "quit" {
		t.Fatalf("ran=%q, want quit (handler converted from gpui.Menu)", ran)
	}
	if bar.SelectedIndex() != -1 {
		t.Fatalf("selected=%d after activation, want -1", bar.SelectedIndex())
	}
	// SyncToWindow converts back without dropping the entries.
	bar.SyncToWindow(win2)
	menus := win2.AppMenu()
	if len(menus) != 1 || menus[0].Name != "File" || len(menus[0].Items) != 3 {
		t.Fatalf("synced menus = %+v, want File with 3 items", menus)
	}
	if !menus[0].Items[1].Separator || !menus[0].Items[2].Disabled {
		t.Fatalf("synced items lost separator/disabled: %+v", menus[0].Items)
	}
}

// TestAppMenuBarPopupPaintsInScene is the regression for the popup being
// state-open but invisible: the deferred menu surface inherited the
// heading row's scroll-container content mask (24px tall), clipping the
// whole popup. Clicking a heading through the platform window must yield
// a scene quad at the menu bounds whose mask covers the quad.
func TestAppMenuBarPopupPaintsInScene(t *testing.T) {
	file := NewAppMenuFromItems("File", NewPopupMenuItem("New"), NewPopupMenuItem("Open..."))
	edit := NewAppMenuFromItems("Edit", NewPopupMenuItem("Undo"))
	bar := NewAppMenuBar(file, edit)

	hp := headless.New(geometry.SizePixels(720, 520))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[editorTestView](appl, platform.WindowOptions{Title: "live"},
		func(*gpui.Window, *app.Context[editorTestView]) editorTestView { return editorTestView{} })
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, _ *app.App) gpui.Element {
		page := elements.NewDiv().FlexCol().Size_Full().Gap_4().P_4()
		page.Child(bar)
		body := elements.NewDiv().FlexCol().ItemsStart().Gap_4().P_2()
		body.Child(NewLabel("Last action").SemiBold())
		page.Child(body)
		return page
	})
	handle.Window.Draw()
	hw := hp.LastWindow()
	b := handle.Window.ElementBounds(bar)
	pos := geometry.PointPixels(b.Origin.X.AsF32()+20, b.Origin.Y.AsF32()+12)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	handle.Window.Draw()
	if bar.SelectedIndex() != 0 {
		t.Fatalf("selected=%d after heading click, want 0", bar.SelectedIndex())
	}
	mb := handle.Window.ElementBounds(file.Menu)
	sc := hp.LastScene()
	if sc == nil {
		t.Fatal("no presented scene")
	}
	found := false
	for _, q := range sc.Quads {
		qb := q.Bounds
		if qb.Size.Width.AsF32() != mb.Size.Width.AsF32() || qb.Size.Height.AsF32() != mb.Size.Height.AsF32() {
			continue
		}
		if qb.Origin.X.AsF32() != mb.Origin.X.AsF32() || qb.Origin.Y.AsF32() != mb.Origin.Y.AsF32() {
			continue
		}
		found = true
		mask := q.ContentMask.Bounds
		if mask.Origin.X.AsF32() > qb.Origin.X.AsF32() || mask.Origin.Y.AsF32() > qb.Origin.Y.AsF32() ||
			mask.Origin.X.AsF32()+mask.Size.Width.AsF32() < qb.Origin.X.AsF32()+qb.Size.Width.AsF32() ||
			mask.Origin.Y.AsF32()+mask.Size.Height.AsF32() < qb.Origin.Y.AsF32()+qb.Size.Height.AsF32() {
			t.Fatalf("menu quad mask %v does not cover quad %v (popup would be clipped)", mask, qb)
		}
	}
	if !found {
		t.Fatalf("no scene quad at menu bounds %v (popup not painted)", mb)
	}
}
