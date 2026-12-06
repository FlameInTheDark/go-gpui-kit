package component

import (
	"fmt"
	"image"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ColorPicker is a wheel-less HSL color picker (the kit color_picker): a
// saturation/lightness gradient area, a hue bar, an alpha bar and a hex read
// out. Dragging or clicking a control updates the color and fires OnChange.
type ColorPicker struct {
	h, s, l, a float32
	width      float32
	showHex    bool
	onChange   func(c gc.Hsla, w *gpui.Window)

	// paint-time control bounds (absolute window pixels) used to map
	// pointer positions onto picker values.
	areaBounds  geometry.Bounds[geometry.Pixels]
	hueBounds   geometry.Bounds[geometry.Pixels]
	alphaBounds geometry.Bounds[geometry.Pixels]

	// raster caches; PaintImage keys on the buffer identity, so a cache is
	// rebuilt only when its inputs change.
	areaImg  *image.RGBA
	areaHue  int
	hueImg   *image.RGBA
	alphaImg *image.RGBA
	alphaKey uint32

	root *elements.Div
}

// NewColorPicker creates a picker initialized with a blue tone.
func NewColorPicker() *ColorPicker {
	return &ColorPicker{
		h:     217.0 / 360.0,
		s:     0.85,
		l:     0.6,
		a:     1,
		width: 240,
	}
}

// Color sets the picked color (fluent form of SetColor).
func (p *ColorPicker) Color(c gc.Hsla) *ColorPicker {
	p.SetColor(c)
	return p
}

// SetColor replaces the picked color without firing OnChange.
func (p *ColorPicker) SetColor(c gc.Hsla) {
	cl := gc.HSLA(c.H, c.S, c.L, c.A)
	p.h, p.s, p.l, p.a = cl.H, cl.S, cl.L, cl.A
}

// Current returns the picked color.
func (p *ColorPicker) Current() gc.Hsla { return gc.HSLA(p.h, p.s, p.l, p.a) }

// OnChange registers the handler fired when a picker control changes the
// color.
func (p *ColorPicker) OnChange(f func(c gc.Hsla, w *gpui.Window)) *ColorPicker {
	p.onChange = f
	return p
}

// ShowHex shows the color swatch + hex value row below the bars.
func (p *ColorPicker) ShowHex(v ...bool) *ColorPicker {
	if len(v) > 0 {
		p.showHex = v[0]
	} else {
		p.showHex = true
	}
	return p
}

// Width sets the picker width in logical pixels (default 240).
func (p *ColorPicker) Width(v float32) *ColorPicker { p.width = v; return p }

// HexString formats the current color as #rrggbb (+#rrggbbaa when
// translucent).
func (p *ColorPicker) HexString() string {
	c := p.Current().ToRgb()
	b8 := func(v float32) int { return int(v*255 + 0.5) }
	if p.a < 1 {
		return fmt.Sprintf("#%02x%02x%02x%02x", b8(c.R), b8(c.G), b8(c.B), b8(c.A))
	}
	return fmt.Sprintf("#%02x%02x%02x", b8(c.R), b8(c.G), b8(c.B))
}

// clampUnit clamps v into [0, 1].
func clampUnit(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ElementID implements gpui.Element.
func (p *ColorPicker) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *ColorPicker) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *ColorPicker) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *ColorPicker) Paint(w *gpui.Window) { p.root.Paint(w) }

func (p *ColorPicker) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("color-picker", 0))
	st := d.StyleRef()
	st.FlexCol()
	st.W(px(p.width))
	st.P(def(12))
	st.SetGap(def(8))
	d.Child(p.buildArea(w))
	d.Child(p.buildBar(w, "color-hue", func(b geometry.Bounds[geometry.Pixels], wp *gpui.Window) {
		p.hueBounds = b
		p.paintHue(b, wp)
	}, func(pos geometry.Point[geometry.Pixels], wp *gpui.Window) { p.pickHue(pos, wp) }))
	d.Child(p.buildBar(w, "color-alpha", func(b geometry.Bounds[geometry.Pixels], wp *gpui.Window) {
		p.alphaBounds = b
		p.paintAlpha(b, wp)
	}, func(pos geometry.Point[geometry.Pixels], wp *gpui.Window) { p.pickAlpha(pos, wp) }))
	if p.showHex {
		d.Child(p.buildHexRow(w))
	}
	return d
}

// buildArea renders the saturation/lightness gradient area with its pointer
// handlers.
func (p *ColorPicker) buildArea(w *gpui.Window) *elements.Div {
	wrap := elements.NewDiv()
	wrap.ID(idFor("color-area", 0))
	wst := wrap.StyleRef()
	wst.W_Full()
	wst.H(px(150))
	wst.Rounded(abs(6))
	wst.OverflowHidden()
	wrap.OnMouseDown(func(ev platform.MouseDownEvent, wp *gpui.Window) { p.pickSL(ev.Position, wp) })
	wrap.OnMouseMove(func(ev platform.MouseMoveEvent, wp *gpui.Window) {
		if ev.Dragging() {
			p.pickSL(ev.Position, wp)
		}
	})
	canvas := elements.NewCanvas(nil, func(b geometry.Bounds[geometry.Pixels], wp *gpui.Window) {
		p.areaBounds = b
		p.paintArea(b, wp)
	})
	cvst := canvas.StyleRef()
	cvst.W_Full()
	cvst.H_Full()
	wrap.Child(canvas)
	return wrap
}

// buildBar renders a slider-style control (hue or alpha) with pointer
// handlers around its canvas.
func (p *ColorPicker) buildBar(w *gpui.Window, key string, paint func(geometry.Bounds[geometry.Pixels], *gpui.Window), pick func(geometry.Point[geometry.Pixels], *gpui.Window)) *elements.Div {
	wrap := elements.NewDiv()
	wrap.ID(idFor(key, 0))
	wst := wrap.StyleRef()
	wst.W_Full()
	wst.H(px(12))
	wst.Rounded(abs(6))
	wst.OverflowHidden()
	wrap.OnMouseDown(func(ev platform.MouseDownEvent, wp *gpui.Window) { pick(ev.Position, wp) })
	wrap.OnMouseMove(func(ev platform.MouseMoveEvent, wp *gpui.Window) {
		if ev.Dragging() {
			pick(ev.Position, wp)
		}
	})
	canvas := elements.NewCanvas(nil, paint)
	cvst := canvas.StyleRef()
	cvst.W_Full()
	cvst.H_Full()
	wrap.Child(canvas)
	return wrap
}

// buildHexRow renders the swatch + read-only hex value of the picked color.
func (p *ColorPicker) buildHexRow(w *gpui.Window) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("color-hex", 0))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(8))
	swatch := elements.NewDiv()
	swatch.ID(idFor("color-swatch", 0))
	sst := swatch.StyleRef()
	sst.W(px(16))
	sst.H(px(16))
	sst.Rounded(abs(4))
	sst.BgColor(p.Current())
	sst.SetBorderColor(t.Border)
	sst.Border(abs(1))
	row.Child(swatch)
	hex := labelText(p.HexString(), t.MutedForeground, t.FontSizeXs)
	hex.ID(idFor("color-hex-value", 0))
	row.Child(hex)
	return row
}

// pointerFraction maps an absolute pointer position onto the 0..1 fraction
// of the given control bounds.
func (p *ColorPicker) pointerFraction(pos geometry.Point[geometry.Pixels], b geometry.Bounds[geometry.Pixels]) float32 {
	w := b.Size.Width.AsF32()
	if w <= 0 {
		return 0
	}
	return clampUnit((pos.X.AsF32() - b.Origin.X.AsF32()) / w)
}

// emitChange fires OnChange with the current color and refreshes the window.
func (p *ColorPicker) emitChange(w *gpui.Window) {
	if p.onChange != nil {
		p.onChange(p.Current(), w)
	}
	w.Refresh()
}

// pickSL maps the pointer onto the saturation (x) and lightness (y) axes.
func (p *ColorPicker) pickSL(pos geometry.Point[geometry.Pixels], w *gpui.Window) {
	b := p.areaBounds
	wv, hv := b.Size.Width.AsF32(), b.Size.Height.AsF32()
	if wv <= 0 || hv <= 0 {
		return
	}
	p.s = clampUnit((pos.X.AsF32() - b.Origin.X.AsF32()) / wv)
	p.l = clampUnit(1 - (pos.Y.AsF32()-b.Origin.Y.AsF32())/hv)
	p.emitChange(w)
}

// pickHue maps the pointer onto the hue bar.
func (p *ColorPicker) pickHue(pos geometry.Point[geometry.Pixels], w *gpui.Window) {
	p.h = p.pointerFraction(pos, p.hueBounds)
	p.emitChange(w)
}

// pickAlpha maps the pointer onto the alpha bar.
func (p *ColorPicker) pickAlpha(pos geometry.Point[geometry.Pixels], w *gpui.Window) {
	p.a = p.pointerFraction(pos, p.alphaBounds)
	p.emitChange(w)
}

// paintArea draws the saturation/lightness gradient (cached per hue) and the
// double-ring cursor at the current s/l position.
func (p *ColorPicker) paintArea(b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	w.PaintImage(b, geometry.AllCorners(geometry.Px(6)), p.areaImage(), false)
	bw := b.Size.Width.AsF32()
	bh := b.Size.Height.AsF32()
	if bw <= 0 || bh <= 0 {
		return
	}
	cx := b.Origin.X.AsF32() + p.s*bw
	cy := b.Origin.Y.AsF32() + (1-p.l)*bh
	dark := gc.Hsla{H: 0, S: 0, L: 0, A: 0.45}
	w.PaintQuad(ringQuad(1, dark, 6), rectAt(cx-6, cy-6, 12, 12))
	white := gc.Hsla{H: 0, S: 0, L: 1, A: 1}
	w.PaintQuad(ringQuad(2, white, 4), rectAt(cx-4, cy-4, 8, 8))
}

// paintHue draws the rainbow hue bar and its cursor.
func (p *ColorPicker) paintHue(b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	w.PaintImage(b, geometry.AllCorners(geometry.Px(6)), p.hueImage(), false)
	p.paintBarCursor(b, w, p.h)
}

// paintAlpha draws the opaque backdrop with the current color's alpha ramp
// and its cursor.
func (p *ColorPicker) paintAlpha(b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	t := themed(w)
	base := style.DefaultStyle()
	bg := gc.SolidBackground(t.MutedBackground)
	base.Background = &bg
	w.PaintQuad(base, b)
	w.PaintImage(b, geometry.AllCorners(geometry.Px(6)), p.alphaImage(), false)
	p.paintBarCursor(b, w, p.a)
}

// paintBarCursor draws the white ring cursor at the given bar fraction.
func (p *ColorPicker) paintBarCursor(b geometry.Bounds[geometry.Pixels], w *gpui.Window, frac float32) {
	bw := b.Size.Width.AsF32()
	if bw <= 0 {
		return
	}
	x := b.Origin.X.AsF32() + clampUnit(frac)*bw
	y := b.Origin.Y.AsF32()
	white := gc.Hsla{H: 0, S: 0, L: 1, A: 1}
	w.PaintQuad(ringQuad(2, white, 3), rectAt(x-3, y-2, 6, 16))
}

// ringQuad builds a border-only quad style (a ring).
func ringQuad(width float32, col gc.Hsla, radius float32) style.Style {
	st := style.DefaultStyle()
	st.BorderColor = &col
	st.BorderWidths = geometry.EdgesAbsolute{
		Top: abs(width), Right: abs(width), Bottom: abs(width), Left: abs(width),
	}
	st.CornerRadii = geometry.CornersAbsolute{
		TopLeft: abs(radius), TopRight: abs(radius),
		BottomRight: abs(radius), BottomLeft: abs(radius),
	}
	return st
}

// rasterRamp builds a 1px-high horizontal gradient image sampled by f.
func rasterRamp(steps int, f func(t float32) gc.Hsla) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, steps, 1))
	for x := 0; x < steps; x++ {
		c := f(float32(x) / float32(steps-1)).ToRgb()
		writeRGBA(img, x, 0, c)
	}
	return img
}

// areaImage builds (or returns the cached) saturation/lightness gradient for
// the current hue.
func (p *ColorPicker) areaImage() *image.RGBA {
	key := int(p.h * 720)
	if p.areaImg != nil && p.areaHue == key {
		return p.areaImg
	}
	const n = 128
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		l := 1 - float32(y)/float32(n-1)
		for x := 0; x < n; x++ {
			s := float32(x) / float32(n-1)
			c := gc.HSLA(p.h, s, l, 1).ToRgb()
			writeRGBA(img, x, y, c)
		}
	}
	p.areaImg, p.areaHue = img, key
	return img
}

// hueImage builds (or returns the cached) rainbow hue ramp.
func (p *ColorPicker) hueImage() *image.RGBA {
	if p.hueImg != nil {
		return p.hueImg
	}
	p.hueImg = rasterRamp(256, func(t float32) gc.Hsla {
		return gc.HSLA(t, 1, 0.5, 1)
	})
	return p.hueImg
}

// alphaImage builds (or returns the cached) alpha ramp of the current color.
func (p *ColorPicker) alphaImage() *image.RGBA {
	key := uint32(p.h*720)<<16 | uint32(p.s*255)<<8 | uint32(p.l*255)
	if p.alphaImg != nil && p.alphaKey == key {
		return p.alphaImg
	}
	h, s, l := p.h, p.s, p.l
	p.alphaImg = rasterRamp(256, func(t float32) gc.Hsla {
		return gc.HSLA(h, s, l, t)
	})
	p.alphaKey = key
	return p.alphaImg
}

// writeRGBA writes a float color into an RGBA buffer.
func writeRGBA(img *image.RGBA, x, y int, c gc.Rgba) {
	i := (y-img.Rect.Min.Y)*img.Stride + (x-img.Rect.Min.X)*4
	img.Pix[i] = uint8(c.R*255 + 0.5)
	img.Pix[i+1] = uint8(c.G*255 + 0.5)
	img.Pix[i+2] = uint8(c.B*255 + 0.5)
	img.Pix[i+3] = uint8(c.A*255 + 0.5)
}
