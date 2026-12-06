// Command input is a stateful text field whose
// value is reflected by a greeting below it.
package main

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
)

type example struct {
	input *component.Input
}

func main() {
	e := &example{}
	e.input = component.NewInput().Placeholder("Enter your name").Width(320).
		OnChange(func(_ string, w *gpui.Window) { w.Refresh() })

	demo.Run("Input", 800, 600, func(w *gpui.Window) gpui.Element {
		text := "Hello!"
		if v := e.input.Text(); v != "" {
			text = fmt.Sprintf("Hello, %s!", v)
		}
		return demo.WindowPage(w, demo.Center(
			e.input,
			component.NewLabel(text),
		))
	})
}
