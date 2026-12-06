// Command window_title shows a custom (client-side) title bar above
// the window content: the OS frame is dropped and the kit TitleBar
// replaces it, including window dragging and caption controls.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func main() {
	decorations := platform.DecorationsClient
	// Created once, outside the render function: the TitleBar holds
	// drag state between frames (like every stateful kit component).
	bar := component.NewTitleBar("App with Custom title bar").
		Left(component.NewLabel("App with Custom title bar")).
		Right(component.NewLabel("Right Item").Muted()).
		Draggable().
		BorderBottom()
	demo.RunWithOptions("Custom title bar", 800, 600, func(opts *platform.WindowOptions) {
		opts.WindowDecorations = &decorations
	}, func(w *gpui.Window) gpui.Element {
		body := elements.NewDiv().Flex1().P_5().Child(demo.Center(
			component.NewLabel("Hello, World!"),
			component.NewButton("Let's Go!").Variant(component.ButtonPrimary),
		))

		return demo.WindowPage(w, bar, body)
	})
}
