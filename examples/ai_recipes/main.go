// Command ai_recipes is the bootstrap example: a minimal application window
// with a settings form: profile fields, toggles and an about dialog.

package main

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	name     *component.Input
	remember *component.Checkbox
	enabled  *component.Switch
	delivery *component.RadioGroup
	changes  int
	dialog   *component.Dialog
}

func main() {
	e := &example{}
	e.name = component.NewInput().Placeholder("Name").FillWidth().
		OnChange(func(_ string, w *gpui.Window) {
			e.changes++
			w.Refresh()
		})
	e.remember = component.NewCheckbox("Remember name").LabelRight().
		OnChange(func(_ bool, w *gpui.Window) { w.Refresh() })
	e.enabled = component.NewSwitch().Label("Enable notifications").
		OnChange(func(_ bool, w *gpui.Window) { w.Refresh() })
	e.delivery = component.NewRadioGroup(
		component.NewRadio("Immediately"),
		component.NewRadio("Daily summary"),
	).Vertical()
	e.dialog = component.NewDialog("About").
		Content(component.NewLabel("A complete go-gpui-kit window.")).
		Open(false).
		OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })

	demo.Run("AI recipes", 720, 620, func(w *gpui.Window) gpui.Element {
		preview := e.name.Text()
		if preview == "" {
			preview = "(empty)"
		}
		form := component.NewForm(
			component.NewField("Name", e.name),
			component.NewField("Preview", component.NewLabel(preview)),
			component.NewField("", e.remember),
			component.NewField("", e.enabled),
			component.NewField("Delivery", e.delivery),
			component.NewField("Changes", component.NewLabel(fmt.Sprintf("%d", e.changes)).Muted()),
		)
		page := elements.NewDiv().FlexCol().Size_Full().P_4().Gap_3()
		page.Child(component.NewLabel("My application").SemiBold().Size(component.SizeXl))
		page.Child(component.NewLabel("Profile").Muted())
		page.Child(form)
		page.Child(component.NewButton("About").Variant(component.ButtonOutline).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.dialog.SetOpen(true)
				w.Refresh()
			}))
		return demo.WindowPage(w, page, e.dialog)
	})
}
