package component

import (
	"reflect"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// growControl asks a control that supports FillWidth to expand inside the
// field's full-width wrapper (Input, TextArea, DatePicker, TimeField). Other
// elements are returned unchanged.
func growControl(e gpui.Element) gpui.Element {
	if e == nil {
		return e
	}
	v := reflect.ValueOf(e)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return e
	}
	m := v.MethodByName("FillWidth")
	if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 {
		return e
	}
	out := m.Call(nil)
	if len(out) == 1 {
		if el, ok := out[0].Interface().(gpui.Element); ok {
			return el
		}
	}
	return e
}

// Field pairs a label with a control (the kit form field): an optional
// description, a required marker, an error message and an optional
// horizontal label/control layout.
type Field struct {
	label       string
	control     gpui.Element
	description string
	errorText   string
	required    bool
	horizontal  bool
	disabled    bool
	visible     bool
	align       string // "start" (default), "end", "center"
	colSpan     int
	labelWidth  float32

	root *elements.Div
}

// NewField creates a labeled field for the given control element (any
// gpui.Element, typically an Input, TextArea, Select or NumberInput).
func NewField(label string, control gpui.Element) *Field {
	return &Field{label: label, control: control, visible: true}
}

// Visible shows or hides the field (default true).
func (f *Field) Visible(v bool) *Field { f.visible = v; return f }

// ItemsStart aligns the horizontal label/control row to the top (default).
func (f *Field) ItemsStart() *Field { f.align = "start"; return f }

// ItemsEnd aligns the horizontal label/control row to the bottom.
func (f *Field) ItemsEnd() *Field { f.align = "end"; return f }

// ItemsCenter centers the horizontal label/control row vertically.
func (f *Field) ItemsCenter() *Field { f.align = "center"; return f }

// ColSpan spans the field across n columns of a multi-column Form.
func (f *Field) ColSpan(n int) *Field { f.colSpan = n; return f }

// LabelWidth overrides the label column width (default 160) in horizontal
// layout.
func (f *Field) LabelWidth(v float32) *Field { f.labelWidth = v; return f }

// Description adds a muted helper line under the label.
func (f *Field) Description(s string) *Field { f.description = s; return f }

// Required marks the label with a red asterisk.
func (f *Field) Required() *Field { f.required = true; return f }

// Error shows a danger-colored message below the control.
func (f *Field) Error(s string) *Field { f.errorText = s; return f }

// Horizontal places the label column on the left and the control on the
// right (the default stacks them vertically).
func (f *Field) Horizontal() *Field { f.horizontal = true; return f }

// Disabled implements Disableable.
func (f *Field) Disabled() bool { return f.disabled }

// SetDisabled implements Disableable: the state is forwarded to the
// control when it supports it.
func (f *Field) SetDisabled(v bool) {
	f.disabled = v
	if d, ok := f.control.(Disableable); ok {
		d.SetDisabled(v)
	}
}

// ElementID implements gpui.Element.
func (f *Field) ElementID() gpui.ElementId {
	if f.root == nil {
		return gpui.ElementId{}
	}
	return f.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (f *Field) RequestLayout(w *gpui.Window) { f.root = mountRoot(f.build(w), w) }

// Prepaint implements gpui.Element.
func (f *Field) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(f.root, w, bounds)
}

// Paint implements gpui.Element.
func (f *Field) Paint(w *gpui.Window) { f.root.Paint(w) }

func (f *Field) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	if !f.visible {
		d := elements.NewDiv()
		d.ID(idFor("field", f.label))
		return d
	}
	if f.horizontal {
		d := elements.NewDiv()
		d.ID(idFor("field", f.label))
		st := d.StyleRef()
		st.Flex()
		switch f.align {
		case "end":
			st.ItemsEnd()
		case "center":
			st.ItemsCenter()
		default:
			st.ItemsStart()
		}
		st.SetGap(def(4))
		st.W_Full()
		d.Child(f.labelColumn(w))
		if f.control != nil {
			wrap := elements.NewDiv()
			wst := wrap.StyleRef()
			wst.Flex1()
			wst.MinW(px(0))
			wrap.Child(growControl(f.control))
			d.Child(wrap)
		}
		if f.errorText != "" {
			d.Child(labelText(f.errorText, t.DangerForeground, 11))
		}
		return d
	}

	d := elements.NewDiv()
	d.ID(idFor("field", f.label))
	st := d.StyleRef()
	st.FlexCol()
	st.SetGap(def(2))
	st.W_Full()
	d.Child(f.labelColumn(w))
	if f.control != nil {
		wrap := elements.NewDiv()
		wst := wrap.StyleRef()
		wst.Flex()
		wst.W_Full()
		wst.MinW(px(0))
		wrap.Child(growControl(f.control))
		d.Child(wrap)
	}
	if f.errorText != "" {
		d.Child(labelText(f.errorText, t.DangerForeground, 11))
	}
	return d
}

// labelColumn builds the label plus optional description block.
func (f *Field) labelColumn(w *gpui.Window) *elements.Div {
	t := themed(w)
	col := elements.NewDiv()
	col.ID(idFor("field-label", f.label))
	st := col.StyleRef()
	st.FlexCol()
	st.SetGap(def(1))
	if f.horizontal {
		width := f.labelWidth
		if width <= 0 {
			width = 160
		}
		st.W(px(width))
	} else {
		st.W_Full()
	}
	row := elements.NewDiv()
	row.ID(idFor("field-label-row", f.label))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(1))
	row.Child(labelText(f.label, t.Foreground, 13))
	if f.required {
		row.Child(labelText("*", t.DangerForeground, 13))
	}
	col.Child(row)
	if f.description != "" {
		col.Child(labelText(f.description, t.MutedForeground, 11))
	}
	return col
}

// Form is a vertical stack of fields with an optional submit button
// (the kit form). Disabling the form disables every field that supports
// the Disableable interface.
type Form struct {
	fields      []*Field
	submitLabel string
	onSubmit    func(w *gpui.Window)
	disabled    bool
	horizontal  bool
	columns     int
	labelWidth  float32
	footer      gpui.Element

	root *elements.Div
}

// NewForm creates a form from the given fields.
func NewForm(fields ...*Field) *Form {
	return &Form{fields: fields, submitLabel: "Submit"}
}

// Horizontal lays every field out with its label left of the control.
func (fm *Form) Horizontal() *Form {
	fm.horizontal = true
	for _, f := range fm.fields {
		if f != nil {
			f.horizontal = true
		}
	}
	return fm
}

// Vertical stacks labels above their controls (the default).
func (fm *Form) Vertical() *Form {
	fm.horizontal = false
	for _, f := range fm.fields {
		if f != nil {
			f.horizontal = false
		}
	}
	return fm
}

// Columns arranges the fields into a grid of n columns (1 = vertical stack).
func (fm *Form) Columns(n int) *Form {
	if n < 1 {
		n = 1
	}
	fm.columns = n
	return fm
}

// LabelWidth sets the horizontal label column width in logical pixels.
func (fm *Form) LabelWidth(v float32) *Form {
	fm.labelWidth = v
	for _, f := range fm.fields {
		if f != nil {
			f.labelWidth = v
		}
	}
	return fm
}

// Footer pins a custom element below the fields (and submit action).
func (fm *Form) Footer(e gpui.Element) *Form { fm.footer = e; return fm }

// Child appends a field, inheriting the form's layout settings.
func (fm *Form) Child(f *Field) *Form {
	if f == nil {
		return fm
	}
	f.horizontal = fm.horizontal
	if fm.labelWidth > 0 {
		f.labelWidth = fm.labelWidth
	}
	fm.fields = append(fm.fields, f)
	return fm
}

// Children appends several fields, inheriting the form's layout settings.
func (fm *Form) Children(fs ...*Field) *Form {
	for _, f := range fs {
		fm.Child(f)
	}
	return fm
}

// OnSubmit adds a primary submit button at the end of the form that calls
// f when pressed.
func (fm *Form) OnSubmit(f func(w *gpui.Window)) *Form { fm.onSubmit = f; return fm }

// SubmitLabel overrides the submit button label (default "Submit").
func (fm *Form) SubmitLabel(s string) *Form { fm.submitLabel = s; return fm }

// Disabled implements Disableable.
func (fm *Form) Disabled() bool { return fm.disabled }

// SetDisabled implements Disableable: every field implementing Disableable
// receives the state.
func (fm *Form) SetDisabled(v bool) {
	fm.disabled = v
	for _, f := range fm.fields {
		if f != nil {
			f.SetDisabled(v)
		}
	}
}

// ElementID implements gpui.Element.
func (fm *Form) ElementID() gpui.ElementId {
	if fm.root == nil {
		return gpui.ElementId{}
	}
	return fm.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (fm *Form) RequestLayout(w *gpui.Window) { fm.root = mountRoot(fm.build(w), w) }

// Prepaint implements gpui.Element.
func (fm *Form) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(fm.root, w, bounds)
}

// Paint implements gpui.Element.
func (fm *Form) Paint(w *gpui.Window) { fm.root.Paint(w) }

func (fm *Form) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("form", nil))
	st := d.StyleRef()
	st.FlexCol()
	st.SetGap(def(4))
	st.W_Full()

	if fm.columns > 1 {
		grid := elements.NewDiv()
		grid.ID(idFor("form-grid", nil))
		gst := grid.StyleRef()
		gst.FlexCol()
		gst.SetGap(def(12))
		gst.W_Full()

		// Lay fields out in flex rows of equal-width cells. A field spanning
		// more than one column flushes the current row so it can take the
		// remaining width on its own.
		used := 0
		var rowEl *elements.Div
		newRow := func() {
			rowEl = elements.NewDiv()
			rst := rowEl.StyleRef()
			rst.Flex()
			rst.SetGap(def(12))
			rst.W_Full()
			grid.Child(rowEl)
			used = 0
		}
		newRow()
		for _, f := range fm.fields {
			if f == nil {
				continue
			}
			span := f.colSpan
			if span < 1 {
				span = 1
			}
			if span > fm.columns {
				span = fm.columns
			}
			if span > 1 && used > 0 {
				newRow()
			}
			cell := elements.NewDiv()
			cst := cell.StyleRef()
			cst.Flex1()
			cst.MinW(px(0))
			cell.Child(f)
			rowEl.Child(cell)
			used += span
			if used >= fm.columns {
				newRow()
			}
		}
		d.Child(grid)
	} else {
		for _, f := range fm.fields {
			if f != nil {
				d.Child(f)
			}
		}
	}

	if fm.onSubmit != nil {
		row := elements.NewDiv()
		row.ID(idFor("form-actions", nil))
		rst := row.StyleRef()
		rst.Flex()
		rst.JustifyEnd()
		rst.W_Full()
		row.Child(formSubmitButton(w, fm.submitLabel, fm.disabled, func(w *gpui.Window) { fm.onSubmit(w) }))
		d.Child(row)
	}

	if fm.footer != nil {
		d.Child(fm.footer)
	}
	return d
}

// formSubmitButton renders the primary submit action. It is intentionally
// local to the form (matching the kit Button primary styling) so the form
// does not depend on the button component file.
func formSubmitButton(w *gpui.Window, label string, disabled bool, onClick func(*gpui.Window)) *elements.Div {
	t := themed(w)
	size := SizeMd
	b := elements.NewDiv()
	b.ID(idFor("form-submit", label))
	st := b.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.H(px(size.height()))
	st.Px(def(size.padding()))
	st.Rounded(abs(size.radius()))
	st.CursorPointer()
	b.Child(labelText(label, t.PrimaryForeground, size.fontSize()))
	if disabled {
		st.SetOpacity(0.6)
		return b
	}
	st.BgColor(t.PrimaryBackground)
	b.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.PrimaryHover) })
	b.Active(func(as *style.StyleRefinement) { as.BgColor(t.PrimaryActive) })
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { onClick(w) })
	return b
}
