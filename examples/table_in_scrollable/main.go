// Command table_in_scrollable nests a scrollable data table inside a
// scrollable page. Wheeling over the table scrolls its rows first.
package main

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func filler(w *gpui.Window, label string, height float32) gpui.Element {
	t := theme.Active(w)
	d := elements.NewDiv().Flex().ItemsCenter().JustifyCenter().
		W_Full().H(demo.Len(height))
	d.StyleRef().Border(demo.Px(1))
	d.StyleRef().SetBorderColor(t.Border)
	d.Child(component.NewLabel(label).Muted())
	return d
}

func main() {
	cols := []component.TableColumn{
		{ID: "id", Header: "ID", Width: 60},
		{ID: "name", Header: "Name", Width: 160},
		{ID: "email", Header: "Email", Width: 260},
		{ID: "role", Header: "Role", Width: 150},
		{ID: "status", Header: "Status", Width: 110},
	}
	rows := make([]component.TableRow, 0, 30)
	for i := 0; i < 30; i++ {
		rows = append(rows, component.TableRow{
			ID: fmt.Sprintf("row-%d", i),
			Cells: map[string]string{
				"id":     fmt.Sprintf("%d", i),
				"name":   fmt.Sprintf("User %d", i),
				"email":  fmt.Sprintf("user-%d@mail.com", i),
				"role":   "User",
				"status": "Active",
			},
		})
	}
	table := component.NewTable(cols, rows).ZebraStripes().Bordered().Height(300)

	demo.Run("Table in Scrollable", 700, 700, func(w *gpui.Window) gpui.Element {
		body := elements.NewDiv().FlexCol().P_4().Gap_4().
			Child(filler(w, "Content above the table", 400)).
			Child(table).
			Child(filler(w, "Content below the table", 800))
		page := component.NewScrollable(body).Vertical()
		return demo.WindowPage(w, page)
	})
}
