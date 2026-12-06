package component

import (
	"unicode"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// OtpInput renders a fixed row of single-character boxes for one-time
// passwords (the kit otp-input). Typed digits fill the first empty box,
// Backspace removes the last one, and the box after the filled prefix gets
// the ring border while the component is focused.
type OtpInput struct {
	length   int
	value    string
	masked   bool
	size     Size
	disabled bool
	handle   gpui.FocusHandle

	onChange  func(value string, w *gpui.Window)
	onKeyDown func(ev platform.KeyDownEvent, w *gpui.Window)

	root *elements.Div
}

// NewOtpInput creates an OTP input with the given number of boxes
// (defaulting to 6 when length <= 0).
func NewOtpInput(length int) *OtpInput {
	if length <= 0 {
		length = 6
	}
	return &OtpInput{
		length: length,
		size:   SizeMd,
		handle: gpui.NewFocusHandle(),
	}
}

// Value replaces the digits (truncated to the box count).
func (o *OtpInput) Value(v string) *OtpInput {
	o.value = o.truncate(v)
	return o
}

// Text returns the entered digits.
func (o *OtpInput) Text() string { return o.value }

// Masked renders the entered digits as bullets.
func (o *OtpInput) Masked() *OtpInput { o.masked = true; return o }

// Size switches the size step (box side length, font size).
func (o *OtpInput) Size(s Size) *OtpInput { o.size = s; return o }

// Focus attaches a caller-provided focus handle.
func (o *OtpInput) Focus(h gpui.FocusHandle) *OtpInput {
	if h.IsValid() {
		o.handle = h
	}
	return o
}

// OnChange registers a handler fired whenever the digits change.
func (o *OtpInput) OnChange(f func(value string, w *gpui.Window)) *OtpInput {
	o.onChange = f
	return o
}

// OnKeyDown registers a handler invoked before the built-in key handling;
// call w.StopPropagation to consume a key.
func (o *OtpInput) OnKeyDown(f func(ev platform.KeyDownEvent, w *gpui.Window)) *OtpInput {
	o.onKeyDown = f
	return o
}

// Disabled implements Disableable.
func (o *OtpInput) Disabled() bool { return o.disabled }

// SetDisabled implements Disableable.
func (o *OtpInput) SetDisabled(v bool) { o.disabled = v }

// truncate cuts v to the box count.
func (o *OtpInput) truncate(v string) string {
	rr := []rune(v)
	if len(rr) > o.length {
		return string(rr[:o.length])
	}
	return v
}

// ElementID implements gpui.Element.
func (o *OtpInput) ElementID() gpui.ElementId {
	if o.root == nil {
		return gpui.ElementId{}
	}
	return o.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (o *OtpInput) RequestLayout(w *gpui.Window) { o.root = mountRoot(o.build(w), w) }

// Prepaint implements gpui.Element.
func (o *OtpInput) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(o.root, w, bounds)
}

// Paint implements gpui.Element.
func (o *OtpInput) Paint(w *gpui.Window) { o.root.Paint(w) }

func (o *OtpInput) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	focused := o.handle.IsValid() && w.Focused() == o.handle && !o.disabled
	filled := runeCount(o.value)

	d := elements.NewDiv()
	d.ID(idFor("otp-input", int(o.handle.FocusID())))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(2))

	for i := 0; i < o.length; i++ {
		ch := ""
		if rr := []rune(o.value); i < len(rr) {
			ch = string(rr[i])
			if o.masked {
				ch = "•"
			}
		}
		cell := elements.NewDiv()
		cell.ID(idFor("otp-cell", i))
		cst := cell.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.SetSize(px(o.size.height()), px(o.size.height()))
		cst.BgColor(t.Background)
		cst.Rounded(abs(o.size.radius()))
		if focused && i == filled {
			cst.SetBorderColor(t.Ring)
			cst.Border(abs(2))
		} else {
			cst.SetBorderColor(t.InputBorder)
			cst.Border(abs(1))
		}
		if ch != "" {
			c := t.Foreground
			if o.disabled {
				c = t.MutedForeground
			}
			cell.Child(labelText(ch, c, o.size.fontSize()))
		}
		d.Child(cell)
	}

	if !o.disabled && o.handle.IsValid() {
		d.TrackFocus(o.handle)
		d.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) { o.keyDown(ev, w) })
		d.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) { w.Focus(o.handle) })
	}
	return d
}

// keyDown fills the first empty box with typed digits and removes the last
// digit on Backspace, after the user handler (which may consume the key).
func (o *OtpInput) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	if o.disabled {
		return
	}
	if o.onKeyDown != nil {
		o.onKeyDown(ev, w)
		if !w.Propagate() {
			return
		}
	}
	k := ev.Keystroke
	if k.IsModifierKey() || k.Modifiers.Control || k.Modifiers.Alt || k.Modifiers.Platform || k.Modifiers.Function {
		return
	}
	switch k.Key {
	case "backspace":
		if rr := []rune(o.value); len(rr) > 0 {
			o.value = string(rr[:len(rr)-1])
			if o.onChange != nil {
				o.onChange(o.value, w)
			}
			w.Refresh()
		}
		return
	case "left", "right", "up", "down", "home", "end", "enter", "tab", "escape":
		return
	}
	ch := k.KeyChar
	if ch == "" && len(k.Key) == 1 {
		ch = k.Key
	}
	rr := []rune(ch)
	if len(rr) != 1 || !unicode.IsDigit(rr[0]) {
		return
	}
	if runeCount(o.value) >= o.length {
		return
	}
	o.value += ch
	if o.onChange != nil {
		o.onChange(o.value, w)
	}
	w.Refresh()
}
