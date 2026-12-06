// Command stream-markdown replays a Markdown document chunk by chunk so the
// preview grows the way a streamed model response would.
package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

var streamSource = strings.Join([]string{
	"# Streaming Markdown",
	"",
	"A response arrives in small chunks. Each chunk is appended to the document and",
	"the preview re-renders without waiting for the stream to finish.",
	"",
	"## What you should see",
	"",
	"- The scroll position follows the newest text.",
	"- Headings, lists and code blocks appear as soon as their syntax is complete.",
	"- Pausing freezes the document; replay starts it over.",
	"",
	"```go",
	"for chunk := range stream {",
	"\tdocument.WriteString(chunk)",
	"\tpreview.Render(document.String())",
	"}",
	"```",
	"",
	"> Rendering partial Markdown is mostly about tolerating unfinished syntax.",
	"",
	"## Final paragraph",
	"",
	"This last paragraph keeps the document long enough to scroll while it streams.",
	"Every word here is appended a few characters at a time, fifty milliseconds apart.",
	"When the stream ends the status bar switches to **complete** and the loop stops.",
	"",
	"That is the whole trick: append, re-render, follow the bottom.",
}, "\n")

type example struct {
	pos       int
	streaming bool
	last      time.Time
	ticks     int
	follow    bool
}

func main() {
	e := &example{streaming: true, follow: true}
	runes := []rune(streamSource)

	demo.Run("Streaming Markdown", 900, 740, func(w *gpui.Window) gpui.Element {
		if e.streaming {
			now := time.Now()
			if e.last.IsZero() {
				e.last = now
			}
			if now.Sub(e.last) >= 60*time.Millisecond {
				e.last = now
				e.ticks++
				chunk := 5 + (e.ticks*7)%16
				e.pos += chunk
				if e.pos >= len(runes) {
					e.pos = len(runes)
					e.streaming = false
				}
			}
			if e.streaming {
				demo.NextFrame(w)
			}
		}

		partial := string(runes[:e.pos])
		preview := demo.Markdown(w, partial)
		pane := component.NewScrollable(
			elements.NewDiv().P_5().W_Full().Child(preview),
		).Vertical().Height(680)
		if e.follow {
			pane.FollowBottom()
		}

		replay := component.NewButton("Replay").Variant(component.ButtonPrimary).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				e.pos = 0
				e.last = time.Time{}
				e.streaming = true
				win.Refresh()
			})
		pause := component.NewButton("Pause").Variant(component.ButtonOutline).Size(component.SizeSm)
		if !e.streaming {
			pause = component.NewButton("Resume").Variant(component.ButtonOutline).Size(component.SizeSm)
		}
		pause.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.streaming = !e.streaming
			e.last = time.Time{}
			win.Refresh()
		})
		follow := component.NewButton("Follow bottom").Size(component.SizeSm)
		if e.follow {
			follow.Variant(component.ButtonPrimary)
		} else {
			follow.Variant(component.ButtonOutline)
		}
		follow.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.follow = !e.follow
			win.Refresh()
		})

		state := "streaming"
		if !e.streaming {
			if e.pos == 0 {
				state = "ready"
			} else {
				state = "complete"
			}
		}

		t := theme.Active(w)
		page := elements.NewDiv().FlexCol().Size_Full()
		page.Child(elements.NewDiv().Flex().ItemsCenter().Gap_2().Px_4().Py_2().
			BorderB(demo.Px(1)).Children(
			replay, pause, follow,
			elements.NewDiv().Flex1(),
			component.NewLabel(fmt.Sprintf("%s · %d/%d chars", state, e.pos, len(runes))).
				Muted().Size(component.SizeXs),
		))
		page.StyleRef().SetBorderColor(t.Border)
		page.Child(pane)
		return demo.WindowPage(w, page)
	})
}
