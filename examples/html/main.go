// Command html previews an HTML document next to its source. The preview
// strips markup and applies heading, list, quote and code styles.
package main

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

var exampleHTML = strings.Join([]string{
	"<!doctype html>",
	"<html>",
	"  <body>",
	"    <h1>Quarterly report</h1>",
	"    <p>Revenue grew by <strong>18%</strong> quarter over quarter, driven by the desktop client rollout.</p>",
	"",
	"    <h2>Highlights</h2>",
	"    <ul>",
	"      <li>Desktop daily active users are up 24%</li>",
	"      <li>Linux ships through install.sh</li>",
	"      <li>Legacy plans were folded into pro</li>",
	"    </ul>",
	"",
	"    <h2>Example</h2>",
	"    <pre>",
	"go build ./...",
	"./table_in_scrollable",
	"    </pre>",
	"",
	"    <blockquote>Numbers are provisional until the audit closes.</blockquote>",
	"",
	"    <p>See the <a href=\"https://example.com/reports\">full report</a> for details.</p>",
	"  </body>",
	"</html>",
}, "\n")

type example struct {
	source *component.TextArea
	plain  bool
}

func main() {
	e := &example{plain: true}
	e.source = component.NewTextArea().Value(exampleHTML).Width(540)

	demo.Run("HTML preview", 1240, 800, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)
		text := e.source.Text()

		var previewText string
		if e.plain {
			previewText = demo.PlainHTML(text)
		} else {
			previewText = text
		}

		format := component.NewButton("Copy plain").Variant(component.ButtonOutline).Size(component.SizeXs)
		if !e.plain {
			format = component.NewButton("Copy source").Variant(component.ButtonOutline).Size(component.SizeXs)
		}
		format.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.plain = !e.plain
			win.Refresh()
		})
		copier := component.NewButton("Copy").Variant(component.ButtonGhost).Size(component.SizeXs).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				component.CopyToClipboard(win, previewText)
			})

		left := elements.NewDiv().FlexCol().W(demo.Len(540)).FlexShrink(0)
		left.StyleRef().BorderR(demo.Px(1))
		left.StyleRef().SetBorderColor(t.Border)
		left.Child(elements.NewDiv().Flex().ItemsCenter().JustifyBetween().Px_4().Py_2().Children(
			component.NewLabel("index.html").Muted().Size(component.SizeXs),
			component.NewLabel("HTML").Muted().Size(component.SizeXs),
		))
		left.Child(component.NewScrollable(e.source).Vertical().Height(740))

		right := elements.NewDiv().FlexCol().Flex1().MinW_0()
		right.Child(elements.NewDiv().Flex().ItemsCenter().Gap_2().Px_4().Py_2().Children(
			component.NewLabel("Preview").Muted().Size(component.SizeXs),
			elements.NewDiv().Flex1(),
			format,
			copier,
		))
		right.Child(component.NewScrollable(demo.HTMLPreview(w, text)).Vertical().Height(740))

		root := elements.NewDiv().Flex().Size_Full().Children(left, right)
		return demo.WindowPage(w, root)
	})
}
