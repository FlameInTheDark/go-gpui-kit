// Command focus_trap shows Tab focus cycling inside two independent focus
// trap regions while outside controls remain reachable.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func buttons(prefix string, n int) *elements.Div {
	row := elements.NewDiv().Flex().Gap_2()
	for i := 1; i <= n; i++ {
		row.Child(component.NewButton(prefix + " - Button " + string(rune('0'+i))))
	}
	return row
}

func main() {
	trap1 := component.NewFocusTrap(elements.NewDiv().FlexCol().Gap_3().
		Child(component.NewLabel("Focus Trap Area 1").SemiBold()).
		Child(buttons("Trap 1", 3)))
	trap2 := component.NewFocusTrap(elements.NewDiv().FlexCol().Gap_2().
		Child(component.NewLabel("Focus Trap Area 2").SemiBold()).
		Child(buttons("Trap 2", 4)))

	demo.Run("Focus Trap Example", 800, 600, func(w *gpui.Window) gpui.Element {
		page := elements.NewDiv().FlexCol().Size_Full().Gap_6().P_8()
		page.Child(component.NewLabel("Focus Trap Example").SemiBold().Size(component.SizeXl))
		page.Child(component.NewLabel("Press Tab to navigate between buttons. Focus cycles within each trapped area.").Muted())
		page.Child(elements.NewDiv().FlexCol().Gap_3().
			Child(component.NewLabel("Outside Area (No Focus Trap)").SemiBold()).
			Child(buttons("Outside", 3)))
		page.Child(trap1)
		page.Child(elements.NewDiv().FlexCol().Gap_3().
			Child(component.NewLabel("Outside Area (No Focus Trap)").SemiBold()).
			Child(buttons("Middle", 2)))
		page.Child(trap2)
		return demo.WindowPage(w, page)
	})
}
