package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Setting is a settings row (the kit setting item): a bold label with a
// muted description on the left and a control element on the right,
// optionally separated by a bottom border. The control is any element (a
// Switch, Toggle, Input, Button...) supplied by the caller.
type Setting struct {
	label       string
	description string
	control     gpui.Element
	border      bool
	disabled    bool

	root *elements.Div
}

// NewSetting creates a settings row with the given label.
func NewSetting(label string) *Setting { return &Setting{label: label} }

// Description sets the muted supporting line under the label.
func (s *Setting) Description(desc string) *Setting { s.description = desc; return s }

// Control sets the right-side control element.
func (s *Setting) Control(e gpui.Element) *Setting {
	if e != nil {
		s.control = e
	}
	return s
}

// Bordered draws a 1px bottom border under the row.
func (s *Setting) Bordered() *Setting { s.border = true; return s }

// Disabled grays the row out.
func (s *Setting) Disabled() *Setting { s.disabled = true; return s }

// ElementID implements gpui.Element.
func (s *Setting) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Setting) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Setting) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Setting) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Setting) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("setting", s.label))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyBetween()
	st.SetGap(def(12))
	st.Py(def(10))
	st.W_Full()
	if s.border {
		st.SetBorderColor(t.Border)
		st.BorderB(abs(1))
	}

	textCol := elements.NewDiv()
	tst := textCol.StyleRef()
	tst.Flex()
	tst.FlexCol()
	tst.SetGap(def(2))
	tst.Flex1()
	title := navKitText(s.label, t.Foreground, 13, 600)
	textCol.Child(title)
	if s.description != "" {
		textCol.Child(labelText(s.description, t.MutedForeground, 12))
	}
	row.Child(textCol)

	if s.control != nil {
		holder := elements.NewDiv()
		hst := holder.StyleRef()
		hst.Flex()
		hst.ItemsCenter()
		hst.FlexNone()
		holder.Child(s.control)
		row.Child(holder)
	}

	if s.disabled {
		st.SetOpacity(0.5)
	}
	return row
}

// SettingsGroup renders a titled group box around setting rows (the kit
// SettingGroup): the title followed by the given rows inside a rounded,
// bordered GroupBoxBackground surface.
//
// Unlike the struct components this helper has no window in its signature,
// so it reads the global default theme (theme.Global); per-app themed apps
// should prefer wrapping Settings rows in a themed GroupBox themselves.
func SettingsGroup(title string, rows ...gpui.Element) *elements.Div {
	t := theme.Global()
	d := elements.NewDiv()
	d.ID(idFor("settings-group", title))
	st := d.StyleRef()
	st.Flex()
	st.FlexCol()
	st.SetGap(def(12))
	st.P(def(12))
	st.W_Full()
	st.Rounded(abs(8))
	st.SetBorderColor(t.Border)
	st.Border(abs(1))
	if !t.GroupBoxBackground.IsTransparent() {
		st.BgColor(t.GroupBoxBackground)
	}

	if title != "" {
		d.Child(navKitText(title, t.GroupBoxForeground, 13, 600))
	}
	for _, r := range rows {
		if r != nil {
			d.Child(r)
		}
	}
	return d
}
