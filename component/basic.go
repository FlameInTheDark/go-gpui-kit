package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Kbd renders a keyboard shortcut badge (the kit kbd): the keystroke text
// inside a small chip.
type Kbd struct {
	keys       string
	appearance bool
	outline    bool
	root       *elements.Div
}

// NewKbd creates a keyboard shortcut badge for the given keystroke text
// ("Ctrl+C", "Cmd+K", ...).
func NewKbd(keys string) *Kbd { return &Kbd{keys: keys, appearance: true} }

// NewKbdLabel creates a Kbd that shows the text as-is rather than parsing it
// as a keystroke ("Esc", "Cmd+K / Ctrl+K", ...).
func NewKbdLabel(text string) *Kbd { return &Kbd{keys: text, appearance: true} }

// Keys replaces the keystroke text.
func (k *Kbd) Keys(s string) *Kbd { k.keys = s; return k }

// Appearance(false) renders the shortcut as plain text without the chip
// background (default true).
func (k *Kbd) Appearance(v bool) *Kbd { k.appearance = v; return k }

// Outline draws a bordered chip on the window background instead of the
// muted fill.
func (k *Kbd) Outline() *Kbd { k.outline = true; return k }

// ElementID implements gpui.Element.
func (k *Kbd) ElementID() gpui.ElementId {
	if k.root == nil {
		return gpui.ElementId{}
	}
	return k.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (k *Kbd) RequestLayout(w *gpui.Window) { k.root = mountRoot(k.build(w), w) }

// Prepaint implements gpui.Element.
func (k *Kbd) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(k.root, w, bounds)
}

// Paint implements gpui.Element.
func (k *Kbd) Paint(w *gpui.Window) { k.root.Paint(w) }

func (k *Kbd) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("kbd", k.keys))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.TextColor(t.MutedForeground)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
	if k.outline {
		st.BgColor(t.Background)
		st.SetBorderColor(t.Border)
		st.Border(abs(1))
	} else if k.appearance {
		st.BgColor(t.MutedBackground)
	}
	if k.appearance {
		st.Rounded(abs(t.RadiusMd / 2))
		st.Px(def(4))
		st.Py(def(2))
		st.MinW(px(20))
		st.TextAlignCenter()
		st.SetFlexShrink0()
	}
	d.Child(elements.NewText(k.keys))
	return d
}

// Separator renders a horizontal or vertical rule (the kit separator).
// A label splits the rule into two segments with the text centered between
// them; Dashed draws a 4/2 dash pattern instead of a solid line.
type Separator struct {
	vertical bool
	dashed   bool
	label    string
	color    gc.Hsla
	hasColor bool
	root     *elements.Div
}

// NewSeparator creates a horizontal separator.
func NewSeparator() *Separator { return &Separator{} }

// NewVerticalSeparator creates a vertical separator.
func NewVerticalSeparator() *Separator { return &Separator{vertical: true} }

// NewDashedSeparator creates a horizontal dashed separator.
func NewDashedSeparator() *Separator { return &Separator{dashed: true} }

// NewVerticalDashedSeparator creates a vertical dashed separator.
func NewVerticalDashedSeparator() *Separator { return &Separator{vertical: true, dashed: true} }

// Vertical switches the separator to a vertical rule.
func (s *Separator) Vertical() *Separator { s.vertical = true; return s }

// Horizontal switches the separator back to a horizontal rule.
func (s *Separator) Horizontal() *Separator { s.vertical = false; return s }

// Dashed switches the line to a dashed style.
func (s *Separator) Dashed() *Separator { s.dashed = true; return s }

// Label centers a text label between the two halves of the rule.
func (s *Separator) Label(text string) *Separator { s.label = text; return s }

// Color overrides the line color (default Border).
func (s *Separator) Color(c gc.Hsla) *Separator { s.color = c; s.hasColor = true; return s }

// ElementID implements gpui.Element.
func (s *Separator) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Separator) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Separator) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Separator) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Separator) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	color := t.Border
	if s.hasColor {
		color = s.color
	}
	d := elements.NewDiv()
	d.ID(idFor("separator", s.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()

	if s.label == "" {
		if s.vertical {
			st.W(px(1))
			st.H_Full()
		} else {
			st.W_Full()
			st.H(px(1))
		}
		if s.dashed {
			d.Child(s.rule(color, false))
		} else {
			st.BgColor(color)
		}
		return d
	}

	if s.vertical {
		st.FlexCol()
	} else {
		st.Flex()
	}
	d.Child(s.rule(color, true))
	lbl := elements.NewDiv()
	lst := lbl.StyleRef()
	lst.Px(def(8))
	lst.Py(def(4))
	lst.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
	lst.TextColor(t.MutedForeground)
	lst.BgColor(t.Background)
	lbl.Child(elements.NewText(s.label))
	d.Child(lbl)
	d.Child(s.rule(color, true))
	return d
}

// rule builds one solid or dashed line segment. grow stretches it to fill the
// remaining space next to a label.
func (s *Separator) rule(color gc.Hsla, grow bool) gpui.Element {
	if s.dashed {
		vertical := s.vertical
		c := elements.NewCanvas(nil, func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			b := render.NewPathBuilder()
			b.Stroke(1).WithDash([]float32{4, 2})
			if vertical {
				x := bounds.Origin.X.AsF32() + bounds.Size.Width.AsF32()/2
				y0 := bounds.Origin.Y.AsF32()
				y1 := y0 + bounds.Size.Height.AsF32()
				b.MoveTo(geometry.Point[float32]{X: x, Y: y0})
				b.LineTo(geometry.Point[float32]{X: x, Y: y1})
			} else {
				y := bounds.Origin.Y.AsF32() + bounds.Size.Height.AsF32()/2
				x0 := bounds.Origin.X.AsF32()
				x1 := x0 + bounds.Size.Width.AsF32()
				b.MoveTo(geometry.Point[float32]{X: x0, Y: y})
				b.LineTo(geometry.Point[float32]{X: x1, Y: y})
			}
			w.PaintPath(b, bounds, color)
		})
		cst := c.StyleRef()
		if s.vertical {
			cst.W(px(1))
			if grow {
				cst.Flex1()
			} else {
				cst.H_Full()
			}
		} else {
			cst.H(px(1))
			if grow {
				cst.Flex1()
			} else {
				cst.W_Full()
			}
		}
		return c
	}

	r := elements.NewDiv()
	rst := r.StyleRef()
	if s.vertical {
		rst.W(px(1))
		if grow {
			rst.Flex1()
		} else {
			rst.H_Full()
		}
	} else {
		rst.H(px(1))
		if grow {
			rst.Flex1()
		} else {
			rst.W_Full()
		}
	}
	rst.BgColor(color)
	return r
}

// Link renders a clickable link label (the kit link).
type Link struct {
	text     string
	onOpen   func(w *gpui.Window)
	disabled bool
	root     *elements.Div
}

// NewLink creates a link with the given label.
func NewLink(text string) *Link { return &Link{text: text} }

// OnOpen registers the activation handler (typically opens a URL).
func (l *Link) OnOpen(f func(w *gpui.Window)) *Link { l.onOpen = f; return l }

// Disabled implements Disableable.
func (l *Link) Disabled() bool { return l.disabled }

// SetDisabled implements Disableable.
func (l *Link) SetDisabled(v bool) { l.disabled = v }

// ElementID implements gpui.Element.
func (l *Link) ElementID() gpui.ElementId {
	if l.root == nil {
		return gpui.ElementId{}
	}
	return l.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (l *Link) RequestLayout(w *gpui.Window) { l.root = mountRoot(l.build(w), w) }

// Prepaint implements gpui.Element.
func (l *Link) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(l.root, w, bounds)
}

// Paint implements gpui.Element.
func (l *Link) Paint(w *gpui.Window) { l.root.Paint(w) }

func (l *Link) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("link", l.text))
	st := d.StyleRef()
	st.Flex()
	st.TextColor(t.Link)
	st.CursorPointer()
	st.Underline()
	if l.disabled {
		st.TextColor(t.MutedForeground)
		st.CursorNotAllowed()
	} else {
		d.Hover(func(h *style.StyleRefinement) {
			h.TextColor(t.LinkHover)
		})
		d.Active(func(a *style.StyleRefinement) {
			a.TextColor(t.LinkActive)
		})
	}
	if l.onOpen != nil && !l.disabled {
		d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { l.onOpen(w) })
	}
	d.Child(elements.NewText(l.text))
	return d
}

// MarkerBar renders a vertical accent bar, used to highlight the active item
// of lists, tree rows and notifications.
type MarkerBar struct {
	color string
	root  *elements.Div
}

// NewMarkerBar creates a marker bar with the given color kind
// ("primary", "danger", "success", "warning", "info", "muted").
func NewMarkerBar(color string) *MarkerBar { return &MarkerBar{color: color} }

// Color switches the accent color kind.
func (m *MarkerBar) Color(color string) *MarkerBar { m.color = color; return m }

// ElementID implements gpui.Element.
func (m *MarkerBar) ElementID() gpui.ElementId {
	if m.root == nil {
		return gpui.ElementId{}
	}
	return m.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (m *MarkerBar) RequestLayout(w *gpui.Window) { m.root = mountRoot(m.build(w), w) }

// Prepaint implements gpui.Element.
func (m *MarkerBar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(m.root, w, bounds)
}

// Paint implements gpui.Element.
func (m *MarkerBar) Paint(w *gpui.Window) { m.root.Paint(w) }

func (m *MarkerBar) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	c := t.Foreground
	switch m.color {
	case "primary":
		c = t.PrimaryBackground
	case "danger":
		c = t.DangerBackground
	case "success":
		c = t.SuccessBackground
	case "warning":
		c = t.WarningBackground
	case "info":
		c = t.InfoBackground
	case "muted":
		c = t.MutedForeground
	}
	d := elements.NewDiv()
	d.ID(idFor("marker-bar", m.color))
	st := d.StyleRef()
	st.W(px(3))
	st.H_Full()
	st.Rounded(abs(2))
	st.BgColor(c)
	return d
}
