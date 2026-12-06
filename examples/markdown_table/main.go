// Command markdown_table renders the same tabular report in wrap and
// horizontal-scroll modes, mirroring the markdown_table example.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	wrap bool
}

func reportTable() *component.Table {
	cols := []component.TableColumn{
		{ID: "metric", Header: "Metric", Width: 180},
		{ID: "value", Header: "Value", Width: 120},
		{ID: "change", Header: "QoQ", Width: 100},
		{ID: "note", Header: "Note", Width: 320},
		{ID: "owner", Header: "Owner", Width: 160},
	}
	rows := []component.TableRow{
		{ID: "revenue", Cells: map[string]string{"metric": "Revenue", "value": "$4.8M", "change": "+18%", "note": "Desktop rollout", "owner": "Finance"}},
		{ID: "dau", Cells: map[string]string{"metric": "Desktop DAU", "value": "128k", "change": "+24%", "note": "macOS leads", "owner": "Product"}},
		{ID: "churn", Cells: map[string]string{"metric": "Churn", "value": "2.1%", "change": "flat", "note": "Stable", "owner": "Success"}},
		{ID: "mobile", Cells: map[string]string{"metric": "Mobile MAU", "value": "74k", "change": "+9%", "note": "Steady", "owner": "Mobile"}},
		{ID: "web", Cells: map[string]string{"metric": "Web MAU", "value": "31k", "change": "-3%", "note": "Migrating to desktop", "owner": "Web"}},
	}
	return component.NewTable(cols, rows).ZebraStripes().Bordered().Height(240)
}

func main() {
	e := &example{wrap: true}
	demo.Run("Markdown table", 900, 700, func(w *gpui.Window) gpui.Element {
		label := "Table: wrap"
		if !e.wrap {
			label = "Table: scroll"
		}
		bar := elements.NewDiv().Flex().P_2().Child(
			component.NewButton(label).Variant(component.ButtonOutline).Size(component.SizeSm).
				OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					e.wrap = !e.wrap
					w.Refresh()
				}),
		)

		table := reportTable()
		var body gpui.Element = table
		if !e.wrap {
			table.Width(940)
			body = component.NewScrollable(elements.NewDiv().W(demo.Len(940)).Child(table)).Horizontal()
		}
		content := elements.NewDiv().FlexCol().Flex1().P_4().Gap_4().
			Child(component.NewLabel("Quarterly report").SemiBold().Size(component.SizeLg)).
			Child(component.NewLabel("Resize the window to see the columns wrap and then scroll.").Muted()).
			Child(body)
		page := elements.NewDiv().FlexCol().Size_Full().Children(bar, content)
		return demo.WindowPage(w, page)
	})
}
