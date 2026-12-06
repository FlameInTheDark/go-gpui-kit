package component

import (
	"os"
	"strings"
	"testing"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

func TestFoldRanges(t *testing.T) {
	lines := []string{
		"use std::time::Duration;",
		"",
		"pub struct HelloWorld {",
		"    name: String,",
		"}",
	}
	folds := foldRanges(lines)
	if got, ok := folds[2]; !ok || got != 4 {
		t.Fatalf("fold at line 2 = %d, %v; want 4, true (%v)", got, ok, folds)
	}
}

func TestFoldRangesFixture(t *testing.T) {
	data, err := os.ReadFile("../examples/editor/fixtures/test.rs")
	if err != nil {
		t.Skip(err)
	}
	lines := strings.Split(string(data), "\n")
	folds := foldRanges(lines)
	if len(folds) == 0 {
		t.Fatal("no folds detected in fixture")
	}
	if _, ok := folds[17]; !ok {
		t.Fatalf("expected fold for HelloWorld struct at line 17, got %v", folds)
	}
}

// TestFoldKeepsOpeningAndClosingLinesVisible guards the shape of a collapsed
// block: folding hides the interior, but the opening line (with its gutter
// chevron) and the closing line stay on screen so the block can be unfolded.
func TestFoldKeepsOpeningAndClosingLinesVisible(t *testing.T) {
	e := NewEditor("rust", "start {\ninside\nend\n}\ntail").Folding(true)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	e.folded[0] = true
	layout := e.computeLayout(themed(win), win)
	got := make([]int, 0, len(layout.rows))
	for _, row := range layout.rows {
		got = append(got, row.line)
	}
	if want := []int{0, 3, 4}; !equalInts(got, want) {
		t.Fatalf("folded rows = %v, want %v", got, want)
	}
	if e.displayRowForOffset(len("start {\ninside")) != 0 {
		t.Fatalf("a caret inside the fold mapped to row %d, want 0", e.displayRowForOffset(len("start {\ninside")))
	}
	if got := e.displayRowForOffset(len("start {\ninside\nend\n")); got != 1 {
		t.Fatalf("closing line display row = %d, want 1", got)
	}

	e.folded[0] = false
	layout = e.computeLayout(themed(win), win)
	got = got[:0]
	for _, row := range layout.rows {
		got = append(got, row.line)
	}
	if want := []int{0, 1, 2, 3, 4}; !equalInts(got, want) {
		t.Fatalf("unfolded rows = %v, want %v", got, want)
	}
}

// TestFoldSkipsHiddenLinesWhenMoving checks that arrow navigation only visits
// the visible ends of a folded block.
func TestFoldSkipsHiddenLinesWhenMoving(t *testing.T) {
	e := NewEditor("rust", "start {\ninside\nend\n}\ntail").Folding(true)
	e.folded[0] = true

	closing := len("start {\ninside\nend\n")
	to, _ := e.verticalTargetAt(0, -1, 1)
	if to != closing {
		t.Fatalf("down from opening = %d, want %d", to, closing)
	}
	tail := len("start {\ninside\nend\n}\n")
	to, _ = e.verticalTargetAt(to, -1, 1)
	if to != tail {
		t.Fatalf("down from closing = %d, want %d", to, tail)
	}
	to, _ = e.verticalTargetAt(to, -1, -1)
	if to != closing {
		t.Fatalf("up from tail = %d, want %d", to, closing)
	}
	to, _ = e.verticalTargetAt(to, -1, -1)
	if to != 0 {
		t.Fatalf("up from closing = %d, want 0", to)
	}
}

// TestGutterFoldButtonTogglesCollapsedBlock clicks the gutter chevron on a
// folded block and checks that it can be expanded again.
func TestGutterFoldButtonTogglesCollapsedBlock(t *testing.T) {
	e := NewEditor("rust", "start {\ninside\nend\n}\ntail").Folding(true)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Draw()

	clickChevron := func() {
		pos := geometry.PointPixels(8, 6+10)
		win.HandleInput(platform.MouseMoveEvent{Position: pos})
		win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
		win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
		win.Draw()
	}

	clickChevron()
	if !e.folded[0] {
		t.Fatal("gutter chevron did not collapse the block")
	}
	clickChevron()
	if e.folded[0] {
		t.Fatal("gutter chevron did not expand the block again")
	}
}

// TestFoldPillExpandsCollapsedBlock presses the gray ellipsis pill painted at
// the end of a folded line and checks that the block expands again.
func TestFoldPillExpandsCollapsedBlock(t *testing.T) {
	e := NewEditor("rust", "start {\ninside\nend\n}\ntail").Folding(true)
	e.folded[0] = true
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Draw()

	if e.foldPill == nil {
		t.Fatal("no fold pill painted for the collapsed block")
	}
	b := win.ElementBounds(e.foldPill)
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		t.Fatalf("fold pill has no bounds: %+v", b)
	}
	pos := geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()/2,
		b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.Draw()

	if e.folded[0] {
		t.Fatal("pressing the fold pill did not expand the block")
	}
}

// TestLineNumbersToggleChangesGutter checks that turning line numbers off
// actually removes the number column: with folding off the gutter disappears
// entirely, and with folding on only the narrow chevron column remains.
func TestLineNumbersToggleChangesGutter(t *testing.T) {
	e := NewEditor("rust", "one\ntwo\nthree")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	withNumbers := e.computeLayout(themed(win), win).gutterW
	if withNumbers < 48 {
		t.Fatalf("gutter with line numbers = %v, want at least 48", withNumbers)
	}

	e.LineNumbers(false)
	off := e.computeLayout(themed(win), win)
	if off.gutterW != 0 {
		t.Fatalf("gutter without line numbers or folding = %v, want 0", off.gutterW)
	}
	if e.build(win) == nil {
		t.Fatal("build with line numbers off returned nil")
	}

	e.Folding(true)
	foldOnly := e.computeLayout(themed(win), win)
	if foldOnly.gutterW <= 0 || foldOnly.gutterW >= withNumbers {
		t.Fatalf("fold-only gutter = %v, want a narrow column below %v", foldOnly.gutterW, withNumbers)
	}

	e.LineNumbers(true)
	if got := e.computeLayout(themed(win), win).gutterW; got < 48 {
		t.Fatalf("gutter after re-enabling line numbers = %v, want at least 48", got)
	}
}

// TestHorizontalScrollExtent checks that a long line creates a horizontal
// scroll extent in the body scroller, that Shift+wheel pans it, and that a
// short document has no phantom extent.
func TestHorizontalScrollExtent(t *testing.T) {
	long := strings.Repeat("x", 300)
	e := NewEditor("rust", long)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Draw()

	if got := e.scroller.Handle().MaxLeft().AsF32(); got <= 0 {
		t.Fatalf("long line: MaxLeft = %v, want a positive horizontal extent", got)
	}

	b := win.ElementBounds(e)
	pos := geometry.PointPixels(b.Origin.X.AsF32()+200, b.Origin.Y.AsF32()+100)
	win.HandleInput(platform.ScrollEvent{
		Position:  pos,
		Delta:     platform.ScrollDeltaPixels(geometry.Px(0), geometry.Px(-120)),
		Modifiers: keymap.Modifiers{Shift: true},
	})
	win.Draw()
	left := e.scroller.Handle().Left().AsF32()
	if left <= 0 {
		t.Fatalf("Shift+wheel did not pan horizontally: Left = %v", left)
	}

	before := left
	win.HandleInput(platform.ScrollEvent{
		Position: pos,
		Delta:    platform.ScrollDeltaPixels(geometry.Px(-60), geometry.Px(0)),
	})
	win.Draw()
	if got := e.scroller.Handle().Left().AsF32(); got <= before {
		t.Fatalf("native horizontal wheel did not pan further: Left %v -> %v", before, got)
	}
}

func TestShortDocumentHasNoHorizontalExtent(t *testing.T) {
	e := NewEditor("rust", "let x = 1;")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Draw()
	if got := e.scroller.Handle().MaxLeft().AsF32(); got != 0 {
		t.Fatalf("short document: MaxLeft = %v, want 0 (no phantom horizontal scroll)", got)
	}
}

// TestCaretAtLineEndScrollsHorizontally checks that moving the caret to the
// end of a long line pans the viewport so the caret stays visible.
func TestCaretAtLineEndScrollsHorizontally(t *testing.T) {
	line := strings.Repeat("y", 300)
	e := NewEditor("rust", line)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	e.SetCursorPosition(0, len(line))
	win.Draw()

	left := e.scroller.Handle().Left().AsF32()
	if left <= 0 {
		t.Fatalf("caret at end of long line: Left = %v, want a positive pan", left)
	}
	viewW := e.lastWidth - e.computeLayout(themed(win), win).gutterW - 16
	caretX := float32(len(line))*e.charW + e.padding*2
	if caretX < left || caretX > left+viewW {
		t.Fatalf("caret x %v outside viewport [%v, %v]", caretX, left, left+viewW)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestIndentForEnterAt(t *testing.T) {
	e := NewEditor("rust", "fn main() {\n    let x = 1;\n}")
	if got := e.indentForEnterAt(len("fn main() {")); got != "    " {
		t.Fatalf("indent after brace = %q, want four spaces", got)
	}
	// Pressing Enter on the already indented line keeps its indentation.
	if got := e.indentForEnterAt(len("fn main() {\n    let x = 1;")); got != "    " {
		t.Fatalf("indent on indented line = %q", got)
	}
	// A following line with deeper indentation wins.
	e2 := NewEditor("rust", "if x {\n        y\n    }")
	if got := e2.indentForEnterAt(len("if x {")); got != "        " {
		t.Fatalf("indent adopting next line = %q", got)
	}
	// Enter before a closing bracket of a parenthesized expression dedents.
	e3 := NewEditor("rust", "    foo(\n        bar)")
	off := strings.Index(e3.Text(), ")")
	if got := e3.indentForEnterAt(off); got != "    " {
		t.Fatalf("indent before closer = %q", got)
	}
}

func TestSearchAndReplace(t *testing.T) {
	e := NewEditor("go", "foo Foo food\nbar foo")
	if n := e.Search("foo", true); n != 4 {
		t.Fatalf("case-insensitive matches = %d, want 4", n)
	}
	if cur, total := e.SearchStatus(); cur != 1 || total != 4 {
		t.Fatalf("status = %d/%d, want 1/4", cur, total)
	}
	// Search only highlights: it must not move the caret or selection.
	if _, ok := e.Selection(); ok {
		t.Fatalf("search must not select a match")
	}
	if e.caret != 0 || e.anchor != 0 {
		t.Fatalf("search moved the caret to %d/%d", e.caret, e.anchor)
	}
	e.SearchNext()
	if cur, _ := e.SearchStatus(); cur != 2 {
		t.Fatalf("after next status = %d, want 2", cur)
	}
	if e.caret != 0 || e.anchor != 0 {
		t.Fatalf("navigation moved the caret to %d/%d", e.caret, e.anchor)
	}
	e.SearchPrevious()
	if cur, _ := e.SearchStatus(); cur != 1 {
		t.Fatalf("after previous status = %d, want 1", cur)
	}
	if n := e.Search("foo", false); n != 3 {
		t.Fatalf("case-sensitive matches = %d, want 3", n)
	}
	if n := e.ReplaceAllSearch("x", nil); n != 3 {
		t.Fatalf("replaced = %d, want 3", n)
	}
	if got := e.Text(); got != "x Foo xd\nbar x" {
		t.Fatalf("after replace all = %q", got)
	}
	e.CloseSearch()
	if cur, total := e.SearchStatus(); cur != 0 || total != 0 {
		t.Fatalf("status after close = %d/%d, want 0/0", cur, total)
	}
}

func TestIndentLines(t *testing.T) {
	e := NewEditor("go", "a\nb\n")
	e.Select(0, len(e.Text()))
	e.indentLines(false)
	if got := e.Text(); got != "    a\n    b\n" {
		t.Fatalf("after indent = %q", got)
	}
	e.indentLines(true)
	if got := e.Text(); got != "a\nb\n" {
		t.Fatalf("after outdent = %q", got)
	}
}

func TestBuildBlockSelection(t *testing.T) {
	e := NewEditor("go", "abc\ndef\nghi")
	layout := &editorLayout{rows: []editorRow{
		{line: 0, key: 0, segStart: 0, segEnd: 3, display: "abc", caret: -1},
		{line: 1, key: 1, segStart: 4, segEnd: 7, display: "def", caret: -1},
		{line: 2, key: 2, segStart: 8, segEnd: 11, display: "ghi", caret: -1},
	}}
	e.buildBlockSelection(layout, 0, 1, 2, 3)
	if got := e.selectedTexts(); len(got) != 3 || got[0] != "bc" || got[1] != "ef" || got[2] != "hi" {
		t.Fatalf("block selections = %#v", got)
	}
	e.insertAtSelections(false, "X")
	if got := e.Text(); got != "aX\ndX\ngX" {
		t.Fatalf("block replace = %q", got)
	}
}

func TestDisplayTextExpandsTabs(t *testing.T) {
	cases := []struct {
		in   string
		show bool
		want string
	}{
		{"a\tb", false, "a   b"},
		{"\t", false, "    "},
		{"\tx", false, "    x"},
		{"ab\tc", false, "ab  c"},
		{"a\tb", true, "a→  b"},
	}
	for _, c := range cases {
		got, _ := displayText(c.in, c.show, 4)
		if got != c.want {
			t.Fatalf("displayText(%q, %v) = %q, want %q", c.in, c.show, got, c.want)
		}
	}

	_, mapping := displayText("a\tb", false, 4)
	e := NewEditor("go", "a\tb")
	row := editorRow{segStart: 0, segEnd: 3, display: "a   b", mapping: mapping}
	if got := e.offsetAtDisplayByte(row, 4); got != 2 {
		t.Fatalf("offset at tab end = %d, want 2 (before b)", got)
	}
	if got := e.offsetAtDisplayByte(row, 2); got != 1 {
		t.Fatalf("offset inside tab = %d, want 1 (before tab)", got)
	}
	if got := displayCells("a   b", 4); got != 5 {
		t.Fatalf("displayCells = %d, want 5", got)
	}
}

// editorTestView is the empty root view required by OpenWindow in the
// component-level editor tests.
type editorTestView struct{}

// openEditorWindow opens a headless window whose root element is built by
// build and performs the first draw.
func openEditorWindow(t *testing.T, build func(*gpui.Window) gpui.Element) *gpui.Window {
	t.Helper()
	hp := headless.New(geometry.SizePixels(800, 600))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[editorTestView](appl, platform.WindowOptions{Title: "editor-test"},
		func(*gpui.Window, *app.Context[editorTestView]) editorTestView { return editorTestView{} })
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *gpui.Window, _ *app.App) gpui.Element {
		return build(w)
	})
	handle.Window.Draw()
	return handle.Window
}

// TestEditorWideCharacterCaretMapping checks that pointer positions resolved
// through the shaped row land on the correct byte offsets around CJK glyphs
// and emoji clusters.
func TestEditorWideCharacterCaretMapping(t *testing.T) {
	const line = "/// This is CJK 中文🎊 for test line, column."
	e := NewEditor("rust", line)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	layout := e.computeLayout(themed(win), win)
	if len(layout.rows) == 0 {
		t.Fatal("editor produced no rows")
	}
	row := layout.rows[0]
	lay := e.shapedRow(win, row)
	if lay == nil {
		t.Skip("text shaping unavailable")
	}

	beforeCJK := len("/// This is CJK ")
	afterCJK := len("/// This is CJK 中文")
	afterEmoji := len("/// This is CJK 中文🎊")
	points := []struct {
		name string
		x    float32
		want int
	}{
		{"before CJK", lay.XForIndex(beforeCJK).AsF32(), beforeCJK},
		{"after CJK", lay.XForIndex(afterCJK).AsF32(), afterCJK},
		{"after emoji", lay.XForIndex(afterEmoji).AsF32(), afterEmoji},
	}
	for _, p := range points {
		e.setCaretAt(row, p.x, win)
		if e.caret != p.want {
			t.Fatalf("%s: caret = %d, want %d", p.name, e.caret, p.want)
		}
	}

	// A press in the right half of the wide glyph snaps after it.
	left := lay.XForIndex(beforeCJK).AsF32()
	right := lay.XForIndex(afterCJK).AsF32()
	e.setCaretAt(row, left+(right-left)*0.9, win)
	if e.caret != afterCJK {
		t.Fatalf("press in right half of CJK: caret = %d, want %d", e.caret, afterCJK)
	}
}

// TestDragBlockSelection builds a columnar selection with Alt+drag, checks one
// selection per display row, and verifies the joined copy text.
func TestDragBlockSelection(t *testing.T) {
	e := NewEditor("go", "alpha\nbravo\ncharlie\ndelta")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	layout := e.computeLayout(themed(win), win)
	if len(layout.rows) != 4 {
		t.Fatalf("rows = %d, want 4", len(layout.rows))
	}
	e.blockRow, e.blockCol = 0, 1
	lay := e.shapedRow(win, layout.rows[0])
	endX := float32(3) * e.charW
	if lay != nil {
		endX = lay.XForIndex(3).AsF32()
	}
	win.Draw()
	cb := win.ElementBounds(e.scroller.content)
	pos := geometry.PointPixels(
		cb.Origin.X.AsF32()+e.padding+endX,
		cb.Origin.Y.AsF32()+editorPadY+2*e.lineHeight+1,
	)
	e.dragBlock(layout, pos, cb, win)

	want := []string{"lp", "ra", "ha"}
	got := e.selectedTexts()
	if len(got) != len(want) {
		t.Fatalf("block selections = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("block selections = %#v, want %#v", got, want)
		}
	}
	if sel, ok := e.Selection(); !ok || sel != "lp" {
		t.Fatalf("primary selection = %q/%v, want lp", sel, ok)
	}
}

func TestSelectionQuadsCoverRange(t *testing.T) {
	e := NewEditor("rust", "abcdefghij\nklmnopqrst\nuvwxyz")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	layout := e.computeLayout(themed(win), win) // A selection that spans whole lines paints each line's glyphs plus a
	// one-space cell for the selected newline.
	e.Select(3, 22)
	row0 := layout.rows[0]
	q0 := e.selectionQuads(win, row0, themed(win))
	if len(q0) != 1 {
		t.Fatalf("row 0 quads = %#v", q0)
	}
	lay0 := e.shapedRow(win, row0)
	wantW := lay0.XForIndex(len(row0.display)).AsF32() - lay0.XForIndex(3).AsF32() + e.charW
	if diff := q0[0].w - wantW; diff > 0.5 || diff < -0.5 {
		t.Fatalf("row 0 quad width = %.2f, want %.2f", q0[0].w, wantW)
	}

	row1 := layout.rows[1]
	q1 := e.selectionQuads(win, row1, themed(win))
	if len(q1) != 1 {
		t.Fatalf("row 1 quads = %#v", q1)
	}
	lay1 := e.shapedRow(win, row1)
	want1 := lay1.XForIndex(len(row1.display)).AsF32() + e.charW
	if diff := q1[0].w - want1; diff > 0.5 || diff < -0.5 {
		t.Fatalf("row 1 quad width = %.2f, want %.2f", q1[0].w, want1)
	}

	if q2 := e.selectionQuads(win, layout.rows[2], themed(win)); len(q2) != 0 {
		t.Fatalf("row 2 quads = %#v, want none", q2)
	}

	// Ending exactly at the line end selects the text but not the newline.
	e.Select(3, 10)
	row0 = layout.rows[0]
	q0 = e.selectionQuads(win, row0, themed(win))
	if len(q0) != 1 {
		t.Fatalf("line-end quads = %#v", q0)
	}
	if diff := q0[0].w - (lay0.XForIndex(10).AsF32() - lay0.XForIndex(3).AsF32()); diff > 0.5 || diff < -0.5 {
		t.Fatalf("line-end quad width = %.2f", q0[0].w)
	}
}

func TestEditorSelectionIsPainted(t *testing.T) {
	const text = "/// HelloWorld struct"
	e := NewEditor("rust", text)
	e.Select(0, len(text))
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()
	img := win.RenderToImage()
	found := 0
	for y := 0; y < 30 && y < img.Height; y++ {
		for x := 40; x < 500 && x < img.Width; x++ {
			i := (y*img.Width + x) * 4
			r, g, b := int(img.Pixels[i]), int(img.Pixels[i+1]), int(img.Pixels[i+2])
			// The selection wash is the light palette's translucent blue:
			// blue dominates red and the pixel stays bright.
			if b-r > 25 && b > 225 && g > r {
				found++
			}
		}
	}
	if found < 400 {
		t.Fatalf("selection background pixels = %d, want a filled block", found)
	}
}

// absI returns the absolute value of an int.
func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestEditorCodeActionsUseRawSelectionRange checks that Ctrl+. hands the raw
// selection range (possibly empty) to the provider and that an action may
// replace a wider quick-fix range.
func TestEditorCodeActionsUseRawSelectionRange(t *testing.T) {
	e := NewEditor("rust", "recieve value")
	var gotStart, gotEnd int
	var calls int
	e.SetCodeActionProvider(func(selected, language string, start, end int) []CodeAction {
		calls++
		gotStart, gotEnd = start, end
		if selected != "" {
			t.Fatalf("provider selected = %q, want empty", selected)
		}
		return []CodeAction{{
			Title: "Change to 'receive'",
			Start: 0,
			End:   7,
			Apply: func(string) string { return "receive" },
		}}
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	e.SetCursorPosition(0, 3)
	e.openActionsAtCaret(win)
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
	if gotStart != 3 || gotEnd != 3 {
		t.Fatalf("provider range = %d..%d, want 3..3", gotStart, gotEnd)
	}
	if !e.actionOpen || len(e.actions) != 1 {
		t.Fatalf("menu open = %v with %d actions, want 1 action", e.actionOpen, len(e.actions))
	}
	e.applyAction(0, win)
	if e.Text() != "receive value" {
		t.Fatalf("text after action = %q, want %q", e.Text(), "receive value")
	}
	if e.caret != len("receive") {
		t.Fatalf("caret after action = %d, want %d", e.caret, len("receive"))
	}
}

// TestEditorEmptySelectionWithoutActionsKeepsMenuClosed mirrors the original
// text converter, which offers nothing for a collapsed caret.
func TestEditorEmptySelectionWithoutActionsKeepsMenuClosed(t *testing.T) {
	e := NewEditor("rust", "hello world")
	e.SetCodeActionProvider(func(selected, language string, start, end int) []CodeAction {
		return nil
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	e.SetCursorPosition(0, 2)
	e.openActionsAtCaret(win)
	if e.actionOpen || len(e.actions) != 0 {
		t.Fatalf("menu open = %v with %d actions, want closed", e.actionOpen, len(e.actions))
	}
}

// TestEditorHoverDismissHandlers checks the popover stays open over its own
// card and closes on a move or press outside the word and card.
func TestEditorHoverDismissHandlers(t *testing.T) {
	e := NewEditor("rust", "const value")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	show := func() {
		e.hover = "Define a constant value."
		e.hoverOK = true
		e.hoverRect = geometry.Bounds[geometry.Pixels]{
			Origin: geometry.PointPixels(100, 20),
			Size:   geometry.SizePixels(60, 20),
		}
		e.hoverPopup = geometry.Bounds[geometry.Pixels]{
			Origin: geometry.PointPixels(100, 44),
			Size:   geometry.SizePixels(240, 60),
		}
		win.Draw()
	}

	show()
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(150, 50)})
	if !e.hoverOK {
		t.Fatal("hover closed while the pointer was over the popover")
	}

	show()
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(400, 300)})
	if e.hoverOK {
		t.Fatal("hover stayed open after the pointer left word and popover")
	}

	show()
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(400, 300), ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(400, 300), ClickCount: 1})
	if e.hoverOK {
		t.Fatal("hover stayed open after a press outside word and popover")
	}
}

// TestEditorDiagnosticHoverPopup checks that resting the pointer on a squiggle
// opens its message card and moving onto plain text closes it.
func TestEditorDiagnosticHoverPopup(t *testing.T) {
	e := NewEditor("rust", "let teh = 1;")
	e.SetDiagnostics([]Diagnostic{{Start: 4, End: 7, Message: "AutoCorrect: the", Severity: DiagnosticHint}})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	b := win.ElementBounds(e)
	overTypo := geometry.PointPixels(b.Origin.X.AsF32()+48+4+5*e.charW, b.Origin.Y.AsF32()+16)
	win.HandleInput(platform.MouseMoveEvent{Position: overTypo})
	win.Draw()
	if !e.diagOK {
		t.Fatal("diagnostic card did not open over the squiggle")
	}
	if e.diagMessage != "AutoCorrect: the" || e.diagSeverity != DiagnosticHint {
		t.Fatalf("unexpected diagnostic card %q (%v)", e.diagMessage, e.diagSeverity)
	}

	overPlain := geometry.PointPixels(b.Origin.X.AsF32()+48+4+0.5*e.charW, b.Origin.Y.AsF32()+16)
	win.HandleInput(platform.MouseMoveEvent{Position: overPlain})
	win.Draw()
	if e.diagOK {
		t.Fatal("diagnostic card stayed open over plain text")
	}
}

// TestEditorCtrlHoverDefinition checks that holding the platform modifier
// underlines a resolvable symbol, that the underline follows the pointer off
// the symbol, and that Alt clears the hover surface entirely.
func TestEditorCtrlHoverDefinition(t *testing.T) {
	e := NewEditor("rust", "Duration::new()")
	e.SetDefinitionProvider(func(word, language string) (DefinitionTarget, bool) {
		if word == "Duration" {
			return DefinitionTarget{Offset: 0}, true
		}
		return DefinitionTarget{}, false
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })

	b := win.ElementBounds(e)
	over := func(col float32) platform.MouseMoveEvent {
		return platform.MouseMoveEvent{
			Position:  geometry.PointPixels(b.Origin.X.AsF32()+48+4+col*e.charW, b.Origin.Y.AsF32()+16),
			Modifiers: keymap.Modifiers{Control: true},
		}
	}

	win.HandleInput(over(2))
	win.Draw()
	if !e.defHoverOK {
		t.Fatal("definition underline did not open over the symbol")
	}
	if e.defHoverStart != 0 || e.defHoverEnd != len("Duration") {
		t.Fatalf("definition span = %d..%d, want 0..%d", e.defHoverStart, e.defHoverEnd, len("Duration"))
	}

	// The separator resolves nothing, so the underline goes away.
	win.HandleInput(over(9))
	win.Draw()
	if e.defHoverOK {
		t.Fatal("definition underline stayed on an unresolved symbol")
	}

	win.HandleInput(over(2))
	win.Draw()
	alt := over(2)
	alt.Modifiers = keymap.Modifiers{Alt: true}
	win.HandleInput(alt)
	win.Draw()
	if e.defHoverOK {
		t.Fatal("Alt did not clear the definition underline")
	}
}

// typeRune sends one printable key press to the focused window.
func typeRune(win *gpui.Window, ch string) {
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: ch, KeyChar: ch}})
}

// TestEditorCompletionLatchRefinesOneQuery checks that successive keystrokes
// keep extending the same completion query, that a backspace shortens it, and
// that punctuation starts a fresh (empty) query and closes the menu.
func TestEditorCompletionLatchRefinesOneQuery(t *testing.T) {
	e := NewEditor("rust", "")
	e.SetCompletionProvider(func(prefix, _ string) []CompletionItem {
		if strings.HasPrefix("const", prefix) {
			return []CompletionItem{{
				Label:         "const",
				Insert:        strings.ReplaceAll("const", prefix, ""),
				InsertAtCaret: true,
			}}
		}
		return nil
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	typeRune(win, "c")
	typeRune(win, "o")
	win.Draw()
	if !e.compOpen || e.compQuery != "co" || e.compStart != 0 {
		t.Fatalf("after co: open=%v query=%q start=%d", e.compOpen, e.compQuery, e.compStart)
	}

	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "backspace"}})
	win.Draw()
	if !e.compOpen || e.compQuery != "c" || e.compStart != 0 {
		t.Fatalf("after backspace: open=%v query=%q start=%d", e.compOpen, e.compQuery, e.compStart)
	}

	typeRune(win, ".")
	win.Draw()
	if e.compOpen {
		t.Fatalf("menu stayed open with punctuation query %q", e.compQuery)
	}
	if e.compQuery != "c." {
		t.Fatalf("query after punctuation = %q, want c.", e.compQuery)
	}
}

// TestEditorCompletionInsertAtCaret reproduces providers that return only the
// remainder of a word: it is inserted at the caret, not used to replace the
// typed prefix.
func TestEditorCompletionInsertAtCaret(t *testing.T) {
	e := NewEditor("rust", "")
	e.SetCompletionProvider(func(prefix, _ string) []CompletionItem {
		if strings.HasPrefix("return", prefix) {
			return []CompletionItem{{Label: "return", Insert: "etun", InsertAtCaret: true}}
		}
		return nil
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	typeRune(win, "r")
	win.Draw()
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "enter"}})
	win.Draw()
	if got := e.Text(); got != "retun" {
		t.Fatalf("insert-at-caret result = %q, want retun", got)
	}
}

// TestEditorCompletionDismissOnOutsidePress checks that pressing anywhere
// outside the open menu closes it, matching the popover's outside-click
// dismissal.
func TestEditorCompletionDismissOnOutsidePress(t *testing.T) {
	e := NewEditor("rust", "")
	e.SetCompletionProvider(func(prefix, _ string) []CompletionItem {
		return []CompletionItem{{Label: prefix + "x"}}
	})
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	typeRune(win, "a")
	win.Draw()
	if !e.compOpen {
		t.Fatal("completion menu did not open")
	}
	pos := geometry.PointPixels(700, 500)
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.Draw()
	if e.compOpen {
		t.Fatal("completion menu stayed open after an outside press")
	}
}

// clickPosFor maps a zero-based character column on the first line to a
// window point inside the editor text, for synthetic pointer tests.
func clickPosFor(w *gpui.Window, e *Editor, line, col int) geometry.Point[geometry.Pixels] {
	layout := e.computeLayout(themed(w), w)
	row := layout.rows[line]
	x := layout.gutterW + e.padding
	if lay := e.shapedRow(w, row); lay != nil {
		x += lay.XForIndex(clampInt(col, 0, len(row.display))).AsF32()
	}
	y := editorPadY + float32(line)*e.lineHeight + e.lineHeight/2
	return geometry.PointPixels(x, y)
}

func pressAt(win *gpui.Window, p geometry.Point[geometry.Pixels], mods keymap.Modifiers) {
	win.HandleInput(platform.MouseMoveEvent{Position: p, Modifiers: mods})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: p, Modifiers: mods, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: p, Modifiers: mods, ClickCount: 1})
}

// TestEditorMouseSelection checks the selection semantics of pointer input:
// a plain press collapses the selection at the clicked position instead of
// selecting from the previous caret, a drag extends from the pressed
// position, and a shift press extends from the existing anchor.
func TestEditorMouseSelection(t *testing.T) {
	e := NewEditor("plain", "abcdefghij\nklmnopqrst")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	e.Select(0, 0)
	pressAt(win, clickPosFor(win, e, 0, 5), keymap.Modifiers{})
	if got, ok := e.Selection(); ok {
		t.Fatalf("plain press left selection %q", got)
	}
	if e.caret != 5 {
		t.Fatalf("plain press caret = %d, want 5", e.caret)
	}

	// Drag from column 2 to column 7 selects exactly that range.
	start := clickPosFor(win, e, 0, 2)
	end := clickPosFor(win, e, 0, 7)
	win.HandleInput(platform.MouseMoveEvent{Position: start})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: start, ClickCount: 1})
	btn := platform.ButtonLeft
	win.HandleInput(platform.MouseMoveEvent{Position: end, PressedButton: &btn})
	win.HandleInput(platform.MouseUpEvent{Button: btn, Position: end, ClickCount: 1})
	if got, _ := e.Selection(); got != "cdefg" {
		t.Fatalf("drag selection = %q, want cdefg", got)
	}

	// Shift press extends from the existing anchor.
	pressAt(win, clickPosFor(win, e, 0, 9), keymap.Modifiers{Shift: true})
	if got, _ := e.Selection(); got != "cdefghi" {
		t.Fatalf("shift-click selection = %q, want cdefghi", got)
	}

	// After collapsing the selection, a shift press extends from the caret.
	pressAt(win, clickPosFor(win, e, 0, 5), keymap.Modifiers{})
	pressAt(win, clickPosFor(win, e, 0, 9), keymap.Modifiers{Shift: true})
	if got, _ := e.Selection(); got != "fghi" {
		t.Fatalf("shift-click after collapse = %q, want fghi", got)
	}
}

// TestSelectionHiddenWithoutFocus checks that a selection stops painting when
// the editor loses focus, matching the original input's selection focus.
func TestSelectionHiddenWithoutFocus(t *testing.T) {
	e := NewEditor("plain", "abcdefghij")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()
	e.Select(2, 6)
	layout := e.computeLayout(themed(win), win)
	if q := e.selectionQuads(win, layout.rows[0], themed(win)); len(q) == 0 {
		t.Fatal("focused editor painted no selection")
	}
	win.Blur()
	if q := e.selectionQuads(win, layout.rows[0], themed(win)); len(q) != 0 {
		t.Fatalf("blurred editor painted %#v", q)
	}
	if sel, ok := e.Selection(); !ok || sel != "cdef" {
		t.Fatalf("blur cleared the selection: %q/%v", sel, ok)
	}
}

// TestWordRangeAtText checks the double-click word selector matches the
// original: word runs connect, whitespace runs connect, and everything else
// selects a single character.
func TestWordRangeAtText(t *testing.T) {
	cases := []struct {
		text        string
		offset      int
		start, end  int
		ok          bool
		description string
	}{
		{"foo bar.baz", 5, 4, 7, true, "word"},
		{"foo bar.baz", 3, 3, 4, true, "space"},
		{"foo bar.baz", 7, 7, 8, true, "punctuation"},
		{"中文 test", 0, 0, 3, true, "CJK is one character"},
		{"a__b", 1, 0, 4, true, "underscore joins"},
		{"", 0, 0, 0, false, "empty text"},
		{"abc", 3, 0, 0, false, "past the end"},
	}
	for _, c := range cases {
		start, end, ok := wordRangeAtText(c.text, c.offset)
		if start != c.start || end != c.end || ok != c.ok {
			t.Fatalf("%s: wordRangeAtText(%q, %d) = %d..%d/%v, want %d..%d/%v",
				c.description, c.text, c.offset, start, end, ok, c.start, c.end, c.ok)
		}
	}
}

// TestWordNavigation checks Ctrl+Left/Right movement uses Unicode word
// boundaries, so punctuation is its own stop instead of blocking movement.
func TestWordNavigation(t *testing.T) {
	const text = "foo.bar baz"
	left := []struct {
		from, want int
	}{
		{10, 8},
		{8, 0},
		{4, 3},
		{3, 0},
		{0, 0},
	}
	for _, c := range left {
		if got := wordLeft(text, c.from); got != c.want {
			t.Fatalf("wordLeft(%q, %d) = %d, want %d", text, c.from, got, c.want)
		}
	}
	right := []struct {
		from, want int
	}{
		{0, 7},
		{3, 4},
		{4, 7},
		{7, 11},
		{8, 11},
		{11, 11},
	}
	for _, c := range right {
		if got := wordRight(text, c.from); got != c.want {
			t.Fatalf("wordRight(%q, %d) = %d, want %d", text, c.from, got, c.want)
		}
	}
}

// TestEditorDoubleClickDrag checks that a double click selects the whole word
// and that dragging back over it keeps the word selected.
func TestEditorDoubleClickDrag(t *testing.T) {
	e := NewEditor("plain", "hello world")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	p := clickPosFor(win, e, 0, 2)
	win.HandleInput(platform.MouseMoveEvent{Position: p})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: p, ClickCount: 2})
	if got, _ := e.Selection(); got != "hello" {
		t.Fatalf("double-click selection = %q, want hello", got)
	}

	// Dragging within the selected word cannot shrink the selection below it.
	inside := clickPosFor(win, e, 0, 3)
	btn := platform.ButtonLeft
	win.HandleInput(platform.MouseMoveEvent{Position: inside, PressedButton: &btn})
	if got, _ := e.Selection(); got != "hello" {
		t.Fatalf("drag inside word = %q, want hello", got)
	}

	// Dragging past the word extends from the word end normally.
	win.HandleInput(platform.MouseMoveEvent{Position: clickPosFor(win, e, 0, 9), PressedButton: &btn})
	if got, _ := e.Selection(); got != "hello wor" {
		t.Fatalf("drag past word = %q, want %q", got, "hello wor")
	}
	win.HandleInput(platform.MouseUpEvent{Button: btn, Position: clickPosFor(win, e, 0, 9), ClickCount: 1})

	// After the button is released the word latch is gone.
	pressAt(win, clickPosFor(win, e, 0, 1), keymap.Modifiers{})
	if got, ok := e.Selection(); ok {
		t.Fatalf("plain press after drag left selection %q", got)
	}
}

// TestEditorIMEComposition checks the installed platform input handler drives
// IME preedit through UTF-16 ranges, commits on UnmarkText as one undo step,
// and cancels an empty preedit without leaving an undo entry.
func TestEditorIMEComposition(t *testing.T) {
	e := NewEditor("plain", "A😀Z")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()

	pw := win.PlatformWindow()
	h := pw.TakeInputHandler()
	if h == nil {
		t.Fatal("editor did not install an IME input handler")
	}
	if !h.AcceptsTextInput() {
		t.Fatal("editor handler does not accept text input")
	}
	if got := h.TextLength(); got != 4 {
		t.Fatalf("TextLength = %d, want 4 UTF-16 units", got)
	}

	// Caret after A and the astral emoji: byte 5, UTF-16 3.
	e.SetCursorPosition(0, 2)
	if s, en, rev, ok := h.SelectedTextRange(false); !ok || s != 3 || en != 3 || rev {
		t.Fatalf("selection = %d..%d rev=%v ok=%v, want 3..3", s, en, rev, ok)
	}

	// Replace the emoji (UTF-16 1..3, UTF-8 1..5) with a preedit and mark a
	// clause inside it. The converted clause becomes the selection.
	h.ReplaceAndMarkTextInRange(1, 3, "a😀dY😀", 1, 3)
	if got := e.Text(); got != "Aa😀dY😀Z" {
		t.Fatalf("value after mark = %q, want Aa😀dY😀Z", got)
	}
	if s, en, ok := h.MarkedTextRange(); !ok || s != 1 || en != 8 {
		t.Fatalf("marked range = %d..%d ok=%v, want 1..8", s, en, ok)
	}
	if got, _ := e.Selection(); got != "😀" {
		t.Fatalf("preedit clause = %q, want 😀", got)
	}
	if got, ok := h.TextForRange(2, 4); !ok || got != "😀" {
		t.Fatalf("TextForRange(2,4) = %q/%v", got, ok)
	}

	// An explicit range replaces the whole preedit even while a clause is
	// selected, and keeps the composition marked.
	h.ReplaceAndMarkTextInRange(1, 8, "xy", 2, 2)
	if got := e.Text(); got != "AxyZ" {
		t.Fatalf("value after second preedit = %q, want AxyZ", got)
	}
	if s, en, ok := h.MarkedTextRange(); !ok || s != 1 || en != 3 {
		t.Fatalf("marked range = %d..%d ok=%v, want 1..3", s, en, ok)
	}
	if s, en, rev, ok := h.SelectedTextRange(false); !ok || s != 3 || en != 3 || rev {
		t.Fatalf("selection = %d..%d rev=%v ok=%v, want 3..3", s, en, rev, ok)
	}

	// Committing with UnmarkText keeps the preedit and records one undo step.
	h.UnmarkText()
	if _, _, ok := h.MarkedTextRange(); ok {
		t.Fatal("marked range survived UnmarkText")
	}
	if got := e.Text(); got != "AxyZ" {
		t.Fatalf("committed value = %q, want AxyZ", got)
	}
	if len(e.undo) != 1 {
		t.Fatalf("undo entries after commit = %d, want 1", len(e.undo))
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "z", KeyChar: "z"}})
	win.Draw()
	h = win.PlatformWindow().TakeInputHandler()
	if got := e.Text(); got != "AxyzZ" {
		t.Fatalf("typed value = %q, want AxyzZ", got)
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "z", KeyChar: "z", Modifiers: keymap.Modifiers{Control: true}}})
	win.Draw()
	if got := e.Text(); got != "AxyZ" {
		t.Fatalf("after undo = %q, want AxyZ", got)
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "z", KeyChar: "z", Modifiers: keymap.Modifiers{Control: true}}})
	win.Draw()
	if got := e.Text(); got != "A😀Z" {
		t.Fatalf("after second undo = %q, want A😀Z", got)
	}
}

// TestEditorIMECancel checks that an empty preedit cancels the composition,
// removes the preedit text, and leaves no undo entry behind.
func TestEditorIMECancel(t *testing.T) {
	e := NewEditor("plain", "Ad")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return e })
	win.Focus(e.FocusHandle())
	win.Draw()
	h := win.PlatformWindow().TakeInputHandler()
	if h == nil {
		t.Fatal("editor did not install an IME input handler")
	}
	e.SetCursorPosition(0, 2)
	h.ReplaceAndMarkTextInRange(-1, -1, "ni", 2, 2)
	if got := e.Text(); got != "Adni" {
		t.Fatalf("preedit value = %q, want Adni", got)
	}
	h.ReplaceAndMarkTextInRange(-1, -1, "", -1, -1)
	if got := e.Text(); got != "Ad" {
		t.Fatalf("cancelled value = %q, want Ad", got)
	}
	if len(e.undo) != 0 {
		t.Fatalf("cancel left %d undo entries", len(e.undo))
	}
	if _, _, ok := h.MarkedTextRange(); ok {
		t.Fatal("cancel left a marked range")
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "x", KeyChar: "x"}})
	win.Draw()
	if got := e.Text(); got != "Adx" {
		t.Fatalf("value after typing = %q, want Adx", got)
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "z", KeyChar: "z", Modifiers: keymap.Modifiers{Control: true}}})
	win.Draw()
	if got := e.Text(); got != "Ad" {
		t.Fatalf("undo after cancel = %q, want Ad", got)
	}
}

// TestSearchDoesNotMoveCaret checks that querying and navigating matches only
// highlights and scrolls, leaving the caret and selection untouched.
func TestSearchDoesNotMoveCaret(t *testing.T) {
	e := NewEditor("go", "foo Foo foo")
	e.Select(0, 0)
	if n := e.Search("foo", true); n != 3 {
		t.Fatalf("matches = %d, want 3", n)
	}
	if e.caret != 0 || e.anchor != 0 {
		t.Fatalf("search moved the caret to %d/%d", e.caret, e.anchor)
	}
	e.SearchNext()
	e.SearchNext()
	if cur, total := e.SearchStatus(); cur != 3 || total != 3 {
		t.Fatalf("status = %d/%d, want 3/3", cur, total)
	}
	if e.caret != 0 || e.anchor != 0 {
		t.Fatalf("navigation moved the caret to %d/%d", e.caret, e.anchor)
	}
	e.SearchNext()
	if cur, _ := e.SearchStatus(); cur != 1 {
		t.Fatalf("wrapped status = %d, want 1", cur)
	}
	e.SearchPrevious()
	if cur, _ := e.SearchStatus(); cur != 3 {
		t.Fatalf("backward wrap status = %d, want 3", cur)
	}

	// An anchor past the last match keeps the last occurrence.
	e.SetCursorPosition(0, 11)
	e.Search("foo", true)
	if cur, _ := e.SearchStatus(); cur != 3 {
		t.Fatalf("anchored status = %d, want 3", cur)
	}
}

// TestMultiCursorIndent checks that block indent and outdent apply to every
// cursor's line and remap all carets.
func TestMultiCursorIndent(t *testing.T) {
	e := NewEditor("go", "a\nb\nc")
	e.caret, e.anchor = 0, 0
	e.extraSel = []editorSelection{{caret: 2, anchor: 2, preferredCol: -1}}
	e.indentLines(false)
	if got := e.Text(); got != "    a\n    b\nc" {
		t.Fatalf("after indent = %q", got)
	}
	if e.caret != 4 || e.extraSel[0].caret != 10 {
		t.Fatalf("carets after indent = %d,%d want 4,10", e.caret, e.extraSel[0].caret)
	}
	e.indentLines(true)
	if got := e.Text(); got != "a\nb\nc" {
		t.Fatalf("after outdent = %q", got)
	}
	if e.caret != 0 || e.extraSel[0].caret != 2 {
		t.Fatalf("carets after outdent = %d,%d want 0,2", e.caret, e.extraSel[0].caret)
	}
}
