# Grid

Explicit cell grid.

Source: `component/grid_layout.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#grid--explicit-cell-grid) · Example: [`component/dock_test.go`](../../component/dock_test.go)

## Usage

```go
grid := kit.NewGridLayout(2).
	Rows(2).
	RowHeights([]float32{100, 100}).
	Gap(0)
```

## Features and API

- `type GridCellKey = [2]int` (row, col)
- `NewGridLayout(cols int) *GridLayout`
- Setters: `Rows(n)`, `ColWidths([]float32)`, `RowHeights([]float32)`, `Gap(v)`, `Cell(row, col int, e gpui.Element)`, `Cells(map[GridCellKey]gpui.Element)`, `HScroll()`, `VScroll()`
