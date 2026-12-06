package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func contextRightClick(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
}

func contextArea(cm *ContextMenu) gpui.Element {
	content := elements.NewDiv().W(px(200)).H(px(100))
	return elements.NewDiv().FlexCol().ItemsStart().Child(cm.Content(content))
}

func TestContextMenuRightClickKeyboardAndFocusRestore(t *testing.T) {
	var ran []string
	trap := NewFocusTrap(nil)
	cm := NewContextMenu([]MenuItem{
		{Label: "Open", OnSelect: func(w *gpui.Window) { ran = append(ran, "open") }},
		{Separator: true},
		{Label: "Disabled", Disabled: true},
		{Label: "Quit", OnSelect: func(w *gpui.Window) { ran = append(ran, "quit") }},
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	win.Focus(trap.Focus())

	contextRightClick(win, geometry.PointPixels(20, 20))
	if !cm.IsOpen() {
		t.Fatal("context menu not open after right-click")
	}
	if win.Focused() != cm.Popup().FocusHandle() {
		t.Fatalf("focus = %v, want popup focus %v", win.Focused(), cm.Popup().FocusHandle())
	}
	menuKey(win, "down")
	if cm.Popup().SelectedIndex() != 0 {
		t.Fatalf("after down: selected=%d, want 0", cm.Popup().SelectedIndex())
	}
	menuKey(win, "down")
	if cm.Popup().SelectedIndex() != 3 {
		t.Fatalf("after 2nd down: selected=%d, want 3 (skipped separator+disabled)", cm.Popup().SelectedIndex())
	}
	menuKey(win, "enter")
	if len(ran) != 1 || ran[0] != "quit" {
		t.Fatalf("ran=%v, want [quit]", ran)
	}
	if cm.IsOpen() {
		t.Fatal("context menu still open after activation")
	}
	if win.Focused() != trap.Focus() {
		t.Fatalf("focus = %v, want restored trap handle %v", win.Focused(), trap.Focus())
	}
}

type contextTestAction struct{ ID string }

func TestContextMenuTypedActionDispatch(t *testing.T) {
	received := false
	cm := NewContextMenu([]MenuItem{
		{Label: "Close", Action: contextTestAction{ID: "close"}},
	})
	win := openEditorWindow(t, func(w *gpui.Window) gpui.Element {
		gpui.OnAction[contextTestAction](w, func(a contextTestAction, phase gpui.DispatchPhase, w *gpui.Window) {
			if phase == gpui.BubblePhase && a.ID == "close" {
				received = true
			}
		})
		return contextArea(cm)
	})
	contextRightClick(win, geometry.PointPixels(20, 20))
	if !cm.IsOpen() {
		t.Fatal("context menu not open")
	}
	menuKey(win, "down")
	menuKey(win, "enter")
	if !received {
		t.Fatal("typed action not dispatched to OnAction listener")
	}
	if cm.IsOpen() {
		t.Fatal("context menu still open after action activation")
	}
}

func TestContextMenuEmptyDoesNotOpen(t *testing.T) {
	cm := NewContextMenu(nil)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	contextRightClick(win, geometry.PointPixels(20, 20))
	if cm.IsOpen() {
		t.Fatal("empty context menu opened")
	}
}

func TestContextMenuLongPressOpens(t *testing.T) {
	cm := NewContextMenu([]MenuItem{{Label: "Open"}})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	pos := geometry.PointPixels(30, 30)
	win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseStarted, StartPosition: pos, Position: pos})
	if !cm.IsOpen() {
		t.Fatal("context menu not open after long press")
	}
}

func TestContextMenuShiftF10Opens(t *testing.T) {
	cm := NewContextMenu([]MenuItem{{Label: "Open"}})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(40, 40)})
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "f10", Modifiers: keymap.Modifiers{Shift: true}}})
	if !cm.IsOpen() {
		t.Fatal("context menu not open after Shift+F10 over trigger")
	}
	menuKey(win, "escape")
	if cm.IsOpen() {
		t.Fatal("context menu still open after Escape")
	}
}

func TestContextMenuSubmenuKeyboard(t *testing.T) {
	var ran []string
	cm := NewContextMenu([]MenuItem{
		{Label: "Top", OnSelect: func(w *gpui.Window) { ran = append(ran, "top") }},
		{Label: "More", Children: []MenuItem{
			{Label: "Child", OnSelect: func(w *gpui.Window) { ran = append(ran, "child") }},
		}},
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	contextRightClick(win, geometry.PointPixels(20, 20))
	menuKey(win, "down") // Top
	menuKey(win, "down") // More
	menuKey(win, "right")
	sub := cm.Popup().items[1].submenu
	if sub == nil {
		t.Fatal("submenu not converted")
	}
	if win.Focused() != sub.FocusHandle() {
		t.Fatalf("focus = %v, want submenu focus %v", win.Focused(), sub.FocusHandle())
	}
	menuKey(win, "enter")
	if len(ran) != 1 || ran[0] != "child" {
		t.Fatalf("ran=%v, want [child]", ran)
	}
	if cm.IsOpen() {
		t.Fatal("context menu chain still open")
	}
}

func TestContextMenuPerTriggerIndependent(t *testing.T) {
	mk := func(label string) *ContextMenu {
		return NewContextMenu([]MenuItem{{Label: label}}).
			Content(elements.NewDiv().W(px(200)).H(px(40)))
	}
	first, second := mk("First"), mk("Second")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		return elements.NewDiv().FlexCol().ItemsStart().Child(first).Child(second)
	})
	b := win.ElementBounds(second)
	if b.Size.Height.AsF32() <= 0 {
		t.Fatalf("second trigger bounds = %v, want non-zero", b)
	}
	contextRightClick(win, geometry.PointPixels(b.Origin.X.AsF32()+10, b.Origin.Y.AsF32()+10))
	if first.IsOpen() {
		t.Fatal("first trigger's menu opened from second trigger's press")
	}
	if !second.IsOpen() {
		t.Fatal("second trigger's menu did not open")
	}
}

func TestContextMenuConversion(t *testing.T) {
	items, initialSel := convertMenuItems([]MenuItem{
		{Separator: true},
		{Label: "Wrap", ShowCheck: true, Checked: true, Selected: true},
		{Separator: true},
		{Separator: true},
		{Label: "Delete", Danger: true, Action: contextTestAction{}},
		{Separator: true},
	})
	if initialSel != 0 {
		t.Fatalf("initialSel=%d, want 0", initialSel)
	}
	if len(items) != 3 {
		t.Fatalf("converted %d items, want 3 (leading/doubled/trailing separators dropped)", len(items))
	}
	wrap := items[0]
	if !wrap.checkable || !wrap.checked {
		t.Fatalf("wrap item checkable=%v checked=%v, want both true", wrap.checkable, wrap.checked)
	}
	if !items[2].danger {
		t.Fatal("danger flag lost in conversion")
	}
	if _, ok := items[2].action.(contextTestAction); !ok {
		t.Fatalf("action lost in conversion: %T", items[2].action)
	}
}

// TestContextMenuSubmenuMouse is the regression for squeezed submenu
// panels: the submenu surface must lay out at full width beside the
// parent row (not clamped by the parent items container), and clicking a
// submenu item must activate it exactly once.
func TestContextMenuSubmenuMouse(t *testing.T) {
	var ran []string
	cm := NewContextMenu([]MenuItem{
		{Label: "Top", OnSelect: func(w *gpui.Window) { ran = append(ran, "top") }},
		{Label: "More", Children: []MenuItem{
			{Label: "main.go", OnSelect: func(w *gpui.Window) { ran = append(ran, "main.go") }},
			{Label: "popup_menu.go", OnSelect: func(w *gpui.Window) { ran = append(ran, "popup_menu.go") }},
		}},
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return contextArea(cm) })
	contextRightClick(win, geometry.PointPixels(20, 20))
	if !cm.IsOpen() {
		t.Fatal("context menu not open")
	}
	win.Draw()
	popup := cm.Popup()
	pb := win.ElementBounds(popup)
	if pb.Size.Width.AsF32() <= 0 {
		t.Fatalf("popup bounds = %v, want non-zero", pb)
	}
	// Hover the "More" row (second row: padding 4 + row 26 + gap 2 + half row).
	hover := geometry.PointPixels(pb.Origin.X.AsF32()+40, pb.Origin.Y.AsF32()+4+26+2+13)
	win.HandleInput(platform.MouseMoveEvent{Position: hover})
	win.Draw()
	sub := popup.items[1].submenu
	if sub == nil {
		t.Fatal("submenu not converted")
	}
	sb := win.ElementBounds(sub)
	if sb.Size.Width.AsF32() < 120 {
		t.Fatalf("submenu bounds width=%v, want >= 120 (panel squeezed?) bounds=%v", sb.Size.Width.AsF32(), sb)
	}
	if sb.Size.Height.AsF32() < 50 {
		t.Fatalf("submenu bounds height=%v, want >= 50 (two rows + padding) bounds=%v", sb.Size.Height.AsF32(), sb)
	}
	parentRight := pb.Origin.X.AsF32() + pb.Size.Width.AsF32()
	if sb.Origin.X.AsF32() < parentRight-16 {
		t.Fatalf("submenu origin x=%v, want beside parent (right edge %v)", sb.Origin.X.AsF32(), parentRight)
	}
	// Hovering the first submenu row must highlight it (hitboxes land
	// where the submenu is painted).
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(sb.Origin.X.AsF32()+40, sb.Origin.Y.AsF32()+17)})
	win.Draw()
	if sub.SelectedIndex() != 0 {
		t.Fatalf("submenu selected=%d after hovering first row, want 0", sub.SelectedIndex())
	}
	// Click the first submenu row.
	menuClick(win, geometry.PointPixels(sb.Origin.X.AsF32()+40, sb.Origin.Y.AsF32()+17))
	if len(ran) != 1 || ran[0] != "main.go" {
		t.Fatalf("ran=%v, want [main.go] exactly once", ran)
	}
	if cm.IsOpen() {
		t.Fatal("context menu chain still open after submenu activation")
	}
}
