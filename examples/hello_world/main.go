// Command hello_world is the smallest go-gpui-kit example: a centered label
// and a primary button.
package main

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
)

func main() {
	demo.Run("Hello World", 800, 600, func(w *gpui.Window) gpui.Element {
		return demo.WindowPage(w, demo.Center(
			component.NewLabel("Hello, World!"),
			component.NewButton("Let's Go!").
				Variant(component.ButtonPrimary).
				Icon("check").
				OnClick(func(_ gpui.ClickEvent, _ *gpui.Window) {
					fmt.Println("Clicked!")
				}),
		))
	})
}
