package component

import (
	"fmt"
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Calendar renders a month grid date picker (the kit calendar): a header
// with prev/next month navigation, a weekday row (weeks start on Monday) and
// a fixed six-row day grid. English and Chinese weekday/month labels are
// supported.
type Calendar struct {
	year, month int // displayed month
	selY, selM  int
	selD        int // 0 = no selection

	// Optional highlighted range (inclusive); endD 0 disables it.
	rangeStartY, rangeStartM, rangeStartD int
	rangeEndY, rangeEndM, rangeEndD       int

	language   string
	showHeader bool
	width      float32
	weekStart  int // 0 = Sunday.. 6 = Saturday; default 1 (Monday)
	onSelect   func(y, m, d int, w *gpui.Window)

	root *elements.Div
}

// NewCalendar creates a calendar showing the current month.
func NewCalendar() *Calendar {
	now := time.Now()
	return &Calendar{
		year:       now.Year(),
		month:      int(now.Month()),
		language:   "en",
		showHeader: true,
		width:      260,
		weekStart:  1,
	}
}

// Month sets the displayed month (1..12).
func (c *Calendar) Month(m int) *Calendar {
	if m < 1 {
		m = 1
	}
	if m > 12 {
		m = 12
	}
	c.month = m
	return c
}

// Year sets the displayed year.
func (c *Calendar) Year(y int) *Calendar { c.year = y; return c }

// SetDate selects the given date and shows its month.
func (c *Calendar) SetDate(y, m, d int) *Calendar {
	c.selY, c.selM, c.selD = y, m, d
	c.year, c.month = y, m
	return c
}

// Date returns the selected date (year, month, day); day 0 when none.
func (c *Calendar) Date() (int, int, int) { return c.selY, c.selM, c.selD }

// Range highlights the inclusive span between two dates. Passing a zero end
// clears the highlight. The range is display-only: clicks still report the
// picked day through OnSelect.
func (c *Calendar) Range(y1, m1, d1, y2, m2, d2 int) *Calendar {
	if y2 == 0 || d2 == 0 {
		c.ClearRange()
		return c
	}
	if dateKey(y2, m2, d2) < dateKey(y1, m1, d1) {
		y1, m1, d1, y2, m2, d2 = y2, m2, d2, y1, m1, d1
	}
	c.rangeStartY, c.rangeStartM, c.rangeStartD = y1, m1, d1
	c.rangeEndY, c.rangeEndM, c.rangeEndD = y2, m2, d2
	return c
}

// ClearRange removes the highlighted range.
func (c *Calendar) ClearRange() {
	c.rangeStartY, c.rangeStartM, c.rangeStartD = 0, 0, 0
	c.rangeEndY, c.rangeEndM, c.rangeEndD = 0, 0, 0
}

// RangeValue reports the highlighted range endpoints; zeroes when unset.
func (c *Calendar) RangeValue() (int, int, int, int, int, int) {
	return c.rangeStartY, c.rangeStartM, c.rangeStartD,
		c.rangeEndY, c.rangeEndM, c.rangeEndD
}

// dateKey packs a date into a comparable integer.
func dateKey(y, m, d int) int { return y*10000 + m*100 + d }

// SelectedDay selects a day within the currently displayed month.
func (c *Calendar) SelectedDay(d int) *Calendar {
	c.selY, c.selM, c.selD = c.year, c.month, d
	return c
}

// OnSelect registers the day activation handler.
func (c *Calendar) OnSelect(f func(y, m, d int, w *gpui.Window)) *Calendar {
	c.onSelect = f
	return c
}

// Language switches the labels: "en" (default) or "zh".
func (c *Calendar) Language(l string) *Calendar {
	c.language = l
	return c
}

// ShowHeader shows or hides the month navigation header (on by default).
func (c *Calendar) ShowHeader(v ...bool) *Calendar {
	if len(v) > 0 {
		c.showHeader = v[0]
	} else {
		c.showHeader = true
	}
	return c
}

// Width sets the calendar width in logical pixels (default 260).
func (c *Calendar) Width(v float32) *Calendar { c.width = v; return c }

// WeekStart sets the first weekday column: 0 = Sunday.. 6 = Saturday
// (default 1 = Monday).
func (c *Calendar) WeekStart(day int) *Calendar {
	if day < 0 || day > 6 {
		day = 1
	}
	c.weekStart = day
	return c
}

// WeekdayLabels returns the ordered weekday captions for the current
// language and first weekday (Sunday-first when WeekStart(0)).
func (c *Calendar) WeekdayLabels() []string { return c.weekdayNames() }

// weekdayNames returns the weekday labels for the language, ordered from the
// configured first weekday.
func (c *Calendar) weekdayNames() []string {
	en := []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
	zh := []string{"日", "一", "二", "三", "四", "五", "六"}
	names := en
	if c.language == "zh" {
		names = zh
	}
	out := make([]string, 0, 7)
	for i := 0; i < 7; i++ {
		out = append(out, names[(c.weekStart+i)%7])
	}
	return out
}

// monthLabel renders the "November 2026" style header caption.
func (c *Calendar) monthLabel() string {
	if c.language == "zh" {
		return fmt.Sprintf("%d年%d月", c.year, c.month)
	}
	return fmt.Sprintf("%s %d", time.Month(c.month), c.year)
}

// daysInMonth returns the number of days of the given month.
func (c *Calendar) daysInMonth(y, m int) int {
	return time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// firstOffset returns how many leading cells the first day occupies given the
// configured first weekday.
func (c *Calendar) firstOffset(y, m int) int {
	wd := int(time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.UTC).Weekday())
	return (wd - c.weekStart + 7) % 7
}

// ElementID implements gpui.Element.
func (c *Calendar) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Calendar) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Calendar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Calendar) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *Calendar) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("calendar", 0))
	st := d.StyleRef()
	st.FlexCol()
	st.ItemsCenter()
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	st.W(px(c.width))
	if c.showHeader {
		d.Child(c.buildHeader(w))
	}
	d.Child(c.buildWeekdays(w))
	d.Child(c.buildGrid(w))
	return d
}

// buildHeader renders the prev/next navigation arrows and month caption.
func (c *Calendar) buildHeader(w *gpui.Window) *elements.Div {
	t := themed(w)
	head := elements.NewDiv()
	head.ID(idFor("calendar-head", 0))
	hst := head.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.W_Full()
	hst.H(px(36))
	hst.Px(def(8))
	head.Child(c.navButton(w, icons.IconChevronLeft, "calendar-prev", func() {
		c.month--
		if c.month < 1 {
			c.month = 12
			c.year--
		}
	}))
	label := elements.NewDiv()
	label.ID(idFor("calendar-label", 0))
	lst := label.StyleRef()
	lst.Flex1()
	lst.JustifyCenter()
	lst.TextColor(t.Foreground)
	lst.TextSize(abs(t.FontSizeSm))
	lst.FontWeight(500)
	label.Child(elements.NewText(c.monthLabel()))
	head.Child(label)
	head.Child(c.navButton(w, icons.IconChevronRight, "calendar-next", func() {
		c.month++
		if c.month > 12 {
			c.month = 1
			c.year++
		}
	}))
	return head
}

// navButton renders a 28x28 icon button used for month navigation.
func (c *Calendar) navButton(w *gpui.Window, name icons.IconName, key string, step func()) *elements.Div {
	t := themed(w)
	b := elements.NewDiv()
	b.ID(idFor(key, nil))
	bst := b.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.W(px(28))
	bst.H(px(28))
	bst.Rounded(abs(4))
	bst.CursorPointer()
	b.Hover(func(h *style.StyleRefinement) {
		h.BgColor(t.MutedBackground)
	})
	b.Child(icons.Svg(name, 16, t.MutedForeground))
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		step()
		w.Refresh()
	})
	return b
}

// buildWeekdays renders the Monday-first weekday caption row.
func (c *Calendar) buildWeekdays(w *gpui.Window) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("calendar-weekdays", 0))
	rst := row.StyleRef()
	rst.Flex()
	rst.H(px(20))
	for i, name := range c.weekdayNames() {
		cell := elements.NewDiv()
		cell.ID(idFor("calendar-weekday", i))
		cst := cell.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.W(px(32))
		cst.H(px(20))
		cst.TextColor(t.MutedForeground)
		cst.TextSize(abs(t.FontSizeXs))
		cell.Child(elements.NewText(name))
		row.Child(cell)
	}
	return row
}

// buildGrid renders the fixed six-row day grid; leading and trailing cells
// show the adjacent months in the muted color.
func (c *Calendar) buildGrid(w *gpui.Window) *elements.Div {
	grid := elements.NewDiv()
	grid.ID(idFor("calendar-grid", 0))
	gst := grid.StyleRef()
	gst.FlexCol()
	offset := c.firstOffset(c.year, c.month)
	total := c.daysInMonth(c.year, c.month)
	prevY, prevM := c.neighbors(-1)
	prevDays := c.daysInMonth(prevY, prevM)
	for r := 0; r < 6; r++ {
		row := elements.NewDiv()
		row.ID(idFor("calendar-row", r))
		rst := row.StyleRef()
		rst.Flex()
		for col := 0; col < 7; col++ {
			i := r*7 + col
			dayNum := i - offset + 1
			var y, m, day int
			inMonth := dayNum >= 1 && dayNum <= total
			switch {
			case inMonth:
				y, m, day = c.year, c.month, dayNum
			case dayNum < 1:
				y, m, day = prevY, prevM, prevDays+dayNum
			default:
				ny, nm := c.neighbors(1)
				y, m, day = ny, nm, dayNum-total
			}
			row.Child(c.buildDay(w, y, m, day, inMonth))
		}
		grid.Child(row)
	}
	return grid
}

// neighbors returns the year/month before (dir -1) or after (dir 1) the
// displayed month.
func (c *Calendar) neighbors(dir int) (int, int) {
	m := c.month + dir
	y := c.year
	if m < 1 {
		m = 12
		y--
	}
	if m > 12 {
		m = 1
		y++
	}
	return y, m
}

// buildDay renders one day cell with its selection/today/hover states.
func (c *Calendar) buildDay(w *gpui.Window, y, m, day int, inMonth bool) *elements.Div {
	t := themed(w)
	now := time.Now()
	selected := c.selD != 0 && y == c.selY && m == c.selM && day == c.selD
	today := y == now.Year() && m == int(now.Month()) && day == now.Day()
	inRange := c.rangeEndD != 0 &&
		dateKey(y, m, day) >= dateKey(c.rangeStartY, c.rangeStartM, c.rangeStartD) &&
		dateKey(y, m, day) <= dateKey(c.rangeEndY, c.rangeEndM, c.rangeEndD)
	endpoint := c.rangeEndD != 0 &&
		dateKey(y, m, day) == dateKey(c.rangeEndY, c.rangeEndM, c.rangeEndD)

	d := elements.NewDiv()
	d.ID(idFor("calendar-day", fmt.Sprintf("%d-%d-%d", y, m, day)))
	dst := d.StyleRef()
	dst.Flex()
	dst.ItemsCenter()
	dst.JustifyCenter()
	dst.W(px(32))
	dst.H(px(32))
	dst.Rounded(abs(6))
	dst.CursorPointer()
	if selected || endpoint {
		dst.BgColor(t.PrimaryBackground)
		dst.TextColor(t.PrimaryForeground)
	} else {
		if inRange {
			dst.BgColor(t.Selection)
		}
		if inMonth {
			dst.TextColor(t.Foreground)
		} else {
			dst.TextColor(t.MutedForeground)
		}
		d.Hover(func(h *style.StyleRefinement) {
			h.BgColor(t.MutedBackground)
		})
	}
	if today {
		dst.SetBorderColor(t.Ring)
		dst.Border(abs(1))
	}
	dst.TextSize(abs(t.FontSizeSm))
	d.Child(elements.NewText(fmt.Sprintf("%d", day)))
	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		c.selY, c.selM, c.selD = y, m, day
		if !inMonth {
			c.year, c.month = y, m
		}
		if c.onSelect != nil {
			c.onSelect(y, m, day, w)
		}
		w.Refresh()
	})
	return d
}
