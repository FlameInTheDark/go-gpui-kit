package component_test

import (
	"math"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
	"github.com/FlameInTheDark/go-gpui/render"
)

// inputTestView is the empty root view required by OpenWindow.
type inputTestView struct{}

// inputOpenWindow opens a headless window whose root element is built by f
// and performs the first draw.
func inputOpenWindow(t *testing.T, hp *headless.Platform, build func(w *gpui.Window) gpui.Element) (*gpui.Window, *headless.Window) {
	t.Helper()
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[inputTestView](appl, platform.WindowOptions{Title: "input-test"},
		func(w *gpui.Window, cx *app.Context[inputTestView]) inputTestView { return inputTestView{} })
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

// inputClick dispatches a left click at the given position.
func inputClick(hw *headless.Window, x, y float32) {
	pos := geometry.PointPixels(x, y)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

// inputKey dispatches one key-down with the given key name and typed char.
func inputKey(hw *headless.Window, key, char string) {
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: key, KeyChar: char}})
}

// inputForeignPixels counts pixels in the region that clearly differ from
// bg (text glyphs, icons...).
func inputForeignPixels(img *render.RenderImage, x0, y0, x1, y1 int, bg gc.Hsla) int {
	rgb := bg.ToRgb()
	count := 0
	for y := y0; y < y1 && y < img.Height; y++ {
		for x := x0; x < x1 && x < img.Width; x++ {
			i := (y*img.Width + x) * 4
			d := math.Abs(float64(img.Pixels[i])/255-float64(rgb.R)) +
				math.Abs(float64(img.Pixels[i+1])/255-float64(rgb.G)) +
				math.Abs(float64(img.Pixels[i+2])/255-float64(rgb.B))
			if d > 0.12 {
				count++
			}
		}
	}
	return count
}

// TestInputTypesAndEdits focuses the input by clicking it, types text,
// edits with Backspace/Left, fires OnChange/OnPressEnter and inserts
// multi-byte runes without splitting them.
func TestInputTypesAndEdits(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 100))
	in := kit.NewInput().Width(240)
	changes := 0
	in.OnChange(func(v string, w *gpui.Window) { changes++ })
	entered := 0
	in.OnPressEnter(func(w *gpui.Window) { entered++ })
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(in)
	})
	win.Draw()

	// The field sits at (16, 16)-(256, 48): click its middle to focus it.
	inputClick(hw, 100, 32)
	inputKey(hw, "h", "h")
	inputKey(hw, "e", "e")
	inputKey(hw, "l", "l")
	inputKey(hw, "l", "l")
	inputKey(hw, "o", "o")
	if got := in.Text(); got != "hello" {
		t.Fatalf("after typing = %q, want %q", got, "hello")
	}
	if changes != 5 {
		t.Fatalf("changes = %d, want 5", changes)
	}

	// Left + Backspace delete the second 'l'.
	inputKey(hw, "left", "")
	inputKey(hw, "backspace", "")
	if got := in.Text(); got != "helo" {
		t.Fatalf("after left+backspace = %q, want %q", got, "helo")
	}
	if changes != 6 {
		t.Fatalf("changes = %d, want 6", changes)
	}

	inputKey(hw, "enter", "")
	if entered != 1 {
		t.Fatalf("entered = %d, want 1", entered)
	}

	// A multi-byte character inserts as one rune at the caret: after
	// Left+Backspace the caret sits between "hel" and "o".
	inputKey(hw, "é", "é")
	if got := in.Text(); got != "heléo" {
		t.Fatalf("after é = %q, want %q", got, "heléo")
	}

	// Control chords never insert characters.
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "a", KeyChar: "a", Modifiers: keymap.Modifiers{Control: true},
	}})
	if got := in.Text(); got != "heléo" {
		t.Fatalf("after ctrl+a = %q, want %q", got, "heléo")
	}
	hw.Close()
}

// TestInputSelection verifies Shift selection, Ctrl+A and replacement
// editing in a focused single-line input.
func TestInputSelection(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 100))
	in := kit.NewInput().Width(240)
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(in)
	})
	_ = win
	inputClick(hw, 100, 32)
	for _, c := range "hello" {
		inputKey(hw, string(c), string(c))
	}

	// Shift+Left twice selects "lo".
	for i := 0; i < 2; i++ {
		hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
			Key: "left", Modifiers: keymap.Modifiers{Shift: true},
		}})
	}
	if got, ok := in.Selection(); !ok || got != "lo" {
		t.Fatalf("selection = %q/%v, want lo/true", got, ok)
	}

	// Typing replaces the selection.
	inputKey(hw, "p", "p")
	if got := in.Text(); got != "help" {
		t.Fatalf("after replacing selection = %q, want help", got)
	}
	if _, ok := in.Selection(); ok {
		t.Fatal("selection remained after typing")
	}

	// Ctrl+A selects all, so one more character replaces the whole value.
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "a", KeyChar: "a", Modifiers: keymap.Modifiers{Control: true},
	}})
	if got, ok := in.Selection(); !ok || got != "help" {
		t.Fatalf("ctrl+a selection = %q/%v, want help/true", got, ok)
	}
	inputKey(hw, "z", "z")
	if got := in.Text(); got != "z" {
		t.Fatalf("after replacing all = %q, want z", got)
	}

	// Ctrl+Backspace removes the previous word.
	in.SetText("one two")
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "backspace", Modifiers: keymap.Modifiers{Control: true},
	}})
	if got := in.Text(); got != "one " {
		t.Fatalf("after ctrl+backspace = %q, want %q", got, "one ")
	}
	hw.Close()
}

// TestInputRendersPlaceholder verifies the placeholder is painted when the
// field is empty and nothing leaks into an empty field without one.
func TestInputRendersPlaceholder(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 120))
	withPH := kit.NewInput().Width(240).Placeholder("Type here")
	empty := kit.NewInput().Width(240)
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		col := elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Gap_4().
			BgColor(theme.Global().Background)
		col.Child(withPH).Child(empty)
		return col
	})
	win.Draw()

	img := hw.Image()
	if img == nil {
		t.Fatal("no rendered image")
	}
	bg := theme.Global().Background
	// Field 1 at y 16..48, field 2 at y 64..96 (Gap_4 = 16px on the
	// Tailwind scale). The outlined variant paints a 1px border ring,
	// so the field-2 probe insets 6px to sample the interior only:
	// an empty field must not paint text or stray content there.
	if got := inputForeignPixels(img, 22, 22, 250, 42, bg); got == 0 {
		t.Fatal("placeholder text was not rendered")
	}
	if got := inputForeignPixels(img, 22, 70, 250, 90, bg); got != 0 {
		t.Fatalf("empty input without placeholder rendered %d stray pixels inside", got)
	}
	hw.Close()
}

// TestInputNumberSteps drives the NumberInput with the Up/Down arrows and
// typed text: stepping respects Min/Max, typed digits parse, invalid text
// keeps the last valid value.
func TestInputNumberSteps(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 100))
	changes := 0
	n := kit.NewNumberInput().Value(5).Min(0).Max(10).Step(2)
	n.OnChange(func(v float64, w *gpui.Window) { changes++ })
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(n)
	})
	win.Draw()

	inputClick(hw, 100, 32) // focus the inner field
	inputKey(hw, "up", "")
	if got := n.Number(); got != 7 {
		t.Fatalf("after up = %v, want 7", got)
	}
	inputKey(hw, "down", "")
	if got := n.Number(); got != 5 {
		t.Fatalf("after down = %v, want 5", got)
	}
	inputKey(hw, "up", "")
	inputKey(hw, "up", "")
	inputKey(hw, "up", "") // 5 -> 7 -> 9 -> 11 clamped to 10
	if got := n.Number(); got != 10 {
		t.Fatalf("after clamped ups = %v, want 10", got)
	}
	inputKey(hw, "up", "") // stays at Max
	if got := n.Number(); got != 10 {
		t.Fatalf("after extra up = %v, want 10", got)
	}
	if changes != 5 {
		t.Fatalf("changes = %d, want 5", changes)
	}

	// Typed digits parse on every change: Home+Delete+Delete empties the
	// field ("" keeps the last valid value), then 1 and 2 parse and clamp.
	inputKey(hw, "home", "")
	inputKey(hw, "delete", "")
	inputKey(hw, "delete", "")
	inputKey(hw, "1", "1")
	inputKey(hw, "2", "2")
	if got := n.Number(); got != 10 { // 12 clamped to Max(10)
		t.Fatalf("after typing 12 = %v, want 10", got)
	}
	if changes != 8 {
		t.Fatalf("changes = %d, want 8", changes)
	}

	// Invalid text keeps the last valid value.
	inputKey(hw, "x", "x")
	if got := n.Number(); got != 10 {
		t.Fatalf("after invalid text = %v, want 10", got)
	}
	if changes != 8 {
		t.Fatalf("changes after invalid text = %d, want 8", changes)
	}
	hw.Close()
}

// TestInputSearchableListFilters filters through the exported API and
// selects the first filtered row with a click.
func TestInputSearchableListFilters(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 300))
	items := []kit.ListItem{
		{ID: "apple", Label: "Apple"},
		{ID: "banana", Label: "Banana"},
		{ID: "grape", Label: "Grape", Description: "purple fruit"},
	}
	sl := kit.NewSearchableList(items).Width(200).Height(100)
	selected := ""
	sl.OnSelect(func(item kit.ListItem, w *gpui.Window) {
		selected = item.ID
		w.Refresh()
	})
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().FlexCol().P_2().Size_Full().
			BgColor(theme.Global().Background).
			Child(sl)
	})
	win.Draw()
	win.Draw() // warm the virtualized list item-height cache

	if got := len(sl.FilteredItems()); got != 3 {
		t.Fatalf("unfiltered items = %d, want 3", got)
	}
	sl.Filter("an")
	filtered := sl.FilteredItems()
	if len(filtered) != 1 || filtered[0].ID != "banana" {
		t.Fatalf("filter %q = %v, want only banana", "an", filtered)
	}
	sl.Filter("ra")
	filtered = sl.FilteredItems()
	if len(filtered) != 1 || filtered[0].ID != "grape" {
		t.Fatalf("filter %q = %v, want only grape (description not matched)", "ra", filtered)
	}

	// Layout: window padding 8 + list padding 4, search field 26, gap 4;
	// the first row (32 high) spans y 42..74 — click its center.
	inputClick(hw, 90, 58)
	if selected != "grape" {
		t.Fatalf("selected = %q, want %q", selected, "grape")
	}
	hw.Close()
}

// TestInputOtpDigits fills the boxes with digits and removes them with
// Backspace; letters are ignored.
func TestInputOtpDigits(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 100))
	otp := kit.NewOtpInput(4)
	h := gpui.NewFocusHandle()
	otp.Focus(h)
	changes := 0
	otp.OnChange(func(v string, w *gpui.Window) { changes++ })
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(otp)
	})
	win.Focus(h)
	win.Draw()

	inputKey(hw, "1", "1")
	inputKey(hw, "2", "2")
	if got := otp.Text(); got != "12" {
		t.Fatalf("after digits = %q, want %q", got, "12")
	}
	inputKey(hw, "backspace", "")
	if got := otp.Text(); got != "1" {
		t.Fatalf("after backspace = %q, want %q", got, "1")
	}
	inputKey(hw, "a", "a") // letters never fill boxes
	if got := otp.Text(); got != "1" {
		t.Fatalf("after letter = %q, want %q", got, "1")
	}
	if changes != 3 {
		t.Fatalf("changes = %d, want 3", changes)
	}
	hw.Close()
}

// TestInputTextAreaMultiline types across a newline and moves the caret
// between lines with Up while keeping the column.
func TestInputTextAreaMultiline(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 200))
	ta := kit.NewTextArea().Rows(2)
	h := gpui.NewFocusHandle()
	ta.Focus(h)
	changes := 0
	ta.OnChange(func(v string, w *gpui.Window) { changes++ })
	win, hw := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(ta)
	})
	win.Focus(h)
	win.Draw()

	inputKey(hw, "a", "a")
	inputKey(hw, "b", "b")
	inputKey(hw, "enter", "")
	inputKey(hw, "c", "c")
	inputKey(hw, "d", "d")
	if got := ta.Text(); got != "ab\ncd" {
		t.Fatalf("text = %q, want %q", got, "ab\ncd")
	}
	// Up from (line 1, col 2) keeps column 2 on line 0: the caret lands
	// at the end of "ab" (standard editor column preservation).
	inputKey(hw, "up", "")
	inputKey(hw, "x", "x")
	if got := ta.Text(); got != "abx\ncd" {
		t.Fatalf("after up+x = %q, want %q", got, "abx\ncd")
	}
	if changes != 6 {
		t.Fatalf("changes = %d, want 6", changes)
	}
	hw.Close()
}

// TestInputIMEComposition drives the single-line input's IME adapter through
// the platform handler: a preedit with a converted clause, commit, cancel and
// the read-only gate.
func TestInputIMEComposition(t *testing.T) {
	hp := headless.New(geometry.SizePixels(300, 100))
	in := kit.NewInput().Width(240).SetText("ab")
	focus := gpui.NewFocusHandle()
	in.Focus(focus)
	win, _ := inputOpenWindow(t, hp, func(w *gpui.Window) gpui.Element {
		return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
			BgColor(theme.Global().Background).
			Child(in)
	})
	win.Focus(focus)
	win.Draw()

	ime := win.PlatformWindow().TakeInputHandler()
	if ime == nil {
		t.Fatal("input did not install an IME handler")
	}
	if !ime.AcceptsTextInput() {
		t.Fatal("focused input rejects text input")
	}
	if got := ime.TextLength(); got != 2 {
		t.Fatalf("TextLength = %d, want 2", got)
	}
	if s, e, rev, ok := ime.SelectedTextRange(false); !ok || s != 2 || e != 2 || rev {
		t.Fatalf("selection = %d..%d rev=%v ok=%v, want 2..2", s, e, rev, ok)
	}

	// A preedit replacing the collapsed caret, with the second clause marked
	// as converted: it becomes the visible selection.
	ime.ReplaceAndMarkTextInRange(-1, -1, "ni", 2, 2)
	if got := in.Text(); got != "abni" {
		t.Fatalf("value after preedit = %q, want abni", got)
	}
	if s, e, ok := ime.MarkedTextRange(); !ok || s != 2 || e != 4 {
		t.Fatalf("marked range = %d..%d ok=%v, want 2..4", s, e, ok)
	}
	if s, e, rev, ok := ime.SelectedTextRange(false); !ok || s != 4 || e != 4 || rev {
		t.Fatalf("preedit selection = %d..%d rev=%v ok=%v, want 4..4", s, e, rev, ok)
	}
	if got, ok := ime.TextForRange(2, 4); !ok || got != "ni" {
		t.Fatalf("TextForRange = %q/%v, want ni/true", got, ok)
	}

	// UnmarkText commits the preedit: the text stays and the mark clears.
	ime.UnmarkText()
	if _, _, ok := ime.MarkedTextRange(); ok {
		t.Fatal("marked range survived UnmarkText")
	}
	if got := in.Text(); got != "abni" {
		t.Fatalf("committed value = %q, want abni", got)
	}

	// An empty preedit cancels the composition and removes the preedit text.
	ime.ReplaceAndMarkTextInRange(-1, -1, "xy", 2, 2)
	if got := in.Text(); got != "abnixy" {
		t.Fatalf("second preedit value = %q, want abnixy", got)
	}
	ime.ReplaceAndMarkTextInRange(-1, -1, "", -1, -1)
	if got := in.Text(); got != "abni" {
		t.Fatalf("cancelled value = %q, want abni", got)
	}
	if _, _, ok := ime.MarkedTextRange(); ok {
		t.Fatal("cancel left a marked range")
	}

	// A read-only field installs a handler that rejects text input and
	// ignores replacement requests.
	in.ReadOnly()
	win.Draw()
	ime = win.PlatformWindow().TakeInputHandler()
	if ime == nil {
		t.Fatal("read-only input lost its handler")
	}
	if ime.AcceptsTextInput() {
		t.Fatal("read-only input accepts text input")
	}
	if _, _, _, ok := ime.SelectedTextRange(true); ok {
		t.Fatal("read-only input reports a selectable range")
	}
	ime.ReplaceTextInRange(0, 0, "z")
	if got := in.Text(); got != "abni" {
		t.Fatalf("read-only replace changed the value to %q", got)
	}
}
