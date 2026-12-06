package component

import (
	"strconv"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// Slider renders a horizontal slider (the kit slider): a rounded track
// with a filled portion up to the thumb. Pointer press, move and release
// set the value from the x position (clamped to the track, snapped to the
// step when one is set). The track, fill and thumb are painted through an
// elements.Canvas.
type Slider struct {
	min, max  float32
	value     float32
	step      float32 // 0 = continuous
	disabled  bool
	width     float32
	height    float32
	showValue bool
	onChange  func(v float32, w *gpui.Window)

	dragging  bool
	bounds    geometry.Bounds[geometry.Pixels]
	hasBounds bool

	root *elements.Div
}

// NewSlider creates a horizontal slider over the given range with the
// value clamped into it.
func NewSlider(min, max float32) *Slider {
	if max < min {
		min, max = max, min
	}
	return &Slider{min: min, max: max, value: min, width: 160, height: 24}
}

// Value sets the slider value (clamped to the range).
func (s *Slider) Value(v float32) *Slider { s.SetValue(v); return s }

// Number reports the current value.
func (s *Slider) Number() float32 { return s.value }

// SetValue sets the slider value (clamped to the range).
func (s *Slider) SetValue(v float32) {
	if v < s.min {
		v = s.min
	}
	if v > s.max {
		v = s.max
	}
	s.value = v
}

// Step sets the value increment (0 = continuous).
func (s *Slider) Step(v float32) *Slider { s.step = v; return s }

// OnChange registers the handler fired whenever the value changes while
// dragging. Disabled sliders do not fire it.
func (s *Slider) OnChange(f func(v float32, w *gpui.Window)) *Slider { s.onChange = f; return s }

// Disabled implements Disableable.
func (s *Slider) Disabled() bool { return s.disabled }

// SetDisabled implements Disableable.
func (s *Slider) SetDisabled(v bool) { s.disabled = v; s.dragging = false }

// Width sets the slider width in logical pixels (default 160).
func (s *Slider) Width(v float32) *Slider { s.width = v; return s }

// Height sets the slider height in logical pixels (default 24).
func (s *Slider) Height(v float32) *Slider { s.height = v; return s }

// ShowValue renders the current value as a label at the right side.
func (s *Slider) ShowValue() *Slider { s.showValue = true; return s }

// ElementID implements gpui.Element.
func (s *Slider) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Slider) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Slider) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Slider) Paint(w *gpui.Window) { s.root.Paint(w) }

// selSliderFraction reports the thumb position along the track in 0..1.
func (s *Slider) selSliderFraction() float32 {
	span := s.max - s.min
	if span <= 0 {
		return 0
	}
	f := (s.value - s.min) / span
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

// selSnapStep snaps a raw value to the configured step.
func (s *Slider) selSnapStep(v float32) float32 {
	if s.step <= 0 {
		return v
	}
	steps := float32(int((v-s.min)/s.step + 0.5))
	snap := s.min + steps*s.step
	if snap < s.min {
		snap = s.min
	}
	if snap > s.max {
		snap = s.max
	}
	return snap
}

// selApplyPointer maps a window-space pointer position onto the track and
// updates the value.
func (s *Slider) selApplyPointer(pos geometry.Point[geometry.Pixels], w *gpui.Window) {
	if !s.hasBounds {
		return
	}
	width := s.bounds.Size.Width.AsF32()
	if width <= 0 {
		return
	}
	f := (pos.X.AsF32() - s.bounds.Origin.X.AsF32()) / width
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	v := s.selSnapStep(s.min + f*(s.max-s.min))
	if v != s.value {
		s.value = v
		if s.onChange != nil {
			s.onChange(v, w)
		}
	}
}

func (s *Slider) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("slider", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGapX(def(8))
	st.SetSize(px(s.width), px(s.height))

	canvas := elements.NewCanvas(
		func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			s.bounds = bounds
			s.hasBounds = true
		},
		func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			s.paintSlider(bounds, w)
		},
	)
	canvas.StyleRef().Size_Full()
	if s.showValue {
		wrap := elements.NewDiv()
		wst := wrap.StyleRef()
		wst.Flex1()
		wst.H_Full()
		wrap.Child(canvas)
		d.Child(wrap)
		d.Child(labelText(strconv.FormatFloat(float64(s.value), 'g', -1, 32), t.MutedForeground, t.FontSizeSm))
	} else {
		d.Child(canvas)
	}

	if !s.disabled {
		st.CursorPointer()
		d.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			s.dragging = true
			s.selApplyPointer(ev.Position, w)
			if hb, ok := w.ListenerHitbox(); ok {
				w.CapturePointer(hb.ID)
			}
			w.Refresh()
		})
		d.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
			if !s.dragging {
				return
			}
			s.selApplyPointer(ev.Position, w)
			w.Refresh()
		})
		d.OnMouseUp(func(ev platform.MouseUpEvent, w *gpui.Window) {
			if !s.dragging {
				return
			}
			s.dragging = false
			w.ReleasePointer()
			w.Refresh()
		})
	}
	return d
}

// paintSlider draws the track, the filled portion and the thumb.
func (s *Slider) paintSlider(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	t := themed(w)
	width := bounds.Size.Width.AsF32()
	height := bounds.Size.Height.AsF32()
	if width <= 0 || height <= 0 {
		return
	}
	barH := float32(6)
	cy := bounds.Origin.Y.AsF32() + height/2
	trackColor := t.SliderBarBackground.Opacity(0.2)
	fillColor := t.SliderBarBackground
	thumbRing := t.SliderBarBackground.Opacity(0.5)
	thumbColor := t.SliderThumbBackground
	if s.disabled {
		trackColor = t.SliderBarBackground.Opacity(0.1)
		fillColor = t.SliderBarBackground.Opacity(0.5)
		thumbRing = t.SliderBarBackground.Opacity(0.25)
		thumbColor = t.SliderThumbBackground.Opacity(0.5)
	}

	// Track.
	w.PaintQuad(selQuadStyle(trackColor, barH/2), geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(bounds.Origin.X.AsF32(), cy-barH/2),
		Size:   geometry.SizePixels(width, barH),
	})
	// Filled portion.
	fillW := width * s.selSliderFraction()
	if fillW > 0 {
		w.PaintQuad(selQuadStyle(fillColor, barH/2), geometry.Bounds[geometry.Pixels]{
			Origin: geometry.PointPixels(bounds.Origin.X.AsF32(), cy-barH/2),
			Size:   geometry.SizePixels(fillW, barH),
		})
	}
	// Thumb: a 16px outer disc in the bar color at 50% with a 14px inner disc.
	thumbOuter := float32(16)
	thumbInner := float32(14)
	tx := bounds.Origin.X.AsF32() + fillW - thumbOuter/2
	if tx < bounds.Origin.X.AsF32() {
		tx = bounds.Origin.X.AsF32()
	}
	if tx+thumbOuter > bounds.Origin.X.AsF32()+width {
		tx = bounds.Origin.X.AsF32() + width - thumbOuter
	}
	w.PaintQuad(selQuadStyle(thumbRing, thumbOuter/2), geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(tx, cy-thumbOuter/2),
		Size:   geometry.SizePixels(thumbOuter, thumbOuter),
	})
	w.PaintQuad(selQuadStyle(thumbColor, thumbInner/2), geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(tx+(thumbOuter-thumbInner)/2, cy-thumbInner/2),
		Size:   geometry.SizePixels(thumbInner, thumbInner),
	})
}
