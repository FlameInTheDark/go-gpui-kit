package component

import (
	"strconv"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Stepper renders a minus | value | plus control (the kit stepper): the
// buttons increment and decrement the value by Step, clamped to
// [min, max]; the buttons gray out at the bounds.
type Stepper struct {
	min, max int
	value    int
	step     int
	disabled bool
	size     Size
	onChange func(v int, w *gpui.Window)

	root *elements.Div
}

// NewStepper creates a stepper over [min, max] with the value clamped into
// the range.
func NewStepper(min, max int) *Stepper {
	if max < min {
		min, max = max, min
	}
	v := 0
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return &Stepper{min: min, max: max, value: v, step: 1, size: SizeMd}
}

// Value sets the value (clamped to the range).
func (s *Stepper) Value(v int) *Stepper { s.SetValue(v); return s }

// Number reports the current value.
func (s *Stepper) Number() int { return s.value }

// SetValue sets the value (clamped to the range).
func (s *Stepper) SetValue(v int) {
	if v < s.min {
		v = s.min
	}
	if v > s.max {
		v = s.max
	}
	s.value = v
}

// Step sets the increment (default 1).
func (s *Stepper) Step(v int) *Stepper {
	if v <= 0 {
		v = 1
	}
	s.step = v
	return s
}

// OnChange registers the handler fired after each value change.
func (s *Stepper) OnChange(f func(v int, w *gpui.Window)) *Stepper { s.onChange = f; return s }

// Disabled implements Disableable.
func (s *Stepper) Disabled() bool { return s.disabled }

// SetDisabled implements Disableable.
func (s *Stepper) SetDisabled(v bool) { s.disabled = v }

// Size switches the size step.
func (s *Stepper) Size(size Size) *Stepper { s.size = size; return s }

// ElementID implements gpui.Element.
func (s *Stepper) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Stepper) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Stepper) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Stepper) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Stepper) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	btnSide := s.size.height()
	// The outer box height includes its 1px border, so the buttons must be
	// sized to the inner box: otherwise they overflow by a pixel on each side
	// and their background paints over the bottom border.
	innerSide := btnSide
	if !s.disabled {
		innerSide -= 2
	}

	d := elements.NewDiv()
	d.ID(idFor("stepper", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.H(px(btnSide))
	st.Rounded(abs(s.size.radius()))
	st.OverflowHidden()
	if !s.disabled {
		st.SetBorderColor(t.InputBorder)
		st.Border(abs(1))
	}

	button := func(name string, iconName icons.IconName, active bool, hit func(w *gpui.Window)) *elements.Div {
		b := elements.NewDiv()
		b.ID(idFor("stepper-"+name, nil))
		bst := b.StyleRef()
		bst.Flex()
		bst.ItemsCenter()
		bst.JustifyCenter()
		bst.SetSize(px(innerSide), px(innerSide))
		bst.FlexNone()
		if s.disabled || !active {
			bst.BgColor(t.Background)
		} else {
			bst.BgColor(t.Background)
			b.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
		}
		iconColor := t.Foreground
		if s.disabled {
			iconColor = t.MutedForeground.Opacity(0.6)
		} else if !active {
			iconColor = t.MutedForeground.Opacity(0.4)
		}
		b.Child(icons.Svg(iconName, s.size.iconSize(), iconColor))
		if hit != nil {
			b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				if s.disabled {
					return
				}
				hit(w)
			})
		}
		return b
	}

	valueText := strconv.Itoa(s.value)
	color := t.Foreground
	if s.disabled {
		color = t.MutedForeground
	}
	label := labelText(valueText, color, s.size.fontSize())
	lst := label.StyleRef()
	lst.Flex1()
	lst.ItemsCenter()
	lst.JustifyCenter()
	lst.TextAlignCenter()

	d.Children(
		button("minus", icons.IconMinus, s.value > s.min, func(w *gpui.Window) {
			v := s.value - s.step
			if v < s.min {
				v = s.min
			}
			if v == s.value {
				return
			}
			s.value = v
			if s.onChange != nil {
				s.onChange(v, w)
			}
			w.Refresh()
		}),
		label,
		button("plus", icons.IconPlus, s.value < s.max, func(w *gpui.Window) {
			v := s.value + s.step
			if v > s.max {
				v = s.max
			}
			if v == s.value {
				return
			}
			s.value = v
			if s.onChange != nil {
				s.onChange(v, w)
			}
			w.Refresh()
		}),
	)
	return d
}
