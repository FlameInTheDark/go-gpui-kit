// Command large-text opens a two-thousand-line document in a text area,
// with a wrapping-width toggle and a go-to-line dialog.
package main

import (
	"fmt"
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

const lineCount = 2000

type example struct {
	editor    *component.TextArea
	lineInput *component.Input
	dialog    *component.Dialog
	wrap      bool
	peek      string
}

func sampleDocument() string {
	paragraph := "The quick brown fox jumps over the lazy dog. " +
		"Packed with enough content to make this document feel genuinely large, " +
		"the line still renders as ordinary prose in a soft-wrapped text area."
	var b strings.Builder
	for i := 1; i <= lineCount; i++ {
		fmt.Fprintf(&b, "%5d  %s\n", i, paragraph)
	}
	return b.String()
}

func main() {
	e := &example{wrap: true}
	e.editor = component.NewTextArea().
		Value(sampleDocument()).
		Placeholder("Enter your code here...").
		FillWidth()
	e.lineInput = component.NewInput().Placeholder("line or line:column").Width(240)
	e.dialog = component.NewDialog("Go to line").
		Content(e.lineInput).
		Footer(component.NewButton("Go").Variant(component.ButtonPrimary).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.jump()
				e.dialog.SetOpen(false)
				w.Refresh()
			})).
		Open(false)

	demo.Run("Large Text Editor", 1200, 820, func(w *gpui.Window) gpui.Element {
		if e.wrap {
			e.editor.FillWidth()
		} else {
			e.editor.Width(3200)
		}

		softWrap := component.NewButton("Soft Wrap").Variant(component.ButtonGhost).Size(component.SizeXs)
		if e.wrap {
			softWrap.Variant(component.ButtonPrimary)
		}
		softWrap.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.wrap = !e.wrap
			win.Refresh()
		})

		text := e.editor.Text()
		lines := strings.Count(text, "\n") + 1
		status := component.NewStatusBar().
			Left(softWrap).
			Center(component.NewLabel(fmt.Sprintf("%d lines · %d chars", lines, len(text))).Muted().Size(component.SizeXs)).
			Right(component.NewButton(fmt.Sprintf("Ln 1, Col 1")).
				Variant(component.ButtonGhost).Size(component.SizeXs).
				OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
					e.dialog.SetOpen(true)
					win.Refresh()
				}))

		body := elements.NewDiv().FlexCol().Size_Full()
		body.Child(elements.NewDiv().Flex().ItemsCenter().JustifyBetween().Px_4().Py_2().
			Child(component.NewLabel("Large Text Editor").SemiBold()).
			Child(component.NewLabel(fmt.Sprintf("%d lines", lineCount)).Muted().Size(component.SizeXs)))
		editorBox := elements.NewDiv().FlexCol().Flex1().MinH_0().W_Full()
		editorBox.Child(component.NewScrollable(e.editor).Both())
		body.Child(editorBox)
		if e.peek != "" {
			body.Child(elements.NewDiv().Px_4().Py_2().
				Child(component.NewLabel(e.peek).Mono().Muted().Size(component.SizeXs)))
		}
		body.Child(status)

		root := elements.NewDiv().FlexCol().Size_Full().Children(body, e.dialog)
		return demo.WindowPage(w, root)
	})
}

func (e *example) jump() {
	query := strings.TrimSpace(e.lineInput.Text())
	line, col := 0, 0
	if _, err := fmt.Sscanf(query, "%d:%d", &line, &col); err != nil {
		if _, err := fmt.Sscanf(query, "%d", &line); err != nil {
			e.peek = "Enter a line number, for example 120 or 120:4."
			return
		}
	}
	if line < 1 || line > lineCount {
		e.peek = fmt.Sprintf("Line %d is outside the document (1-%d).", line, lineCount)
		return
	}
	lines := strings.Split(e.editor.Text(), "\n")
	if line-1 < len(lines) {
		e.peek = fmt.Sprintf("Line %d:%d  %s", line, col, strings.TrimSpace(lines[line-1]))
	}
}
