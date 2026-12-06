// Command link_tooltip shows a selectable report whose links reveal their
// destination in a tooltip while the pointer rests on them.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func link(label, url string) gpui.Element {
	return component.NewTooltip(
		component.NewLink(label),
		component.NewLabel(url).Size(component.SizeSm),
	).Placement("top")
}

func main() {
	demo.Run("Link previews", 720, 360, func(w *gpui.Window) gpui.Element {
		doc := elements.NewDiv().FlexCol().Gap_3().
			Child(component.NewLabel("Reports").SemiBold().Size(component.SizeXl)).
			Child(component.NewLabel("Move the pointer along a link to inspect its destination.").Muted()).
			Child(link("Cleanup report", "file:///home/demo/reports/cleanup-report.json")).
			Child(link("Review the complete report with a link label that wraps across multiple lines and remains selectable",
				"https://example.com/reports/2026/11/cleanup-report.json")).
			Child(link("GPUI Kit documentation", "https://gpui-kit.com/docs/getting-started"))
		return demo.WindowPage(w, elements.NewDiv().P_6().Child(doc))
	})
}
