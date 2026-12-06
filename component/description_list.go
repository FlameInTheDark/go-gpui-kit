package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// descriptionEntry holds one label/value pair of a DescriptionList.
type descriptionEntry struct {
	label   string
	value   string
	valueEl gpui.Element
	span    int
}

// DescriptionList renders label/value cells (the kit description list).
// The default layout is horizontal, bordered, three columns, with a 120px
// label column.
type DescriptionList struct {
	items      []descriptionEntry
	vertical   bool
	bordered   bool
	columns    int
	labelWidth float32
	root       *elements.Div
}

// NewDescriptionList creates an empty horizontal, bordered, three-column
// DescriptionList.
func NewDescriptionList() *DescriptionList {
	return &DescriptionList{bordered: true, columns: 3, labelWidth: 120}
}

// Item appends a plain text label/value pair.
func (d *DescriptionList) Item(label, value string) *DescriptionList {
	d.items = append(d.items, descriptionEntry{label: label, value: value, span: 1})
	return d
}

// ItemSpan appends a plain text pair spanning multiple columns.
func (d *DescriptionList) ItemSpan(label, value string, span int) *DescriptionList {
	d.items = append(d.items, descriptionEntry{label: label, value: value, span: span})
	return d
}

// ItemElement appends a pair whose value is a custom element.
func (d *DescriptionList) ItemElement(label string, value gpui.Element) *DescriptionList {
	d.items = append(d.items, descriptionEntry{label: label, valueEl: value, span: 1})
	return d
}

// Horizontal renders the label as a left column and the value at the right
// (the default).
func (d *DescriptionList) Horizontal() *DescriptionList { d.vertical = false; return d }

// Vertical stacks the label above its value.
func (d *DescriptionList) Vertical() *DescriptionList { d.vertical = true; return d }

// Bordered frames the list and separates cells with 1px lines (default true).
func (d *DescriptionList) Bordered() *DescriptionList { d.bordered = true; return d }

// Unbordered removes the frame and separators.
func (d *DescriptionList) Unbordered() *DescriptionList { d.bordered = false; return d }

// Columns sets the horizontal column count (1..10, default 3).
func (d *DescriptionList) Columns(n int) *DescriptionList {
	if n < 1 {
		n = 1
	}
	if n > 10 {
		n = 10
	}
	d.columns = n
	return d
}

// LabelWidth sets the horizontal label column width (default 120).
func (d *DescriptionList) LabelWidth(v float32) *DescriptionList {
	if v > 0 {
		d.labelWidth = v
	}
	return d
}

// ElementID implements gpui.Element.
func (d *DescriptionList) ElementID() gpui.ElementId {
	if d.root == nil {
		return gpui.ElementId{}
	}
	return d.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (d *DescriptionList) RequestLayout(w *gpui.Window) { d.root = mountRoot(d.build(w), w) }

// Prepaint implements gpui.Element.
func (d *DescriptionList) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(d.root, w, bounds)
}

// Paint implements gpui.Element.
func (d *DescriptionList) Paint(w *gpui.Window) { d.root.Paint(w) }

func (d *DescriptionList) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("description-list", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	if d.bordered {
		st.SetBorderColor(th.Border)
		st.Border(abs(1))
		st.Rounded(abs(th.Radius))
		st.OverflowHidden()
	}

	if d.vertical {
		for i, entry := range d.items {
			row := elements.NewDiv()
			row.ID(idFor("desc-row", i))
			rst := row.StyleRef()
			rst.FlexCol()
			rst.ItemsStart()
			if d.bordered {
				rst.SetBorderColor(th.Border)
				rst.BorderB(abs(1))
			}
			label := elements.NewDiv()
			lst := label.StyleRef()
			lst.Px(def(12))
			lst.Py(def(8))
			if d.bordered {
				lst.BgColor(th.DescriptionListLabelBackground)
			}
			lst.TextColor(th.DescriptionListLabelForeground)
			lst.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeSm)))
			label.Child(elements.NewText(entry.label))
			row.Child(label)
			value := elements.NewDiv()
			vst := value.StyleRef()
			vst.Px(def(12))
			vst.Py(def(8))
			vst.Flex1()
			value.Child(d.buildValue(entry, th))
			row.Child(value)
			root.Child(row)
		}
		return root
	}

	columns := d.columns
	if columns < 1 {
		columns = 1
	}
	rows := [][]descriptionEntry{{}}
	used := 0
	for _, entry := range d.items {
		span := entry.span
		if span < 1 {
			span = 1
		}
		if span > columns {
			span = columns
		}
		if used > 0 && used+span > columns {
			rows = append(rows, []descriptionEntry{})
			used = 0
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], entry)
		used += span
	}
	for ri, rowItems := range rows {
		if len(rowItems) == 0 {
			continue
		}
		row := elements.NewDiv()
		row.ID(idFor("desc-row", ri))
		rst := row.StyleRef()
		rst.Flex()
		if d.bordered && ri < len(rows)-1 {
			rst.SetBorderColor(th.Border)
			rst.BorderB(abs(1))
		}
		for ci, entry := range rowItems {
			cell := elements.NewDiv()
			cell.ID(idFor("desc-cell", ri*10+ci))
			cst := cell.StyleRef()
			cst.Flex1()
			cst.MinW(px(0))
			cst.Flex()
			cst.ItemsStretch()
			cst.OverflowHidden()

			label := elements.NewDiv()
			lst := label.StyleRef()
			lst.W(px(d.labelWidth))
			lst.FlexNone()
			lst.OverflowHidden()
			lst.WhitespaceNowrap()
			lst.Px(def(12))
			lst.Py(def(8))
			if d.bordered {
				lst.BgColor(th.DescriptionListLabelBackground)
				lst.SetBorderColor(th.Border)
				lst.BorderR(abs(1))
				if ci > 0 {
					lst.BorderL(abs(1))
				}
			}
			lst.TextColor(th.DescriptionListLabelForeground)
			lst.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeSm)))
			label.Child(elements.NewText(entry.label))
			cell.Child(label)

			value := elements.NewDiv()
			vst := value.StyleRef()
			vst.Flex1()
			vst.MinW(px(0))
			vst.Px(def(12))
			vst.Py(def(8))
			vst.OverflowHidden()
			vst.WhitespaceNowrap()
			value.Child(d.buildValue(entry, th))
			cell.Child(value)
			row.Child(cell)
		}
		root.Child(row)
	}
	return root
}

func (d *DescriptionList) buildValue(entry descriptionEntry, th *theme.Theme) gpui.Element {
	if entry.valueEl != nil {
		return entry.valueEl
	}
	return navKitText(entry.value, th.Foreground, th.FontSizeSm, 0)
}
