package component_test

import (
	"strings"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func TestDatePickerPickDay(t *testing.T) {
	var gotY, gotM, gotD int
	dp := kit.NewDatePicker().Date(2026, 11, 15).OnChange(func(y, m, d int, w *gpui.Window) {
		gotY, gotM, gotD = y, m, d
	})
	_, win, hw := dataOpenWindow(t, 320, 420, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(dp)
	})

	t.Logf("open=%v value=%v", dp.IsOpen(), mustDate(dp))
	dataClick(hw, 100, 18)
	if !dp.IsOpen() {
		t.Fatalf("trigger click did not open the popover")
	}
	win.Draw()
	dataClick(hw, 174, 220)
	t.Logf("after day click open=%v value=%v callback=(%d,%d,%d)", dp.IsOpen(), mustDate(dp), gotY, gotM, gotD)
	if gotY != 2026 || gotM != 11 || gotD != 20 {
		t.Fatalf("OnChange = (%d,%d,%d), want (2026,11,20)", gotY, gotM, gotD)
	}
	if dp.IsOpen() {
		t.Fatalf("popover stayed open after picking a day")
	}
}

func mustDate(dp *kit.DatePicker) [3]int {
	y, m, d := dp.Value()
	return [3]int{y, m, d}
}

func TestDatePickerTimeAndDisplay(t *testing.T) {
	tf := kit.NewTimeField().Time(9, 5, 3).Precision(kit.TimePrecisionSecond)
	if got := tf.DisplayText(); got != "09:05:03" {
		t.Fatalf("TimeField.DisplayText = %q, want 09:05:03", got)
	}
	tf12 := kit.NewTimeField().Time(21, 30, 0).HourCycle(kit.HourCycleH12)
	if got := tf12.DisplayText(); got != "09:30 PM" {
		t.Fatalf("12h DisplayText = %q, want 09:30 PM", got)
	}

	var gotH, gotM, gotS int
	dp := kit.NewDatePicker().Date(2026, 11, 15).
		TimePrecision(kit.TimePrecisionMinute).DefaultTime(9, 30, 0).
		OnDateTimeChange(func(_, _, _, h, mi, s int, w *gpui.Window) {
			gotH, gotM, gotS = h, mi, s
		})
	if h, m, s := dp.TimeValue(); h != 9 || m != 30 || s != 0 {
		t.Fatalf("default time = %02d:%02d:%02d, want 09:30:00", h, m, s)
	}
	_, win, hw := dataOpenWindow(t, 360, 520, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(dp)
	})
	dataClick(hw, 100, 18)
	if !dp.IsOpen() {
		t.Fatalf("trigger click did not open the popover")
	}
	win.Draw()
	if !strings.Contains(dp.Text(), "09:30") {
		t.Fatalf("Text() = %q, want it to contain 09:30", dp.Text())
	}
	dataClick(hw, 174, 220)
	if gotH != 9 || gotM != 30 || gotS != 0 {
		t.Fatalf("OnDateTimeChange time = %02d:%02d:%02d, want 09:30:00", gotH, gotM, gotS)
	}
}

func TestCalendarRangeAndWeekStart(t *testing.T) {
	cal := kit.NewCalendar().WeekStart(0)
	if names := cal.WeekdayLabels(); len(names) != 7 || names[0] != "Su" {
		t.Fatalf("sunday-first weekday labels = %v", names)
	}
	if names := kit.NewCalendar().WeekdayLabels(); names[0] != "Mo" {
		t.Fatalf("default weekday labels = %v", names)
	}

	cal.Range(2026, 11, 20, 2026, 11, 10)
	sy, sm, sd, ey, em, ed := cal.RangeValue()
	if sy != 2026 || sm != 11 || sd != 10 || ey != 2026 || em != 11 || ed != 20 {
		t.Fatalf("range = %d/%d/%d..%d/%d/%d, want swapped 2026/11/10..2026/11/20",
			sy, sm, sd, ey, em, ed)
	}
	cal.ClearRange()
	if _, _, _, _, _, ed := cal.RangeValue(); ed != 0 {
		t.Fatalf("ClearRange left end day %d", ed)
	}
}

func TestDatePickerRangeText(t *testing.T) {
	dp := kit.NewDatePicker().RangeMode().Range(2026, 11, 10, 2026, 11, 20)
	if got := dp.Text(); got != "2026/11/10 \u2013 2026/11/20" {
		t.Fatalf("range Text() = %q", got)
	}
	dp.Range(2026, 11, 10, 0, 0, 0)
	if got := dp.Text(); got != "2026/11/10" {
		t.Fatalf("pending range Text() = %q", got)
	}
	dp.Clear()
	if got := dp.Text(); got != "" {
		t.Fatalf("cleared range Text() = %q", got)
	}
}
