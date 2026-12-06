package component_test

import (
	"fmt"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func tableRows(n int) []kit.TableRow {
	rows := make([]kit.TableRow, n)
	for i := 0; i < n; i++ {
		rows[i] = kit.TableRow{
			ID:    rowID(i),
			Cells: map[string]string{"name": rowName(i), "qty": "1", "note": "n"},
		}
	}
	return rows
}

func rowID(i int) string   { return fmt.Sprintf("r%02d", i) }
func rowName(i int) string { return "row-" + rowID(i) }

func tableKey(hw interface {
	DispatchInput(platform.Input) platform.DispatchEventResult
}, key string) {
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: key}})
}

// TestDataTableWheelScrollPersists is the regression test for wheel
// scrolling doing nothing (or snapping back each frame): the scrollable
// body's list state must be held by the table, not recreated per frame.
func TestDataTableWheelScrollPersists(t *testing.T) {
	rows := make([]kit.TableRow, 20)
	for i := range rows {
		rows[i] = kit.TableRow{ID: rowID(i), Cells: map[string]string{"name": rowName(i)}}
	}
	clicked := ""
	table := kit.NewTable(
		[]kit.TableColumn{{ID: "name", Header: "Name", Width: 200}},
		rows,
	).Height(96).OnRowClick(func(row kit.TableRow, w *gpui.Window) { clicked = row.ID })
	_, win, hw := dataOpenWindow(t, 340, 260, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	pos := geometry.PointPixels(100, 80)
	for i := 0; i < 3; i++ {
		hw.DispatchInput(platform.ScrollEvent{Position: pos, Delta: platform.ScrollDeltaLines(0, -3)})
		win.Draw()
	}
	if off := table.ScrollOffset(); off <= 0 {
		t.Fatalf("ScrollOffset after wheel = %v, want positive", off)
	}

	// Header is 32px: y=48 is 16px into the body viewport.
	dataClick(hw, 100, 48)
	first := clicked
	if first == "" || first == "r00" {
		t.Fatalf("click after wheel selected %q, want a scrolled-to row", first)
	}

	// A plain redraw must not reset the scroll position.
	win.Draw()
	if off := table.ScrollOffset(); off <= 0 {
		t.Fatalf("ScrollOffset after redraw = %v, want it to persist", off)
	}
	clicked = ""
	dataClick(hw, 100, 48)
	if clicked != first {
		t.Fatalf("after redraw the same spot selected %q, want %q (scroll persisted)", clicked, first)
	}

	// Wheeling back up returns to the first row.
	for i := 0; i < 6; i++ {
		hw.DispatchInput(platform.ScrollEvent{Position: pos, Delta: platform.ScrollDeltaLines(0, 3)})
		win.Draw()
	}
	clicked = ""
	dataClick(hw, 100, 48)
	if clicked != "r00" {
		t.Fatalf("after wheeling back to top, click selected %q, want r00", clicked)
	}
}

// TestDataTableNestedScrollChaining replicates the table_in_scrollable
// example: wheeling over the table scrolls its rows first and leaves the
// outer page alone; once the table bottoms out, the wheel falls through
// to the page.
func TestDataTableNestedScrollChaining(t *testing.T) {
	rows := make([]kit.TableRow, 20)
	for i := range rows {
		rows[i] = kit.TableRow{ID: rowID(i), Cells: map[string]string{"name": rowName(i)}}
	}
	table := kit.NewTable(
		[]kit.TableColumn{{ID: "name", Header: "Name", Width: 200}},
		rows,
	).Height(96)
	filler := func(h float32) gpui.Element {
		d := elements.NewDiv().W_Full().H(geometry.LengthFromPixels(geometry.Px(h)))
		d.Child(elements.NewText("filler"))
		return d
	}
	page := kit.NewScrollable(
		elements.NewDiv().FlexCol().Child(filler(100)).Child(table).Child(filler(400)),
	).Vertical()
	_, win, hw := dataOpenWindow(t, 400, 500, func(w *gpui.Window, cx *app.App) gpui.Element {
		return page
	})

	// Table body spans roughly y 132..228 (100 filler + 32 header).
	pos := geometry.PointPixels(100, 180)
	wheel := func(lines float32) {
		hw.DispatchInput(platform.ScrollEvent{Position: pos, Delta: platform.ScrollDeltaLines(0, lines)})
		win.Draw()
	}
	wheel(-3)
	if off := table.ScrollOffset(); off <= 0 {
		t.Fatalf("wheel over table: table offset = %v, want positive", off)
	}
	if off := page.ScrollOffset().Y.AsF32(); off != 0 {
		t.Fatalf("wheel over table also scrolled the page: page offset = %v, want 0", off)
	}

	// Exhaust the table, then keep wheeling: the page must take over.
	for i := 0; i < 20; i++ {
		wheel(-3)
	}
	tableMax := table.ScrollOffset()
	if tableMax <= 0 {
		t.Fatalf("table never scrolled: offset = %v", tableMax)
	}
	for i := 0; i < 3; i++ {
		wheel(-3)
	}
	if off := page.ScrollOffset().Y.AsF32(); off >= 0 {
		t.Fatalf("wheel past table bottom: page offset = %v, want negative (page scrolled)", off)
	}
	if off := table.ScrollOffset(); off != tableMax {
		t.Fatalf("table offset changed past its bottom: %v -> %v", tableMax, off)
	}
}

// TestDataTableKeyboardNavigation exercises focus + arrow/Home/End/Page/
// Escape selection, skipping disabled rows.
func TestDataTableKeyboardNavigation(t *testing.T) {
	rows := tableRows(5)
	rows[1].Disabled = true
	table := kit.NewTable(
		[]kit.TableColumn{{ID: "name", Header: "Name", Width: 200}},
		rows,
	)
	_, win, hw := dataOpenWindow(t, 300, 220, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})
	win.Focus(table.FocusHandle())

	key := func(k string) {
		tableKey(hw, k)
		win.Draw()
	}
	key("down")
	if got := table.Selected(); got != "r00" {
		t.Fatalf("down from none: Selected = %q, want r00", got)
	}
	key("down")
	if got := table.Selected(); got != "r02" {
		t.Fatalf("down past disabled row: Selected = %q, want r02", got)
	}
	key("up")
	if got := table.Selected(); got != "r00" {
		t.Fatalf("up: Selected = %q, want r00", got)
	}
	key("end")
	if got := table.Selected(); got != "r04" {
		t.Fatalf("end: Selected = %q, want r04", got)
	}
	key("home")
	if got := table.Selected(); got != "r00" {
		t.Fatalf("home: Selected = %q, want r00", got)
	}
	key("pagedown")
	if got := table.Selected(); got != "r04" {
		t.Fatalf("pagedown: Selected = %q, want r04 (clamped)", got)
	}
	key("pageup")
	if got := table.Selected(); got != "r00" {
		t.Fatalf("pageup: Selected = %q, want r00 (clamped)", got)
	}
	key("escape")
	if got := table.Selected(); got != "" {
		t.Fatalf("escape: Selected = %q, want cleared", got)
	}
}

// TestDataTableCellSelection exercises cell-mode clicking and keyboard
// cell movement, including skipping a non-selectable column.
func TestDataTableCellSelection(t *testing.T) {
	rows := tableRows(4)
	rows[2].Disabled = true
	table := kit.NewTable(
		[]kit.TableColumn{
			{ID: "name", Header: "Name", Width: 120},
			{ID: "qty", Header: "Qty", Width: 80, NoSelect: true},
			{ID: "note", Header: "Note", Width: 120},
		},
		rows,
	).CellSelectable(true).Height(160)
	var cellClicks [][2]int
	table.OnCellClick(func(r, c int, row kit.TableRow, w *gpui.Window) {
		cellClicks = append(cellClicks, [2]int{r, c})
	})
	_, win, hw := dataOpenWindow(t, 420, 260, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	// Row-header cell occupies x 0..32; the name cell starts at 32.
	// Row 0 spans y 32..64.
	dataClick(hw, 80, 48)
	if r, c, ok := table.SelectedCell(); !ok || r != 0 || c != 0 {
		t.Fatalf("SelectedCell = (%d,%d,%v), want (0,0,true)", r, c, ok)
	}
	if len(cellClicks) != 1 || cellClicks[0] != [2]int{0, 0} {
		t.Fatalf("cell clicks = %v, want [[0 0]]", cellClicks)
	}

	win.Focus(table.FocusHandle())
	key := func(k string) {
		tableKey(hw, k)
		win.Draw()
	}
	key("right") // skips the non-selectable qty column
	if r, c, _ := table.SelectedCell(); r != 0 || c != 2 {
		t.Fatalf("after right: cell = (%d,%d), want (0,2)", r, c)
	}
	key("down")
	if r, c, _ := table.SelectedCell(); r != 1 || c != 2 {
		t.Fatalf("after down: cell = (%d,%d), want (1,2)", r, c)
	}
	key("left") // skips qty again
	if r, c, _ := table.SelectedCell(); r != 1 || c != 0 {
		t.Fatalf("after left: cell = (%d,%d), want (1,0)", r, c)
	}
	key("tab") // reading order: next cell is (1,2) after skipping qty
	if r, c, _ := table.SelectedCell(); r != 1 || c != 2 {
		t.Fatalf("after tab: cell = (%d,%d), want (1,2)", r, c)
	}

	// Disabled row 2 cells are inert.
	dataClick(hw, 80, 32+2*32+16)
	if r, _, _ := table.SelectedCell(); r != 1 {
		t.Fatalf("clicking disabled row cell moved selection to row %d, want 1", r)
	}

	// The row-header cell selects the whole row.
	dataClick(hw, 16, 48)
	if got := table.Selected(); got != "r00" {
		t.Fatalf("row-header click: Selected = %q, want r00", got)
	}
}

// TestDataTableColumnResize drags the header grip and checks the column
// width clamps to its bounds.
func TestDataTableColumnResize(t *testing.T) {
	table := kit.NewTable(
		[]kit.TableColumn{
			{ID: "name", Header: "Name", Width: 100},
			{ID: "qty", Header: "Qty", Width: 100, MaxWidth: 110},
		},
		tableRows(3),
	).Height(96)
	_, win, hw := dataOpenWindow(t, 340, 200, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})
	left := platform.ButtonLeft
	drag := func(x0, x1 float32) {
		hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(x0, 16)})
		hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(x0, 16), ClickCount: 1})
		hw.DispatchInput(platform.MouseMoveEvent{Position: geometry.PointPixels(x1, 16), PressedButton: &left})
		hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: geometry.PointPixels(x1, 16), ClickCount: 1})
		win.Draw()
	}

	// Grip sits on the first column's right edge (x 93..100, y 0..32).
	drag(97, 137)
	if got := table.ColumnWidth(0); got < 139 || got > 141 {
		t.Fatalf("ColumnWidth(0) after +40 drag = %v, want ~140", got)
	}

	// Second column is capped at MaxWidth 110: drag far right.
	drag(237, 400)
	if got := table.ColumnWidth(1); got < 109 || got > 111 {
		t.Fatalf("ColumnWidth(1) after overshoot drag = %v, want ~110 (max clamp)", got)
	}
}

// TestDataTableDoubleClickAndContextMenu checks double-click firing and
// that right-click records the row without changing the selection.
func TestDataTableDoubleClickAndContextMenu(t *testing.T) {
	var clicks, doubles []string
	var ctxRow string
	table := kit.NewTable(
		[]kit.TableColumn{{ID: "name", Header: "Name", Width: 200}},
		tableRows(4),
	).OnRowClick(func(row kit.TableRow, w *gpui.Window) {
		clicks = append(clicks, row.ID)
	}).OnRowDoubleClick(func(row kit.TableRow, w *gpui.Window) {
		doubles = append(doubles, row.ID)
	}).OnRowContextMenu(func(row kit.TableRow, pos geometry.Point[geometry.Pixels], w *gpui.Window) {
		ctxRow = row.ID
	})
	_, win, hw := dataOpenWindow(t, 300, 220, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	// Double-click row 1 (y 64..96): press with ClickCount 1 then 2.
	pos := geometry.PointPixels(100, 80)
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 2})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 2})
	win.Draw()
	if len(doubles) != 1 || doubles[0] != "r01" {
		t.Fatalf("double clicks = %v, want [r01]", doubles)
	}
	if len(clicks) == 0 {
		t.Fatal("row click never fired")
	}

	// Right-click row 2: context callback fires, selection stays on r01.
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonRight, Position: geometry.PointPixels(100, 112), ClickCount: 1})
	win.Draw()
	if ctxRow != "r02" {
		t.Fatalf("context menu row = %q, want r02", ctxRow)
	}
	if got := table.Selected(); got != "r01" {
		t.Fatalf("right-click changed selection to %q, want r01", got)
	}
	if got := table.RightClickedRow(); got != 2 {
		t.Fatalf("RightClickedRow = %d, want 2", got)
	}
}

// TestDataTableRowsSetterAndCustomCells checks data replacement, dump
// output, and custom cell elements.
func TestDataTableRowsSetterAndCustomCells(t *testing.T) {
	clicked := ""
	table := kit.NewTable(
		[]kit.TableColumn{
			{ID: "name", Header: "Name", Width: 150},
			{ID: "qty", Header: "Qty", Width: 100},
		},
		[]kit.TableRow{{ID: "old", Cells: map[string]string{"name": "Old", "qty": "0"}}},
	).OnRowClick(func(row kit.TableRow, w *gpui.Window) { clicked = row.ID })
	_, win, hw := dataOpenWindow(t, 320, 160, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Child(table)
	})

	table.Rows([]kit.TableRow{
		{ID: "c1", Cells: map[string]string{"name": "Carol", "qty": "3"}, Elements: map[string]func(*gpui.Window) gpui.Element{
			"name": func(w *gpui.Window) gpui.Element {
				chip := elements.NewDiv()
				chip.StyleRef().W(geometry.LengthFromPixels(geometry.Px(40)))
				chip.StyleRef().H(geometry.LengthFromPixels(geometry.Px(16)))
				chip.Child(elements.NewText("chip"))
				return chip
			},
		}},
		{ID: "c2", Cells: map[string]string{"name": "Dave", "qty": "4"}},
	})
	win.Draw()

	headers, dumped := table.Dump()
	if len(headers) != 2 || headers[0] != "Name" || headers[1] != "Qty" {
		t.Fatalf("Headers = %v, want [Name Qty]", headers)
	}
	if len(dumped) != 2 || dumped[0][0] != "Carol" || dumped[1][0] != "Dave" {
		t.Fatalf("Dump rows = %v, want Carol/Dave from the new data", dumped)
	}

	dataClick(hw, 100, 48)
	if clicked != "c1" {
		t.Fatalf("click after Rows() = %q, want c1 (custom-cell row still clickable)", clicked)
	}
}
