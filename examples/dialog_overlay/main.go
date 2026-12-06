// Command dialog_overlay shows a modal dialog and a sheet above selectable
// background content, plus a right-click menu on the same surface.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	dialog *component.Dialog
	sheet  *component.Sheet
	menu   *component.ContextMenu
}

func main() {
	e := &example{}
	e.dialog = component.NewDialog("Selectable dialog").
		Content(component.NewLabel("Select this text, then drag the mouse out of the dialog over the paragraph behind it. The text behind must NOT get selected.")).
		Open(false).
		OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })
	e.sheet = component.NewSheet(component.NewLabel("Select this text, then drag the mouse out of the sheet over the paragraph behind it. The text behind must NOT get selected.")).
		Title("Selectable Sheet").
		Side("right").
		Width(360).
		Open(false).
		OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })

	surface := elements.NewDiv().FlexCol().H(demo.Len(160)).P_5().Gap_2().
		Child(component.NewLabel("Hover test here.")).
		Child(component.NewLabel("Right click to show the context menu").Muted())
	e.menu = component.NewContextMenu([]component.MenuItem{
		{Label: "Open", OnSelect: func(w *gpui.Window) { w.Refresh() }},
		{Label: "Delete", Danger: true, OnSelect: func(w *gpui.Window) { w.Refresh() }},
		{Separator: true},
		{Label: "Export", OnSelect: func(w *gpui.Window) { w.Refresh() }},
		{Label: "Info", OnSelect: func(w *gpui.Window) { w.Refresh() }},
	}).Content(surface).OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })

	demo.Run("Dialog & Sheet", 800, 600, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)
		page := elements.NewDiv().FlexCol().Size_Full().P_8().Gap_4()
		page.Child(elements.NewDiv().Flex().Gap_4().Children(
			component.NewButton("Open dialog").Variant(component.ButtonOutline).
				OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					e.dialog.SetOpen(true)
					w.Refresh()
				}),
			component.NewButton("Open Sheet").Variant(component.ButtonOutline).
				OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					e.sheet.SetOpen(true)
					w.Refresh()
				}),
		))
		page.Child(component.NewLabel("Background text behind the modals. While a dialog or sheet is open, a selection started inside it must not extend onto this paragraph."))
		page.Child(e.menu)
		root := elements.NewDiv().FlexCol().Size_Full()
		root.StyleRef().BgColor(t.Background)
		root.Children(page, e.dialog, e.sheet)
		return root
	})
}
