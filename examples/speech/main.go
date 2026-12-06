// Command speech is a notepad you can dictate into. A demo recognizer feeds a
// scripted passage word by word while the waveform animates.
package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/render"
)

var script = strings.Fields(`Online content authoring is not a solved problem.
You might reach for an HTML based editor, or a text based markup format.
This demo feeds a scripted passage into the notepad word by word, so the
waveform, the status line and the session log behave like a live dictation.
Stop at any time, clear the note, or switch the engine to see the fallback.`)

type example struct {
	notepad   *component.TextArea
	recording bool
	engine    string
	words     []string
	last      time.Time
	frame     int
	started   time.Time
	log       []string
	elapsed   float64
}

func (e *example) addLog(line string) {
	e.log = append(e.log, line)
	if len(e.log) > 12 {
		e.log = e.log[len(e.log)-12:]
	}
}

func (e *example) toggle(w *gpui.Window) {
	if e.recording {
		e.recording = false
		e.addLog("stopped · demo recognizer")
		w.Refresh()
		return
	}
	if e.engine == "System" {
		e.addLog("system recognizer unavailable · using demo")
	}
	e.recording = true
	e.started = time.Now()
	e.last = time.Time{}
	e.addLog("listening · demo recognizer")
	w.Refresh()
}

func main() {
	e := &example{engine: "Demo"}
	e.notepad = component.NewTextArea().
		Placeholder("Press Start listening and the transcript appears here...").
		FillWidth()

	engineButton := func(label string) gpui.Element {
		variant := component.ButtonOutline
		if e.engine == label {
			variant = component.ButtonPrimary
		}
		return component.NewButton(label).Variant(variant).Size(component.SizeXs).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.engine = label
				if label == "System" {
					e.addLog("selected system · not available, demo fallback")
				} else {
					e.addLog("selected demo recognizer")
				}
				w.Refresh()
			})
	}

	demo.Run("Speech", 1040, 720, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)

		if e.recording {
			now := time.Now()
			if e.last.IsZero() {
				e.last = now
			}
			if now.Sub(e.last) >= 170*time.Millisecond && len(e.words) < len(script) {
				e.last = now
				e.words = append(e.words, script[len(e.words)])
				e.notepad.SetText(strings.Join(e.words, " "))
				if len(e.words) == len(script) {
					e.recording = false
					e.addLog("transcription complete")
				}
			}
			e.elapsed = now.Sub(e.started).Seconds()
			if e.recording {
				demo.NextFrame(w)
			}
		}

		wave := elements.NewCanvas(nil, func(bounds geometry.Bounds[geometry.Pixels], win *gpui.Window) {
			e.frame++
			ox := bounds.Origin.X.AsF32()
			oy := bounds.Origin.Y.AsF32()
			mid := oy + bounds.Size.Height.AsF32()/2
			bars := 42
			step := bounds.Size.Width.AsF32() / float32(bars)
			for i := 0; i < bars; i++ {
				amp := float32(0.06)
				if e.recording {
					phase := e.elapsed*7 + float64(i)*0.55
					amp = float32(0.12 + 0.85*math.Abs(math.Sin(phase))*math.Abs(math.Cos(phase*0.37)))
				}
				h := bounds.Size.Height.AsF32() * amp * 0.5
				x := ox + step*(float32(i)+0.5)
				pb := render.NewPathBuilder()
				pb.MoveTo(geometry.Point[float32]{X: x, Y: mid - h})
				pb.LineTo(geometry.Point[float32]{X: x, Y: mid + h})
				win.PaintPath(pb.Stroke(3), bounds, t.PrimaryBackground)
			}
		})
		wave.StyleRef().H(demo.Len(72)).W_Full()

		mic := component.NewButton("Start listening").Variant(component.ButtonPrimary)
		if e.recording {
			mic = component.NewButton("Stop listening").Variant(component.ButtonDanger)
		}
		mic.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) { e.toggle(win) })
		clear := component.NewButton("Clear note").Variant(component.ButtonOutline).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				e.words = nil
				e.notepad.SetText("")
				e.addLog("note cleared")
				win.Refresh()
			})

		state := "idle"
		if e.recording {
			state = "listening"
		} else if len(e.words) == len(script) && len(script) > 0 {
			state = "complete"
		}

		main := elements.NewDiv().FlexCol().Flex1().MinW_0().Gap_4().P_5()
		main.Children(
			elements.NewDiv().Flex().ItemsCenter().JustifyBetween().Children(
				component.NewLabel("Notepad").SemiBold().Size(component.SizeXl),
				component.NewLabel(fmt.Sprintf("%s · %s engine", state, e.engine)).Muted().Size(component.SizeXs),
			),
			component.NewScrollable(e.notepad).Vertical().Height(320),
			wave,
			elements.NewDiv().Flex().ItemsCenter().Gap_3().Children(
				mic, clear,
				component.NewLabel(fmt.Sprintf("%d / %d words", len(e.words), len(script))).Muted().Size(component.SizeXs),
			),
		)

		logLines := elements.NewDiv().FlexCol().Gap_2().W_Full()
		for _, line := range e.log {
			logLines.Child(component.NewLabel(line).Mono().Muted().Size(component.SizeXs))
		}
		if len(e.log) == 0 {
			logLines.Child(component.NewLabel("No events yet.").Muted().Size(component.SizeXs))
		}

		side := elements.NewDiv().FlexCol().W(demo.Len(280)).FlexShrink(0).Gap_3().P_4()
		side.StyleRef().BgColor(t.MutedBackground)
		side.StyleRef().BorderL(demo.Px(1))
		side.StyleRef().SetBorderColor(t.Border)
		side.Children(
			component.NewLabel("Recognizer").Muted().Size(component.SizeXs),
			elements.NewDiv().Flex().Gap_2().Children(engineButton("Demo"), engineButton("System")),
			component.NewLabel("Session log").Muted().Size(component.SizeXs),
			component.NewScrollable(logLines).Vertical().Height(320),
			elements.NewDiv().Flex1(),
			component.NewLabel("The system engine needs platform speech services; this build always falls back to the demo passage.").Muted().Size(component.SizeXs),
		)

		root := elements.NewDiv().Flex().Size_Full().Children(main, side)
		return demo.WindowPage(w, root)
	})
}
