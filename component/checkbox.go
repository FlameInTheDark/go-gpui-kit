package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Checkbox renders a square check indicator with a label (the kit
// checkbox). Clicking anywhere on the control toggles the checked state;
// the OnChange handler receives the next state.
type Checkbox struct {
	label         string
	checked       bool
	indeterminate bool
	disabled      bool
	size          Size
	labelRight    bool
	labelBefore   bool
	indicatorSize float32 // 0 = derive from size
	onChange      func(checked bool, w *gpui.Window)

	root *elements.Div
}

// NewCheckbox creates a checkbox with the given label.
func NewCheckbox(label string) *Checkbox {
	return &Checkbox{label: label, size: SizeMd}
}

// Checked sets the checked state.
func (c *Checkbox) Checked(v bool) *Checkbox { c.checked = v; return c }

// IsChecked reports the checked state.
func (c *Checkbox) IsChecked() bool { return c.checked }

// SetChecked sets the checked state.
func (c *Checkbox) SetChecked(v bool) { c.checked = v }

// Selected implements Selectable (checked state).
func (c *Checkbox) Selected() bool { return c.checked }

// SetSelected implements Selectable (checked state).
func (c *Checkbox) SetSelected(v bool) { c.checked = v }

// OnChange registers the handler fired with the next checked state after a
// click. Disabled checkboxes do not fire it.
func (c *Checkbox) OnChange(f func(checked bool, w *gpui.Window)) *Checkbox {
	c.onChange = f
	return c
}

// Indeterminate shows the mixed dash instead of the check mark (the
// indicator stays filled). Activating it requests checked.
func (c *Checkbox) Indeterminate(v bool) *Checkbox { c.indeterminate = v; return c }

// IsIndeterminate reports the mixed state.
func (c *Checkbox) IsIndeterminate() bool { return c.indeterminate }

// Disabled implements Disableable.
func (c *Checkbox) Disabled() bool { return c.disabled }

// SetDisabled implements Disableable.
func (c *Checkbox) SetDisabled(v bool) { c.disabled = v }

// Size switches the size step (indicator and label size).
func (c *Checkbox) Size(s Size) *Checkbox { c.size = s; return c }

// LabelRight places the label after the indicator (the default).
func (c *Checkbox) LabelRight() *Checkbox { c.labelRight = true; c.labelBefore = false; return c }

// LabelLeft places the label before the indicator.
func (c *Checkbox) LabelLeft() *Checkbox { c.labelBefore = true; c.labelRight = false; return c }

// IndicatorSize overrides the indicator side length in logical pixels.
func (c *Checkbox) IndicatorSize(v float32) *Checkbox { c.indicatorSize = v; return c }

// ElementID implements gpui.Element.
func (c *Checkbox) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Checkbox) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Checkbox) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Checkbox) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *Checkbox) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("checkbox", c.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGapX(def(8))
	if !c.disabled {
		st.CursorPointer()
	}

	side := c.indicatorSize
	if side <= 0 {
		switch c.size {
		case SizeXs:
			side = 12
		case SizeSm:
			side = 14
		case SizeLg, SizeXl:
			side = 18
		default:
			side = 16
		}
	}
	filled := c.checked || c.indeterminate

	box := elements.NewDiv()
	box.ID(idFor("checkbox-box", c.label))
	bst := box.StyleRef()
	bst.SetSize(px(side), px(side))
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.FlexNone()
	bst.Mt(px(side * 0.125))
	radius := t.Radius
	if radius > 4 {
		radius = 4
	}
	bst.Rounded(abs(radius))
	if filled {
		bg := t.PrimaryBackground
		if c.disabled {
			bg = bg.Opacity(0.5)
		}
		bst.BgColor(bg)
		bst.SetBorderColor(bg)
	} else {
		bst.BgColor(inputFill(t))
		border := t.InputBorder
		if c.disabled {
			border = border.Opacity(0.5)
		}
		bst.SetBorderColor(border)
	}
	bst.Border(abs(1))
	if filled {
		iconColor := t.PrimaryForeground
		if c.disabled {
			iconColor = iconColor.Opacity(0.5)
		}
		mark := icons.IconCheck
		if c.indeterminate {
			mark = icons.IconMinus
		}
		box.Child(icons.Svg(mark, side*0.75, iconColor))
	}

	labelColor := t.Foreground
	if c.disabled {
		labelColor = t.MutedForeground
	}
	label := labelText(c.label, labelColor, c.size.fontSize())

	onClick := func(_ gpui.ClickEvent, w *gpui.Window) {
		if c.disabled {
			return
		}
		c.checked = !c.checked
		c.indeterminate = false
		if c.onChange != nil {
			c.onChange(c.checked, w)
		}
		w.Refresh()
	}
	d.OnClick(onClick)

	if c.labelBefore {
		d.Children(label, box)
	} else {
		d.Children(box, label)
	}
	return d
}

// selQuadStyle builds a solid-background paint style for window.PaintQuad.
// Shared by the canvas-painting components (slider, progress).
func selQuadStyle(c gc.Hsla, radius float32) style.Style {
	st := style.DefaultStyle()
	bg := gc.SolidBackground(c)
	st.Background = &bg
	st.CornerRadii = geometry.CornersAbsolute{
		TopLeft:     abs(radius),
		TopRight:    abs(radius),
		BottomRight: abs(radius),
		BottomLeft:  abs(radius),
	}
	return st
}
