package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

type editorTestView struct{}

// openEditorExample renders the example on a headless window.
func openEditorExample(t *testing.T, e *example) (*core.Window, *headless.Platform) {
	t.Helper()
	hp := headless.New(geometry.SizePixels(1200, 750))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[editorTestView](appl,
		platform.WindowOptions{Title: "editor-example"},
		func(*core.Window, *app.Context[editorTestView]) editorTestView {
			return editorTestView{}
		})
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *core.Window, _ *app.App) core.Element {
		return e.render(w)
	})
	handle.Window.Draw()
	return handle.Window, hp
}

func clickAt(win *core.Window, x, y float32) {
	pos := geometry.PointPixels(x, y)
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

func typeKey(win *core.Window, key, char string) {
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: key, KeyChar: char}})
}

func ctrlKey(win *core.Window, key string) {
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: key, Modifiers: keymap.Modifiers{Control: true},
	}})
}

// TestEditorFileTreeSwitchesDocument guards the file-tree wiring: clicking a
// file row loads it, updates the language and moves the selection highlight.
func TestEditorFileTreeSwitchesDocument(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	if e.language != "rust" || e.fileName != "test.rs" {
		t.Fatalf("default document = %q/%q, want rust/test.rs", e.language, e.fileName)
	}
	if e.tree.Selected() != "" {
		t.Fatalf("selected tree node = %q, want no initial selection", e.tree.Selected())
	}

	b := win.ElementBounds(e.tree)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("tree has no bounds")
	}
	// Root rows: src, Cargo.toml, README.md, app.js, completion_items.json,
	// config.json, main.go, script.py, test.rs.
	clickAt(win, b.Origin.X.AsF32()+80, b.Origin.Y.AsF32()+6*24+12)
	win.Draw()

	if e.fileName != "main.go" || e.language != "go" {
		t.Fatalf("after click = %q/%q, want main.go/go", e.fileName, e.language)
	}
	if !strings.Contains(e.editor.Text(), "func Greeting") {
		t.Fatal("main.go content not loaded")
	}
	if e.tree.Selected() != "fixtures/main.go" {
		t.Fatalf("selected node = %q, want fixtures/main.go", e.tree.Selected())
	}

	// Folder rows must not replace the open document.
	clickAt(win, b.Origin.X.AsF32()+80, b.Origin.Y.AsF32()+12)
	win.Draw()
	if e.fileName != "main.go" {
		t.Fatalf("folder click changed document to %q", e.fileName)
	}
}

// TestEditorGutterFoldTogglesBlock clicks the gutter chevron on the
// HelloWorld struct and checks that a collapsed block can be expanded again.
func TestEditorGutterFoldTogglesBlock(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	b := win.ElementBounds(e.editor)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("editor has no bounds")
	}
	// The HelloWorld struct opens on buffer line 17 and its chevron sits in
	// the gutter, 2px from the editor's left edge.
	x := b.Origin.X.AsF32() + 8
	y := b.Origin.Y.AsF32() + 6 + 17*20 + 10

	clickAt(win, x, y)
	win.Draw()
	if !e.editor.Folded(17) {
		t.Fatal("gutter chevron did not collapse the block")
	}

	// Both the opening and closing line of a folded block stay visible, so
	// the same chevron is still there to expand it again.
	clickAt(win, x, y)
	win.Draw()
	if e.editor.Folded(17) {
		t.Fatal("gutter chevron did not expand the collapsed block")
	}
}

// TestEditorLineNumberToggleButton clicks the status-bar "Line Number"
// toggle and checks that it flips the example state (and therefore the
// editor gutter) in both directions.
func TestEditorLineNumberToggleButton(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	if !e.lineNumber {
		t.Fatal("line numbers should start on")
	}
	// The button is the first (icon-only) item in the status bar below the
	// editor pane: just right of the editor's left edge, under its bottom.
	b := win.ElementBounds(e.editor)
	x := b.Origin.X.AsF32() + 20
	y := b.Origin.Y.AsF32() + b.Size.Height.AsF32() + 14

	clickAt(win, x, y)
	win.Draw()
	if e.lineNumber {
		t.Fatal("clicking the Line Number button did not turn line numbers off")
	}

	clickAt(win, x, y)
	win.Draw()
	if !e.lineNumber {
		t.Fatal("clicking the Line Number button again did not turn line numbers back on")
	}
}

// TestEditorFolderExpandsAndOpensNestedFile expands src and opens lib.rs.
func TestEditorFolderExpandsAndOpensNestedFile(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	b := win.ElementBounds(e.tree)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("tree has no bounds")
	}
	// The src chevron sits at the left edge of the first row.
	clickAt(win, b.Origin.X.AsF32()+16, b.Origin.Y.AsF32()+12)
	win.Draw()

	// The nested lib.rs row is the second row once src is expanded.
	clickAt(win, b.Origin.X.AsF32()+120, b.Origin.Y.AsF32()+12+24)
	win.Draw()
	if e.fileName != "lib.rs" || e.language != "rust" {
		t.Fatalf("nested file = %q/%q, want lib.rs/rust", e.fileName, e.language)
	}
	if !strings.Contains(e.editor.Text(), "pub fn add") {
		t.Fatal("lib.rs content not loaded")
	}
}

// TestEditorFolderRowClickToggles checks the folder UX: clicking anywhere
// on a folder row (its label, not only the small chevron) expands it, and
// clicking again collapses it — without replacing the open document.
func TestEditorFolderRowClickToggles(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	b := win.ElementBounds(e.tree)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatal("tree has no bounds")
	}
	const rowH = 24
	folderLabel := func() {
		// Label area of the first row ("src"), well right of the chevron.
		clickAt(win, b.Origin.X.AsF32()+80, b.Origin.Y.AsF32()+12)
		win.Draw()
	}
	secondRow := func() {
		clickAt(win, b.Origin.X.AsF32()+120, b.Origin.Y.AsF32()+12+rowH)
		win.Draw()
	}

	// Expand via the label: the second row becomes lib.rs.
	folderLabel()
	if e.fileName != "test.rs" {
		t.Fatalf("folder click replaced the document with %q", e.fileName)
	}
	secondRow()
	if e.fileName != "lib.rs" {
		t.Fatalf("after folder label click, second row opened %q, want lib.rs (folder expanded)", e.fileName)
	}

	// Collapse via the label again: the second row is Cargo.toml again.
	folderLabel()
	secondRow()
	if e.fileName != "Cargo.toml" {
		t.Fatalf("after second folder label click, second row opened %q, want Cargo.toml (folder collapsed)", e.fileName)
	}
}

// TestEditorTypingUndoAndClipboard exercises editing, undo/redo and the
// platform clipboard through keyboard input.
func TestEditorTypingUndoAndClipboard(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	e.editor.SetValue("")
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	typeKey(win, "a", "a")
	typeKey(win, "b", "b")
	win.Draw()
	if got := e.editor.Text(); got != "ab" {
		t.Fatalf("typed text = %q, want ab", got)
	}

	ctrlKey(win, "z")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after undo = %q, want empty (typing coalesces)", got)
	}
	ctrlKey(win, "z")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after second undo = %q, want empty", got)
	}
	ctrlKey(win, "y")
	ctrlKey(win, "y")
	win.Draw()
	if got := e.editor.Text(); got != "ab" {
		t.Fatalf("after redo = %q, want ab", got)
	}

	// Select all, copy, clear, then paste.
	ctrlKey(win, "a")
	ctrlKey(win, "c")
	typeKey(win, "backspace", "")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after backspace = %q, want empty", got)
	}
	ctrlKey(win, "v")
	win.Draw()
	if got := e.editor.Text(); got != "ab" {
		t.Fatalf("after paste = %q, want ab", got)
	}

	// Consecutive backspaces coalesce into one undo step.
	e.editor.SetCursorPosition(0, 2)
	win.Draw()
	typeKey(win, "backspace", "")
	typeKey(win, "backspace", "")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after backspaces = %q, want empty", got)
	}
	ctrlKey(win, "z")
	win.Draw()
	if got := e.editor.Text(); got != "ab" {
		t.Fatalf("backspace undo = %q, want ab", got)
	}

	// Consecutive forward deletes coalesce too.
	e.editor.SetCursorPosition(0, 0)
	win.Draw()
	typeKey(win, "delete", "")
	typeKey(win, "delete", "")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after deletes = %q, want empty", got)
	}
	ctrlKey(win, "z")
	win.Draw()
	if got := e.editor.Text(); got != "ab" {
		t.Fatalf("delete undo = %q, want ab", got)
	}
}

// TestEditorCompletionAndInlineSuggestion checks the completion menu accepts
// an entry and that Tab expands ghost text.
func TestEditorCompletionAndInlineSuggestion(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	e.editor.SetValue("")
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	typeKey(win, "s", "s")
	typeKey(win, "t", "t")
	typeKey(win, "r", "r")
	typeKey(win, "enter", "\n")
	win.Draw()
	if got := e.editor.Text(); got != "struct" {
		t.Fatalf("completion result = %q, want struct", got)
	}

	// A fresh function header offers ghost text that Tab accepts.
	e.editor.SetValue("")
	win.Focus(e.editor.FocusHandle())
	win.Draw()
	for _, ch := range "fn demo" {
		typeKey(win, string(ch), string(ch))
	}
	win.Draw()
	typeKey(win, "tab", "\t")
	win.Draw()
	if got := e.editor.Text(); !strings.Contains(got, "fn demo() {") {
		t.Fatalf("inline completion result = %q", got)
	}
}

// TestEditorGoToLine checks the go-to dialog applies a line:column query.
func TestEditorGoToLine(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.openGoTo(win)
	if !e.dialog.IsOpen() {
		t.Fatal("go-to dialog did not open")
	}
	e.goTo.SetText("6:3")
	e.confirmGoTo(win)
	if e.dialog.IsOpen() {
		t.Fatal("go-to dialog did not close")
	}
	line, col, _ := e.editor.CursorPosition()
	if line != 6 || col != 3 {
		t.Fatalf("cursor = %d:%d, want 6:3", line, col)
	}
}

// TestEditorSearchAndReplace opens the search panel with Ctrl+F, navigates
// matches and replaces them through the panel state.
func TestEditorSearchAndReplace(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetCursorPosition(0, 0)
	win.Draw()

	ctrlKey(win, "f")
	win.Draw()
	if !e.searchOpen {
		t.Fatal("Ctrl+F did not open the search panel")
	}
	e.search.SetText("HelloWorld")
	e.editor.Search("HelloWorld", true)
	if _, total := e.editor.SearchStatus(); total != 77 {
		t.Fatalf("search matches = %d, want 77", total)
	}
	e.editor.SearchNext()
	if _, total := e.editor.SearchStatus(); total != 77 {
		t.Fatalf("matches after next = %d, want 77", total)
	}
	e.openSearch(true, win)
	e.replace.SetText("Greeting")
	if n := e.editor.ReplaceAllSearch("Greeting", win); n != 77 {
		t.Fatalf("replaced = %d, want 77", n)
	}
	if strings.Contains(e.editor.Text(), "HelloWorld") {
		t.Fatal("replace all left HelloWorld behind")
	}
	if !strings.Contains(e.editor.Text(), "Greeting") {
		t.Fatal("replace all did not insert the replacement")
	}
	e.closeSearch(win)
	if e.searchOpen {
		t.Fatal("closeSearch left the panel open")
	}
}

// TestEditorAutoClosePairs covers the automatic bracket insertion, skipping
// over an existing closer, pair deletion and the Enter split.
func TestEditorAutoClosePairs(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("")
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	typeKey(win, "(", "(")
	typeKey(win, "x", "x")
	win.Draw()
	if got := e.editor.Text(); got != "(x)" {
		t.Fatalf("after typing (x = %q, want (x)", got)
	}

	// Typing the closer moves over the generated one instead of duplicating.
	typeKey(win, ")", ")")
	typeKey(win, "y", "y")
	win.Draw()
	if got := e.editor.Text(); got != "(x)y" {
		t.Fatalf("after skipping closer = %q, want (x)y", got)
	}

	// Backspace between the halves removes the whole pair.
	e.editor.SetValue("")
	e.editor.SetCursorPosition(0, 0)
	typeKey(win, "[", "[")
	win.Draw()
	if got := e.editor.Text(); got != "[]" {
		t.Fatalf("after typing [ = %q, want []", got)
	}
	typeKey(win, "backspace", "")
	win.Draw()
	if got := e.editor.Text(); got != "" {
		t.Fatalf("after pair backspace = %q, want empty", got)
	}

	// Enter between braces keeps the closing brace on its own indented line.
	e.editor.SetValue("")
	e.editor.SetCursorPosition(0, 0)
	typeKey(win, "{", "{")
	typeKey(win, "enter", "")
	win.Draw()
	if got := e.editor.Text(); got != "{\n    \n}" {
		t.Fatalf("after Enter between braces = %q", got)
	}
}

// TestEditorOpenPath loads a file from disk and applies the extension's
// language, matching the Ctrl+O flow without the native dialog.
func TestEditorOpenPath(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	path := filepath.Join(t.TempDir(), "sample.go")
	if err := os.WriteFile(path, []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !e.openPath(path) {
		t.Fatal("openPath failed")
	}
	if e.language != "go" || e.fileName != "sample.go" {
		t.Fatalf("after openPath = %q/%q, want go/sample.go", e.language, e.fileName)
	}
	if got := e.editor.Text(); got != "package sample\n" {
		t.Fatalf("file contents = %q", got)
	}
	// The headless platform has no native dialog; the handler must no-op.
	e.openOpenDialog(win)
}

// TestEditorContextMenuKeyboard selects all through the right-click menu.
func TestEditorContextMenuKeyboard(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("one two")
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	b := win.ElementBounds(e.editor)
	pos := geometry.PointPixels(b.Origin.X.AsF32()+220, b.Origin.Y.AsF32()+8)
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
	// Up from the first item wraps to the last enabled one: Select All.
	typeKey(win, "up", "")
	typeKey(win, "enter", "")
	win.Draw()
	if sel, ok := e.editor.Selection(); !ok || sel != "one two" {
		t.Fatalf("select all via context menu = %q/%v", sel, ok)
	}
}

// TestEditorVerticalPreferredColumn keeps the goal column across a short line.
// TestEditorMultiCursorCut deletes every selection with Ctrl+X and reports
// the joined clipboard text rather than only the primary selection.
func TestEditorMultiCursorCut(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("abc\ndef")
	e.editor.SetCursorPosition(0, 1)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	down := platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "down", Modifiers: keymap.Modifiers{Control: true, Alt: true},
	}}
	win.HandleInput(down)
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "right", Modifiers: keymap.Modifiers{Shift: true},
	}})
	win.Draw()
	ctrlKey(win, "x")
	win.Draw()
	if got := e.editor.Text(); got != "ac\ndf" {
		t.Fatalf("multi-cursor cut = %q, want %q", got, "ac\ndf")
	}
}

func TestEditorVerticalPreferredColumn(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("abcdef\nx\nabcdef")
	e.editor.SetCursorPosition(0, 6)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	typeKey(win, "down", "")
	win.Draw()
	if _, col, _ := e.editor.CursorPosition(); col != 2 {
		t.Fatalf("column on the short line = %d, want 2", col)
	}
	typeKey(win, "down", "")
	win.Draw()
	if _, col, _ := e.editor.CursorPosition(); col != 7 {
		t.Fatalf("column after the second move = %d, want 7", col)
	}
}

// TestEditorMultiCursor adds cursors with Ctrl+Alt+Up/Down and edits all of
// them at once.
func TestEditorMultiCursor(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("aaa\nbbb\nccc")
	e.editor.SetCursorPosition(0, 1)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	down := platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "down", Modifiers: keymap.Modifiers{Control: true, Alt: true},
	}}
	win.HandleInput(down)
	win.HandleInput(down)
	win.Draw()
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "X", KeyChar: "X"}})
	win.Draw()

	if got := e.editor.Text(); got != "aXaa\nbXbb\ncXcc" {
		t.Fatalf("multi-cursor typing = %q", got)
	}

	typeKey(win, "escape", "")
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "Y", KeyChar: "Y"}})
	win.Draw()
	if got := e.editor.Text(); got != "aXYaa\nbXbb\ncXcc" {
		t.Fatalf("typing after escape = %q", got)
	}
}

// TestEditorMouseCaretAndSelection clicks and drags in the code surface.
func TestEditorMouseCaretAndSelection(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	b := win.ElementBounds(e.editor)
	// The sixth rendered line starts at the top padding plus five rows.
	y := b.Origin.Y.AsF32() + 6 + 5*20 + 10
	x := b.Origin.X.AsF32() + 110
	clickAt(win, x, y)
	win.Draw()
	line, _, _ := e.editor.CursorPosition()
	if line != 6 {
		t.Fatalf("clicked line = %d, want 6", line)
	}

	pos := geometry.PointPixels(x, y)
	left := platform.ButtonLeft
	win.HandleInput(platform.MouseDownEvent{Button: left, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseMoveEvent{
		Position:      geometry.PointPixels(x+120, y+40),
		PressedButton: &left,
	})
	win.HandleInput(platform.MouseUpEvent{Button: left, Position: geometry.PointPixels(x+120, y+40), ClickCount: 1})
	win.Draw()
	if _, ok := e.editor.Selection(); !ok {
		t.Fatal("drag did not create a selection")
	}
}

// TestEditorPasteDistributesLines checks that a multi-line clipboard is
// distributed one line per cursor when the counts match, and repeated at every
// cursor otherwise.
func TestEditorPasteDistributesLines(t *testing.T) {
	e := newExample()
	win, hp := openEditorExample(t, e)
	e.editor.SetValue("aaa\nbbb\nccc")
	e.editor.SetCursorPosition(0, 1)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	down := platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "down", Modifiers: keymap.Modifiers{Control: true, Alt: true},
	}}
	win.HandleInput(down)
	win.HandleInput(down)
	hp.LastWindow().WriteClipboard(platform.ClipboardItem{Text: "1\n2\n3"})
	ctrlKey(win, "v")
	win.Draw()
	if got := e.editor.Text(); got != "a1aa\nb2bb\nc3cc" {
		t.Fatalf("distributed paste = %q, want %q", got, "a1aa\nb2bb\nc3cc")
	}

	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "escape"}})
	e.editor.SetValue("aaa\nbbb\nccc")
	e.editor.SetCursorPosition(0, 1)
	win.Draw()
	win.HandleInput(down)
	win.HandleInput(down)
	hp.LastWindow().WriteClipboard(platform.ClipboardItem{Text: "x"})
	ctrlKey(win, "v")
	win.Draw()
	if got := e.editor.Text(); got != "axaa\nbxbb\ncxcc" {
		t.Fatalf("repeated paste = %q, want %q", got, "axaa\nbxbb\ncxcc")
	}
}

// TestEditorBlockSelectionDrag builds a columnar selection with Alt+drag,
// copies it, and checks one clipboard line per touched row.
func TestEditorBlockSelectionDrag(t *testing.T) {
	e := newExample()
	win, hp := openEditorExample(t, e)
	e.editor.SetValue("alpha\nbravo\ncharlie\ndelta")
	e.editor.SetCursorPosition(0, 0)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	b := win.ElementBounds(e.editor)
	left := platform.ButtonLeft
	mods := keymap.Modifiers{Alt: true, Shift: true}
	x1 := b.Origin.X.AsF32() + 70
	x2 := b.Origin.X.AsF32() + 180
	y1 := b.Origin.Y.AsF32() + 16
	y2 := b.Origin.Y.AsF32() + 56
	win.HandleInput(platform.MouseDownEvent{Button: left, Position: geometry.PointPixels(x1, y1), Modifiers: mods, ClickCount: 1})
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(x2, y2), PressedButton: &left, Modifiers: mods})
	win.HandleInput(platform.MouseUpEvent{Button: left, Position: geometry.PointPixels(x2, y2), Modifiers: mods, ClickCount: 1})
	win.Draw()
	if sel, ok := e.editor.Selection(); !ok || sel == "" {
		t.Fatalf("block selection = %q/%v, want a non-empty range", sel, ok)
	}
	ctrlKey(win, "c")
	win.Draw()
	item, ok := hp.LastWindow().ReadClipboard()
	if !ok || item.Text == "" {
		t.Fatal("block copy wrote no clipboard text")
	}
	if item.Text != "pha\navo\narlie" {
		t.Fatalf("block copy = %q, want %q", item.Text, "pha\navo\narlie")
	}
}

// TestEditorAltClickAddsCursor checks that Alt+click adds a second caret
// without discarding the existing selection, and that typing edits both.
func TestEditorAltClickAddsCursor(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("alpha\nbravo")
	e.editor.Select(0, 5)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	b := win.ElementBounds(e.editor)
	left := platform.ButtonLeft
	pos := geometry.PointPixels(b.Origin.X.AsF32()+70, b.Origin.Y.AsF32()+36)
	win.HandleInput(platform.MouseDownEvent{Button: left, Position: pos, Modifiers: keymap.Modifiers{Alt: true}, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: left, Position: pos, Modifiers: keymap.Modifiers{Alt: true}, ClickCount: 1})
	win.Draw()
	typeKey(win, "X", "X")
	win.Draw()
	if got := e.editor.Text(); got != "X\nbrXavo" {
		t.Fatalf("alt-click typing = %q, want %q", got, "X\nbrXavo")
	}
}

// TestEditorCodeActions checks the two provider flavours: a spelling quick fix
// for a collapsed caret inside the word and case refactors for a selection.
func TestEditorCodeActions(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)

	e.editor.SetValue("let x = recieve;")
	e.editor.SetCursorPosition(0, 10)
	e.lint()
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	ctrlKey(win, ".")
	win.Draw()
	typeKey(win, "enter", "")
	win.Draw()
	if got := e.editor.Text(); got != "let x = receive;" {
		t.Fatalf("quick fix = %q, want %q", got, "let x = receive;")
	}

	// A collapsed caret away from any typo offers nothing.
	e.editor.SetValue("let x = 1;")
	e.editor.SetCursorPosition(0, 4)
	win.Draw()
	ctrlKey(win, ".")
	win.Draw()
	if got := e.editor.Text(); got != "let x = 1;" {
		t.Fatalf("collapsed caret changed text to %q", got)
	}

	// A selection exposes the text conversions.
	e.editor.SetValue("hello world")
	e.editor.Select(0, 5)
	win.Draw()
	ctrlKey(win, ".")
	win.Draw()
	typeKey(win, "enter", "")
	win.Draw()
	if got := e.editor.Text(); got != "HELLO world" {
		t.Fatalf("uppercase action = %q, want %q", got, "HELLO world")
	}
}

// TestEditorCompletionRepeatedPrefixQuirk locks the demo completion insert
// text to the original provider: it removes every occurrence of the typed
// query from the label and inserts the rest at the caret. Typing "r" and
// accepting "return" therefore yields "retun".
func TestEditorCompletionRepeatedPrefixQuirk(t *testing.T) {
	e := newExample()
	win, _ := openEditorExample(t, e)
	e.editor.SetValue("")
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	typeKey(win, "r", "r")
	win.Draw()
	typeKey(win, "down", "")
	typeKey(win, "enter", "")
	win.Draw()
	if got := e.editor.Text(); got != "retun" {
		t.Fatalf("repeated-prefix accept = %q, want retun", got)
	}
}
