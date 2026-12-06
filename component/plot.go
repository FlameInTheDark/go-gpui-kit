package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Plot renders a scatter plot with axes and optional grid on a
// custom-painted canvas (the kit plot). Points draw as filled circles
// spaced evenly along the x axis (index space) with their Value as y.
type Plot struct {
	points     []ChartPoint
	xmin, xmax float32
	ymin, ymax float32
	xset, yset bool
	pointSize  float32
	color      gc.Hsla
	showGrid   bool
	showAxes   bool
	width      float32
	height     float32

	root *elements.Div
}

// NewPlot creates an empty scatter plot with auto-fitted ranges.
func NewPlot() *Plot {
	return &Plot{
		pointSize: 4,
		width:     300,
		height:    180,
	}
}

// Points replaces the plotted points (Value is the y coordinate; points are
// spaced evenly along x by their index).
func (p *Plot) Points(pts []ChartPoint) *Plot {
	p.points = append([]ChartPoint(nil), pts...)
	return p
}

// XRange pins the x axis range; by default it auto-fits the point indices.
func (p *Plot) XRange(min, max float32) *Plot {
	p.xmin, p.xmax, p.xset = min, max, true
	return p
}

// YRange pins the y axis range; by default it auto-fits the point values.
func (p *Plot) YRange(min, max float32) *Plot {
	p.ymin, p.ymax, p.yset = min, max, true
	return p
}

// PointSize sets the point diameter in logical pixels (default 4).
func (p *Plot) PointSize(v float32) *Plot { p.pointSize = v; return p }

// Color sets the point color; the theme's Chart1 color is used when unset.
func (p *Plot) Color(c gc.Hsla) *Plot { p.color = c; return p }

// ShowGrid draws grid lines across the plot area.
func (p *Plot) ShowGrid(v ...bool) *Plot {
	if len(v) > 0 {
		p.showGrid = v[0]
	} else {
		p.showGrid = true
	}
	return p
}

// ShowAxes draws the left and bottom axis lines.
func (p *Plot) ShowAxes(v ...bool) *Plot {
	if len(v) > 0 {
		p.showAxes = v[0]
	} else {
		p.showAxes = true
	}
	return p
}

// Width sets the plot width in logical pixels (default 300).
func (p *Plot) Width(v float32) *Plot { p.width = v; return p }

// Height sets the plot height in logical pixels (default 180).
func (p *Plot) Height(v float32) *Plot { p.height = v; return p }

// ElementID implements gpui.Element.
func (p *Plot) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *Plot) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *Plot) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *Plot) Paint(w *gpui.Window) { p.root.Paint(w) }

// ranges resolves the axis ranges: pinned when set, otherwise auto-fitted
// from the data (x spans the point indices, y the values) with a small
// margin; flat ranges expand to a unit span.
func (p *Plot) ranges() (xmin, xmax, ymin, ymax float32) {
	n := len(p.points)
	xmin, xmax = 0, 1
	if n > 1 {
		xmin, xmax = expandRange(0, float32(n-1))
	}
	if p.xset {
		xmin, xmax = p.xmin, p.xmax
		if xmax <= xmin {
			xmax = xmin + 1
		}
	}
	ymin, ymax = 0, 1
	if n > 0 {
		ymin, ymax = p.points[0].Value, p.points[0].Value
		for _, pt := range p.points {
			if pt.Value < ymin {
				ymin = pt.Value
			}
			if pt.Value > ymax {
				ymax = pt.Value
			}
		}
		ymin, ymax = expandRange(ymin, ymax)
	}
	if p.yset {
		ymin, ymax = p.ymin, p.ymax
		if ymax <= ymin {
			ymax = ymin + 1
		}
	}
	return xmin, xmax, ymin, ymax
}

// expandRange pads a range by 10% (a flat range becomes a unit span).
func expandRange(min, max float32) (float32, float32) {
	if max < min {
		min, max = max, min
	}
	if max == min {
		return min - 0.5, max + 0.5
	}
	span := (max - min) * 0.1
	return min - span, max + span
}

func (p *Plot) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("plot", 0))
	st := d.StyleRef()
	st.W(px(p.width))
	st.H(px(p.height))
	canvas := elements.NewCanvas(nil, p.paint)
	cvst := canvas.StyleRef()
	cvst.W_Full()
	cvst.H_Full()
	cvst.OverflowHidden()
	d.Child(canvas)
	return d
}

func (p *Plot) paint(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	t := themed(w)
	const pad = 12
	left := bounds.Origin.X.AsF32() + pad
	top := bounds.Origin.Y.AsF32() + pad
	plotW := bounds.Size.Width.AsF32() - 2*pad
	plotH := bounds.Size.Height.AsF32() - 2*pad
	if plotW <= 1 || plotH <= 1 {
		return
	}
	bottom := top + plotH

	xmin, xmax, ymin, ymax := p.ranges()
	toX := func(v float32) float32 { return left + (v-xmin)/(xmax-xmin)*plotW }
	toY := func(v float32) float32 { return bottom - (v-ymin)/(ymax-ymin)*plotH }

	// Grid: 4 divisions in both directions.
	if p.showGrid {
		st := style.DefaultStyle()
		bg := gc.SolidBackground(t.ChartGrid)
		st.Background = &bg
		const divisions = 4
		for i := 1; i < divisions; i++ {
			x := left + plotW*float32(i)/divisions
			w.PaintQuad(st, rectAt(x, top, 1, plotH))
			y := top + plotH*float32(i)/divisions
			w.PaintQuad(st, rectAt(left, y, plotW, 1))
		}
	}
	// Axes: left + bottom edges.
	if p.showAxes {
		st := style.DefaultStyle()
		bg := gc.SolidBackground(t.Border)
		st.Background = &bg
		w.PaintQuad(st, rectAt(left, bottom-1, plotW, 1))
		w.PaintQuad(st, rectAt(left, top, 1, plotH))
	}

	if len(p.points) == 0 {
		return
	}
	color := p.color
	if color.A <= 0 {
		color = t.Chart1
	}
	radius := p.pointSize / 2
	if radius < 1 {
		radius = 1
	}
	pb := render.NewPathBuilder()
	for i, pt := range p.points {
		x := toX(float32(i))
		y := toY(pt.Value)
		pb.AddCircle(pathPt(x, y), radius)
	}
	w.PaintPath(pb, bounds, color)
}
