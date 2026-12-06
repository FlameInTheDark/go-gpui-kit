// Command brush is a small paint program: drag on the canvas to draw strokes
// with the selected colour, size and opacity.
package main

import (
	"fmt"
	"math"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/render"
)

type stroke struct {
	points []geometry.Point[float32]
	color  gc.Hsla
	size   float32
}

type example struct {
	strokes  []stroke
	current  *stroke
	drawing  bool
	color    gc.Hsla
	colorix  int
	size     *component.Slider
	opacity  *component.Slider
	showGrid bool
	bounds   geometry.Bounds[geometry.Pixels]
	haveBox  bool
}

var palette = []gc.Hsla{
	gc.HSLA(0.0, 0.0, 0.1, 1),
	gc.Red(),
	gc.HSLA(0.08, 0.95, 0.55, 1),
	gc.HSLA(0.33, 0.7, 0.42, 1),
	gc.Blue(),
	gc.HSLA(0.78, 0.7, 0.6, 1),
}

func main() {
	e := &example{color: palette[0]}
	e.size = component.NewSlider(1, 40).Value(5).Step(1).Width(180).ShowValue()
	e.opacity = component.NewSlider(0.1, 1).Value(1).Step(0.05).Width(180).ShowValue()

	demo.Run("Brush", 1000, 720, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)

		canvas := elements.NewCanvas(
			func(bounds geometry.Bounds[geometry.Pixels], _ *gpui.Window) {
				e.bounds = bounds
				e.haveBox = true
			},
			func(bounds geometry.Bounds[geometry.Pixels], win *gpui.Window) {
				ox, oy := bounds.Origin.X.AsF32(), bounds.Origin.Y.AsF32()

				if e.showGrid {
					step := float32(24)
					for x := ox; x < ox+bounds.Size.Width.AsF32(); x += step {
						pb := render.NewPathBuilder()
						pb.MoveTo(geometry.Point[float32]{X: x, Y: oy})
						pb.LineTo(geometry.Point[float32]{X: x, Y: oy + bounds.Size.Height.AsF32()})
						win.PaintPath(pb.Stroke(1), bounds, t.Border.Opacity(0.5))
					}
					for y := oy; y < oy+bounds.Size.Height.AsF32(); y += step {
						pb := render.NewPathBuilder()
						pb.MoveTo(geometry.Point[float32]{X: ox, Y: y})
						pb.LineTo(geometry.Point[float32]{X: ox + bounds.Size.Width.AsF32(), Y: y})
						win.PaintPath(pb.Stroke(1), bounds, t.Border.Opacity(0.5))
					}
				}

				all := e.strokes
				if e.current != nil {
					all = append(all, *e.current)
				}
				for _, s := range all {
					if len(s.points) == 0 {
						continue
					}
					pb := render.NewPathBuilder()
					pts := make([]geometry.Point[float32], len(s.points))
					for i, p := range s.points {
						pts[i] = geometry.Point[float32]{X: ox + p.X, Y: oy + p.Y}
					}
					if len(pts) == 1 {
						pb.AddCircle(pts[0], s.size/2)
					} else {
						addRoundStroke(pb, pts, s.size/2)
					}
					win.PaintPath(pb, bounds, s.color)
				}
			})
		canvas.StyleRef().Size_Full()

		surface := elements.NewDiv().
			Relative().Flex1().MinW(demo.Len(320)).OverflowHidden().
			OnMouseDown(func(ev platform.MouseDownEvent, win *gpui.Window) {
				if ev.Button != platform.ButtonLeft {
					return
				}
				e.drawing = true
				e.current = &stroke{
					points: []geometry.Point[float32]{e.local(ev.Position)},
					color:  e.color.Opacity(e.opacity.Number()),
					size:   e.size.Number(),
				}
				win.Refresh()
			}).
			OnMouseMove(func(ev platform.MouseMoveEvent, win *gpui.Window) {
				if !e.drawing || e.current == nil {
					return
				}
				p := e.local(ev.Position)
				last := e.current.points[len(e.current.points)-1]
				if abs(p.X-last.X) >= 1 || abs(p.Y-last.Y) >= 1 {
					e.current.points = append(e.current.points, p)
					win.Refresh()
				}
			}).
			OnMouseUp(func(ev platform.MouseUpEvent, win *gpui.Window) {
				if !e.drawing {
					return
				}
				e.drawing = false
				if e.current != nil && len(e.current.points) > 1 {
					e.strokes = append(e.strokes, *e.current)
				}
				e.current = nil
				win.Refresh()
			})
		surface.StyleRef().BgColor(t.Background)
		surface.StyleRef().Border(demo.Px(1))
		surface.StyleRef().SetBorderColor(t.Border)
		surface.StyleRef().Rounded(demo.Px(10))
		surface.Child(canvas)

		swatches := elements.NewDiv().Flex().FlexWrap().Gap_2()
		for i, c := range palette {
			ix := i
			sw := elements.NewDiv().W(demo.Len(28)).H(demo.Len(28)).Rounded(demo.Px(14)).
				OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
					e.color = palette[ix]
					e.colorix = ix
					win.Refresh()
				})
			sw.StyleRef().BgColor(c)
			if ix == e.colorix {
				sw.StyleRef().Border(demo.Px(3))
				sw.StyleRef().SetBorderColor(t.Foreground)
			}
			swatches.Child(sw)
		}

		clear := component.NewButton("Clear").Variant(component.ButtonOutline).Size(component.SizeSm).
			OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				e.strokes = nil
				e.current = nil
				win.Refresh()
			})
		grid := component.NewButton("Grid").Size(component.SizeSm)
		if e.showGrid {
			grid.Variant(component.ButtonPrimary)
		} else {
			grid.Variant(component.ButtonOutline)
		}
		grid.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.showGrid = !e.showGrid
			win.Refresh()
		})

		panel := elements.NewDiv().FlexCol().W(demo.Len(260)).FlexShrink(0).Gap_4().P_4()
		panel.StyleRef().BgColor(t.MutedBackground)
		panel.StyleRef().BorderR(demo.Px(1))
		panel.StyleRef().SetBorderColor(t.Border)
		panel.Children(
			component.NewLabel("Brush").SemiBold().Size(component.SizeLg),
			component.NewLabel("Drag on the canvas to paint.").Muted().Size(component.SizeSm),
			elements.NewDiv().FlexCol().Gap_2().Child(component.NewLabel("Colour").Muted().Size(component.SizeXs)).Child(swatches),
			elements.NewDiv().FlexCol().Gap_2().Child(component.NewLabel("Size").Muted().Size(component.SizeXs)).Child(e.size),
			elements.NewDiv().FlexCol().Gap_2().Child(component.NewLabel("Opacity").Muted().Size(component.SizeXs)).Child(e.opacity),
			elements.NewDiv().Flex().Gap_2().Children(clear, grid),
			component.NewLabel(fmt.Sprintf("%d strokes", len(e.strokes))).Muted().Size(component.SizeXs),
		)

		root := elements.NewDiv().Flex().Size_Full().Children(panel, surface)
		return demo.WindowPage(w, root)
	})
}

func (e *example) local(p geometry.Point[geometry.Pixels]) geometry.Point[float32] {
	if !e.haveBox {
		return geometry.Point[float32]{X: p.X.AsF32(), Y: p.Y.AsF32()}
	}
	return geometry.Point[float32]{
		X: p.X.AsF32() - e.bounds.Origin.X.AsF32(),
		Y: p.Y.AsF32() - e.bounds.Origin.Y.AsF32(),
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// addRoundStroke appends a thick polyline as one fill path: a quad per segment
// plus a disc at every vertex. Every contour is wound the same way, so the
// nonzero fill rule merges them into a seamless stroke with round caps and
// joins. Building it this way avoids the thin notches a per-segment stroke
// leaves at shallow joins on a large brush.
func addRoundStroke(pb *render.PathBuilder, pts []geometry.Point[float32], halfW float32) {
	if halfW <= 0 || len(pts) == 0 {
		return
	}
	for i := 0; i+1 < len(pts); i++ {
		a, c := pts[i], pts[i+1]
		dx, dy := c.X-a.X, c.Y-a.Y
		l := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*halfW, dx/l*halfW
		pb.AddPolygon([]geometry.Point[float32]{
			{X: a.X - nx, Y: a.Y - ny},
			{X: c.X - nx, Y: c.Y - ny},
			{X: c.X + nx, Y: c.Y + ny},
			{X: a.X + nx, Y: a.Y + ny},
		}, true)
	}
	for _, p := range pts {
		pb.AddCircle(p, halfW)
	}
}
