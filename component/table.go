package component

import (
	"sort"
	"strings"
	"sync/atomic"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// TableColumn describes one column of a Table.
type TableColumn struct {
	// ID keys row cells (TableRow.Cells) and identifies the sort column.
	ID string
	// Header is the text shown in the header cell.
	Header string
	// Width fixes the column width in logical pixels; 0 distributes the
	// remaining space evenly (Flex1).
	Width float32
	// Align is the cell text alignment: "left" (default), "center", "right".
	Align string
	// Sortable allows the header click to sort rows by this column.
	Sortable bool
	// SortFunc compares two cell values of this column; it receives the two
	// cell strings (as any). When nil, cells compare as strings.
	SortFunc func(a, b any) int
	// MinWidth and MaxWidth bound drag-resizing of this column (0 uses the
	// defaults 20 and 1200, like the upstream Column).
	MinWidth float32
	MaxWidth float32
	// NoResize excludes this column from drag-resize grips.
	NoResize bool
	// NoSelect excludes this column (and its cells) from selection.
	NoSelect bool
}

func (c TableColumn) minWidth() float32 {
	if c.MinWidth > 0 {
		return c.MinWidth
	}
	return 20
}

func (c TableColumn) maxWidth() float32 {
	if c.MaxWidth > 0 {
		return c.MaxWidth
	}
	return 1200
}

func (c TableColumn) selectable() bool { return !c.NoSelect }

// TableRow is one data row of a Table. Cells are keyed by column ID.
type TableRow struct {
	ID       string
	Cells    map[string]string
	Data     any
	Disabled bool
	// Elements optionally renders custom cell content per column ID instead
	// of the plain text cell (the upstream delegate's render_td equivalent
	// for this string-cell model).
	Elements map[string]func(*gpui.Window) gpui.Element
}

// Table renders a themed data table (the kit DataTable): a header row with
// sortable columns, zebra striping, row selection and an optional
// virtualized scroll viewport.
//
// Selection modes follow upstream: row selection is on by default;
// ColSelectable and CellSelectable add column/cell selection. The table is
// focusable — clicking it focuses it and arrow keys, Home/End, PageUp/
// PageDown and Escape move or clear the selection (Tab moves between cells
// in cell mode). Fixed-width header columns can be drag-resized by their
// right edge unless ColResizable is turned off.
type Table struct {
	cols       []TableColumn
	rows       []TableRow
	view       []TableRow
	sortCol    string
	sortDesc   bool
	selectedID string
	selectedIx int
	rowHeight  float32
	header     bool
	zebra      bool
	bordered   bool
	scrollable bool
	height     float32
	width      float32
	loading    bool
	loadRows   int
	seed       uint64

	focus          gpui.FocusHandle
	scrollHandle   *elements.ScrollHandle
	viewport       *elements.Div
	rowSelectable  bool
	colSelectable  bool
	cellSelectable bool
	colResizable   bool
	loopSelection  bool
	headerHeight   float32

	selectedCol    int
	cellRow        int
	cellCol        int
	hasCell        bool
	rightClickedID string
	rightClickedIx int

	onRowClick        func(row TableRow, w *gpui.Window)
	onCellClick       func(rowIx, colIx int, row TableRow, w *gpui.Window)
	onRowDoubleClick  func(row TableRow, w *gpui.Window)
	onCellDoubleClick func(rowIx, colIx int, row TableRow, w *gpui.Window)
	onRowContextMenu  func(row TableRow, pos geometry.Point[geometry.Pixels], w *gpui.Window)

	resizeCol    int
	resizeStartX float32
	resizeStartW float32
	resizing     bool

	headCells []gpui.Element
	colWidths []float32

	root *elements.Div
}

// tableSeedCounter generates stable per-construction element id seeds so the
// virtualized list inside a scrollable table keeps its element state (scroll
// offset) across frames.
var tableSeedCounter atomic.Uint64

// NewTable creates a table with the given columns and rows.
func NewTable(cols []TableColumn, rows []TableRow) *Table {
	t := &Table{
		rowHeight:      32,
		header:         true,
		bordered:       true,
		height:         240,
		seed:           tableSeedCounter.Add(1),
		focus:          gpui.NewFocusHandle(),
		scrollHandle:   elements.NewScrollHandle(),
		rowSelectable:  true,
		colResizable:   true,
		selectedIx:     -1,
		selectedCol:    -1,
		rightClickedIx: -1,
		resizeCol:      -1,
	}
	t.cols = append([]TableColumn(nil), cols...)
	t.rows = append([]TableRow(nil), rows...)
	t.applySort()
	return t
}

// Columns replaces the column definitions.
func (t *Table) Columns(cols []TableColumn) *Table {
	t.cols = append([]TableColumn(nil), cols...)
	if t.selectedCol >= len(t.cols) {
		t.selectedCol = -1
	}
	if t.hasCell && t.cellCol >= len(t.cols) {
		t.hasCell = false
	}
	return t
}

// Rows replaces the data rows, re-applying the active sort. The scroll
// position is kept where possible; a selection pointing at removed rows is
// cleared.
func (t *Table) Rows(rows []TableRow) *Table {
	t.rows = append([]TableRow(nil), rows...)
	t.applySort()
	if t.selectedID != "" && t.indexOfID(t.selectedID) < 0 {
		t.selectedID = ""
		t.selectedIx = -1
	}
	if t.hasCell && (t.cellRow < 0 || t.cellRow >= len(t.view)) {
		t.hasCell = false
	}
	return t
}

func (t *Table) indexOfID(id string) int {
	for i, r := range t.view {
		if r.ID == id {
			return i
		}
	}
	return -1
}

// Sort orders the rows by the given column. When the column declares a
// SortFunc it is used, otherwise cell values compare as strings.
func (t *Table) Sort(colID string, desc bool) *Table {
	t.sortCol, t.sortDesc = colID, desc
	t.applySort()
	return t
}

// SortColumn returns the current sort column and whether it is descending.
// The column is empty when no sort is active.
func (t *Table) SortColumn() (string, bool) { return t.sortCol, t.sortDesc }

// OnRowClick registers the row activation handler.
func (t *Table) OnRowClick(f func(row TableRow, w *gpui.Window)) *Table {
	t.onRowClick = f
	return t
}

// OnCellClick registers the cell activation handler (cell selection mode).
func (t *Table) OnCellClick(f func(rowIx, colIx int, row TableRow, w *gpui.Window)) *Table {
	t.onCellClick = f
	return t
}

// OnRowDoubleClick registers the row double-click handler.
func (t *Table) OnRowDoubleClick(f func(row TableRow, w *gpui.Window)) *Table {
	t.onRowDoubleClick = f
	return t
}

// OnCellDoubleClick registers the cell double-click handler (cell mode).
func (t *Table) OnCellDoubleClick(f func(rowIx, colIx int, row TableRow, w *gpui.Window)) *Table {
	t.onCellDoubleClick = f
	return t
}

// OnRowContextMenu registers the row right-click handler. A right-click
// records the right-clicked row (RightClickedRow) without changing the
// selection, like upstream.
func (t *Table) OnRowContextMenu(f func(row TableRow, pos geometry.Point[geometry.Pixels], w *gpui.Window)) *Table {
	t.onRowContextMenu = f
	return t
}

// SelectedID selects the row with the given id (empty clears the selection).
func (t *Table) SelectedID(id string) *Table {
	t.selectedID = id
	if id == "" {
		t.selectedIx = -1
	} else {
		t.selectedIx = t.indexOfID(id)
	}
	return t
}

// Selected returns the id of the selected row ("" when none).
func (t *Table) Selected() string { return t.selectedID }

// SelectedRow returns the view index of the selected row (-1 when none).
func (t *Table) SelectedRow() int {
	if t.cellSelectable && t.hasCell {
		return t.cellRow
	}
	if t.selectedIx >= 0 && t.selectedIx < len(t.view) {
		return t.selectedIx
	}
	if t.selectedID != "" {
		return t.indexOfID(t.selectedID)
	}
	return -1
}

// SetSelectedRow selects the row at the given view index and scrolls it
// into view. Disabled rows are skipped for selection purposes only when
// moving by keyboard; an explicit index is honored as given.
func (t *Table) SetSelectedRow(ix int) *Table {
	if ix < 0 || ix >= len(t.view) {
		return t
	}
	t.selectViewIx(ix)
	return t
}

// RowSelectable toggles row selection (on by default).
func (t *Table) RowSelectable(v ...bool) *Table {
	t.rowSelectable = true
	if len(v) > 0 {
		t.rowSelectable = v[0]
	}
	return t
}

// ColSelectable toggles column selection: clicking a header selects its
// column and Left/Right move the column selection.
func (t *Table) ColSelectable(v ...bool) *Table {
	t.colSelectable = true
	if len(v) > 0 {
		t.colSelectable = v[0]
	}
	return t
}

// CellSelectable toggles cell selection: clicking a cell selects it, a
// narrow row-header column appears for selecting whole rows, and the arrow
// keys move the cell cursor.
func (t *Table) CellSelectable(v ...bool) *Table {
	t.cellSelectable = true
	if len(v) > 0 {
		t.cellSelectable = v[0]
	}
	return t
}

// SelectedCol returns the selected column index (-1 when none).
func (t *Table) SelectedCol() int { return t.selectedCol }

// SetSelectedCol selects a column by index (-1 clears).
func (t *Table) SetSelectedCol(ix int) *Table {
	if ix < 0 {
		t.selectedCol = -1
		return t
	}
	if ix < len(t.cols) {
		t.selectedCol = ix
	}
	return t
}

// SelectedCell returns the selected cell position and whether one is set.
func (t *Table) SelectedCell() (rowIx, colIx int, ok bool) {
	return t.cellRow, t.cellCol, t.hasCell
}

// SetSelectedCell selects a cell by view row/column index.
func (t *Table) SetSelectedCell(rowIx, colIx int) *Table {
	if rowIx < 0 || rowIx >= len(t.view) || colIx < 0 || colIx >= len(t.cols) {
		return t
	}
	t.hasCell = true
	t.cellRow, t.cellCol = rowIx, colIx
	t.selectViewIx(rowIx)
	return t
}

// RightClickedRow returns the view index recorded by the last row
// right-click (-1 when none).
func (t *Table) RightClickedRow() int { return t.rightClickedIx }

// LoopSelection makes keyboard selection wrap around at the ends.
func (t *Table) LoopSelection(v ...bool) *Table {
	t.loopSelection = true
	if len(v) > 0 {
		t.loopSelection = v[0]
	}
	return t
}

// ColResizable toggles drag-resizing of columns (on by default).
func (t *Table) ColResizable(v ...bool) *Table {
	t.colResizable = true
	if len(v) > 0 {
		t.colResizable = v[0]
	}
	return t
}

// ColumnWidth returns the current width of column ix: the fixed width when
// set, otherwise the last measured header width.
func (t *Table) ColumnWidth(ix int) float32 {
	if ix < 0 || ix >= len(t.cols) {
		return 0
	}
	if ix < len(t.colWidths) && t.colWidths[ix] > 0 {
		return t.colWidths[ix]
	}
	return t.cols[ix].Width
}

// ScrollToRow scrolls the given view row to the top of the viewport on
// the next frame (scrollable mode). Out-of-range indexes are ignored.
func (t *Table) ScrollToRow(ix int) *Table {
	if ix >= 0 && ix < len(t.view) && t.scrollHandle != nil {
		t.scrollHandle.SetTop(geometry.Px(float32(ix) * t.rowHeight))
	}
	return t
}

// ScrollOffset returns the current vertical scroll offset in pixels.
func (t *Table) ScrollOffset() float32 {
	if t.scrollHandle == nil {
		return 0
	}
	return t.scrollHandle.Top().AsF32()
}

// revealRow scrolls the minimum amount needed to make row ix visible.
func (t *Table) revealRow(ix int) {
	if t.scrollHandle == nil || t.rowHeight <= 0 {
		return
	}
	vh := t.height
	if vh <= 0 {
		vh = 240
	}
	top := t.scrollHandle.Top().AsF32()
	rowTop := float32(ix) * t.rowHeight
	switch {
	case rowTop < top:
		t.scrollHandle.SetTop(geometry.Px(rowTop))
	case rowTop+t.rowHeight > top+vh:
		t.scrollHandle.SetTop(geometry.Px(rowTop + t.rowHeight - vh))
	}
}

// Headers returns the column header labels (upstream TableState::headers).
func (t *Table) Headers() []string {
	out := make([]string, len(t.cols))
	for i, c := range t.cols {
		out[i] = c.Header
	}
	return out
}

// Dump returns the headers and every displayed row's cell strings in column
// order (upstream TableState::dump), for tests and debugging.
func (t *Table) Dump() ([]string, [][]string) {
	rows := make([][]string, len(t.view))
	for i, r := range t.view {
		cells := make([]string, len(t.cols))
		for j, c := range t.cols {
			cells[j] = r.Cells[c.ID]
		}
		rows[i] = cells
	}
	return t.Headers(), rows
}

// FocusHandle returns the table's focus handle.
func (t *Table) FocusHandle() gpui.FocusHandle { return t.focus }

// Focus focuses the table through the window.
func (t *Table) Focus(w *gpui.Window) { w.Focus(t.focus) }

// RowHeight sets the row (and header) height in logical pixels; default 32.
func (t *Table) RowHeight(h float32) *Table {
	t.rowHeight = h
	return t
}

// HeaderHeight sets the header row height separately from the body rows;
// 0 uses the row height.
func (t *Table) HeaderHeight(h float32) *Table { t.headerHeight = h; return t }

func (t *Table) headerRowHeight() float32 {
	if t.headerHeight > 0 {
		return t.headerHeight
	}
	return t.rowHeight
}

// Header shows or hides the header row (on by default).
func (t *Table) Header(v ...bool) *Table {
	if len(v) > 0 {
		t.header = v[0]
	} else {
		t.header = true
	}
	return t
}

// ZebraStripes paints even rows with the theme's TableEvenBackground.
func (t *Table) ZebraStripes(v ...bool) *Table {
	if len(v) > 0 {
		t.zebra = v[0]
	} else {
		t.zebra = true
	}
	return t
}

// Bordered draws the outer frame plus row separator lines with the theme's
// border colors (on by default, the kit behavior).
func (t *Table) Bordered(v ...bool) *Table {
	if len(v) > 0 {
		t.bordered = v[0]
	} else {
		t.bordered = true
	}
	return t
}

// Scrollable puts the body rows into a virtualized scroll viewport
// (elements.NewList with a painted scrollbar).
func (t *Table) Scrollable(v ...bool) *Table {
	if len(v) > 0 {
		t.scrollable = v[0]
	} else {
		t.scrollable = true
	}
	return t
}

// Height sets the scroll viewport height in logical pixels and puts the body
// in scrollable mode, so rows keep their row height and the table scrolls
// instead of shrinking (default 240 in scrollable mode).
func (t *Table) Height(h float32) *Table {
	t.height = h
	t.scrollable = true
	return t
}

// Loading shows skeleton rows instead of the data (default 6 rows).
func (t *Table) Loading(v bool) *Table { t.loading = v; return t }

// LoadingRows sets how many skeleton rows the loading state draws.
func (t *Table) LoadingRows(n int) *Table {
	if n > 0 {
		t.loadRows = n
	}
	return t
}

// Width fixes the table width in logical pixels; by default the table fills
// its container.
func (t *Table) Width(w float32) *Table { t.width = w; return t }

// applySort recomputes the displayed row order from the sort state.
func (t *Table) applySort() {
	view := append([]TableRow(nil), t.rows...)
	if t.sortCol == "" {
		t.view = view
		return
	}
	var col *TableColumn
	for i := range t.cols {
		if t.cols[i].ID == t.sortCol {
			col = &t.cols[i]
			break
		}
	}
	if col == nil {
		t.view = view
		return
	}
	sort.SliceStable(view, func(i, j int) bool {
		c := t.compare(col, view[i], view[j])
		if t.sortDesc {
			return c > 0
		}
		return c < 0
	})
	t.view = view
}

// compare orders two rows by the column: SortFunc when declared, else a
// string comparison of the cell values.
func (t *Table) compare(col *TableColumn, a, b TableRow) int {
	av, bv := a.Cells[col.ID], b.Cells[col.ID]
	if col.SortFunc != nil {
		return col.SortFunc(av, bv)
	}
	return strings.Compare(av, bv)
}

// selectViewIx records the row selection for a view index and asks the
// scroll viewport to reveal it.
func (t *Table) selectViewIx(ix int) {
	if ix < 0 || ix >= len(t.view) {
		return
	}
	t.selectedIx = ix
	t.selectedID = t.view[ix].ID
	if t.scrollable {
		t.revealRow(ix)
	}
	if t.cellSelectable && t.hasCell {
		t.cellRow = ix
	}
}

// ElementID implements gpui.Element.
func (t *Table) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *Table) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *Table) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// canScrollBy reports whether the body viewport can still scroll in the
// direction of a wheel delta (negative Y = wheel down = content moves up).
func (t *Table) canScrollBy(dy float32) bool {
	if t.scrollHandle == nil {
		return false
	}
	switch {
	case dy < 0:
		return t.scrollHandle.Top().AsF32() < t.scrollHandle.MaxTop().AsF32()-0.5
	case dy > 0:
		return t.scrollHandle.Top().AsF32() > 0.5
	}
	return false
}

// paintBodyScrollbar paints the overlay track+thumb for the body viewport
// from the scroll handle's live offset and extent.
func (t *Table) paintBodyScrollbar(w *gpui.Window) {
	if t.viewport == nil || t.scrollHandle == nil {
		return
	}
	maxTop := t.scrollHandle.MaxTop().AsF32()
	if maxTop <= 0 {
		return
	}
	bounds := w.ElementBounds(t.viewport)
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		return
	}
	th := themed(w)
	width := geometry.Px(6)
	viewportH := bounds.Size.Height.AsF32()
	contentH := t.scrollHandle.ContentSize().Height.AsF32()
	thumbH := viewportH * (viewportH / maxF32(contentH, viewportH))
	if thumbH > viewportH {
		thumbH = viewportH
	}
	travel := viewportH - thumbH
	progress := t.scrollHandle.Top().AsF32() / maxTop
	track := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{
			X: bounds.Origin.X.Add(bounds.Size.Width.Sub(width)),
			Y: bounds.Origin.Y,
		},
		Size: geometry.Size[geometry.Pixels]{Width: width, Height: bounds.Size.Height},
	}
	w.PaintQuad(scrollbarQuadStyle(th.ScrollbarBackground.Opacity(0.5)), track)
	thumb := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{
			X: track.Origin.X,
			Y: bounds.Origin.Y.Add(geometry.Px(clampF32(progress, 0, 1) * travel)),
		},
		Size: geometry.Size[geometry.Pixels]{Width: width, Height: geometry.Px(thumbH)},
	}
	w.PaintQuad(scrollbarQuadStyle(th.ScrollbarThumbBackground.Opacity(0.6)), thumb)
}

// Paint implements gpui.Element.
func (t *Table) Paint(w *gpui.Window) {
	t.root.Paint(w)
	if t.scrollable && !t.loading {
		t.paintBodyScrollbar(w)
	}
	// Remember measured header widths so ColumnWidth and drag-resize
	// starts can use the rendered size of flex columns.
	if len(t.colWidths) != len(t.cols) {
		t.colWidths = make([]float32, len(t.cols))
	}
	for i, cell := range t.headCells {
		if cell == nil || i >= len(t.colWidths) {
			continue
		}
		if bw := w.ElementBounds(cell).Size.Width.AsF32(); bw > 0 {
			t.colWidths[i] = bw
		}
	}
}

func (t *Table) build(w *gpui.Window) *elements.Div {
	tt := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("table", int(t.seed)))
	st := d.StyleRef()
	st.FlexCol()
	st.TextColor(tt.Foreground)
	st.TextSize(abs(tt.FontSizeBase))
	st.BgColor(tt.TableBackground)
	if t.bordered {
		st.Rounded(abs(tt.Radius))
		st.SetBorderColor(tt.Border)
		st.Border(abs(1))
		st.OverflowHidden()
	}
	if t.width > 0 {
		st.W(px(t.width))
	} else {
		st.W_Full()
	}
	if t.focus.IsValid() {
		d.TrackFocus(t.focus)
		d.OnKeyDown(func(ev platform.KeyDownEvent, win *gpui.Window) { t.keyDown(ev, win) })
	}
	if t.scrollable {
		// Nested scrolling: the body list's wheel handler runs first
		// (deepest hitbox); this bubble handler then stops the event
		// from also scrolling an outer page while the table itself can
		// still scroll in that direction. At the table's limits the
		// event falls through to the outer scroller.
		d.OnScroll(func(ev platform.ScrollEvent, w *gpui.Window) {
			dy := ev.Delta.PixelDelta(geometry.Px(20)).Y.AsF32()
			if t.canScrollBy(dy) {
				w.StopPropagation()
			}
		})
	}
	if t.header && len(t.cols) > 0 {
		d.Child(t.buildHeader(w))
	}
	if t.loading {
		d.Child(t.buildLoading(w))
		return d
	}
	if t.scrollable {
		// Body rows are uniform height, so the viewport renders only the
		// visible slice (plus overdraw) inside a framework scroll div
		// tracked by our ScrollHandle. The framework's variable-height
		// List cannot be used here: recreated per frame it loses its
		// scroll offset, and its walk positions items from row 0
		// regardless of offset. The tracked div's native wheel handling
		// moves the offset and syncs the handle immediately.
		bodyH := t.height
		if bodyH <= 0 {
			bodyH = 240
		}
		if t.scrollHandle == nil {
			t.scrollHandle = elements.NewScrollHandle()
		}
		viewport := elements.NewDiv()
		viewport.ID(idFor("table-body", int(t.seed)))
		vst := viewport.StyleRef()
		vst.W_Full()
		vst.H(px(bodyH))
		vst.OverflowYScroll()
		vst.OverflowXHidden()
		viewport.TrackScroll(t.scrollHandle)

		content := elements.NewDiv()
		content.ID(idFor("table-body-content", int(t.seed)))
		cst := content.StyleRef()
		cst.FlexCol()
		cst.W_Full()
		cst.H(px(float32(len(t.view)) * t.rowHeight))

		top := t.scrollHandle.Top().AsF32()
		first := 0
		if t.rowHeight > 0 {
			first = int(top / t.rowHeight)
		}
		if first < 0 {
			first = 0
		}
		if first > len(t.view) {
			first = len(t.view)
		}
		visible := 1
		if t.rowHeight > 0 {
			visible = int(bodyH/t.rowHeight) + 1
		}
		start := first - 2
		if start < 0 {
			start = 0
		}
		end := first + visible + 2
		if end > len(t.view) {
			end = len(t.view)
		}
		if start > 0 {
			spacer := elements.NewDiv()
			spacer.StyleRef().H(px(float32(start) * t.rowHeight))
			spacer.StyleRef().FlexNone()
			content.Child(spacer)
		}
		for i := start; i < end; i++ {
			content.Child(t.buildRow(i, w))
		}
		viewport.Child(content)
		t.viewport = viewport
		d.Child(viewport)
	} else {
		for i := range t.view {
			d.Child(t.buildRow(i, w))
		}
	}
	return d
}

// keyDown handles keyboard selection when the table holds focus.
func (t *Table) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	key := ev.Keystroke.Key
	switch key {
	case "up":
		t.moveRow(-1, w)
	case "down":
		t.moveRow(1, w)
	case "pageup":
		t.moveRow(-t.pageRows(), w)
	case "pagedown":
		t.moveRow(t.pageRows(), w)
	case "home":
		t.selectEdge(true, w)
	case "end":
		t.selectEdge(false, w)
	case "left":
		if t.cellSelectable {
			t.moveCell(0, -1, w)
		} else if t.colSelectable {
			t.moveCol(-1, w)
		} else {
			return
		}
	case "right":
		if t.cellSelectable {
			t.moveCell(0, 1, w)
		} else if t.colSelectable {
			t.moveCol(1, w)
		} else {
			return
		}
	case "tab":
		if !t.cellSelectable {
			return
		}
		d := 1
		if ev.Keystroke.Modifiers.Shift {
			d = -1
		}
		t.moveCellTab(d, w)
	case "escape":
		t.selectedID = ""
		t.selectedIx = -1
		t.selectedCol = -1
		t.hasCell = false
	default:
		return
	}
	w.Refresh()
}

func (t *Table) pageRows() int {
	if t.rowHeight <= 0 {
		return 1
	}
	h := t.height
	if h <= 0 {
		h = 240
	}
	if n := int(h / t.rowHeight); n > 0 {
		return n
	}
	return 1
}

// moveRow moves the row selection by delta enabled rows (negative up).
func (t *Table) moveRow(delta int, w *gpui.Window) {
	if len(t.view) == 0 {
		return
	}
	if t.cellSelectable {
		t.moveCell(delta, 0, w)
		return
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	remaining := delta
	if remaining < 0 {
		remaining = -remaining
	}
	cur := t.SelectedRow()
	for remaining > 0 {
		next := t.stepEnabled(cur, step)
		if next < 0 {
			break
		}
		cur = next
		remaining--
	}
	if cur >= 0 {
		t.selectViewIx(cur)
	}
}

// stepEnabled returns the next enabled row index from cur in direction
// step (+1/-1), or -1 when there is none (wrapping when loopSelection).
// From no selection, it returns the first enabled row in that direction.
func (t *Table) stepEnabled(cur, step int) int {
	n := len(t.view)
	if cur < 0 {
		if step > 0 {
			for i := 0; i < n; i++ {
				if !t.view[i].Disabled {
					return i
				}
			}
		} else {
			for i := n - 1; i >= 0; i-- {
				if !t.view[i].Disabled {
					return i
				}
			}
		}
		return -1
	}
	idx := cur
	for k := 0; k < n; k++ {
		idx += step
		if idx < 0 || idx >= n {
			if !t.loopSelection {
				return -1
			}
			idx = (idx%n + n) % n
			// A full wrap back to the start means no other row exists.
			if idx == cur {
				return -1
			}
		}
		if !t.view[idx].Disabled {
			return idx
		}
	}
	return -1
}

func (t *Table) selectEdge(first bool, w *gpui.Window) {
	ix := t.stepEnabled(-1, 1)
	if !first {
		ix = t.stepEnabled(-1, -1)
	}
	if ix < 0 {
		return
	}
	if t.cellSelectable {
		if !t.hasCell {
			t.hasCell = true
			t.cellCol = t.firstSelectableCol()
		}
		t.cellRow = ix
	}
	t.selectViewIx(ix)
}

func (t *Table) firstSelectableCol() int {
	for i, c := range t.cols {
		if c.selectable() {
			return i
		}
	}
	return 0
}

// moveCol moves the column selection by one selectable column.
func (t *Table) moveCol(delta int, w *gpui.Window) {
	if len(t.cols) == 0 {
		return
	}
	cur := t.selectedCol
	if cur < 0 {
		cur = t.firstSelectableCol()
		t.selectedCol = cur
		return
	}
	idx := cur
	for k := 0; k < len(t.cols); k++ {
		idx += delta
		if idx < 0 || idx >= len(t.cols) {
			if !t.loopSelection {
				return
			}
			idx = (idx%len(t.cols) + len(t.cols)) % len(t.cols)
			if idx == cur {
				return
			}
		}
		if t.cols[idx].selectable() {
			t.selectedCol = idx
			return
		}
	}
}

// moveCell moves the cell cursor by (dRow, dCol), skipping disabled rows
// and non-selectable columns.
func (t *Table) moveCell(dRow, dCol int, w *gpui.Window) {
	if len(t.view) == 0 || len(t.cols) == 0 {
		return
	}
	if !t.hasCell {
		row := t.SelectedRow()
		if row < 0 {
			row = t.stepEnabled(-1, 1)
		}
		if row < 0 {
			return
		}
		t.hasCell = true
		t.cellRow = row
		t.cellCol = t.cellColOrFirst()
		t.selectViewIx(row)
		return
	}
	if dRow != 0 {
		step := 1
		if dRow < 0 {
			step = -1
		}
		remaining := dRow
		if remaining < 0 {
			remaining = -remaining
		}
		cur := t.cellRow
		for remaining > 0 {
			next := t.stepEnabled(cur, step)
			if next < 0 {
				break
			}
			cur = next
			remaining--
		}
		t.cellRow = cur
		t.selectViewIx(cur)
	}
	if dCol != 0 {
		col := t.cellCol
		idx := t.cellCol
		for k := 0; k < len(t.cols); k++ {
			idx += dCol
			if idx < 0 || idx >= len(t.cols) {
				break
			}
			if t.cols[idx].selectable() {
				col = idx
				break
			}
		}
		t.cellCol = col
	}
}

func (t *Table) cellColOrFirst() int {
	if t.cellCol >= 0 && t.cellCol < len(t.cols) && t.cols[t.cellCol].selectable() {
		return t.cellCol
	}
	return t.firstSelectableCol()
}

// moveCellTab advances the cell cursor in reading order (Tab), or backwards
// with Shift+Tab.
func (t *Table) moveCellTab(d int, w *gpui.Window) {
	if len(t.view) == 0 || len(t.cols) == 0 {
		return
	}
	if !t.hasCell {
		t.moveCell(0, 0, w)
		return
	}
	row, col := t.cellRow, t.cellCol
	for attempts := 0; attempts < len(t.view)*len(t.cols); attempts++ {
		col += d
		if col < 0 || col >= len(t.cols) {
			row += d
			if row < 0 || row >= len(t.view) {
				return
			}
			col = 0
			if d < 0 {
				col = len(t.cols) - 1
			}
		}
		if t.view[row].Disabled {
			continue
		}
		if col >= 0 && col < len(t.cols) && t.cols[col].selectable() {
			t.cellRow, t.cellCol = row, col
			t.selectViewIx(row)
			return
		}
	}
}

// buildLoading renders skeleton placeholder rows for the loading state.
func (t *Table) buildLoading(w *gpui.Window) *elements.Div {
	tt := themed(w)
	n := t.loadRows
	if n <= 0 {
		n = 6
	}
	body := elements.NewDiv()
	body.ID(idFor("table-loading", int(t.seed)))
	bst := body.StyleRef()
	bst.FlexCol()
	bst.W_Full()
	for i := 0; i < n; i++ {
		row := elements.NewDiv()
		row.ID(idFor("table-loading-row", int(t.seed)*100+i))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.W_Full()
		rst.H(px(t.rowHeight))
		if t.bordered && i > 0 {
			rst.BorderT(abs(1))
			rst.SetBorderColor(tt.TableRowBorder)
		}
		if t.zebra && i%2 == 1 {
			rst.BgColor(tt.TableEvenBackground)
		}
		for j := range t.cols {
			col := t.cols[j]
			cell := elements.NewDiv()
			cst := cell.StyleRef()
			cst.Flex()
			cst.ItemsCenter()
			cst.H_Full()
			cst.Px(def(8))
			t.applyColumnWidth(cst, col)
			barW := float32(60 + (j*17)%40)
			if col.Width > 0 {
				barW = col.Width * 0.55
			}
			bar := elements.NewDiv()
			bar.StyleRef().H(px(10))
			bar.StyleRef().W(px(barW))
			bar.StyleRef().Rounded(abs(4))
			bar.StyleRef().BgColor(tt.SkeletonBackground)
			cell.Child(bar)
			row.Child(cell)
		}
		body.Child(row)
	}
	return body
}

// buildHeader renders the header row: themed head background with sortable
// columns showing a sort-direction chevron and toggling the sort on click.
func (t *Table) buildHeader(w *gpui.Window) *elements.Div {
	tt := themed(w)
	head := elements.NewDiv()
	head.ID(idFor("table-head", int(t.seed)))
	hst := head.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.W_Full()
	hst.H(px(t.headerRowHeight()))
	hst.BgColor(tt.TableHeadBackground)
	if t.bordered {
		hst.BorderB(abs(1))
		hst.SetBorderColor(tt.TableRowBorder)
	}
	t.headCells = make([]gpui.Element, len(t.cols))
	if t.cellSelectable {
		hc := elements.NewDiv()
		hc.StyleRef().W(px(32))
		hc.StyleRef().H_Full()
		hc.StyleRef().FlexNone()
		head.Child(hc)
	}
	for i := range t.cols {
		col := t.cols[i]
		cell := elements.NewDiv()
		cell.ID(idFor("table-head-cell", col.ID))
		t.headCells[i] = cell
		cst := cell.StyleRef()
		cst.Flex()
		cst.Relative()
		cst.ItemsCenter()
		cst.H_Full()
		t.applyColumnWidth(cst, col)
		t.applyColumnJustify(cst, col.Align)
		cst.Px(def(8))
		cst.SetGap(def(4))
		cst.TextColor(tt.TableHeadForeground)
		cst.TextSize(abs(tt.FontSizeXs))
		cst.FontWeight(500)
		if col.Sortable {
			cst.CursorPointer()
			desc := t.sortCol == col.ID && t.sortDesc
			active := t.sortCol == col.ID
			iconName := icons.IconChevronsUpDown
			iconColor := tt.MutedForeground
			if active {
				iconName = icons.IconSortAscending
				iconColor = tt.TableHeadForeground
				if desc {
					iconName = icons.IconSortDescending
				}
			}
			label := elements.NewDiv()
			label.StyleRef().Flex1()
			label.Child(elements.NewText(col.Header))
			cell.Child(label)
			cell.Child(icons.Svg(iconName, 12, iconColor))
			colIx := i
			colID := col.ID
			cell.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				if t.focus.IsValid() {
					w.Focus(t.focus)
				}
				// Three states, the kit order: unsorted → descending →
				// ascending → unsorted.
				if t.sortCol == colID {
					if t.sortDesc {
						t.sortDesc = false
					} else {
						t.sortCol, t.sortDesc = "", false
					}
				} else {
					t.sortCol, t.sortDesc = colID, true
				}
				if t.colSelectable && t.cols[colIx].selectable() {
					t.selectedCol = colIx
				}
				t.applySort()
				w.Refresh()
			})
		} else {
			cell.Child(elements.NewText(col.Header))
			if t.colSelectable && col.selectable() {
				cst.CursorPointer()
				colIx := i
				cell.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					if t.focus.IsValid() {
						w.Focus(t.focus)
					}
					t.selectedCol = colIx
					w.Refresh()
				})
			}
		}
		if t.colResizable && !col.NoResize {
			cell.Child(t.buildResizeGrip(i, cell))
		}
		head.Child(cell)
	}
	return head
}

// buildResizeGrip renders the drag handle on a header cell's right edge.
// Pressing it captures the pointer (slider pattern) and vertical/horizontal
// motion updates the column width between its min/max bounds.
func (t *Table) buildResizeGrip(colIx int, cell *elements.Div) *elements.Div {
	grip := elements.NewDiv()
	grip.ID(idFor("table-col-resize", int(t.seed)*1000+colIx))
	gst := grip.StyleRef()
	gst.Absolute()
	gst.Right(px(0))
	gst.Top(px(0))
	gst.Bottom(px(0))
	gst.W(px(7))
	gst.CursorColResize()
	grip.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		startW := t.cols[colIx].Width
		if startW <= 0 {
			startW = w.ElementBounds(cell).Size.Width.AsF32()
		}
		if startW <= 0 {
			startW = t.ColumnWidth(colIx)
		}
		t.resizing = true
		t.resizeCol = colIx
		t.resizeStartX = ev.Position.X.AsF32()
		t.resizeStartW = startW
		if hb, ok := w.ListenerHitbox(); ok {
			w.CapturePointer(hb.ID)
		}
		w.StopPropagation()
		w.Refresh()
	})
	grip.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
		if !t.resizing || t.resizeCol != colIx {
			return
		}
		col := &t.cols[colIx]
		nw := t.resizeStartW + (ev.Position.X.AsF32() - t.resizeStartX)
		if nw < col.minWidth() {
			nw = col.minWidth()
		}
		if nw > col.maxWidth() {
			nw = col.maxWidth()
		}
		col.Width = nw
		w.Refresh()
	})
	grip.OnMouseUp(func(_ platform.MouseUpEvent, w *gpui.Window) {
		if !t.resizing || t.resizeCol != colIx {
			return
		}
		t.resizing = false
		t.resizeCol = -1
		w.ReleasePointer()
		w.Refresh()
	})
	return grip
}

// applyColumnWidth applies the column width: fixed pixels or Flex1. Fixed
// columns do not shrink below their width.
func (t *Table) applyColumnWidth(st *style.StyleRefinement, col TableColumn) {
	if col.Width > 0 {
		st.W(px(col.Width))
		st.SetFlexShrink0()
	} else {
		st.Flex1()
	}
}

// applyColumnJustify maps the column alignment to main-axis justification.
func (t *Table) applyColumnJustify(st *style.StyleRefinement, align string) {
	switch align {
	case "center":
		st.JustifyCenter()
	case "right":
		st.JustifyEnd()
	default:
		st.JustifyStart()
	}
}

// buildRow renders one body row: themed background (selection, zebra), row
// border, hover highlight and per-column aligned cells.
func (t *Table) buildRow(ix int, w *gpui.Window) *elements.Div {
	tt := themed(w)
	row := t.view[ix]
	d := elements.NewDiv()
	d.ID(idFor("table-row", row.ID))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.W_Full()
	st.H(px(t.rowHeight))
	rowSelected := (row.ID != "" && row.ID == t.selectedID) || (row.ID == "" && t.selectedIx == ix)
	switch {
	case rowSelected && !t.cellSelectable && t.rowSelectable:
		st.BgColor(tt.TableActiveBackground)
	case t.zebra && ix%2 == 1:
		st.BgColor(tt.TableEvenBackground)
	default:
		st.BgColor(tt.TableBackground)
	}
	if t.bordered && ix > 0 {
		st.BorderT(abs(1))
		st.SetBorderColor(tt.TableRowBorder)
	}
	if row.Disabled {
		st.TextColor(tt.MutedForeground)
	} else {
		st.TextColor(tt.Foreground)
		st.CursorPointer()
		d.Hover(func(h *style.StyleRefinement) {
			if !(rowSelected && !t.cellSelectable) {
				h.BgColor(tt.TableHoverBackground)
			}
		})
		if !t.cellSelectable && t.rowSelectable {
			d.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
				if t.focus.IsValid() {
					w.Focus(t.focus)
				}
				t.selectViewIx(ix)
				if ev.Down.ClickCount >= 2 && t.onRowDoubleClick != nil {
					t.onRowDoubleClick(row, w)
				}
				if t.onRowClick != nil {
					t.onRowClick(row, w)
				}
				w.Refresh()
			})
		}
		d.OnRightDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			t.rightClickedID = row.ID
			t.rightClickedIx = ix
			if t.onRowContextMenu != nil {
				t.onRowContextMenu(row, ev.Position, w)
			}
			w.Refresh()
		})
	}
	st.TextSize(abs(tt.FontSizeSm))

	if t.cellSelectable {
		hc := elements.NewDiv()
		hc.StyleRef().W(px(32))
		hc.StyleRef().FlexNone()
		hc.StyleRef().H_Full()
		hc.StyleRef().Flex()
		hc.StyleRef().ItemsCenter()
		hc.StyleRef().JustifyCenter()
		hc.StyleRef().TextColor(tt.MutedForeground)
		hc.StyleRef().TextSize(abs(tt.FontSizeXs))
		if rowSelected {
			hc.StyleRef().BgColor(tt.TableActiveBackground)
		}
		hc.Child(elements.NewText(itoa(ix + 1)))
		if !row.Disabled && t.rowSelectable {
			hc.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				if t.focus.IsValid() {
					w.Focus(t.focus)
				}
				t.selectViewIx(ix)
				if t.onRowClick != nil {
					t.onRowClick(row, w)
				}
				w.Refresh()
			})
		}
		d.Child(hc)
	}

	for ci := range t.cols {
		col := t.cols[ci]
		cell := elements.NewDiv()
		cell.ID(idFor("table-cell", col.ID))
		cst := cell.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		t.applyColumnWidth(cst, col)
		t.applyColumnJustify(cst, col.Align)
		cst.Px(def(8))
		switch {
		case t.cellSelectable && t.hasCell && t.cellRow == ix && t.cellCol == ci:
			cst.BgColor(tt.TableActiveBackground)
		case t.colSelectable && t.selectedCol == ci && col.selectable():
			cst.BgColor(tt.TableActiveBackground)
		}
		if t.cellSelectable && !row.Disabled && col.selectable() {
			rIx, cIx := ix, ci
			cell.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
				if t.focus.IsValid() {
					w.Focus(t.focus)
				}
				t.hasCell = true
				t.cellRow, t.cellCol = rIx, cIx
				t.selectViewIx(rIx)
				if ev.Down.ClickCount >= 2 && t.onCellDoubleClick != nil {
					t.onCellDoubleClick(rIx, cIx, row, w)
				} else if t.onCellClick != nil {
					t.onCellClick(rIx, cIx, row, w)
				}
				w.Refresh()
			})
		}
		if fn := row.Elements[col.ID]; fn != nil {
			cell.Child(fn(w))
		} else {
			text := row.Cells[col.ID]
			if text == "" {
				text = " "
			}
			cell.Child(elements.NewText(text))
		}
		d.Child(cell)
	}
	return d
}
