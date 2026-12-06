package component_test

import (
	"image"
	"testing"
	"time"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// dataView is the root view entity for data-display tests.
type dataView struct{}

// dataOpenWindow opens a headless window with the given root element builder
// and draws the first frame.
func dataOpenWindow(t *testing.T, width, height int, build func(w *gpui.Window, cx *app.App) gpui.Element) (*headless.Platform, *gpui.Window, *headless.Window) {
	t.Helper()
	hp := headless.New(geometry.SizePixels(float32(width), float32(height)))
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[dataView](appl, platform.WindowOptions{Title: "data"},
		func(w *gpui.Window, cx *app.Context[dataView]) dataView { return dataView{} })
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), build)
	handle.Window.Draw()
	hw := hp.LastWindow()
	if hw == nil {
		t.Fatal("no headless window")
	}
	return hp, handle.Window, hw
}

// dataClick dispatches a left-button press+release at the given position.
func dataClick(hw *headless.Window, x, y float32) {
	pos := geometry.PointPixels(x, y)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

// dataPixelAt reads one RGBA pixel from the headless framebuffer.
func dataPixelAt(t *testing.T, hw *headless.Window, x, y int) (r, g, b, a uint8) {
	t.Helper()
	img := hw.Image()
	if img == nil {
		t.Fatal("no rendered image")
	}
	rgba := headless.ImageToRGBA(img)
	c := rgba.RGBAAt(x, y)
	return c.R, c.G, c.B, c.A
}

// TestDataRendersAndRowClick checks the header/body/zebra rendering and that
// clicking a row selects it and fires OnRowClick.
func TestDataRendersAndRowClick(t *testing.T) {
	clicked := ""
	table := kit.NewTable(
		[]kit.TableColumn{
			{ID: "name", Header: "Name", Width: 150, Sortable: true},
			{ID: "qty", Header: "Qty", Width: 150, Align: "right"},
		},
		[]kit.TableRow{
			{ID: "bob", Cells: map[string]string{"name": "Bob", "qty": "1"}},
			{ID: "alice", Cells: map[string]string{"name": "Alice", "qty": "2"}},
			{ID: "carol", Cells: map[string]string{"name": "Carol", "qty": "3"}},
		},
	).ZebraStripes().OnRowClick(func(row kit.TableRow, w *gpui.Window) {
		clicked = row.ID
		w.Refresh()
	})
	_, _, hw := dataOpenWindow(t, 320, 160, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	// Header strip (#fafafa) differs from the first body row (white), and
	// zebra stripes paint the second row like the header.
	hR, hG, hB, _ := dataPixelAt(t, hw, 150, 16)
	r0, g0, b0, _ := dataPixelAt(t, hw, 150, 48)
	r1, g1, b1, _ := dataPixelAt(t, hw, 150, 80)
	if hR == r0 && hG == g0 && hB == b0 {
		t.Fatalf("header strip renders like the body: header=(%d,%d,%d) row0=(%d,%d,%d)", hR, hG, hB, r0, g0, b0)
	}
	if hR != r1 || hG != g1 || hB != b1 {
		t.Fatalf("zebra row differs from header: header=(%d,%d,%d) row1=(%d,%d,%d)", hR, hG, hB, r1, g1, b1)
	}

	// The second body row (alice) spans y 64..96 (header 0..32, bob 32..64).
	dataClick(hw, 100, 80)
	if clicked != "alice" {
		t.Fatalf("row click fired for %q, want alice", clicked)
	}
	if table.Selected() != "alice" {
		t.Fatalf("Selected() = %q, want alice", table.Selected())
	}
}

// TestDataSortOrdersRows verifies that Sort reorders the rows and that header
// clicks toggle the sort state.
func TestDataSortOrdersRows(t *testing.T) {
	clicked := ""
	table := kit.NewTable(
		[]kit.TableColumn{
			{ID: "name", Header: "Name", Width: 300, Sortable: true},
		},
		[]kit.TableRow{
			{ID: "carol", Cells: map[string]string{"name": "Carol"}},
			{ID: "alice", Cells: map[string]string{"name": "Alice"}},
			{ID: "bob", Cells: map[string]string{"name": "Bob"}},
		},
	).OnRowClick(func(row kit.TableRow, w *gpui.Window) {
		clicked = row.ID
	})
	_, win, hw := dataOpenWindow(t, 320, 140, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	// Programmatic ascending sort: the top body row is Alice.
	table.Sort("name", false)
	win.Draw()
	dataClick(hw, 100, 48)
	if clicked != "alice" {
		t.Fatalf("after ascending sort the top row is %q, want alice", clicked)
	}

	// Descending: Carol on top.
	table.Sort("name", true)
	win.Draw()
	dataClick(hw, 100, 48)
	if clicked != "carol" {
		t.Fatalf("after descending sort the top row is %q, want carol", clicked)
	}
	if col, desc := table.SortColumn(); col != "name" || !desc {
		t.Fatalf("SortColumn() = (%q, %v), want (name, true)", col, desc)
	}

	// Header click toggles the sort direction.
	dataClick(hw, 100, 16)
	if _, desc := table.SortColumn(); desc {
		t.Fatal("header click did not toggle the descending sort off")
	}
	if col, _ := table.SortColumn(); col != "name" {
		t.Fatalf("header click lost the sort column: %q", col)
	}
}

// TestDataCalendarSelectDay clicks the deterministic cell of a known date and
// checks the selection callback and state.
func TestDataCalendarSelectDay(t *testing.T) {
	selectedY, selectedM, selectedD := 0, 0, 0
	cal := kit.NewCalendar().Year(2026).Month(11).OnSelect(func(y, m, d int, w *gpui.Window) {
		selectedY, selectedM, selectedD = y, m, d
		w.Refresh()
	})
	_, _, hw := dataOpenWindow(t, 300, 280, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(cal)
	})

	// Independent weekday math: November 1, 2026; weeks start on Monday.
	offset := (int(time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC).Weekday()) + 6) % 7
	index := offset + 14 // day 15
	row, col := index/7, index%7
	x := float32(18 + col*32 + 16) // the 224px grid centers in the 260px calendar
	y := float32(56 + row*32 + 16) // header 36 + weekday row 20
	dataClick(hw, x, y)

	if selectedY != 2026 || selectedM != 11 || selectedD != 15 {
		t.Fatalf("OnSelect = (%d, %d, %d), want (2026, 11, 15)", selectedY, selectedM, selectedD)
	}
	if y2, m2, d2 := cal.Date(); y2 != 2026 || m2 != 11 || d2 != 15 {
		t.Fatalf("Date() = (%d, %d, %d), want (2026, 11, 15)", y2, m2, d2)
	}
}

// TestDataColorPicker simulates pointer interaction on the saturation /
// lightness area and the hue bar and checks the resulting color.
func TestDataColorPicker(t *testing.T) {
	changes := 0
	picker := kit.NewColorPicker().
		Color(gc.HSLA(0.6, 0.1, 0.5, 1)).
		ShowHex().
		OnChange(func(c gc.Hsla, w *gpui.Window) {
			changes++
		})
	_, _, hw := dataOpenWindow(t, 300, 400, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(picker)
	})

	// Picker width 240 with 12px padding: the SL area spans x 12..228,
	// y 12..162; the hue bar starts at y 170 (8px gap).
	dataClick(hw, 120, 87) // area center: s = 0.5, l = 0.5
	cur := picker.Current()
	if dataAbsF(cur.S-0.5) > 0.02 || dataAbsF(cur.L-0.5) > 0.02 || dataAbsF(cur.H-0.6) > 0.02 {
		t.Fatalf("after SL click Current() = %+v, want s=0.5 l=0.5 h=0.6", cur)
	}

	dataClick(hw, 66, 176) // 25% along the hue bar
	cur = picker.Current()
	if dataAbsF(cur.H-0.25) > 0.02 {
		t.Fatalf("after hue click Current().H = %v, want ~0.25", cur.H)
	}
	if dataAbsF(cur.S-0.5) > 0.02 || dataAbsF(cur.L-0.5) > 0.02 {
		t.Fatalf("hue click changed s/l: %+v", cur)
	}
	if changes != 2 {
		t.Fatalf("OnChange fired %d times, want 2", changes)
	}

	// Programmatic set + hex formatting round trip.
	picker.SetColor(gc.RGB(0xff7f00).Hsla())
	if got, want := picker.HexString(), "#ff7f00"; got != want {
		t.Fatalf("HexString() = %q, want %q", got, want)
	}
	if c := picker.Current(); dataAbsF(c.A-1) > 0.001 {
		t.Fatalf("Current().A = %v, want 1", c.A)
	}
}

// dataAbsF returns |v|.
func dataAbsF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TestDataImagePixels renders a synthetic two-color image stretched across
// the canvas and checks the framebuffer colors on both sides.
func TestDataImagePixels(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	// Left pixel red, right pixel blue (straight RGBA bytes).
	img.Pix[0], img.Pix[1], img.Pix[2], img.Pix[3] = 255, 0, 0, 255
	img.Pix[4], img.Pix[5], img.Pix[6], img.Pix[7] = 0, 0, 255, 255
	picture := kit.NewImage(img).Fit("fill").Width(20).Height(10)
	_, _, hw := dataOpenWindow(t, 80, 40, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(picture)
	})
	r, g, b, a := dataPixelAt(t, hw, 5, 5)
	if a == 0 {
		t.Fatal("image area is transparent")
	}
	if r < 200 || g > 80 || b > 80 {
		t.Fatalf("left half pixel = (%d,%d,%d,%d), want red-dominant", r, g, b, a)
	}
	r, g, b, a = dataPixelAt(t, hw, 15, 5)
	if b < 200 || r > 80 || g > 80 {
		t.Fatalf("right half pixel = (%d,%d,%d,%d), want blue-dominant", r, g, b, a)
	}
}

// TestDataChartsAndPlotRender draws every chart kind plus plots (including
// empty data) and checks painted pixels to smoke out panics and gaps.
func TestDataChartsAndPlotRender(t *testing.T) {
	series := []kit.ChartSeries{
		{Name: "Alpha", Points: []kit.ChartPoint{{Label: "Q1", Value: 2}, {Label: "Q2", Value: 5}, {Label: "Q3", Value: 3}}},
		{Name: "Beta", Points: []kit.ChartPoint{{Label: "Q1", Value: 4}, {Label: "Q2", Value: 1}, {Label: "Q3", Value: 4}}, Color: gc.RGB(0xff8800).Hsla()},
	}
	line := kit.NewChart(kit.ChartLine, series).ShowGrid().ShowAxes().ShowLegend()
	bar := kit.NewChart(kit.ChartBar, series[:1]).ShowGrid().ShowAxes().ShowValues()
	pie := kit.NewChart(kit.ChartPie, []kit.ChartSeries{
		{Name: "One", Points: []kit.ChartPoint{{Value: 3}}},
		{Name: "Two", Points: []kit.ChartPoint{{Value: 2}}},
		{Name: "Three", Points: []kit.ChartPoint{{Value: 1}}},
	}).ShowLegend().ShowValues()
	area := kit.NewChart(kit.ChartArea, series[:1]).ShowGrid()
	empty := kit.NewChart(kit.ChartPie, nil).ShowGrid().ShowAxes().ShowLegend()
	plot := kit.NewPlot().Points([]kit.ChartPoint{
		{Label: "a", Value: 1}, {Label: "b", Value: 3}, {Label: "c", Value: 2},
	}).ShowGrid().ShowAxes()
	emptyPlot := kit.NewPlot()
	gap := geometry.PixelsDefinite(geometry.Px(6))
	_, _, hw := dataOpenWindow(t, 340, 1300, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().FlexCol().Gap(gap).
			Children(line, bar, pie, area, empty, plot, emptyPlot)
	})

	// The bar chart is the second child (y 186..366). Its first bar (value
	// 2 of max 5) fills the left third of the plot: sample inside it.
	r, g, b, a := dataPixelAt(t, hw, 50, 320)
	if a < 200 || b < 200 || r > 200 {
		t.Fatalf("bar pixel = (%d,%d,%d,%d), want an opaque blue-ish chart color", r, g, b, a)
	}
	// The pie chart is the third child (y 372..552); its first wedge covers
	// the point right of center.
	r, g, b, a = dataPixelAt(t, hw, 170, 461)
	if a < 200 {
		t.Fatalf("pie wedge pixel = (%d,%d,%d,%d), want an opaque wedge fill", r, g, b, a)
	}
}

// TestDataAttachmentChipActions renders a file chip and checks the open and
// remove handlers (the remove click must not trigger the open handler).
func TestDataAttachmentChipActions(t *testing.T) {
	opened, removed := 0, 0
	att := kit.NewAttachment("report.pdf").FileType("pdf").Size("2.4 MB").
		OnOpen(func(w *gpui.Window) { opened++ }).
		OnRemove(func(w *gpui.Window) { removed++ })
	_, win, hw := dataOpenWindow(t, 300, 60, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(att)
	})

	// The chip fills the window origin; click on the icon/name area.
	dataClick(hw, 60, 15)
	if opened != 1 {
		t.Fatalf("open fired %d times, want 1", opened)
	}
	if removed != 0 {
		t.Fatalf("remove fired %d times before clicking X, want 0", removed)
	}

	// Uploading mode: the chip becomes 240px wide with the progress bar and
	// the X button pins to its right edge (x 210..230, row center y ~15).
	att.Uploading(0.5)
	win.Draw()
	dataClick(hw, 220, 15)
	if removed != 1 {
		t.Fatalf("remove fired %d times, want 1", removed)
	}
	if opened != 1 {
		t.Fatalf("open fired %d times after remove click, want 1", opened)
	}
}
