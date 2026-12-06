package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// TestVisualProbe writes screenshots for manual comparison during development.
func TestVisualProbe(t *testing.T) {
	dir := os.Getenv("EDITOR_SHOTS")
	if dir == "" {
		t.Skip("set EDITOR_SHOTS to a directory")
	}
	e := newExample()
	win, hp := openEditorExample(t, e)

	save := func(name string) {
		win.Draw()
		png, err := hp.LastWindow().PNG()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), png, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	save("01-default.png")

	e.openFile("fixtures/main.go")
	save("02-main-go.png")

	e.openFile("fixtures/app.js")
	save("03-app-js.png")

	e.openFile("fixtures/config.json")
	save("04-config-json.png")

	e.openFile("fixtures/README.md")
	save("05-readme.png")

	// Completion menu with its documentation card.
	e.editor.SetValue("")
	e.editor.SetCursorPosition(0, 0)
	win.Focus(e.editor.FocusHandle())
	win.Draw()
	typeKey(win, "c", "c")
	typeKey(win, "o", "o")
	save("05b-completions.png")
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "escape"}})
	win.Draw()

	// Hover docs: park the pointer over the "const" keyword on line 6 and
	// wait out the 150 ms popover delay.
	e.openFile("fixtures/test.rs")
	win.Draw()
	ebHover := win.ElementBounds(e.editor)
	hoverPos := geometry.PointPixels(ebHover.Origin.X.AsF32()+48+8+6*8+4, ebHover.Origin.Y.AsF32()+6+6*20+10)
	win.HandleInput(platform.MouseMoveEvent{Position: hoverPos})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: hoverPos})
	time.Sleep(200 * time.Millisecond)
	save("05c-hover.png")

	// Soft wrap on.
	e.openFile("fixtures/test.rs")
	e.softWrap = true
	e.editor.SoftWrap(true)
	save("06-soft-wrap.png")

	// Whitespace markers and read-only off.
	e.softWrap = false
	e.editor.SoftWrap(false)
	e.showWhitespaces = true
	e.editor.ShowWhitespaces(true)
	e.folding = false
	e.editor.Folding(false)
	save("07-whitespace.png")

	// A selection and the code actions menu.
	e.folding = true
	e.editor.Folding(true)
	e.showWhitespaces = false
	e.editor.ShowWhitespaces(false)
	text := e.editor.Text()
	if at := strings.Index(text, "/// HelloWorld struct"); at >= 0 {
		e.editor.Select(at, at+len("/// HelloWorld struct"))
	}
	save("08-selection.png")

	// Right-click context menu.
	eb := win.ElementBounds(e.editor)
	pos := geometry.PointPixels(eb.Origin.X.AsF32()+220, eb.Origin.Y.AsF32()+6+17*20+10)
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonRight, Position: pos, ClickCount: 1})
	save("09-context.png")
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "escape"}})
	win.Draw()

	// Code-action menu for the selected line.
	text = e.editor.Text()
	if at := strings.Index(text, "HelloWorld struct"); at >= 0 {
		e.editor.Select(at, at+len("HelloWorld struct"))
	}
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: ".", Modifiers: keymap.Modifiers{Control: true}}})
	save("10-actions.png")
	win.HandleInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "escape"}})
	win.Draw()

	// Search and replace panel.
	e.openSearch(false, win)
	e.search.SetText("HelloWorld")
	e.editor.Search("HelloWorld", true)
	save("11-search.png")
	e.openSearch(true, win)
	e.replace.SetText("Greeting")
	save("12-replace.png")
	e.closeSearch(win)
	save("13-closed.png")

	// Multiple cursors added with Ctrl+Alt+Down.
	e.editor.SetValue("alpha\nbravo\ncharlie\ndelta")
	e.editor.SetCursorPosition(0, 2)
	win.Focus(e.editor.FocusHandle())
	win.Draw()
	down := platform.KeyDownEvent{Keystroke: keymap.Keystroke{
		Key: "down", Modifiers: keymap.Modifiers{Control: true, Alt: true},
	}}
	win.HandleInput(down)
	win.HandleInput(down)
	save("14-multicursor.png")

	// Wide characters: select the CJK text, then park the caret after the
	// emoji on the same line.
	e.openFile("fixtures/test.rs")
	text = e.editor.Text()
	if at := strings.Index(text, "中文"); at >= 0 {
		e.editor.Select(at, at+len("中文"))
	}
	save("15-cjk-selection.png")
	e.editor.SetCursorPosition(9, 20)
	save("15b-cjk-caret.png")

	// Columnar (Alt+drag) selection across three rows.
	e.editor.SetValue("alpha\nbravo\ncharlie\ndelta")
	e.editor.SetCursorPosition(0, 0)
	win.Focus(e.editor.FocusHandle())
	win.Draw()
	eb2 := win.ElementBounds(e.editor)
	left := platform.ButtonLeft
	mods := keymap.Modifiers{Alt: true, Shift: true}
	p1 := geometry.PointPixels(eb2.Origin.X.AsF32()+60, eb2.Origin.Y.AsF32()+16)
	p2 := geometry.PointPixels(eb2.Origin.X.AsF32()+83, eb2.Origin.Y.AsF32()+56)
	win.HandleInput(platform.MouseDownEvent{Button: left, Position: p1, Modifiers: mods, ClickCount: 1})
	win.HandleInput(platform.MouseMoveEvent{Position: p2, PressedButton: &left, Modifiers: mods})
	win.HandleInput(platform.MouseUpEvent{Button: left, Position: p2, Modifiers: mods, ClickCount: 1})
	if _, ok := e.editor.Selection(); !ok {
		t.Fatal("block selection missing")
	}
	save("16-block.png")

	// Collapsed block: the hidden lines are replaced by a gray ellipsis pill
	// at the end of the opening line.
	e.openFile("fixtures/test.rs")
	e.editor.SetFolded(17, true)
	save("16b-folded.png")
	e.editor.UnfoldAll()

	// Diagnostic popover: hover the misspelled word "teh" and show its card.
	e.editor.SetValue("let teh = 1;\n")
	e.lint()
	win.Focus(e.editor.FocusHandle())
	win.Draw()
	ebDiag := win.ElementBounds(e.editor)
	diagPos := geometry.PointPixels(ebDiag.Origin.X.AsF32()+48+4+5*8, ebDiag.Origin.Y.AsF32()+16)
	win.HandleInput(platform.MouseMoveEvent{Position: diagPos})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: diagPos})
	win.Draw()
	save("17-diagnostic.png")

	// Go-to-line dialog in its alert layout. Move the pointer off the
	// misspelled word first so the diagnostic card has closed.
	clear := geometry.PointPixels(340, 36)
	win.HandleInput(platform.MouseMoveEvent{Position: clear})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: clear})
	win.Draw()
	e.openGoTo(win)
	save("18-goto.png")
	e.dialog.SetOpen(false)
	win.Focus(e.editor.FocusHandle())
	win.Draw()

	// Line numbers off: the gutter collapses and leaves only fold chevrons.
	e.openFile("fixtures/test.rs")
	e.lineNumber = false
	e.editor.LineNumbers(false)
	save("19-line-numbers-off.png")
	// With folding also off there is no gutter at all and the text starts at
	// the editor's left edge.
	e.folding = false
	e.editor.Folding(false)
	save("19b-no-gutter.png")
	e.folding = true
	e.editor.Folding(true)
	e.lineNumber = true
	e.editor.LineNumbers(true)

	// Horizontal scroll: a long line pushes the scroll extent past the
	// viewport and Shift+wheel pans it.
	e.editor.SetValue(strings.Repeat("// a very long line that cannot fit horizontally in this window ", 4))
	win.Draw()
	save("20a-horizontal-before.png")
	ebScroll := win.ElementBounds(e.editor)
	scrollPos := geometry.PointPixels(ebScroll.Origin.X.AsF32()+200, ebScroll.Origin.Y.AsF32()+100)
	win.HandleInput(platform.ScrollEvent{
		Position:  scrollPos,
		Delta:     platform.ScrollDeltaPixels(geometry.Px(0), geometry.Px(-120)),
		Modifiers: keymap.Modifiers{Shift: true},
	})
	save("20-horizontal-scroll.png")

	// Caret at the end of the long line: the viewport pans to follow it.
	e.editor.SetCursorPosition(0, len(e.editor.Text()))
	save("20b-caret-end.png")

	// Folder row click: clicking the "src" label (not the chevron) expands it.
	e.editor.SetValue("let x = 1;\n")
	win.Draw()
	tb := win.ElementBounds(e.tree)
	clickAt(win, tb.Origin.X.AsF32()+80, tb.Origin.Y.AsF32()+12)
	save("22-folder-expanded.png")

	// Narrow window: the icon-only status bar must stay compact and its
	// buttons must not overlap.
	e.editor.SetValue("let x = 1;\n")
	if pw, ok := win.PlatformWindow().(interface {
		Resize(geometry.Size[geometry.Pixels])
	}); ok {
		pw.Resize(geometry.SizePixels(560, 750))
	}
	save("21-narrow.png")
}
