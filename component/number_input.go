package component

import (
	"math"
	"strconv"
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// NumberInput is a numeric text field with stepper buttons and Up/Down
// arrow support (the kit number-input). Typed text is parsed on every
// change; invalid input keeps the last valid value, and the display snaps
// back to the parsed number whenever the field is not focused.
type NumberInput struct {
	num       float64
	min, max  float64 // NaN = unbounded
	step      float64
	precision int
	size      Size
	width     float32
	disabled  bool
	stepper   bool

	field    *Input
	onChange func(v float64, w *gpui.Window)

	root *elements.Div
}

// NewNumberInput creates a number input with step 1, integer precision and
// no bounds.
func NewNumberInput() *NumberInput {
	n := &NumberInput{
		step:    1,
		size:    SizeMd,
		width:   200,
		stepper: true,
		min:     math.NaN(),
		max:     math.NaN(),
	}
	n.field = NewInput()
	n.field.OnChange(n.fieldChanged)
	n.field.OnKeyDown(n.fieldKey)
	return n
}

// Value sets the current number.
func (n *NumberInput) Value(v float64) *NumberInput { n.num = v; return n }

// Number returns the current number.
func (n *NumberInput) Number() float64 { return n.num }

// Min sets the inclusive lower bound (NaN removes it).
func (n *NumberInput) Min(v float64) *NumberInput { n.min = v; return n }

// Max sets the inclusive upper bound (NaN removes it).
func (n *NumberInput) Max(v float64) *NumberInput { n.max = v; return n }

// Step sets the increment applied by the steppers and Up/Down keys.
func (n *NumberInput) Step(s float64) *NumberInput {
	if s > 0 {
		n.step = s
	}
	return n
}

// Precision sets the decimal places kept in the display (0 = integers).
func (n *NumberInput) Precision(p int) *NumberInput {
	if p < 0 {
		p = 0
	}
	n.precision = p
	return n
}

// Size switches the size step.
func (n *NumberInput) Size(s Size) *NumberInput { n.size = s; return n }

// Width sets the fixed width; 0 lets the field grow with its container.
func (n *NumberInput) Width(w float32) *NumberInput { n.width = w; return n }

// Stepper controls the minus/plus buttons (shown by default).
func (n *NumberInput) Stepper(v bool) *NumberInput { n.stepper = v; return n }

// Placeholder forwards a hint text to the underlying field.
func (n *NumberInput) Placeholder(s string) *NumberInput { n.field.Placeholder(s); return n }

// OnChange registers a handler fired whenever the parsed number changes.
func (n *NumberInput) OnChange(f func(v float64, w *gpui.Window)) *NumberInput {
	n.onChange = f
	return n
}

// Disabled implements Disableable.
func (n *NumberInput) Disabled() bool { return n.disabled }

// SetDisabled implements Disableable.
func (n *NumberInput) SetDisabled(v bool) { n.disabled = v }

// clamp restricts v to the [Min, Max] bounds when they are set.
func (n *NumberInput) clamp(v float64) float64 {
	if !math.IsNaN(n.min) && v < n.min {
		v = n.min
	}
	if !math.IsNaN(n.max) && v > n.max {
		v = n.max
	}
	return v
}

// format renders the number with the configured precision.
func (n *NumberInput) format() string {
	if n.precision <= 0 {
		return strconv.FormatInt(int64(math.Round(n.num)), 10)
	}
	return strconv.FormatFloat(n.num, 'f', n.precision, 64)
}

// setNum stores the clamped value, syncs the field display and notifies.
func (n *NumberInput) setNum(v float64, w *gpui.Window) {
	n.num = n.clamp(v)
	n.field.SetText(n.format())
	if n.onChange != nil {
		n.onChange(n.num, w)
	}
	w.Refresh()
}

// fieldChanged parses typed text on every change; unparseable text keeps
// the last valid value.
func (n *NumberInput) fieldChanged(text string, w *gpui.Window) {
	if n.disabled {
		return
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	v = n.clamp(v)
	if v == n.num {
		return
	}
	n.num = v
	if n.onChange != nil {
		n.onChange(v, w)
	}
	w.Refresh()
}

// fieldKey handles the Up/Down arrows (stepping, consuming the key so the
// caret is not moved) and commits typed text on Enter.
func (n *NumberInput) fieldKey(ev platform.KeyDownEvent, w *gpui.Window) {
	if n.disabled {
		return
	}
	switch ev.Keystroke.Key {
	case "up":
		next := n.clamp(n.num + n.step)
		if next != n.num {
			n.setNum(next, w)
		}
		w.StopPropagation()
	case "down":
		next := n.clamp(n.num - n.step)
		if next != n.num {
			n.setNum(next, w)
		}
		w.StopPropagation()
	case "enter":
		v, err := strconv.ParseFloat(strings.TrimSpace(n.field.Text()), 64)
		if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			n.setNum(v, w)
		} else {
			n.field.SetText(n.format())
			w.Refresh()
		}
	}
}

// decrementButton builds the leading minus button.
func (n *NumberInput) decrementButton(w *gpui.Window) gpui.Element {
	return n.stepButton(w, icons.IconMinus, -1, true)
}

// incrementButton builds the trailing plus button.
func (n *NumberInput) incrementButton(w *gpui.Window) gpui.Element {
	return n.stepButton(w, icons.IconPlus, 1, false)
}

// stepButton builds one step button: dir is +1 (increment) or -1
// (decrement); leading marks the left button so only its outer corners are
// rounded.
func (n *NumberInput) stepButton(w *gpui.Window, name icons.IconName, dir float64, leading bool) *elements.Div {
	t := themed(w)
	b := elements.NewDiv()
	b.ID(idFor("number-step", int(n.field.handle.FocusID())+int(dir)))
	st := b.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.H_Full()
	minW := float32(32)
	if n.size == SizeXs || n.size == SizeSm {
		minW = 24
	}
	st.MinW(px(minW))
	radius := t.Radius - 1
	if radius < 0 {
		radius = 0
	}
	if leading {
		st.RoundedTL(abs(radius))
		st.RoundedBL(abs(radius))
	} else {
		st.RoundedTR(abs(radius))
		st.RoundedBR(abs(radius))
	}

	value := n.num
	atBound := (!math.IsNaN(n.min) && dir < 0 && value <= n.min) ||
		(!math.IsNaN(n.max) && dir > 0 && value >= n.max)
	if n.disabled || atBound {
		color := t.SecondaryForeground
		if atBound {
			color = t.MutedForeground.Opacity(0.5)
		}
		b.Child(iconOf(w, name, n.size.iconSize(), color))
		return b
	}
	st.CursorPointer()
	b.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.InputBorder.Opacity(0.4)) })
	b.Active(func(as *style.StyleRefinement) { as.BgColor(t.InputBorder.Opacity(0.6)) })
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		n.setNum(n.num+dir*n.step, w)
		w.StopPropagation()
	})
	b.Child(iconOf(w, name, n.size.iconSize(), t.SecondaryForeground))
	return b
}

// ElementID implements gpui.Element.
func (n *NumberInput) ElementID() gpui.ElementId {
	if n.root == nil {
		return gpui.ElementId{}
	}
	return n.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (n *NumberInput) RequestLayout(w *gpui.Window) { n.root = mountRoot(n.build(w), w) }

// Prepaint implements gpui.Element.
func (n *NumberInput) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(n.root, w, bounds)
}

// Paint implements gpui.Element.
func (n *NumberInput) Paint(w *gpui.Window) { n.root.Paint(w) }

// build syncs the underlying field with the current number and delegates
// to its element tree.
func (n *NumberInput) build(w *gpui.Window) *elements.Div {
	focused := n.field.handle.IsValid() && w.Focused() == n.field.handle
	if !focused {
		n.field.SetText(n.format())
	}
	n.field.SetDisabled(n.disabled)
	n.field.Size(n.size)
	if n.width > 0 {
		n.field.Width(n.width)
	} else {
		n.field.FillWidth()
	}
	// The frame owns the height; the step buttons sit inside the border and
	// the value is centered (the kit number-input).
	n.field.PaddingX(0).Gap(0).TextAlignCenter()
	if n.stepper {
		n.field.Prefix(n.decrementButton(w))
		n.field.Suffix(n.incrementButton(w))
	} else {
		n.field.Prefix(nil)
		n.field.Suffix(nil)
	}
	return n.field.build(w)
}
