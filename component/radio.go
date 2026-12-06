package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Radio renders a circular single-choice indicator with a label
// (the kit radio). Clicking selects it; unchecking happens through a
// RadioGroup enforcing single selection.
type Radio struct {
	label    string
	checked  bool
	disabled bool
	// groupDisabled is set by the owning RadioGroup each frame; Disabled
	// reports the union.
	groupDisabled bool
	group         string
	size          Size
	// userOnChange is the handler registered through OnChange; onChange is
	// the effective handler the group wraps.
	userOnChange func(checked bool, w *gpui.Window)
	onChange     func(checked bool, w *gpui.Window)

	root *elements.Div
}

// NewRadio creates a radio with the given label.
func NewRadio(label string) *Radio { return &Radio{label: label, size: SizeMd} }

// Checked sets the checked state.
func (r *Radio) Checked(v bool) *Radio { r.checked = v; return r }

// IsChecked reports the checked state.
func (r *Radio) IsChecked() bool { return r.checked }

// SetChecked sets the checked state.
func (r *Radio) SetChecked(v bool) { r.checked = v }

// Selected implements Selectable (checked state).
func (r *Radio) Selected() bool { return r.checked }

// SetSelected implements Selectable (checked state).
func (r *Radio) SetSelected(v bool) { r.checked = v }

// OnChange registers the handler fired when the radio is selected with
// checked=true. Disabled radios do not fire it.
func (r *Radio) OnChange(f func(checked bool, w *gpui.Window)) *Radio {
	r.userOnChange = f
	return r
}

// Disabled implements Disableable.
func (r *Radio) Disabled() bool { return r.disabled || r.groupDisabled }

// SetDisabled implements Disableable.
func (r *Radio) SetDisabled(v bool) { r.disabled = v }

// Size switches the size step.
func (r *Radio) Size(s Size) *Radio { r.size = s; return r }

// Group tags the radio with a visual grouping key (no selection logic).
func (r *Radio) Group(name string) *Radio { r.group = name; return r }

// ElementID implements gpui.Element.
func (r *Radio) ElementID() gpui.ElementId {
	if r.root == nil {
		return gpui.ElementId{}
	}
	return r.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (r *Radio) RequestLayout(w *gpui.Window) { r.root = mountRoot(r.build(w), w) }

// Prepaint implements gpui.Element.
func (r *Radio) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(r.root, w, bounds)
}

// Paint implements gpui.Element.
func (r *Radio) Paint(w *gpui.Window) { r.root.Paint(w) }

func (r *Radio) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("radio", r.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsStart()
	st.SetGapX(def(8))
	if !r.Disabled() {
		st.CursorPointer()
	}

	side := float32(16)
	switch r.size {
	case SizeXs:
		side = 12
	case SizeSm:
		side = 14
	case SizeLg, SizeXl:
		side = 18
	}
	circle := elements.NewDiv()
	circle.ID(idFor("radio-circle", r.label))
	cst := circle.StyleRef()
	cst.SetSize(px(side), px(side))
	cst.Flex()
	cst.ItemsCenter()
	cst.JustifyCenter()
	cst.FlexNone()
	cst.Mt(px(side * 0.125))
	cst.Rounded_Full()
	cst.Border(abs(1))
	if r.checked {
		border := t.PrimaryBackground
		bg := t.PrimaryBackground
		if r.Disabled() {
			border = border.Opacity(0.5)
			bg = bg.Opacity(0.5)
		}
		cst.SetBorderColor(border)
		cst.BgColor(bg)
		iconColor := t.PrimaryForeground
		if r.Disabled() {
			iconColor = iconColor.Opacity(0.5)
		}
		circle.Child(icons.Svg(icons.IconCheck, side*0.75, iconColor))
	} else {
		cst.BgColor(inputFill(t))
		border := t.InputBorder
		if r.Disabled() {
			border = border.Opacity(0.5)
		}
		cst.SetBorderColor(border)
	}

	labelColor := t.Foreground
	if r.Disabled() {
		labelColor = t.MutedForeground
	}
	label := labelText(r.label, labelColor, r.size.fontSize())

	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if r.Disabled() {
			return
		}
		r.checked = true
		if r.onChange != nil {
			r.onChange(true, w)
		} else if r.userOnChange != nil {
			r.userOnChange(true, w)
		}
		w.Refresh()
	})

	d.Children(circle, label)
	return d
}

// RadioGroup lays out radios and enforces single selection (the kit
// radio group). Selecting one radio unchecks the others; OnChange reports
// the selected index.
type RadioGroup struct {
	radios   []*Radio
	vertical bool
	disabled bool
	selected int
	onChange func(selected int, w *gpui.Window)

	root *elements.Div
}

// NewRadioGroup creates a vertical group from the given radios (call
// Horizontal for a row).
func NewRadioGroup(radios ...*Radio) *RadioGroup {
	g := &RadioGroup{radios: radios, selected: -1, vertical: true}
	for i, r := range radios {
		if r != nil && r.checked {
			g.selected = i
		}
	}
	return g
}

// Add appends a radio to the group.
func (g *RadioGroup) Add(r *Radio) *RadioGroup {
	if r == nil {
		return g
	}
	g.radios = append(g.radios, r)
	if r.checked {
		g.selected = len(g.radios) - 1
	}
	return g
}

// Size applies a size step to every radio in the group.
func (g *RadioGroup) Size(s Size) *RadioGroup {
	for _, r := range g.radios {
		if r != nil {
			r.size = s
		}
	}
	return g
}

// Vertical lays the radios out in a column (the default).
func (g *RadioGroup) Vertical() *RadioGroup { g.vertical = true; return g }

// Horizontal lays the radios out in a wrapping row.
func (g *RadioGroup) Horizontal() *RadioGroup { g.vertical = false; return g }

// OnChange registers the handler fired with the selected radio index.
func (g *RadioGroup) OnChange(f func(selected int, w *gpui.Window)) *RadioGroup {
	g.onChange = f
	return g
}

// SelectedIndex reports the selected radio index (-1 when none).
func (g *RadioGroup) SelectedIndex() int { return g.selected }

// SetSelectedIndex selects the radio at ix (-1 clears).
func (g *RadioGroup) SetSelectedIndex(ix int) {
	if ix >= len(g.radios) {
		ix = -1
	}
	g.selected = ix
	for i, r := range g.radios {
		if r != nil {
			r.checked = i == ix
		}
	}
}

// Disabled implements Disableable.
func (g *RadioGroup) Disabled() bool { return g.disabled }

// SetDisabled implements Disableable.
func (g *RadioGroup) SetDisabled(v bool) { g.disabled = v }

// ElementID implements gpui.Element.
func (g *RadioGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *RadioGroup) RequestLayout(w *gpui.Window) { g.root = mountRoot(g.build(w), w) }

// Prepaint implements gpui.Element.
func (g *RadioGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *RadioGroup) Paint(w *gpui.Window) { g.root.Paint(w) }

func (g *RadioGroup) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("radio-group", nil))
	st := d.StyleRef()
	st.Flex()
	if g.vertical {
		st.FlexCol()
	} else {
		st.FlexRow()
		st.W_Full()
		wrap := style.FlexWrapWrap
		st.FlexWrap = &wrap
	}
	st.SetGap(def(12))

	for i, r := range g.radios {
		if r == nil {
			continue
		}
		r.groupDisabled = g.disabled
		checked := i == g.selected
		r.checked = checked
		radio := r
		index := i
		radio.onChange = func(checked bool, w *gpui.Window) {
			if !checked {
				return
			}
			g.selected = index
			for j, other := range g.radios {
				if other != nil {
					other.checked = j == index
				}
			}
			if g.onChange != nil {
				g.onChange(index, w)
			}
			if radio.userOnChange != nil {
				radio.userOnChange(checked, w)
			}
		}
		d.Child(radio)
	}
	return d
}
