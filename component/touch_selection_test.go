package component

import (
	"strings"
	"testing"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func longPressAt(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseStarted, StartPosition: pos, Position: pos})
	win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseEnded, StartPosition: pos, Position: pos})
	win.Draw()
}

func TestInputTouchSelectionWordAndHandles(t *testing.T) {
	in := NewInput().Value("The quick brown fox jumps").Width(320)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return in })
	win.Focus(in.handle)
	win.Draw()

	b := win.ElementBounds(in.txt)
	lay := in.txt.Layout()
	if lay == nil {
		t.Fatal("input text layout is nil")
	}
	// Press inside "quick" (rune 6).
	x := b.Origin.X.AsF32() + lay.XForIndex(runeToByte(in.edit.value, 6)).AsF32() + 2
	pos := geometry.PointPixels(x, b.Origin.Y.AsF32()+10)
	longPressAt(win, pos)

	if sel, ok := in.Selection(); !ok || sel != "quick" {
		t.Fatalf("long press selection = %q/%v, want quick", sel, ok)
	}
	if !in.touch.active || !in.touch.menuOpen {
		t.Fatalf("touch state = active %v menu %v, want both true after lift", in.touch.active, in.touch.menuOpen)
	}
	if in.touchMenu == nil {
		t.Fatal("edit menu was not built")
	}

	// Drag the end handle (knob below the line at the selection end)
	// rightwards into "brown".
	_, cy, ch, _ := in.touchCaretBox(win, 9)
	ex, _, _, _ := in.touchCaretBox(win, 9)
	down := geometry.PointPixels(ex, cy+ch+4)
	left := platform.ButtonLeft
	win.HandleInput(platform.MouseMoveEvent{Position: down})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: down, ClickCount: 1})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(ex+56, cy+ch+4), PressedButton: &left})
	win.Draw()
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(ex+56, cy+ch+4), ClickCount: 1})
	win.Draw()

	sel, _ := in.Selection()
	if !strings.HasPrefix(sel, "quick") || len(sel) <= len("quick") {
		t.Fatalf("after end-handle drag selection = %q, want it extended past quick", sel)
	}
	if !in.touch.menuOpen {
		t.Fatal("edit menu did not reopen after handle drag ended")
	}
}

func TestInputTouchMenuCopyReadOnly(t *testing.T) {
	in := NewInput().Value("The quick brown fox").Width(320).ReadOnly()
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return in })
	win.Focus(in.handle)
	win.Draw()

	b := win.ElementBounds(in.txt)
	lay := in.txt.Layout()
	x := b.Origin.X.AsF32() + lay.XForIndex(runeToByte(in.edit.value, 5)).AsF32() + 2
	longPressAt(win, geometry.PointPixels(x, b.Origin.Y.AsF32()+10))

	if sel, _ := in.Selection(); sel != "quick" {
		t.Fatalf("selection = %q, want quick", sel)
	}
	if in.touchMenu == nil {
		t.Fatal("no edit menu for read-only touch selection")
	}
	mb := win.ElementBounds(in.touchMenu)
	// First item is Copy in read-only mode.
	clickPos := geometry.PointPixels(mb.Origin.X.AsF32()+26, mb.Origin.Y.AsF32()+mb.Size.Height.AsF32()/2)
	win.HandleInput(platform.MouseMoveEvent{Position: clickPos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: clickPos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: clickPos, ClickCount: 1})
	win.Draw()

	if text, ok := touchClipboardText(win); !ok || text != "quick" {
		t.Fatalf("clipboard after Copy = %q/%v, want quick", text, ok)
	}
	if in.touch.menuOpen {
		t.Fatal("menu stayed open after Copy, want closed")
	}
	if sel, _ := in.Selection(); sel != "quick" {
		t.Fatalf("selection after Copy = %q, want quick kept", sel)
	}
}

func TestInputTouchDropOnEscapeAndType(t *testing.T) {
	in := NewInput().Value("The quick brown fox").Width(320)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return in })
	win.Focus(in.handle)
	win.Draw()

	pressOnce := func() {
		b := win.ElementBounds(in.txt)
		lay := in.txt.Layout()
		x := b.Origin.X.AsF32() + lay.XForIndex(runeToByte(in.edit.value, 5)).AsF32() + 2
		longPressAt(win, geometry.PointPixels(x, b.Origin.Y.AsF32()+10))
	}

	pressOnce()
	if !in.touch.active {
		t.Fatal("touch selection not active after long press")
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "escape"}})
	win.Draw()
	if in.touch.active {
		t.Fatal("Escape did not drop the touch selection")
	}
	if sel, ok := in.Selection(); ok && sel != "" {
		t.Fatalf("selection after Escape = %q, want cleared", sel)
	}

	pressOnce()
	if !in.touch.active {
		t.Fatal("touch selection not active after second long press")
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "x", KeyChar: "x"}})
	win.Draw()
	if in.touch.active {
		t.Fatal("typing did not drop the touch selection")
	}
	if got := in.Text(); got != "The x brown fox" {
		t.Fatalf("value after typing over selection = %q, want The x brown fox", got)
	}
}

func TestTextAreaTouchSelection(t *testing.T) {
	ta := NewTextArea().Value("alpha beta\ngamma delta\nepsilon zeta").Width(400).Rows(3)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return ta })
	win.Focus(ta.handle)
	win.Draw()

	if len(ta.lineRefs) != 3 {
		t.Fatalf("lineRefs = %d, want 3", len(ta.lineRefs))
	}
	ref := &ta.lineRefs[1]
	b := win.ElementBounds(ref.txt)
	lay := ref.txt.Layout()
	if lay == nil {
		t.Fatal("textarea line layout is nil")
	}
	// "delta" starts at rune 6 within line 1.
	x := b.Origin.X.AsF32() + lay.XForIndex(runeToByte(ref.text, 7)).AsF32() + 2
	longPressAt(win, geometry.PointPixels(x, b.Origin.Y.AsF32()+8))

	if a, b, ok := ta.edit.selection(); !ok || selectedRunesText(ta.edit.value, a, b) != "delta" {
		t.Fatalf("textarea long-press selection = %q/%v, want delta", selectedRunesText(ta.edit.value, a, b), ok)
	}

	// Drag the start handle (knob above the line at selection start)
	// leftwards into "gamma".
	sx, sy, _, _ := ta.touchCaretBox(win, 12) // "alpha beta\n" (11) + rune 1 of line 2... start of delta is rune 17
	_ = sx
	startIx := 17 // alpha beta\n = 11 runes, gamma(5)+space = delta at 17
	sx, sy, _, _ = ta.touchCaretBox(win, startIx)
	left := platform.ButtonLeft
	down := geometry.PointPixels(sx, sy-4)
	win.HandleInput(platform.MouseMoveEvent{Position: down})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: down, ClickCount: 1})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(sx-52, sy-4), PressedButton: &left})
	win.Draw()
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(sx-52, sy-4), ClickCount: 1})
	win.Draw()

	sa, sb, _ := ta.edit.selection()
	sel := selectedRunesText(ta.edit.value, sa, sb)
	if !strings.Contains(sel, "gamma") || !strings.Contains(sel, "delta") {
		t.Fatalf("after start-handle drag selection = %q, want it to span gamma..delta", sel)
	}
}

func TestTextViewTouchSelection(t *testing.T) {
	tv := NewTextView("ProseMirror tries to bridge the gap between rich text and structured content.\n\nSecond paragraph stays plain here.").Selectable(true)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return tv })
	win.Draw()

	if len(tv.paras) != 2 {
		t.Fatalf("paragraphs = %d, want 2", len(tv.paras))
	}
	ref := &tv.paras[0]
	b := win.ElementBounds(ref.txt)
	lay := ref.txt.Layout()
	if lay == nil {
		t.Fatal("paragraph layout is nil")
	}
	// "bridge" starts at rune 19 of the paragraph.
	x := b.Origin.X.AsF32() + lay.XForIndex(runeToByte(ref.text, 21)).AsF32() + 2
	longPressAt(win, geometry.PointPixels(x, b.Origin.Y.AsF32()+8))

	if got := tv.SelectedText(); got != "bridge" {
		t.Fatalf("TextView long-press selection = %q, want bridge", got)
	}
	if tv.touchMenu == nil {
		t.Fatal("TextView edit menu was not built")
	}

	// A press far outside the view drops the touch selection.
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(10, 560), ClickCount: 1})
	win.Draw()
	if tv.touch.active {
		t.Fatal("outside press did not drop the TextView touch selection")
	}
	if got := tv.SelectedText(); got != "" {
		t.Fatalf("selection after outside press = %q, want empty", got)
	}
}
