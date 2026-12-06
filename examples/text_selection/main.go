// Command text_selection demonstrates the selection-friendly chat layout:
// several text bubbles, a non-selectable action button and an input.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	input *component.Input
}

func bubble(w *gpui.Window, text string, mine bool) gpui.Element {
	t := theme.Active(w)
	label := component.NewLabel(text)
	box := elements.NewDiv().P_3().MaxW(demo.Len(420)).Child(label)
	box.StyleRef().Rounded(demo.Px(10))
	if mine {
		box.StyleRef().BgColor(t.PrimaryBackground)
		label.Color(t.PrimaryForeground)
	} else {
		box.StyleRef().BgColor(t.MutedBackground)
	}
	row := elements.NewDiv().Flex()
	if mine {
		row.StyleRef().JustifyEnd()
	}
	return row.Child(box)
}

func main() {
	e := &example{}
	e.input = component.NewInput().Placeholder("Type here (selection must NOT start from here)").FillWidth()

	demo.Run("Text selection", 800, 600, func(w *gpui.Window) gpui.Element {
		page := elements.NewDiv().FlexCol().Size_Full().P_4().Gap_3()
		page.Child(bubble(w, "Hello! How can I help you today?", false))
		page.Child(bubble(w, "I want to select text across multiple bubbles.", true))
		page.Child(bubble(w, "Drag from anywhere, even the blank space between bubbles, then press cmd-c to copy everything.", false))
		page.Child(bubble(w, "Nice, it also keeps the top-to-bottom order.", true))
		page.Child(elements.NewDiv().Flex1())
		page.Child(component.NewButton("Clicking me must not start selection"))
		page.Child(e.input)
		return demo.WindowPage(w, page)
	})
}
