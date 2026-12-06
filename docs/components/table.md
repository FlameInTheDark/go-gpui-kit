# Table

Data table.

Source: `component/table.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#table--data-table) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
table := component.NewTable([]component.TableColumn{
	{ID: "name", Header: "Name", Sortable: true},
	{ID: "role", Header: "Role"},
	{ID: "status", Header: "Status", Align: "right"},
}, []component.TableRow{
	{ID: "1", Cells: map[string]string{"name": "Ada", "role": "Engineer", "status": "Active"}},
	{ID: "2", Cells: map[string]string{"name": "Grace", "role": "Engineer", "status": "Active"}},
	{ID: "3", Cells: map[string]string{"name": "Linus", "role": "Maintainer", "status": "Away"}},
	{ID: "4", Cells: map[string]string{"name": "Margaret", "role": "Director", "status": "Active"}},
}).Header(true).ZebraStripes(true)
```

## Features and API

- `type TableColumn struct { ID, Header string; Width float32; Align string; Sortable bool; SortFunc func(a, b any) int; MinWidth, MaxWidth float32; NoResize, NoSelect bool }`
- `type TableRow struct { ID string; Cells map[string]string; Data any; Disabled bool; Elements map[string]func(*gpui.Window) gpui.Element }` — a non-nil `Elements` entry renders custom cell content instead of the text cell
- `NewTable(cols []TableColumn, rows []TableRow) *Table`
- Setters: `Sort(colID, desc)`, `SortColumn() (string, bool)`, `OnRowClick(func(row TableRow, w))`, `OnCellClick(func(rowIx, colIx int, row TableRow, w))`, `OnRowDoubleClick`, `OnCellDoubleClick`, `OnRowContextMenu(func(row TableRow, pos, w))`, `SelectedID(id)`, `Selected()`, `SelectedRow()`, `SetSelectedRow(ix)`, `RowHeight(h)`, `HeaderHeight(h)`, `Header(bool...)`, `ZebraStripes(bool...)`, `Bordered(bool...)`, `Scrollable(bool...)`, `Height`, `Width`, `Loading(bool)`, `LoadingRows(n)`
- Data updates: `Rows(rows)`, `Columns(cols)`; inspection: `Headers()`, `Dump()`, `ColumnWidth(ix)`
- Selection modes: `RowSelectable(bool...)` (default on), `ColSelectable(bool...)`, `CellSelectable(bool...)`, `LoopSelection(bool...)`; accessors `SelectedCol()`, `SetSelectedCol(ix)`, `SelectedCell()`, `SetSelectedCell(rowIx, colIx)`, `RightClickedRow()`
- Scrolling: `ScrollToRow(ix)`, `ScrollOffset()`; the table is focusable (`FocusHandle()`, `Focus(w)`) and clicking a row focuses it
- Sorting is toggled by clicking `Sortable` headers; cells are keyed by column ID.
- Keyboard (when focused): Up/Down move the row (or cell cursor), Left/Right move the column/cell, Home/End jump to the first/last row, PageUp/PageDown move by a page, Tab moves cell-by-cell in cell mode, Escape clears the selection. Disabled rows and `NoSelect` columns are skipped.
- Columns with a fixed `Width` can be drag-resized by their header's right edge (clamped to `MinWidth`/`MaxWidth`, defaults 20/1200) unless `ColResizable(false)` or the column's `NoResize` is set.
- In cell mode a narrow row-header column appears for selecting whole rows.
- The scrollable body renders only the visible rows (plus overdraw) inside a tracked scroll viewport with an overlay scrollbar; nested inside another scroller, the table consumes the wheel until it reaches its own limits, then the outer scroller takes over.

```go
table := component.NewTable(
        []component.TableColumn{
                {ID: "symbol", Header: "Symbol", Sortable: true, Width: 90},
                {ID: "price", Header: "Price", Sortable: true, Align: "right"},
        },
        []component.TableRow{
                {ID: "t1", Cells: map[string]string{"symbol": "AAPL", "price": "182.31"}},
        },
).ZebraStripes(true).Bordered(true).Scrollable(true).Height(210).
        OnRowClick(func(row component.TableRow, w *gpui.Window) {
                table.SelectedID(row.ID)
                w.Refresh()
        })
```
