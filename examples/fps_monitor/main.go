// Command fps_monitor draws an animated scene and overlays a frames-per-second
// readout.
package main

import (
	"fmt"
	"math"
	"time"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/render"
)

type example struct {
	start  time.Time
	last   time.Time
	frames int
	fps    float64
	curves int
}

func (e *example) tick(now time.Time) {
	if e.last.IsZero() {
		e.last = now
	}
	e.frames++
	if now.Sub(e.last) >= 500*time.Millisecond {
		e.fps = float64(e.frames) / now.Sub(e.last).Seconds()
		e.frames = 0
		e.last = now
	}
}

func main() {
	e := &example{start: time.Now(), curves: 6}
	demo.Run("FPS Monitor", 1000, 720, func(w *gpui.Window) gpui.Element {
		now := time.Now()
		e.tick(now)
		demo.NextFrame(w)

		t := theme.Active(w)
		canvas := elements.NewCanvas(func(_ geometry.Bounds[geometry.Pixels], _ *gpui.Window) {},
			func(bounds geometry.Bounds[geometry.Pixels], win *gpui.Window) {
				elapsed := now.Sub(e.start).Seconds()
				cols := int(math.Ceil(math.Sqrt(float64(e.curves))))
				if cols < 1 {
					cols = 1
				}
				rows := (e.curves + cols - 1) / cols
				cellW := float32(bounds.Size.Width) / float32(cols)
				cellH := float32(bounds.Size.Height) / float32(rows)
				for i := 0; i < e.curves; i++ {
					cx := float32(bounds.Origin.X) + cellW*(float32(i%cols)+0.5)
					cy := float32(bounds.Origin.Y) + cellH*(float32(i/cols)+0.5)
					radius := min32(cellW, cellH) * 0.32
					path := render.NewPathBuilder()
					first := true
					for s := 0; s <= 120; s++ {
						a := float64(s)/120*2*math.Pi + elapsed*0.6*float64(1+i%2)
						x := cx + float32(math.Cos(a))*radius
						y := cy + float32(math.Sin(a*1.6))*radius
						if first {
							path.MoveTo(geometry.Point[float32]{X: x, Y: y})
							first = false
						} else {
							path.LineTo(geometry.Point[float32]{X: x, Y: y})
						}
					}
					path.Stroke(1.5)
					win.PaintPath(path, bounds, t.Chart1)
				}
			})
		canvas.StyleRef().Size_Full()

		hud := elements.NewDiv().Absolute().Left(demo.Len(16)).Bottom(demo.Len(16)).
			Flex().ItemsCenter().Gap_2().P_2().Child(
			component.NewLabel(fmt.Sprintf("%.0f FPS", e.fps)).SemiBold(),
		)
		hud.Child(component.NewButton("- load").Variant(component.ButtonGhost).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				if e.curves > 1 {
					e.curves--
				}
				win.Refresh()
			}))
		hud.Child(component.NewLabel(fmt.Sprintf("%d curves", e.curves)).Muted())
		hud.Child(component.NewButton("+ load").Variant(component.ButtonGhost).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				e.curves++
				win.Refresh()
			}))

		root := elements.NewDiv().Relative().Size_Full()
		root.StyleRef().BgColor(t.Background)
		root.Children(canvas, hud)
		return root
	})
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
