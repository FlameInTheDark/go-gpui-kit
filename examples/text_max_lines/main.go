// Command text_max_lines clamps a long document to a whole-line budget and
// lets the slider and the Show more button change the preview.
package main

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

const longText = `Quarterly summary

Revenue grew by 18% quarter over quarter, driven by the desktop client rollout and the new market data subscriptions. Legacy plans are discontinued and folded into pro.

The clip must land on a whole line: however you drag the slider, no line of glyphs is ever cut in half.

Desktop DAU is up 24%:
- macOS +31%, Windows +19%
- Linux ships via install.sh now
- The max_lines preview lands in this release

Text lines are kept whole; the preview never holds blank space it could have filled.`

const shortText = "A short note that fits inside the cap, so it renders at its natural height and no button appears."

type example struct {
	slider   *component.Slider
	maxLines int
	expanded bool
}

func (e *example) preview(w *gpui.Window, text string, height float32) gpui.Element {
	frame := elements.NewDiv().P_4().Child(component.NewLabel(text))
	frame.StyleRef().H(demo.Len(height))
	frame.StyleRef().OverflowHidden()
	return frame
}

func main() {
	e := &example{maxLines: 5}
	e.slider = component.NewSlider(1, 20).Value(5).Step(1).Width(320).
		OnChange(func(v float32, w *gpui.Window) {
			e.maxLines = int(v)
			w.Refresh()
		})

	demo.Run("Clamped previews", 720, 680, func(w *gpui.Window) gpui.Element {
		// The frame pads 16px on every side, so the line budget is measured
		// inside the padding; otherwise the last line is clipped mid-glyph.
		const lineHeight = float32(23)
		const previewPadding = float32(16)
		height := float32(e.maxLines)*lineHeight + 2*previewPadding
		if e.expanded {
			height = 500
		}

		page := elements.NewDiv().FlexCol().Size_Full().P_6().Gap_4()
		page.Child(component.NewLabel("Clamped previews").SemiBold().Size(component.SizeLg))
		page.Child(component.NewLabel("Rendered text bounded to a number of whole lines. Drag the slider, or resize the window to reflow the text.").Muted())
		page.Child(elements.NewDiv().Flex().ItemsCenter().Gap_3().Children(
			component.NewLabel("Lines").Muted(),
			e.slider,
			component.NewLabel(fmt.Sprintf("%d", e.maxLines)),
		))
		preview := e.preview(w, longText, height)
		page.Child(component.NewLabel("Clamped to the line budget").Muted().Size(component.SizeXs))
		page.Child(preview)
		if e.expanded || float32(e.maxLines)*lineHeight < 400 {
			label := "Show more"
			if e.expanded {
				label = "Show less"
			}
			page.Child(component.NewButton(label).Variant(component.ButtonGhost).Size(component.SizeSm).
				OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					e.expanded = !e.expanded
					w.Refresh()
				}))
		}
		page.Child(component.NewLabel("Shorter than the budget").Muted().Size(component.SizeXs))
		page.Child(e.preview(w, shortText, 60))
		return demo.WindowPage(w, page)
	})
}
