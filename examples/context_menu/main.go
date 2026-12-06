// Command context_menu mirrors the upstream dialog_overlay right-click
// area: a dashed hover area whose right-press opens a context menu
// (Open/Delete/Export/Info), plus per-row file menus. Menus are
// keyboard-navigable (arrows + Enter, Escape dismisses and restores
// focus), open on long-press touch, and on Shift+F10 while the pointer
// is over the trigger.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/style"
)

func main() {
	status := "Nothing selected yet - right-click the area or a row."

	pick := func(label string) func(w *gpui.Window) {
		return func(w *gpui.Window) {
			status = "Selected: " + label
			w.Refresh()
		}
	}

	// The dashed hover area (upstream's "second-area").
	area := elements.NewDiv().FlexCol().ItemsCenter().JustifyCenter().Gap_1()
	ast := area.StyleRef()
	ast.W(demo.Len(420))
	ast.H(demo.Len(150))
	ast.SetBorderColor(theme.Global().Border)
	ast.Border(demo.Px(1))
	ast.BorderDashed()
	area.Hover(func(h *style.StyleRefinement) { h.BgColor(theme.Global().MutedBackground) })
	area.Child(component.NewLabel("Hover test here."))
	area.Child(component.NewLabel("Right click to show Context Menu").Muted())

	areaMenu := component.NewContextMenu([]component.MenuItem{
		{Separator: true},
		{Label: "Open", Icon: "folder-open", Keystroke: "ctrl+o", OnSelect: pick("Open")},
		{Label: "Delete", Icon: "trash", Danger: true, OnSelect: pick("Delete")},
		{Label: "Export", Icon: "save", OnSelect: pick("Export")},
		{Label: "Info", Icon: "info", OnSelect: pick("Info")},
		{Separator: true},
		{Label: "Open Recent", Children: []component.MenuItem{
			{Label: "main.go", OnSelect: pick("Recent: main.go")},
			{Label: "popup_menu.go", OnSelect: pick("Recent: popup_menu.go")},
		}},
		{Label: "Word Wrap", ShowCheck: true, Checked: true, OnSelect: pick("Word Wrap (toggled)")},
		{Label: "Documentation", Href: "https://gpui-kit.com"},
		{Label: "Unavailable", Disabled: true},
	}).Content(area)

	// Per-row menus: each file row carries its own context menu instance.
	rows := elements.NewDiv().FlexCol().W_Full()
	for _, name := range []string{"report.pdf", "photo.png", "notes.md"} {
		name := name
		row := elements.NewDiv().Flex().ItemsCenter().Gap_2().Px_2().Py_1().W_Full()
		row.Child(component.NewLabel(name))
		rowMenu := component.NewContextMenu([]component.MenuItem{
			{Label: "Open", OnSelect: pick(name + ": Open")},
			{Label: "Rename", Keystroke: "F2", OnSelect: pick(name + ": Rename")},
			{Separator: true},
			{Label: "Delete", Icon: "trash", Danger: true, OnSelect: pick(name + ": Delete")},
		}).Content(row)
		rows.Child(rowMenu)
	}

	demo.Run("Context Menu", 720, 520, func(w *gpui.Window) gpui.Element {
		page := elements.NewDiv().FlexCol().Size_Full().Gap_4().P_4()
		page.Child(component.NewLabel("Context Menu").SemiBold().Size(component.SizeXl))
		page.Child(component.NewLabel(status))
		page.Child(component.NewLabel("Right-click the area or a row. Long-press works too; Shift+F10 opens under the pointer.").Muted())
		page.Child(areaMenu)
		page.Child(component.NewLabel("Files").SemiBold())
		page.Child(rows)
		return demo.WindowPage(w, page)
	})
}
