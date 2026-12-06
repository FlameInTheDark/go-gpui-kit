package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// defaultGridGap is the gap between grid cells.
const defaultGridGap float32 = 8

// GridCellKey addresses a grid cell by row and column.
type GridCellKey = [2]int

// GridLayout arranges cells in a CSS-grid-like layout (the kit
// grid_layout, condensed): equal or sized columns, sized or natural rows and
// a uniform gap, implemented with nested flex rows.
type GridLayout struct {
	cols       int
	rows       int
	colWidths  []float32
	rowHeights []float32
	gap        float32
	cells      map[GridCellKey]gpui.Element
	hScroll    bool
	vScroll    bool
	root       *elements.Div
}

// NewGridLayout creates a grid with the given number of equal columns.
func NewGridLayout(cols int) *GridLayout {
	return &GridLayout{cols: cols, gap: defaultGridGap, cells: map[GridCellKey]gpui.Element{}}
}

// Rows sets an explicit row count (default: derived from the tallest cell).
func (g *GridLayout) Rows(n int) *GridLayout { g.rows = n; return g }

// ColWidths sets per-column widths in logical pixels; a value of 0 makes the
// column flex and share the remaining space equally. Shorter lists repeat the
// last entry.
func (g *GridLayout) ColWidths(w []float32) *GridLayout { g.colWidths = w; return g }

// RowHeights sets per-row heights in logical pixels; a value of 0 (or a
// missing entry) lets the row size to its content.
func (g *GridLayout) RowHeights(h []float32) *GridLayout { g.rowHeights = h; return g }

// Gap sets the gap between cells (default 8).
func (g *GridLayout) Gap(v float32) *GridLayout {
	if v >= 0 {
		g.gap = v
	}
	return g
}

// Cell places an element at the given row and column.
func (g *GridLayout) Cell(row, col int, e gpui.Element) *GridLayout {
	if g.cells == nil {
		g.cells = map[GridCellKey]gpui.Element{}
	}
	if e == nil {
		delete(g.cells, GridCellKey{row, col})
		return g
	}
	g.cells[GridCellKey{row, col}] = e
	return g
}

// Cells replaces the whole cell map (keys are {row, col} pairs).
func (g *GridLayout) Cells(m map[GridCellKey]gpui.Element) *GridLayout {
	g.cells = m
	return g
}

// HScroll lets the grid scroll horizontally when it overflows.
func (g *GridLayout) HScroll() *GridLayout { g.hScroll = true; return g }

// VScroll lets the grid scroll vertically when it overflows.
func (g *GridLayout) VScroll() *GridLayout { g.vScroll = true; return g }

// ElementID implements gpui.Element.
func (g *GridLayout) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *GridLayout) RequestLayout(w *gpui.Window) { g.root = mountRoot(g.build(w), w) }

// Prepaint implements gpui.Element.
func (g *GridLayout) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *GridLayout) Paint(w *gpui.Window) { g.root.Paint(w) }

// colWidthAt resolves the width mode of column c: > 0 means a fixed pixel
// width, 0 means the column flexes.
func (g *GridLayout) colWidthAt(c int) float32 {
	if len(g.colWidths) == 0 {
		return 0
	}
	if c < len(g.colWidths) {
		return g.colWidths[c]
	}
	return g.colWidths[len(g.colWidths)-1]
}

// rowHeightAt resolves the height of row r; 0 sizes the row to its content.
func (g *GridLayout) rowHeightAt(r int) float32 {
	if r < len(g.rowHeights) {
		return g.rowHeights[r]
	}
	return 0
}

func (g *GridLayout) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("grid-layout", nil))
	st := root.StyleRef()
	st.Flex()
	st.FlexCol()
	st.W_Full()
	st.MinW_0()
	if g.gap > 0 {
		st.SetGapY(def(g.gap))
	}
	if g.hScroll {
		st.OverflowXScroll()
	} else {
		st.OverflowHidden()
	}
	if g.vScroll {
		st.OverflowYScroll()
	}

	cols := g.cols
	if cols <= 0 {
		cols = 1
	}
	// Derive the row count from the cells when Rows was not set.
	rows := g.rows
	if rows <= 0 {
		for key := range g.cells {
			if key[0]+1 > rows {
				rows = key[0] + 1
			}
		}
	}
	if rows <= 0 {
		return root
	}

	for r := 0; r < rows; r++ {
		rowDiv := elements.NewDiv()
		rowDiv.ID(idFor("grid-row", r))
		rs := rowDiv.StyleRef()
		rs.Flex()
		rs.MinW_0()
		if g.gap > 0 {
			rs.SetGap(def(g.gap))
		}
		if h := g.rowHeightAt(r); h > 0 {
			rs.H(px(h))
		}
		for c := 0; c < cols; c++ {
			cell := elements.NewDiv()
			cell.ID(idFor("grid-cell", strconvInt(r)+"x"+strconvInt(c)))
			cs := cell.StyleRef()
			cs.MinW_0()
			if cw := g.colWidthAt(c); cw > 0 {
				cs.W(px(cw))
				cs.FlexNone()
			} else {
				cs.Flex1()
			}
			if h := g.rowHeightAt(r); h > 0 {
				cs.H_Full()
				cs.OverflowHidden()
			}
			if e, ok := g.cells[GridCellKey{r, c}]; ok && e != nil {
				cell.Child(e)
			}
			rowDiv.Child(cell)
		}
		root.Child(rowDiv)
	}
	return root
}
