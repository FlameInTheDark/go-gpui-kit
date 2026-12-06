package component

import (
	"strings"
	"unicode/utf8"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Combobox is an editable select (the kit combobox): a text field with a
// chevron that opens an anchored list filtered by the typed text
// (case-insensitive contains). Enter picks the first visible option,
// Escape closes, clicking an option selects it and copies its label into
// the text field.
type Combobox struct {
	options     []SelectOption
	text        string
	value       string
	multi       bool
	values      map[string]bool
	cleanable   bool
	footer      gpui.Element
	emptyText   string
	open        bool
	openSet     bool
	forcedOpen  bool
	disabled    bool
	fill        bool
	size        Size
	width       float32
	placeholder string
	hover       int
	focus       gpui.FocusHandle
	onChange    func(text string, w *gpui.Window)
	onSelect    func(o SelectOption, w *gpui.Window)

	root *elements.Div
}

// NewCombobox creates an editable combobox from the given options.
func NewCombobox(options []SelectOption) *Combobox {
	return &Combobox{
		options:     options,
		size:        SizeMd,
		width:       180,
		placeholder: "Select...",
		hover:       -1,
		focus:       gpui.NewFocusHandle(),
	}
}

// Text reports the typed text.
func (c *Combobox) Text() string { return c.text }

// SetText replaces the typed text (does not change the selection).
func (c *Combobox) SetText(text string) { c.text = text }

// Value selects the option with the given value and copies its label into
// the text field (values with no matching option keep the text untouched).
// In multiple mode it adds the value to the selection.
func (c *Combobox) Value(v string) *Combobox {
	if c.multi {
		c.SetValues(append(c.Values(), v))
		return c
	}
	for _, opt := range c.options {
		if opt.Value == v {
			c.value = v
			c.text = selOptionLabel(opt)
			return c
		}
	}
	c.value = v
	return c
}

// Multiple enables multiple selection: picking an option toggles it, the
// popup stays open and the field shows the selected labels joined by ", ".
func (c *Combobox) Multiple(v bool) *Combobox {
	c.multi = v
	if v && c.values == nil {
		c.values = map[string]bool{}
	}
	return c
}

// IsMultiple reports whether multiple selection is enabled.
func (c *Combobox) IsMultiple() bool { return c.multi }

// Values returns the selected values in option order.
func (c *Combobox) Values() []string {
	if !c.multi {
		if c.value == "" {
			return nil
		}
		return []string{c.value}
	}
	out := make([]string, 0, len(c.values))
	for _, opt := range c.options {
		if c.values[opt.Value] {
			out = append(out, opt.Value)
		}
	}
	return out
}

// SetValues replaces the selection in multiple mode (and mirrors the labels
// into the field). In single mode it selects the first value.
func (c *Combobox) SetValues(vs []string) *Combobox {
	if !c.multi {
		if len(vs) > 0 {
			c.Value(vs[0])
		}
		return c
	}
	if c.values == nil {
		c.values = map[string]bool{}
	}
	for k := range c.values {
		delete(c.values, k)
	}
	for _, v := range vs {
		c.values[v] = true
	}
	c.text = ""
	return c
}

// Cleanable shows a clear (x) button when the field has content or a
// selection; clicking it empties the field.
func (c *Combobox) Cleanable(v ...bool) *Combobox {
	c.cleanable = len(v) == 0 || v[0]
	return c
}

// Footer renders an extra element pinned below the options list.
func (c *Combobox) Footer(e gpui.Element) *Combobox { c.footer = e; return c }

// Empty overrides the muted message shown when no option matches the query.
func (c *Combobox) Empty(text string) *Combobox {
	c.emptyText = text
	return c
}

// OnChange registers the handler fired whenever the typed text changes.
func (c *Combobox) OnChange(f func(text string, w *gpui.Window)) *Combobox {
	c.onChange = f
	return c
}

// OnSelect registers the handler fired when an option is picked.
func (c *Combobox) OnSelect(f func(o SelectOption, w *gpui.Window)) *Combobox {
	c.onSelect = f
	return c
}

// Placeholder sets the text shown while the field is empty.
func (c *Combobox) Placeholder(p string) *Combobox {
	if p == "" {
		p = "Select..."
	}
	c.placeholder = p
	return c
}

// Disabled implements Disableable.
func (c *Combobox) Disabled() bool { return c.disabled }

// SetDisabled implements Disableable.
func (c *Combobox) SetDisabled(v bool) { c.disabled = v }

// Size switches the size step.
func (c *Combobox) Size(size Size) *Combobox { c.size = size; return c }

// Width sets the field width in logical pixels (default 180).
func (c *Combobox) Width(v float32) *Combobox { c.width = v; return c }

// FillWidth makes the combobox grow inside row/field containers.
func (c *Combobox) FillWidth() *Combobox { c.fill = true; return c }

// Open overrides the open state (controlled mode): the popup renders
// exactly as set until another Open call changes it.
func (c *Combobox) Open(v bool) *Combobox { c.openSet = true; c.forcedOpen = v; return c }

// IsOpen reports the effective open state of the last render.
func (c *Combobox) IsOpen() bool {
	if c.openSet {
		return c.forcedOpen
	}
	return c.open
}

// selVisibleOptions filters the options by the typed text
// (case-insensitive contains on the label).
func (c *Combobox) selVisibleOptions() []SelectOption {
	filter := strings.ToLower(strings.TrimSpace(c.text))
	if filter == "" {
		return c.options
	}
	visible := make([]SelectOption, 0, len(c.options))
	for _, opt := range c.options {
		if strings.Contains(strings.ToLower(selOptionLabel(opt)), filter) {
			visible = append(visible, opt)
		}
	}
	return visible
}

// selText reports the text shown in the field: the typed query, or in
// multiple mode the selected labels joined by ", " when the query is empty.
func (c *Combobox) selText() string {
	if !c.multi {
		return c.text
	}
	if c.text != "" {
		return c.text
	}
	parts := make([]string, 0, len(c.values))
	for _, opt := range c.options {
		if c.values[opt.Value] {
			parts = append(parts, selOptionLabel(opt))
		}
	}
	return strings.Join(parts, ", ")
}

// selPick selects an option: sets the value, copies the label into the
// text field, closes the popup and fires the handlers. In multiple mode it
// toggles the value, clears the query and keeps the popup open.
func (c *Combobox) selPick(opt SelectOption, w *gpui.Window) {
	if c.multi {
		if c.values == nil {
			c.values = map[string]bool{}
		}
		if c.values[opt.Value] {
			delete(c.values, opt.Value)
		} else {
			c.values[opt.Value] = true
		}
		c.text = ""
		c.hover = -1
		if c.onSelect != nil {
			c.onSelect(opt, w)
		}
		if c.onChange != nil {
			c.onChange(c.selText(), w)
		}
		w.Refresh()
		return
	}
	c.value = opt.Value
	c.text = selOptionLabel(opt)
	c.open = false
	c.hover = -1
	if c.onSelect != nil {
		c.onSelect(opt, w)
	}
	if c.onChange != nil {
		c.onChange(c.text, w)
	}
	w.Refresh()
}

// selRemoveLast drops the last selected value in multiple mode (option
// order), mirroring backspace on an empty query.
func (c *Combobox) selRemoveLast() bool {
	if !c.multi || len(c.values) == 0 {
		return false
	}
	vals := c.Values()
	if len(vals) == 0 {
		return false
	}
	delete(c.values, vals[len(vals)-1])
	return true
}

// ElementID implements gpui.Element.
func (c *Combobox) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Combobox) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Combobox) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Combobox) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *Combobox) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	open := c.open
	if c.openSet {
		open = c.forcedOpen
	}

	d := elements.NewDiv()
	d.ID(idFor("combobox", c.placeholder))
	st := d.StyleRef()
	st.Relative()
	st.FlexCol()
	if c.fill {
		st.Flex1()
		st.MinW(px(0))
	} else {
		st.W(px(c.width))
	}

	field := elements.NewDiv()
	field.ID(idFor("combobox-field", c.placeholder))
	fst := field.StyleRef()
	fst.Flex()
	fst.ItemsCenter()
	fst.SetGapX(def(8))
	fst.W_Full()
	fst.H(px(c.size.height()))
	fst.Px(def(c.size.padding()))
	fst.Rounded(abs(c.size.radius()))
	fst.BgColor(t.Background)
	fst.SetBorderColor(t.InputBorder)
	fst.Border(abs(1))
	if c.disabled {
		fst.BgColor(t.MutedBackground)
	} else {
		fst.CursorText()
		field.Hover(func(h *style.StyleRefinement) { h.SetBorderColor(t.Ring) })
		field.FocusStyle(func(h *style.StyleRefinement) {
			h.SetBorderColor(t.Ring)
		})
	}

	textColor := t.Foreground
	if c.disabled {
		textColor = t.MutedForeground
	}
	text := c.selText()
	if text == "" {
		text = c.placeholder
		textColor = t.MutedForeground
	}
	label := labelText(text, textColor, c.size.fontSize())
	lst := label.StyleRef()
	lst.Flex1()
	lst.Truncate()
	field.Child(label)
	if c.cleanable && !c.disabled && (c.selText() != "" || c.value != "" || len(c.values) > 0) {
		clear := elements.NewDiv()
		clear.ID(idFor("combobox-clear", c.placeholder))
		cst := clear.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.W(px(c.size.iconSize()))
		cst.H(px(c.size.iconSize()))
		cst.Rounded(abs(4))
		cst.CursorPointer()
		cst.TextColor(t.MutedForeground)
		clear.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground); h.TextColor(t.Foreground) })
		clear.Child(icons.Svg(icons.IconX, float32(c.size.iconSize()-4), t.MutedForeground))
		clear.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			w.StopPropagation()
			c.text = ""
			c.value = ""
			for k := range c.values {
				delete(c.values, k)
			}
			if c.onChange != nil {
				c.onChange("", w)
			}
			w.Refresh()
		})
		field.Child(clear)
	}
	field.Child(icons.Svg(icons.IconChevronDown, float32(c.size.iconSize()-2), t.MutedForeground))

	if !c.disabled {
		field.TrackFocus(c.focus)
		field.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			c.open = true
			w.Refresh()
		})
		field.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
			k := ev.Keystroke
			switch {
			case k.Key == "escape":
				c.open = false
				w.Refresh()
			case k.Key == "enter":
				visible := c.selVisibleOptions()
				if len(visible) > 0 && !visible[0].Disabled {
					c.selPick(visible[0], w)
					return
				}
				w.Refresh()
			case k.Key == "backspace":
				if c.text != "" {
					_, size := utf8.DecodeLastRuneInString(c.text)
					c.text = c.text[:len(c.text)-size]
					if c.onChange != nil {
						c.onChange(c.selText(), w)
					}
				} else if c.selRemoveLast() && c.onChange != nil {
					c.onChange(c.selText(), w)
				}
				w.Refresh()
			case k.KeyChar != "" && !k.Modifiers.Control && !k.Modifiers.Alt && !k.Modifiers.Platform && !k.Modifiers.Function && !k.IsModifierKey():
				c.text += k.KeyChar
				c.open = true
				if c.onChange != nil {
					c.onChange(c.text, w)
				}
				w.Refresh()
			}
		})
	}
	d.Child(field)

	if open {
		// The field registers itself as the anchor target before the
		// popup's Anchored element resolves its position during prepaint.
		elements.RegisterAnchor(w, c, field)
		extra := selPopupExtra{Footer: c.footer, Empty: c.emptyText}
		selected := c.value
		if c.multi {
			extra.Selected = c.values
			selected = ""
		}
		d.Child(selBuildPopup(w, c, c.size.height(), c.width, c.selVisibleOptions(), selected, &c.hover,
			c.selPick, extra))
	}

	d.OnMouseDownOut(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if !open || c.disabled {
			return
		}
		c.open = false
		c.hover = -1
		w.Refresh()
	})
	return d
}
