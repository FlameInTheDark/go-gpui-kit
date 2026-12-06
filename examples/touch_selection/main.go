// Command touch_selection shows touch selection in an Input, a TextArea
// and a selectable TextView: the word under a long press is selected with
// a grab handle at each end and an edit menu above it. A desktop has no
// long press, so each "Long press" button injects the gesture a finger
// held on the control would produce; from there everything is the real
// thing — drag a handle to move that end, click elsewhere to drop them.
package main

import (
	"fmt"
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/platform"
)

type example struct {
	input    *component.Input
	textarea *component.TextArea
	prose    *component.TextView
}

const fillerText = "Online content authoring isn't a solved problem. You might go with an HTML-based editor, and hope it gives you the kind of HTML you want. Or you might use a text-based markup format, and hope your users understand how to use it."

const proseText = "ProseMirror tries to bridge the gap between **rich text** and structured content, by providing a drop-in editor component with a rigid semantic document model that can be customized to fit your application."

// pressButton injects a long press a finger's width into the control's
// first line of text. The click that runs this is itself being dispatched,
// so the gesture is sent once the click is over.
func pressButton(id string, control gpui.Element) gpui.Element {
	return component.NewButton(id).Label("Long press").Size(component.SizeSm).
		OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			b := w.ElementBounds(control)
			if b.Size.Width.AsF32() <= 0 {
				return
			}
			pos := geometry.PointPixels(b.Origin.X.AsF32()+48, b.Origin.Y.AsF32()+26)
			w.ScheduleAfter(0, func(win *gpui.Window) {
				// Injected long presses do not move the tracked mouse
				// position, and hover checks need it on the target first.
				win.SetMousePosition(pos)
				win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseStarted, StartPosition: pos, Position: pos})
				win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseEnded, StartPosition: pos, Position: pos})
				win.Refresh()
			})
		})
}

func row(label string, button gpui.Element) gpui.Element {
	r := elements.NewDiv().Flex().ItemsCenter().JustifyBetween().W_Full()
	r.Child(component.NewLabel(label).Muted())
	r.Child(button)
	return r
}

func section(label string, button, control gpui.Element) gpui.Element {
	s := elements.NewDiv().FlexCol().Gap_2().W_Full()
	s.Child(row(label, button))
	s.Child(control)
	return s
}

func (e *example) render(w *gpui.Window) gpui.Element {
	proseBefore := component.NewTextView(fillerText).Selectable(true)
	proseAfter := component.NewTextView(strings.Repeat(fillerText+"\n\n", 5) + fillerText).Selectable(true)

	textSection := elements.NewDiv().FlexCol().Gap_2().W_Full()
	textSection.Child(row("TextView", pressButton("press-text", e.prose)))
	textSection.Child(proseBefore)
	textSection.Child(e.prose)
	textSection.Child(proseAfter)

	body := elements.NewDiv().FlexCol().Gap_6().P_5().W_Full()
	body.Child(section("Input", pressButton("press-input", e.input), e.input))
	body.Child(section("Textarea", pressButton("press-textarea", e.textarea), e.textarea))
	body.Child(textSection)

	page := elements.NewDiv().FlexCol().Size_Full()
	page.Child(component.NewScrollable(body).Vertical())
	return demo.WindowPage(w, page)
}

func buildExample() *example {
	var areaLines []string
	for n := 1; n <= 12; n++ {
		areaLines = append(areaLines, fmt.Sprintf("Line %d: online content authoring isn't a solved problem.", n))
	}
	return &example{
		input:    component.NewInput().Value("The quick brown fox jumps over the lazy dog").FillWidth(),
		textarea: component.NewTextArea().Value(strings.Join(areaLines, "\n")).Rows(3).FillWidth(),
		prose:    component.NewTextView(proseText).Selectable(true),
	}
}

func main() {
	e := buildExample()
	demo.Run("Touch selection", 640, 760, func(w *gpui.Window) gpui.Element {
		return e.render(w)
	})
}
