package component

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// TimePrecision selects how many segments a TimeField edits.
type TimePrecision int

// Time field precisions.
const (
	// TimePrecisionHour edits only the hour segment.
	TimePrecisionHour TimePrecision = iota
	// TimePrecisionMinute edits hours and minutes (the default).
	TimePrecisionMinute
	// TimePrecisionSecond edits hours, minutes and seconds.
	TimePrecisionSecond
)

// HourCycle selects the 24-hour or 12-hour display.
type HourCycle int

// Hour cycles.
const (
	// HourCycleH24 shows 00: 00..23: 59.
	HourCycleH24 HourCycle = iota
	// HourCycleH12 shows 12: 00 AM..11: 59 PM.
	HourCycleH12
)

// TimeSegment identifies the active segment of a TimeField.
type TimeSegment int

// Time field segments.
const (
	TimeSegmentHour TimeSegment = iota
	TimeSegmentMinute
	TimeSegmentSecond
	TimeSegmentPeriod
)

// TimeField is a segmented time editor (the kit time field), e.g. 09: 30,
// 09: 30: 15 or 09: 30 PM. Click a segment to select it, use Up/Down to step it
// and Left/Right to move between segments; typing digits fills the active
// segment.
type TimeField struct {
	hour, minute, second int
	precision            TimePrecision
	cycle                HourCycle
	size                 Size
	width                float32
	fill                 bool
	disabled             bool
	invalid              bool
	segment              TimeSegment
	typed                string
	handle               gpui.FocusHandle
	onChange             func(h, m, s int, w *gpui.Window)

	root *elements.Div
}

// NewTimeField creates an empty 00: 00 time field (SizeMd, 24-hour cycle).
func NewTimeField() *TimeField {
	return &TimeField{
		precision: TimePrecisionMinute,
		size:      SizeMd,
		segment:   TimeSegmentHour,
		handle:    gpui.NewFocusHandle(),
	}
}

// Time sets the hour, minute and second value.
func (t *TimeField) Time(h, m, s int) *TimeField {
	t.set(h, m, s)
	return t
}

// SetTime sets the hour, minute and second value.
func (t *TimeField) SetTime(h, m, s int) { t.set(h, m, s) }

// Hour sets the hour (0..23).
func (t *TimeField) Hour(h int) *TimeField { t.set(h, t.minute, t.second); return t }

// Minute sets the minute (0..59).
func (t *TimeField) Minute(m int) *TimeField { t.set(t.hour, m, t.second); return t }

// Second sets the second (0..59).
func (t *TimeField) Second(s int) *TimeField { t.set(t.hour, t.minute, s); return t }

// Value returns the hour, minute and second.
func (t *TimeField) Value() (int, int, int) { return t.hour, t.minute, t.second }

// DisplayText formats the current value, e.g. "09: 30", "09: 30: 15" or
// "09: 30 AM", using the configured precision and hour cycle.
func (t *TimeField) DisplayText() string {
	text := fmt.Sprintf("%02d:%02d", t.displayHour(), t.minute)
	if t.precision >= TimePrecisionSecond {
		text += fmt.Sprintf(":%02d", t.second)
	}
	if t.cycle == HourCycleH12 {
		if t.isPM() {
			text += " PM"
		} else {
			text += " AM"
		}
	}
	return text
}

// Precision sets which segments are shown and edited.
func (t *TimeField) Precision(p TimePrecision) *TimeField { t.precision = p; return t }

// HourCycle switches between the 24-hour and 12-hour display.
func (t *TimeField) HourCycle(c HourCycle) *TimeField { t.cycle = c; return t }

// Size switches the field size step.
func (t *TimeField) Size(s Size) *TimeField { t.size = s; return t }

// Width sets a fixed field width in logical pixels.
func (t *TimeField) Width(v float32) *TimeField { t.width = v; return t }

// FillWidth stretches the field to the parent width.
func (t *TimeField) FillWidth() *TimeField { t.fill = true; return t }

// Invalid draws the danger border color.
func (t *TimeField) Invalid(v bool) *TimeField { t.invalid = v; return t }

// Disabled reports whether the field ignores interaction.
func (t *TimeField) Disabled() bool { return t.disabled }

// SetDisabled enables or disables the field.
func (t *TimeField) SetDisabled(v bool) { t.disabled = v }

// Focus attaches a caller-provided focus handle.
func (t *TimeField) Focus(h gpui.FocusHandle) *TimeField {
	if h.IsValid() {
		t.handle = h
	}
	return t
}

// OnChange registers the handler fired when any segment changes.
func (t *TimeField) OnChange(f func(h, m, s int, w *gpui.Window)) *TimeField {
	t.onChange = f
	return t
}

// Segment returns the active segment.
func (t *TimeField) Segment() TimeSegment { return t.segment }

// set clamps and stores a time value.
func (t *TimeField) set(h, m, s int) {
	t.hour = clampInt(h, 0, 23)
	t.minute = clampInt(m, 0, 59)
	t.second = clampInt(s, 0, 59)
}

// clampInt clamps v into [lo, hi].
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// displayHour returns the hour in the active cycle (1..12 for H12).
func (t *TimeField) displayHour() int {
	if t.cycle != HourCycleH12 {
		return t.hour
	}
	h := t.hour % 12
	if h == 0 {
		h = 12
	}
	return h
}

// isPM reports whether the hour is in the afternoon for H12.
func (t *TimeField) isPM() bool { return t.hour >= 12 }

// ElementID implements gpui.Element.
func (t *TimeField) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *TimeField) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *TimeField) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element.
func (t *TimeField) Paint(w *gpui.Window) { t.root.Paint(w) }

// notified commits a changed value and fires the change handler.
func (t *TimeField) notified(w *gpui.Window) {
	if t.onChange != nil {
		t.onChange(t.hour, t.minute, t.second, w)
	}
	w.Refresh()
}

// selectSegment makes seg active and focuses the field.
func (t *TimeField) selectSegment(seg TimeSegment, w *gpui.Window) {
	if t.disabled {
		return
	}
	t.segment = seg
	t.typed = ""
	w.Focus(t.handle)
	w.Refresh()
}

// segmentCount returns the number of visible segments.
func (t *TimeField) segmentCount() int {
	n := 2
	if t.precision >= TimePrecisionSecond {
		n = 3
	}
	if t.cycle == HourCycleH12 {
		n++
	}
	return n
}

// segmentText returns the label of a segment.
func (t *TimeField) segmentText(seg TimeSegment) (text string, width float32) {
	switch seg {
	case TimeSegmentHour:
		return fmt.Sprintf("%02d", t.displayHour()), t.size.fontSize() * 1.1
	case TimeSegmentMinute:
		return fmt.Sprintf("%02d", t.minute), t.size.fontSize() * 1.1
	case TimeSegmentSecond:
		return fmt.Sprintf("%02d", t.second), t.size.fontSize() * 1.1
	default:
		if t.isPM() {
			return "PM", t.size.fontSize() * 1.9
		}
		return "AM", t.size.fontSize() * 1.9
	}
}

// segmentMax returns the inclusive numeric maximum for a segment.
func (t *TimeField) segmentMax(seg TimeSegment) int {
	switch seg {
	case TimeSegmentHour:
		if t.cycle == HourCycleH12 {
			return 12
		}
		return 23
	case TimeSegmentMinute, TimeSegmentSecond:
		return 59
	default:
		return 1
	}
}

// segmentValue returns the numeric value of a segment.
func (t *TimeField) segmentValue(seg TimeSegment) int {
	switch seg {
	case TimeSegmentHour:
		return t.displayHour()
	case TimeSegmentMinute:
		return t.minute
	case TimeSegmentSecond:
		return t.second
	default:
		if t.isPM() {
			return 1
		}
		return 0
	}
}

// setSegment writes a numeric value to a segment.
func (t *TimeField) setSegment(seg TimeSegment, v int) {
	switch seg {
	case TimeSegmentHour:
		if t.cycle == HourCycleH12 {
			v = clampInt(v, 1, 12)
			if v == 12 {
				v = 0
			}
			if t.isPM() {
				v += 12
			}
		}
		t.hour = clampInt(v, 0, 23)
	case TimeSegmentMinute:
		t.minute = clampInt(v, 0, 59)
	case TimeSegmentSecond:
		t.second = clampInt(v, 0, 59)
	case TimeSegmentPeriod:
		if v == 0 && t.isPM() {
			t.hour -= 12
		} else if v == 1 && !t.isPM() {
			t.hour += 12
		}
	}
}

// stepSegment increments (dir=1) or decrements a segment with wrapping.
func (t *TimeField) stepSegment(seg TimeSegment, dir int, w *gpui.Window) {
	if seg == TimeSegmentHour && t.cycle == HourCycleH12 {
		pm := t.isPM()
		h := t.displayHour() + dir
		if h > 12 {
			h = 1
		}
		if h < 1 {
			h = 12
		}
		t.hour = h % 12
		if pm {
			t.hour += 12
		}
		t.typed = ""
		t.notified(w)
		return
	}
	lo := 0
	max := t.segmentMax(seg)
	v := t.segmentValue(seg) + dir
	if v > max {
		v = lo
	}
	if v < lo {
		v = max
	}
	t.setSegment(seg, v)
	t.typed = ""
	t.notified(w)
}

// keyDown handles segment stepping, navigation and digit entry.
func (t *TimeField) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	if t.disabled {
		return
	}
	k := ev.Keystroke
	if k.IsModifierKey() || k.Modifiers.Control || k.Modifiers.Alt || k.Modifiers.Platform || k.Modifiers.Function {
		return
	}
	switch k.Key {
	case "up":
		t.stepSegment(t.segment, 1, w)
		w.StopPropagation()
	case "down":
		t.stepSegment(t.segment, -1, w)
		w.StopPropagation()
	case "left":
		if t.segment > TimeSegmentHour {
			t.segment--
			t.typed = ""
			w.Refresh()
		}
		w.StopPropagation()
	case "right":
		if int(t.segment) < t.segmentCount()-1 {
			t.segment++
			t.typed = ""
			w.Refresh()
		}
		w.StopPropagation()
	case "backspace":
		t.typed = ""
		t.setSegment(t.segment, 0)
		t.notified(w)
		w.StopPropagation()
	case "enter", "tab", "escape":
		return
	}
	ch := k.KeyChar
	if ch == "" && len(k.Key) == 1 {
		ch = k.Key
	}
	if len(ch) != 1 || ch[0] < '0' || ch[0] > '9' {
		return
	}
	if t.segment == TimeSegmentPeriod {
		t.stepSegment(TimeSegmentPeriod, 1, w)
		w.StopPropagation()
		return
	}
	d := int(ch[0] - '0')
	cur := 0
	if t.typed != "" {
		cur, _ = parseInt(t.typed)
	}
	next := cur*10 + d
	if len(t.typed) >= 2 || next > t.segmentMax(t.segment) {
		next = d
		t.typed = ch
	} else {
		t.typed += ch
	}
	t.setSegment(t.segment, next)
	t.notified(w)
	w.StopPropagation()
}

// parseInt parses a short unsigned decimal string.
func parseInt(s string) (int, bool) {
	v := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		v = v*10 + int(s[i]-'0')
	}
	return v, true
}

func (t *TimeField) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	focused := t.handle.IsValid() && w.Focused() == t.handle && !t.disabled

	d := elements.NewDiv()
	d.ID(idFor("time-field", int(t.handle.FocusID())))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.FlexNone()
	st.H(px(t.size.height()))
	st.Px(def(t.size.padding() - 4))
	st.Rounded(abs(t.size.radius()))
	st.BgColor(th.Background)
	st.SetBorderColor(th.InputBorder)
	st.Border(abs(1))
	st.TextColor(th.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.size.fontSize())))
	switch {
	case t.fill:
		st.Flex1()
		st.MinW(px(0))
	case t.width > 0:
		st.W(px(t.width))
	}
	if t.disabled {
		st.SetOpacity(0.5)
	}
	if t.invalid {
		st.SetBorderColor(th.DangerBackground)
	}
	if focused {
		d.FocusStyle(func(fs *style.StyleRefinement) {
			fs.SetBorderColor(th.Ring)
		})
	}

	addSegment := func(seg TimeSegment) {
		text, minW := t.segmentText(seg)
		box := elements.NewDiv()
		box.ID(idFor("time-segment", int(t.handle.FocusID())*10+int(seg)))
		bst := box.StyleRef()
		bst.Flex()
		bst.ItemsCenter()
		bst.JustifyCenter()
		bst.MinW(px(minW))
		bst.H(px(t.size.height() - 8))
		bst.Rounded(abs(t.size.radius() / 2))
		bst.TextColor(th.Foreground)
		if seg == t.segment && focused {
			bst.BgColor(th.Selection)
		}
		if !t.disabled {
			bst.CursorPointer()
			box.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
				t.selectSegment(seg, w)
			})
		}
		box.Child(elements.NewText(text))
		d.Child(box)
	}

	colon := func() {
		box := elements.NewDiv()
		bst := box.StyleRef()
		bst.Flex()
		bst.ItemsCenter()
		bst.JustifyCenter()
		bst.TextColor(th.MutedForeground)
		box.Child(elements.NewText(":"))
		d.Child(box)
	}

	addSegment(TimeSegmentHour)
	colon()
	addSegment(TimeSegmentMinute)
	if t.precision >= TimePrecisionSecond {
		colon()
		addSegment(TimeSegmentSecond)
	}
	if t.cycle == HourCycleH12 {
		gap := elements.NewDiv()
		gap.StyleRef().W(px(4))
		d.Child(gap)
		addSegment(TimeSegmentPeriod)
	}

	if !t.disabled && t.handle.IsValid() {
		d.TrackFocus(t.handle)
		d.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) { t.keyDown(ev, w) })
		d.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
			if t.segment < 0 || int(t.segment) >= t.segmentCount() {
				t.segment = TimeSegmentHour
			}
			w.Focus(t.handle)
			w.Refresh()
		})
	}
	return d
}
