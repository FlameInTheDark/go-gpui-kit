package component

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// DatePicker is a single-date field (the kit date picker): a bordered input
// lookalike showing the selected date, opening an anchored calendar popover.
type DatePicker struct {
	year, month, day int // day 0 = no selection

	open        bool
	placeholder string
	size        Size
	width       float32
	fill        bool
	clearable   bool
	disabled    bool

	cal      *Calendar
	timeF    *TimeField
	onChange func(y, m, d int, w *gpui.Window)

	hasPrecision         bool
	precision            TimePrecision
	hourCycle            HourCycle
	timeHour, timeMinute int
	timeSecond           int
	onDateTimeChange     func(y, m, d, h, mi, s int, w *gpui.Window)

	rangeMode      bool
	startY, startM int
	startD         int
	endY, endM     int
	endD           int
	presets        []DateRangePreset
	onRangeChange  func(y1, m1, d1, y2, m2, d2 int, w *gpui.Window)

	root *elements.Div
}

// NewDatePicker creates an empty date field (default size SizeMd, width 220).
func NewDatePicker() *DatePicker {
	dp := &DatePicker{
		size:        SizeMd,
		width:       220,
		placeholder: "Select date",
	}
	dp.cal = NewCalendar().Width(252)
	dp.cal.OnSelect(func(y, m, d int, w *gpui.Window) {
		if dp.rangeMode {
			dp.pickRangeDay(y, m, d, w)
			w.Refresh()
			return
		}
		dp.year, dp.month, dp.day = y, m, d
		dp.open = false
		if dp.onChange != nil {
			dp.onChange(y, m, d, w)
		}
		if dp.onDateTimeChange != nil {
			dp.onDateTimeChange(y, m, d, dp.timeHour, dp.timeMinute, dp.timeSecond, w)
		}
		w.Refresh()
	})
	dp.timeF = NewTimeField().Width(104)
	dp.timeF.OnChange(func(h, m, s int, w *gpui.Window) {
		dp.timeHour, dp.timeMinute, dp.timeSecond = h, m, s
		if dp.onDateTimeChange != nil && dp.day != 0 {
			dp.onDateTimeChange(dp.year, dp.month, dp.day, h, m, s, w)
		}
		w.Refresh()
	})
	return dp
}

// DateRangePreset is a named shortcut for a date range shown in the
// DatePicker's preset column (the kit DateRangePreset).
type DateRangePreset struct {
	Label                  string
	StartY, StartM, StartD int
	EndY, EndM, EndD       int
}

// NewDateRangePreset builds a preset with the given inclusive range.
func NewDateRangePreset(label string, sy, sm, sd, ey, em, ed int) DateRangePreset {
	return DateRangePreset{Label: label, StartY: sy, StartM: sm, StartD: sd,
		EndY: ey, EndM: em, EndD: ed}
}

// RangeMode switches the picker to range selection: the first click sets the
// start, the second the end, and an earlier second click restarts the range.
func (dp *DatePicker) RangeMode() *DatePicker { dp.rangeMode = true; return dp }

// IsRangeMode reports whether range selection is enabled.
func (dp *DatePicker) IsRangeMode() bool { return dp.rangeMode }

// Range sets both endpoints of the selected range.
func (dp *DatePicker) Range(sy, sm, sd, ey, em, ed int) *DatePicker {
	dp.rangeMode = true
	dp.startY, dp.startM, dp.startD = sy, sm, sd
	dp.endY, dp.endM, dp.endD = ey, em, ed
	dp.cal.Range(sy, sm, sd, ey, em, ed)
	if sd != 0 {
		dp.cal.SetDate(sy, sm, sd)
	}
	return dp
}

// RangeValue reports the selected range endpoints; zeroes when incomplete.
func (dp *DatePicker) RangeValue() (int, int, int, int, int, int) {
	return dp.startY, dp.startM, dp.startD, dp.endY, dp.endM, dp.endD
}

// Presets sets the shortcuts shown in a column beside the calendar.
func (dp *DatePicker) Presets(presets []DateRangePreset) *DatePicker {
	dp.presets = presets
	return dp
}

// OnRangeChange registers the handler fired when a range endpoint is picked.
func (dp *DatePicker) OnRangeChange(f func(y1, m1, d1, y2, m2, d2 int, w *gpui.Window)) *DatePicker {
	dp.onRangeChange = f
	return dp
}

// pickRangeDay advances the range selection from a clicked calendar day.
func (dp *DatePicker) pickRangeDay(y, m, d int, w *gpui.Window) {
	k := dateKey(y, m, d)
	startSet := dp.startD != 0
	endSet := dp.endD != 0
	switch {
	case !startSet || (startSet && endSet):
		dp.startY, dp.startM, dp.startD = y, m, d
		dp.endY, dp.endM, dp.endD = 0, 0, 0
		dp.cal.ClearRange()
	case k < dateKey(dp.startY, dp.startM, dp.startD):
		dp.startY, dp.startM, dp.startD = y, m, d
		dp.endY, dp.endM, dp.endD = 0, 0, 0
		dp.cal.ClearRange()
	default:
		dp.endY, dp.endM, dp.endD = y, m, d
		dp.cal.Range(dp.startY, dp.startM, dp.startD, y, m, d)
		dp.open = false
	}
	if dp.onRangeChange != nil {
		dp.onRangeChange(dp.startY, dp.startM, dp.startD, dp.endY, dp.endM, dp.endD, w)
	}
}

// applyPreset applies a preset shortcut and closes the popover.
func (dp *DatePicker) applyPreset(p DateRangePreset, w *gpui.Window) {
	dp.Range(p.StartY, p.StartM, p.StartD, p.EndY, p.EndM, p.EndD)
	dp.open = false
	if dp.onRangeChange != nil {
		dp.onRangeChange(p.StartY, p.StartM, p.StartD, p.EndY, p.EndM, p.EndD, w)
	}
}

// dateRangeText formats a range endpoint.
func dateRangeText(y, m, d int) string {
	if d == 0 {
		return ""
	}
	return fmt.Sprintf("%04d/%02d/%02d", y, m, d)
}

// Date selects the given date and shows its month in the popover.
func (dp *DatePicker) Date(y, m, d int) *DatePicker {
	dp.year, dp.month, dp.day = y, m, d
	dp.cal.SetDate(y, m, d)
	return dp
}

// SetDate selects the given date and shows its month in the popover.
func (dp *DatePicker) SetDate(y, m, d int) {
	dp.year, dp.month, dp.day = y, m, d
	dp.cal.SetDate(y, m, d)
}

// Value returns the selected date (year, month, day); day 0 when none.
func (dp *DatePicker) Value() (int, int, int) { return dp.year, dp.month, dp.day }

// Clear removes the selection.
func (dp *DatePicker) Clear() {
	dp.year, dp.month, dp.day = 0, 0, 0
	dp.startY, dp.startM, dp.startD = 0, 0, 0
	dp.endY, dp.endM, dp.endD = 0, 0, 0
	dp.cal.ClearRange()
	dp.cal.SetDate(dp.cal.year, dp.cal.month, 0)
}

// hasValue reports whether the picker shows a usable selection.
func (dp *DatePicker) hasValue() bool {
	if dp.rangeMode {
		return dp.startD != 0
	}
	return dp.day != 0
}

// Placeholder sets the text shown while no date is selected.
func (dp *DatePicker) Placeholder(p string) *DatePicker {
	if p == "" {
		p = "Select date"
	}
	dp.placeholder = p
	return dp
}

// Clearable shows an X button that clears the selection.
func (dp *DatePicker) Clearable() *DatePicker { dp.clearable = true; return dp }

// Size switches the trigger size step.
func (dp *DatePicker) Size(s Size) *DatePicker { dp.size = s; return dp }

// Width sets the trigger width in logical pixels (default 220).
func (dp *DatePicker) Width(v float32) *DatePicker { dp.width = v; return dp }

// FillWidth stretches the trigger to the parent width.
func (dp *DatePicker) FillWidth() *DatePicker { dp.fill = true; return dp }

// Open sets the popover open state (controlled mode).
func (dp *DatePicker) Open(v bool) *DatePicker { dp.open = v; return dp }

// IsOpen reports whether the calendar popover is open.
func (dp *DatePicker) IsOpen() bool { return dp.open }

// OnChange registers the handler fired when a day is picked or cleared.
func (dp *DatePicker) OnChange(f func(y, m, d int, w *gpui.Window)) *DatePicker {
	dp.onChange = f
	return dp
}

// Disabled reports whether the field ignores interaction.
func (dp *DatePicker) Disabled() bool { return dp.disabled }

// SetDisabled enables or disables the field.
func (dp *DatePicker) SetDisabled(v bool) { dp.disabled = v }

// Language switches the calendar labels ("en" or "zh").
func (dp *DatePicker) Language(l string) *DatePicker { dp.cal.Language(l); return dp }

// TimePrecision shows a time field in the popover and includes the selected
// time in the trigger text.
func (dp *DatePicker) TimePrecision(p TimePrecision) *DatePicker {
	dp.hasPrecision = true
	dp.precision = p
	dp.timeF.Precision(p)
	return dp
}

// HourCycle switches the time field between the 24-hour and 12-hour cycle.
func (dp *DatePicker) HourCycle(c HourCycle) *DatePicker {
	dp.hourCycle = c
	dp.timeF.HourCycle(c)
	return dp
}

// DefaultTime sets the time used before the user edits it.
func (dp *DatePicker) DefaultTime(h, m, s int) *DatePicker {
	dp.setTime(h, m, s)
	return dp
}

// Time sets the selected time.
func (dp *DatePicker) Time(h, m, s int) *DatePicker {
	dp.setTime(h, m, s)
	return dp
}

// SetTime sets the selected time.
func (dp *DatePicker) SetTime(h, m, s int) { dp.setTime(h, m, s) }

// setTime stores the time in the picker and its time field.
func (dp *DatePicker) setTime(h, m, s int) {
	dp.timeHour, dp.timeMinute, dp.timeSecond = clampInt(h, 0, 23), clampInt(m, 0, 59), clampInt(s, 0, 59)
	dp.timeF.Time(dp.timeHour, dp.timeMinute, dp.timeSecond)
}

// TimeValue returns the selected hour, minute and second.
func (dp *DatePicker) TimeValue() (int, int, int) {
	return dp.timeHour, dp.timeMinute, dp.timeSecond
}

// OnDateTimeChange registers the handler fired when the date or time changes.
func (dp *DatePicker) OnDateTimeChange(f func(y, m, d, h, mi, s int, w *gpui.Window)) *DatePicker {
	dp.onDateTimeChange = f
	return dp
}

// displayText formats the selected date as YYYY/MM/DD, with the time when a
// time precision is configured.
// displayText formats the trigger text: the date, plus the time when a time
// precision is enabled. Range mode shows "start – end" (or the pending start
// while the second endpoint is not picked yet).
func (dp *DatePicker) displayText() string {
	if dp.rangeMode {
		if dp.startD == 0 {
			return ""
		}
		text := dateRangeText(dp.startY, dp.startM, dp.startD)
		if dp.endD != 0 {
			text += " – " + dateRangeText(dp.endY, dp.endM, dp.endD)
		}
		return text
	}
	if dp.day == 0 {
		return ""
	}
	text := fmt.Sprintf("%04d/%02d/%02d", dp.year, dp.month, dp.day)
	if dp.hasPrecision {
		text += " " + dp.timeF.DisplayText()
	}
	return text
}

// Text reports the trigger text, e.g. "2026/11/15 09: 30".
func (dp *DatePicker) Text() string { return dp.displayText() }

// buildPresets renders the shortcut column shown beside the calendar.
func (dp *DatePicker) buildPresets(w *gpui.Window) *elements.Div {
	t := themed(w)
	col := elements.NewDiv()
	col.ID(idFor("date-picker-presets", dp.placeholder))
	cst := col.StyleRef()
	cst.FlexCol()
	cst.SetGapY(def(2))
	cst.W(px(128))
	cst.SetBorderColor(t.Border)
	cst.BorderR(abs(1))
	cst.Pr(def(10))
	for _, preset := range dp.presets {
		p := preset
		active := dp.startD == p.StartD && dp.startY == p.StartY && dp.startM == p.StartM &&
			dp.endD == p.EndD && dp.endY == p.EndY && dp.endM == p.EndM
		row := elements.NewDiv()
		row.ID(idFor("date-picker-preset", p.Label))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.H(px(30))
		rst.Px(def(8))
		rst.Rounded(abs(t.RadiusSm))
		rst.CursorPointer()
		color := t.Foreground
		if active {
			rst.BgColor(t.Selection)
			color = t.PrimaryForeground
		} else {
			row.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
		}
		lbl := labelText(p.Label, color, t.FontSizeSm)
		lbl.StyleRef().Truncate()
		row.Child(lbl)
		row.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			dp.applyPreset(p, win)
			win.Refresh()
		})
		col.Child(row)
	}
	return col
}

// ElementID implements gpui.Element.
func (dp *DatePicker) ElementID() gpui.ElementId {
	if dp.root == nil {
		return gpui.ElementId{}
	}
	return dp.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (dp *DatePicker) RequestLayout(w *gpui.Window) { dp.root = mountRoot(dp.build(w), w) }

// Prepaint implements gpui.Element.
func (dp *DatePicker) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(dp.root, w, bounds)
}

// Paint implements gpui.Element.
func (dp *DatePicker) Paint(w *gpui.Window) { dp.root.Paint(w) }

func (dp *DatePicker) build(w *gpui.Window) *elements.Div {
	t := themed(w)

	d := elements.NewDiv()
	d.ID(idFor("date-picker", dp.placeholder))
	st := d.StyleRef()
	st.Relative()
	st.FlexCol()
	switch {
	case dp.fill:
		st.Flex1()
		st.MinW(px(0))
	case dp.width > 0:
		st.W(px(dp.width))
	}

	trigger := elements.NewDiv()
	trigger.ID(idFor("date-picker-trigger", dp.placeholder))
	tst := trigger.StyleRef()
	tst.Flex()
	tst.ItemsCenter()
	tst.SetGapX(def(8))
	tst.W_Full()
	tst.H(px(dp.size.height()))
	tst.Px(def(dp.size.padding()))
	tst.Rounded(abs(dp.size.radius()))
	tst.BgColor(t.Background)
	tst.SetBorderColor(t.InputBorder)
	tst.Border(abs(1))
	if dp.disabled {
		tst.BgColor(t.MutedBackground)
		tst.SetOpacity(0.5)
	} else {
		tst.CursorPointer()
		trigger.Hover(func(h *style.StyleRefinement) { h.SetBorderColor(t.Ring) })
	}
	if dp.open {
		tst.SetBorderColor(t.Ring)
	}

	text := dp.displayText()
	color := t.Foreground
	if text == "" {
		text = dp.placeholder
		color = t.MutedForeground
	}
	if dp.disabled {
		color = t.MutedForeground
	}
	label := labelText(text, color, dp.size.fontSize())
	lst := label.StyleRef()
	lst.Flex1()
	lst.Truncate()
	trigger.Child(label)

	iconSize := float32(dp.size.iconSize())
	if dp.clearable && dp.hasValue() && !dp.disabled {
		clear := elements.NewDiv()
		clear.ID(idFor("date-picker-clear", dp.placeholder))
		cst := clear.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.SetSize(px(iconSize), px(iconSize))
		cst.Rounded(abs(t.RadiusSm))
		clear.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
		clear.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			dp.Clear()
			dp.open = false
			if dp.rangeMode {
				if dp.onRangeChange != nil {
					dp.onRangeChange(0, 0, 0, 0, 0, 0, w)
				}
			} else if dp.onChange != nil {
				dp.onChange(0, 0, 0, w)
			}
			w.Refresh()
		})
		clear.Child(iconOf(w, icons.IconX, dp.size.iconSize(), t.MutedForeground))
		trigger.Child(clear)
	} else {
		trigger.Child(iconOf(w, icons.IconCalendar, dp.size.iconSize(), t.MutedForeground))
	}

	trigger.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if dp.disabled {
			return
		}
		dp.open = !dp.open
		w.Refresh()
	})
	d.Child(trigger)

	if dp.open {
		elements.RegisterAnchor(w, dp, trigger)
		pop := elements.NewDiv()
		pop.ID(idFor("date-picker-popup", dp.placeholder))
		pst := pop.StyleRef()
		pst.BgColor(t.PopoverBackground)
		pst.SetBorderColor(t.Border)
		pst.Border(abs(1))
		pst.Rounded(abs(t.RadiusLg))
		pst.P(def(12))

		body := elements.NewDiv()
		body.ID(idFor("date-picker-body", dp.placeholder))
		bst := body.StyleRef()
		bst.FlexCol()
		body.Child(dp.cal)
		if dp.hasPrecision && !dp.rangeMode {
			timeRow := elements.NewDiv()
			timeRow.ID(idFor("date-picker-time", dp.placeholder))
			trst := timeRow.StyleRef()
			trst.Flex()
			trst.ItemsCenter()
			trst.SetGap(def(8))
			trst.Mt(px(8))
			timeRow.Children(labelText("Time", t.MutedForeground, t.FontSizeXs), dp.timeF)
			body.Child(timeRow)
		}

		if len(dp.presets) > 0 {
			pr := elements.NewDiv()
			pr.ID(idFor("date-picker-presets-row", dp.placeholder))
			prst := pr.StyleRef()
			prst.Flex()
			prst.ItemsStart()
			prst.SetGap(def(12))
			pr.Child(dp.buildPresets(w))
			pr.Child(body)
			pop.Child(pr)
		} else {
			pop.Child(body)
		}
		d.Child(elements.NewAnchored(pop).
			AnchorCorner(style.AnchorCornerTopLeft).
			Anchor(dp).
			Offset(geometry.PointPixels(0, dp.size.height()+4)))
	}

	d.OnMouseDownOut(func(_ platform.MouseDownEvent, w *gpui.Window) {
		if !dp.open || dp.disabled {
			return
		}
		dp.open = false
		w.Refresh()
	})
	return d
}
