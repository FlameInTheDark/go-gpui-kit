// Command markdown is a live Markdown preview: edit the source on the left
// and the rendered document updates on the right.
package main

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

var source = strings.Join([]string{
	"# Release notes",
	"",
	"**go-gpui-kit** ships a desktop toolkit built on top of a pure Go GPU UI layer.",
	"Every widget in this document is a native element: no web view, no cgo.",
	"",
	"## Highlights",
	"",
	"- Tables that sort and scroll",
	"- A dock layout with resizable panels",
	"- Light and dark themes selectable at runtime",
	"- Accessible focus handling with focus traps",
	"",
	"> The same Markdown document renders on every platform from one binary.",
	"",
	"## Install",
	"",
	"```go",
	"import \"github.com/FlameInTheDark/go-gpui-kit/component\"",
	"",
	"btn := component.NewButton(\"Save\").Variant(component.ButtonPrimary)",
	"```",
	"",
	"## Metrics",
	"",
	"| Component | Count | Status |",
	"| --- | ---: | --- |",
	"| Inputs | 8 | Stable |",
	"| Tables | 3 | Stable |",
	"| Charts | 6 | Stable |",
	"| Web view | 0 | Not planned |",
	"",
	"## Notes",
	"",
	"Edit any text on the left. Inline `code`, *emphasis*, [links](https://example.com),",
	"and ~~strikethrough~~ are flattened into plain styled text by the preview.",
	"",
	"---",
	"",
	"The preview is intentionally small: the example shows the layout, not a full",
	"CommonMark implementation.",
}, "\n")

type example struct {
	editor *component.TextArea
}

func main() {
	e := &example{}
	e.editor = component.NewTextArea().Value(source).Width(520)

	demo.Run("Markdown", 1240, 800, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)

		preview := demo.Markdown(w, e.editor.Text())
		previewPane := component.NewScrollable(
			elements.NewDiv().P_6().W_Full().Child(preview),
		).Vertical().Height(740)

		left := elements.NewDiv().FlexCol().W(demo.Len(520)).FlexShrink(0)
		left.StyleRef().BorderR(demo.Px(1))
		left.StyleRef().SetBorderColor(t.Border)
		left.Child(elements.NewDiv().Flex().ItemsCenter().JustifyBetween().Px_4().Py_2().
			Child(component.NewLabel("source.md").Muted().Size(component.SizeXs)).
			Child(component.NewLabel("Markdown").Muted().Size(component.SizeXs)))
		left.Child(component.NewScrollable(e.editor).Vertical().Height(740))

		right := elements.NewDiv().FlexCol().Flex1().MinW_0()
		right.Child(elements.NewDiv().Flex().ItemsCenter().Px_4().Py_2().
			Child(component.NewLabel("Preview").Muted().Size(component.SizeXs)))
		right.Child(previewPane)

		root := elements.NewDiv().Flex().Size_Full().Children(left, right)
		return demo.WindowPage(w, root)
	})
}
