package component

import (
	"fmt"
	"math"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ChartType enumerates the supported chart kinds.
type ChartType int

// Chart kinds.
const (
	// ChartLine draws connected line segments through the points.
	ChartLine ChartType = iota
	// ChartBar draws vertical bars grouped per category with 40% group gaps.
	ChartBar
	// ChartPie draws one wedge per series (wedge size = series point sum).
	ChartPie
	// ChartArea draws a translucent fill below the line plus the line itself.
	ChartArea
	// ChartCandlestick draws OHLC candles (bullish green, bearish red).
	ChartCandlestick
	// ChartRadar draws one polygon per series over a radial grid.
	ChartRadar
)

// ChartPoint is one data point of a chart series. For candlestick charts the
// OHLC fields are used; when they are zero the point falls back to Value.
type ChartPoint struct {
	Label string
	Value float32
	Open  float32
	High  float32
	Low   float32
	Close float32
}

// candleOHLC resolves a point's open/high/low/close values, falling back to
// Value when the OHLC fields are unset.
func (p ChartPoint) candleOHLC() (open, high, low, close float32) {
	open, high, low, close = p.Open, p.High, p.Low, p.Close
	if open == 0 && close == 0 && high == 0 && low == 0 {
		open, high, low, close = p.Value, p.Value, p.Value, p.Value
	}
	if high == 0 {
		high = maxF(maxF(open, close), p.Value)
	}
	if low == 0 {
		low = minF(minF(open, close), p.Value)
	}
	return open, high, low, close
}

// ChartSeries is a named sequence of points with an optional color. When
// Color is unset (alpha 0) the theme's Chart1..Chart5 palette cycles.
type ChartSeries struct {
	Name   string
	Points []ChartPoint
	Color  gc.Hsla
}

// Chart renders line, bar, pie and area charts on a custom-painted canvas
// (the kit LineChart/BarChart/PieChart/AreaChart). Empty series render the
// grid and axes only.
type Chart struct {
	kind       ChartType
	series     []ChartSeries
	width      float32
	height     float32
	pad        float32
	showGrid   bool
	showAxes   bool
	showLegend bool
	showValues bool
	maxValue   float32
	gridLines  int

	root *elements.Div
}

// NewChart creates a chart of the given kind from the series list.
func NewChart(kind ChartType, series []ChartSeries) *Chart {
	return &Chart{
		kind:      kind,
		series:    append([]ChartSeries(nil), series...),
		width:     300,
		height:    180,
		pad:       12,
		gridLines: 4,
	}
}

// Width sets the chart width in logical pixels (default 300).
func (c *Chart) Width(v float32) *Chart { c.width = v; return c }

// FullWidth makes the chart fill its container instead of using a fixed
// width. The canvas then follows the container's width.
func (c *Chart) FullWidth() *Chart { c.width = 0; return c }

// Height sets the chart height in logical pixels (default 180); the legend
// and value label rows carve into it.
func (c *Chart) Height(v float32) *Chart { c.height = v; return c }

// Padding sets the inset between the canvas edge and the plot area
// (default 12).
func (c *Chart) Padding(v float32) *Chart { c.pad = v; return c }

// ShowGrid draws horizontal grid lines across the plot area.
func (c *Chart) ShowGrid(v ...bool) *Chart {
	if len(v) > 0 {
		c.showGrid = v[0]
	} else {
		c.showGrid = true
	}
	return c
}

// ShowAxes draws the bottom and left axis lines.
func (c *Chart) ShowAxes(v ...bool) *Chart {
	if len(v) > 0 {
		c.showAxes = v[0]
	} else {
		c.showAxes = true
	}
	return c
}

// ShowLegend draws the color chip + name legend below the plot.
func (c *Chart) ShowLegend(v ...bool) *Chart {
	if len(v) > 0 {
		c.showLegend = v[0]
	} else {
		c.showLegend = true
	}
	return c
}

// ShowValues shows value labels: a value row under the bar categories and
// percentages next to the pie legend entries.
func (c *Chart) ShowValues(v ...bool) *Chart {
	if len(v) > 0 {
		c.showValues = v[0]
	} else {
		c.showValues = true
	}
	return c
}

// MaxValue pins the value scale; when 0 (default) the scale auto-fits the
// largest point across all series.
func (c *Chart) MaxValue(v float32) *Chart { c.maxValue = v; return c }

// GridLines sets the number of horizontal grid divisions (default 4).
func (c *Chart) GridLines(n int) *Chart { c.gridLines = n; return c }

// ElementID implements gpui.Element.
func (c *Chart) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Chart) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Chart) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Chart) Paint(w *gpui.Window) { c.root.Paint(w) }

// paletteColor cycles the theme's Chart1..Chart5 palette.
func paletteColor(i int, t *theme.Theme) gc.Hsla {
	switch ((i % 5) + 5) % 5 {
	case 0:
		return t.Chart1
	case 1:
		return t.Chart2
	case 2:
		return t.Chart3
	case 3:
		return t.Chart4
	default:
		return t.Chart5
	}
}

// seriesColor resolves the draw color for series i: the explicit color or
// the theme's Chart1..Chart5 cycle.
func (c *Chart) seriesColor(i int, t *theme.Theme) gc.Hsla {
	if i >= 0 && i < len(c.series) && c.series[i].Color.A > 0 {
		return c.series[i].Color
	}
	return paletteColor(i, t)
}

// valueMax resolves the scale maximum: the pinned value or the largest point.
func (c *Chart) valueMax() float32 {
	if c.maxValue > 0 {
		return c.maxValue
	}
	max := float32(0)
	for _, s := range c.series {
		for _, p := range s.Points {
			if p.Value > max {
				max = p.Value
			}
		}
	}
	if max <= 0 {
		return 1
	}
	return max
}

// valueDomain resolves the value scale for line/bar/area charts. Zero is
// always part of the domain so the baseline stays meaningful with negative
// values; the top is the pinned value or the largest point. An all-zero
// domain expands to 0..1.
func (c *Chart) valueDomain() (lo, hi float32) {
	if c.maxValue > 0 {
		return 0, c.maxValue
	}
	hi = 0
	for _, s := range c.series {
		for _, p := range s.Points {
			if p.Value > hi {
				hi = p.Value
			}
			if p.Value < lo {
				lo = p.Value
			}
		}
	}
	if hi == lo {
		hi = 1
	}
	return lo, hi
}

// categories returns the longest series length (bar categories).
func (c *Chart) categories() int {
	n := 0
	for _, s := range c.series {
		if len(s.Points) > n {
			n = len(s.Points)
		}
	}
	return n
}

func (c *Chart) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("chart", c.kind))
	st := d.StyleRef()
	st.FlexCol()
	if c.width > 0 {
		st.W(px(c.width))
	} else {
		st.W_Full()
	}
	st.H(px(c.height))
	canvas := elements.NewCanvas(nil, c.paint)
	cvst := canvas.StyleRef()
	cvst.Flex1()
	cvst.W_Full()
	cvst.OverflowHidden()
	d.Child(canvas)
	if c.showValues && c.kind == ChartBar {
		if row := c.buildValuesRow(w); row != nil {
			d.Child(row)
		}
	}
	if c.showLegend && len(c.series) > 0 {
		d.Child(c.buildLegend(w))
	}
	return d
}

// buildValuesRow renders the per-category value labels aligned under the bar
// bands (the row is inset by the chart padding, matching the plot area).
func (c *Chart) buildValuesRow(w *gpui.Window) *elements.Div {
	nCat := c.categories()
	if nCat == 0 {
		return nil
	}
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("chart-values", c.kind))
	rst := row.StyleRef()
	rst.Flex()
	rst.W_Full()
	rst.H(px(14))
	rst.Px(def(c.pad))
	for i := 0; i < nCat; i++ {
		label := c.categoryLabel(i)
		cell := elements.NewDiv()
		cell.ID(idFor("chart-value", i))
		cst := cell.StyleRef()
		cst.Flex1()
		cst.JustifyCenter()
		cst.TextColor(t.MutedForeground)
		cst.TextSize(abs(t.FontSizeXs))
		cell.Child(elements.NewText(label))
		row.Child(cell)
	}
	return row
}

// categoryLabel picks the label of the first series that defines point i.
func (c *Chart) categoryLabel(i int) string {
	for _, s := range c.series {
		if i < len(s.Points) && s.Points[i].Label != "" {
			return s.Points[i].Label
		}
	}
	return ""
}

// buildLegend renders the color chip + name legend. Pie charts show one entry
// per wedge and append the share percentage when values are shown.
func (c *Chart) buildLegend(w *gpui.Window) *elements.Div {
	t := themed(w)
	items := c.legendItems(t)
	row := elements.NewDiv()
	row.ID(idFor("chart-legend", c.kind))
	rst := row.StyleRef()
	rst.Flex()
	rst.SetFlexWrap()
	rst.ItemsCenter()
	rst.JustifyCenter()
	rst.SetGapX(def(12))
	rst.SetGapY(def(4))
	rst.W_Full()
	rst.Py(def(2))
	for i, it := range items {
		item := elements.NewDiv()
		item.ID(idFor("chart-legend-item", i))
		ist := item.StyleRef()
		ist.Flex()
		ist.ItemsCenter()
		ist.FlexNone()
		ist.SetGap(def(5))
		chip := elements.NewDiv()
		chip.ID(idFor("chart-legend-chip", i))
		cpst := chip.StyleRef()
		cpst.W(px(10))
		cpst.H(px(10))
		cpst.Rounded(abs(2))
		cpst.BgColor(it.color)
		item.Child(chip)
		ld := labelText(it.label, t.MutedForeground, t.FontSizeXs)
		ld.StyleRef().WhitespaceNowrap()
		item.Child(ld)
		row.Child(item)
	}
	return row
}

// legendItem is one resolved legend chip.
type legendItem struct {
	label string
	color gc.Hsla
}

// legendItems resolves the legend entries: one per wedge for pie charts and
// one per series for every other kind.
func (c *Chart) legendItems(t *theme.Theme) []legendItem {
	if c.kind == ChartPie {
		slices := c.pieSlices(t)
		total := float32(0)
		for _, sl := range slices {
			if sl.value > 0 {
				total += sl.value
			}
		}
		items := make([]legendItem, 0, len(slices))
		for _, sl := range slices {
			label := sl.label
			if c.showValues && total > 0 {
				label = fmt.Sprintf("%s %.0f%%", label, sl.value/total*100)
			}
			items = append(items, legendItem{label: label, color: sl.color})
		}
		return items
	}
	items := make([]legendItem, 0, len(c.series))
	for i, s := range c.series {
		items = append(items, legendItem{label: s.Name, color: c.seriesColor(i, t)})
	}
	return items
}

func (c *Chart) paint(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	t := themed(w)
	pad := c.pad
	if pad < 2 {
		pad = 2
	}
	left := bounds.Origin.X.AsF32() + pad
	top := bounds.Origin.Y.AsF32() + pad
	plotW := bounds.Size.Width.AsF32() - 2*pad
	plotH := bounds.Size.Height.AsF32() - 2*pad
	if plotW <= 1 || plotH <= 1 {
		return
	}
	bottom := top + plotH

	// Grid: horizontal lines (n divisions).
	if c.showGrid && c.gridLines > 1 {
		st := style.DefaultStyle()
		bg := gc.SolidBackground(t.ChartGrid)
		st.Background = &bg
		for i := 1; i < c.gridLines; i++ {
			y := top + plotH*float32(i)/float32(c.gridLines)
			w.PaintQuad(st, rectAt(left, y, plotW, 1))
		}
	}
	// Axes: bottom + left edges.
	if c.showAxes {
		st := style.DefaultStyle()
		bg := gc.SolidBackground(t.Border)
		st.Background = &bg
		w.PaintQuad(st, rectAt(left, bottom-1, plotW, 1))
		w.PaintQuad(st, rectAt(left, top, 1, plotH))
	}

	switch c.kind {
	case ChartLine, ChartArea:
		c.paintLine(bounds, w, left, top, plotW, plotH, c.kind == ChartArea)
	case ChartBar:
		c.paintBar(bounds, w, left, top, plotW, plotH)
	case ChartPie:
		c.paintPie(bounds, w, left, top, plotW, plotH)
	case ChartCandlestick:
		c.paintCandlestick(bounds, w, left, top, plotW, plotH)
	case ChartRadar:
		c.paintRadar(bounds, w, left, top, plotW, plotH)
	}
}

// paintLine draws the connected line segments (and the translucent fill for
// area charts) for every series. The value domain always includes zero, so
// negative values are scaled correctly; the area fill closes on the zero
// baseline rather than the plot bottom.
func (c *Chart) paintLine(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window, left, top, plotW, plotH float32, area bool) {
	lo, hi := c.valueDomain()
	span := hi - lo
	if span == 0 {
		span = 1
	}
	zeroY := top + hi/span*plotH
	for si, s := range c.series {
		n := len(s.Points)
		if n == 0 {
			continue
		}
		col := c.seriesColor(si, themed(w))
		step := float32(0)
		if n > 1 {
			step = plotW / float32(n-1)
		}
		pxAt := func(i int) (float32, float32) {
			x := left + plotW/2
			if n > 1 {
				x = left + step*float32(i)
			}
			y := top + (hi-s.Points[i].Value)/span*plotH
			return x, y
		}
		if area && n > 1 {
			pb := render.NewPathBuilder()
			x0, y0 := pxAt(0)
			pb.MoveTo(pathPt(x0, y0))
			for i := 1; i < n; i++ {
				x, y := pxAt(i)
				pb.LineTo(pathPt(x, y))
			}
			xl, _ := pxAt(n - 1)
			pb.LineTo(pathPt(xl, zeroY))
			pb.LineTo(pathPt(x0, zeroY))
			pb.Close()
			w.PaintPath(pb, bounds, col.Opacity(0.25))
		}
		if n > 1 {
			pb := render.NewPathBuilder()
			x0, y0 := pxAt(0)
			pb.MoveTo(pathPt(x0, y0))
			for i := 1; i < n; i++ {
				x, y := pxAt(i)
				pb.LineTo(pathPt(x, y))
			}
			w.PaintPath(pb.Stroke(2), bounds, col)
		} else {
			// Single point: draw a centered dot.
			pb := render.NewPathBuilder()
			x, y := pxAt(0)
			pb.AddCircle(pathPt(x, y), 3)
			w.PaintPath(pb, bounds, col)
		}
	}
}

// paintBar draws vertical bars: categories divide the plot width into equal
// bands; each band holds the series group at 60% width with 40% gap. Bars
// grow up from the zero baseline for positive values and down for negative.
func (c *Chart) paintBar(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window, left, top, plotW, plotH float32) {
	nCat := c.categories()
	nSeries := len(c.series)
	if nCat == 0 || nSeries == 0 {
		return
	}
	lo, hi := c.valueDomain()
	span := hi - lo
	if span == 0 {
		span = 1
	}
	zeroY := top + hi/span*plotH
	band := plotW / float32(nCat)
	groupW := band * 0.6
	barW := groupW / float32(nSeries)
	if barW < 1 {
		barW = 1
	}
	for si, s := range c.series {
		col := c.seriesColor(si, themed(w))
		for i, p := range s.Points {
			if i >= nCat || p.Value == 0 {
				continue
			}
			h := absF(p.Value) / span * plotH
			x := left + band*float32(i) + (band-groupW)/2 + float32(si)*barW
			y := zeroY - h
			r := barW / 4
			if r > 2 {
				r = 2
			}
			corners := geometry.CornersAbsolute{TopLeft: abs(r), TopRight: abs(r)}
			if p.Value < 0 {
				y = zeroY
				corners = geometry.CornersAbsolute{BottomLeft: abs(r), BottomRight: abs(r)}
			}
			st := style.DefaultStyle()
			bg := gc.SolidBackground(col)
			st.Background = &bg
			st.CornerRadii = corners
			w.PaintQuad(st, rectAt(x, y, barW, h))
		}
	}
}

// pieSlice is one wedge of a pie chart.
type pieSlice struct {
	label string
	value float32
	color gc.Hsla
}

// pieSlices flattens the series into wedges. Every point contributes one
// wedge (pie semantics); a series that holds a single point keeps
// its series name and color, so both one-series/many-point and
// many-series/one-point charts render correctly.
func (c *Chart) pieSlices(t *theme.Theme) []pieSlice {
	slices := make([]pieSlice, 0)
	for si, s := range c.series {
		for _, p := range s.Points {
			label := p.Label
			if label == "" {
				label = s.Name
			}
			var col gc.Hsla
			switch {
			case s.Color.A > 0:
				col = s.Color
			case len(s.Points) == 1:
				col = c.seriesColor(si, t)
			default:
				col = paletteColor(len(slices), t)
			}
			slices = append(slices, pieSlice{label: label, value: p.Value, color: col})
		}
	}
	return slices
}

// paintPie draws one filled wedge per slice. Wedge angles span the slice's
// share of the positive total; a single 100% slice renders a full circle.
func (c *Chart) paintPie(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window, left, top, plotW, plotH float32) {
	t := themed(w)
	slices := c.pieSlices(t)
	total := float32(0)
	for _, sl := range slices {
		if sl.value > 0 {
			total += sl.value
		}
	}
	if total <= 0 {
		return
	}
	cx := left + plotW/2
	cy := top + plotH/2
	r := minF(plotW, plotH)/2 - 2
	if r < 4 {
		return
	}
	angle := float32(-math.Pi / 2)
	for _, sl := range slices {
		if sl.value <= 0 {
			continue
		}
		frac := sl.value / total
		if frac <= 0 {
			continue
		}
		span := frac * float32(2*math.Pi)
		pb := render.NewPathBuilder()
		if frac >= 0.999 {
			pb.AddCircle(pathPt(cx, cy), r)
		} else {
			pb.MoveTo(pathPt(cx, cy))
			pb.LineTo(pathPtF(float64(cx+r*cosf(angle)), float64(cy+r*sinf(angle))))
			steps := int(frac * 96)
			if steps < 8 {
				steps = 8
			}
			for k := 1; k <= steps; k++ {
				a := angle + span*float32(k)/float32(steps)
				pb.LineTo(pathPtF(float64(cx+r*cosf(a)), float64(cy+r*sinf(a))))
			}
			pb.Close()
		}
		w.PaintPath(pb, bounds, sl.color)
		angle += span
	}
}

// minF returns the smaller of two float32 values.
// paintCandlestick draws OHLC candles scaled to the combined high/low range.
func (c *Chart) paintCandlestick(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window, left, top, plotW, plotH float32) {
	nCat := c.categories()
	if nCat == 0 {
		return
	}
	t := themed(w)
	minV, maxV := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, s := range c.series {
		for _, p := range s.Points {
			_, high, low, _ := p.candleOHLC()
			if high > maxV {
				maxV = high
			}
			if low < minV {
				minV = low
			}
		}
	}
	if maxV <= minV {
		maxV = minV + 1
	}
	span := maxV - minV
	band := plotW / float32(nCat)
	bodyW := band * 0.55
	if bodyW < 2 {
		bodyW = 2
	}
	if bodyW > 18 {
		bodyW = 18
	}
	yOf := func(v float32) float32 {
		return top + plotH*(1-(v-minV)/span)
	}
	for _, s := range c.series {
		for i, p := range s.Points {
			if i >= nCat {
				continue
			}
			open, high, low, close := p.candleOHLC()
			cx := left + band*float32(i) + band/2
			col := t.ChartBullish
			if close < open {
				col = t.ChartBearish
			}
			wick := render.NewPathBuilder()
			wick.MoveTo(geometry.Point[float32]{X: cx, Y: yOf(high)})
			wick.LineTo(geometry.Point[float32]{X: cx, Y: yOf(low)})
			w.PaintPath(wick.Stroke(1), bounds, col)
			yOpen, yClose := yOf(open), yOf(close)
			bodyTop := minF(yOpen, yClose)
			bodyH := absF(yOpen - yClose)
			if bodyH < 1 {
				bodyH = 1
			}
			st := style.DefaultStyle()
			bg := gc.SolidBackground(col)
			st.Background = &bg
			w.PaintQuad(st, rectAt(cx-bodyW/2, bodyTop, bodyW, bodyH))
		}
	}
}

// paintRadar draws the radial grid, axes and one filled polygon per series.
func (c *Chart) paintRadar(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window, left, top, plotW, plotH float32) {
	n := c.categories()
	if n < 3 {
		return
	}
	t := themed(w)
	cx := left + plotW/2
	cy := top + plotH/2
	r := minF(plotW, plotH)/2 - 6
	if r < 8 {
		return
	}
	levels := c.gridLines
	if levels < 2 {
		levels = 4
	}
	vertex := func(i int, radius float32) geometry.Point[float32] {
		a := -math.Pi/2 + float64(i)*2*math.Pi/float64(n)
		return geometry.Point[float32]{X: cx + radius*float32(math.Cos(a)), Y: cy + radius*float32(math.Sin(a))}
	}
	for l := 1; l <= levels; l++ {
		ring := render.NewPathBuilder()
		for i := 0; i < n; i++ {
			p := vertex(i, r*float32(l)/float32(levels))
			if i == 0 {
				ring.MoveTo(p)
			} else {
				ring.LineTo(p)
			}
		}
		ring.Close()
		w.PaintPath(ring.Stroke(1), bounds, t.ChartGrid)
	}
	for i := 0; i < n; i++ {
		p := vertex(i, r)
		axis := render.NewPathBuilder()
		axis.MoveTo(geometry.Point[float32]{X: cx, Y: cy})
		axis.LineTo(p)
		w.PaintPath(axis.Stroke(1), bounds, t.ChartGrid)
	}
	max := c.valueMax()
	for si, s := range c.series {
		col := c.seriesColor(si, t)
		fill := render.NewPathBuilder()
		for i := 0; i < n; i++ {
			v := float32(0)
			if i < len(s.Points) {
				v = s.Points[i].Value
			}
			rad := r * (v / max)
			rad = clampF(rad, 0, r)
			p := vertex(i, rad)
			if i == 0 {
				fill.MoveTo(p)
			} else {
				fill.LineTo(p)
			}
		}
		fill.Close()
		w.PaintPath(fill, bounds, col.Opacity(0.18))
		line := render.NewPathBuilder()
		for i := 0; i < n; i++ {
			v := float32(0)
			if i < len(s.Points) {
				v = s.Points[i].Value
			}
			rad := clampF(r*(v/max), 0, r)
			p := vertex(i, rad)
			if i == 0 {
				line.MoveTo(p)
			} else {
				line.LineTo(p)
			}
		}
		line.Close()
		w.PaintPath(line.Stroke(2), bounds, col)
		if c.showValues {
			st := style.DefaultStyle()
			bg := gc.SolidBackground(col)
			st.Background = &bg
			for i := 0; i < n; i++ {
				v := float32(0)
				if i < len(s.Points) {
					v = s.Points[i].Value
				}
				p := vertex(i, clampF(r*(v/max), 0, r))
				w.PaintQuad(st, rectAt(p.X-2, p.Y-2, 4, 4))
			}
		}
	}
}

func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func absF(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}

// cosf wraps math.Cos for float32 values.
func cosf(v float32) float32 { return float32(math.Cos(float64(v))) }

// sinf wraps math.Sin for float32 values.
func sinf(v float32) float32 { return float32(math.Sin(float64(v))) }

// pathPt builds a path-builder point from absolute pixel coordinates.
func pathPt(x, y float32) geometry.Point[float32] {
	return geometry.Point[float32]{X: x, Y: y}
}

// pathPtF builds a path-builder point from float64 coordinates.
func pathPtF(x, y float64) geometry.Point[float32] {
	return geometry.Point[float32]{X: float32(x), Y: float32(y)}
}

// rectAt builds absolute pixel bounds (used by canvas painters).
func rectAt(x, y, w, h float32) geometry.Bounds[geometry.Pixels] {
	return geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{X: geometry.Px(x), Y: geometry.Px(y)},
		Size:   geometry.Size[geometry.Pixels]{Width: geometry.Px(w), Height: geometry.Px(h)},
	}
}
