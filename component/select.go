package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// SelectOption is one entry of a Select / Combobox dropdown.
type SelectOption struct {
	// Value is the identity reported to OnChange.
	Value string
	// Label is the text rendered in the list (defaults to Value).
	Label string
	// Icon is an optional icons.IconXxx name rendered before the label.
	Icon string
	// Disabled grays the option out and ignores clicks.
	Disabled bool
}

// selOptionLabel returns the display label of an option.
func selOptionLabel(o SelectOption) string {
	if o.Label == "" {
		return o.Value
	}
	return o.Label
}

// selPopupExtra configures optional dropdown behavior beyond the plain
// single-selection list: a multi-selection set (renders check marks and keeps
// the popup open), a sticky footer element and an empty-state message.
type selPopupExtra struct {
	Selected map[string]bool
	Footer   gpui.Element
	Empty    string
}

// selBuildPopup builds the anchored dropdown surface for a Select or
// Combobox: a popover-surface container listing options, pinned below the
// anchor (flipping above when it would overflow the window). options are
// the visible (filtered) entries; selected highlights the matching value;
// hover tracks the hovered row index (nil disables hover tracking); onPick
// runs when a enabled option is clicked.
func selBuildPopup(
	w *gpui.Window,
	anchor any,
	anchorH float32,
	width float32,
	options []SelectOption,
	selected string,
	hover *int,
	onPick func(o SelectOption, w *gpui.Window),
	extras ...selPopupExtra,
) *elements.Anchored {
	var extra selPopupExtra
	if len(extras) > 0 {
		extra = extras[0]
	}
	t := themed(w)
	sf := surface(w)

	list := elements.NewDiv()
	list.ID(idFor("dropdown-list", nil))
	st := list.StyleRef()
	if sf.Background != nil {
		st.Bg(*sf.Background)
	} else {
		st.BgColor(t.PopoverBackground)
	}
	if sf.BorderColor != nil {
		st.SetBorderColor(*sf.BorderColor)
	} else {
		st.SetBorderColor(t.Border)
	}
	st.Border(abs(1))
	st.Rounded(abs(t.RadiusLg))
	st.W(px(width))
	st.MaxH(px(240))
	st.OverflowYScroll()
	st.FlexCol()
	st.Py_1()
	st.SetGapY(def(1))

	for i, opt := range options {
		row := elements.NewDiv()
		row.ID(idFor("dropdown-option", i))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.SetGapX(def(8))
		rst.Px_2()
		rst.Py_1()
		rst.Rounded(abs(4))
		isSelected := (extra.Selected != nil && extra.Selected[opt.Value]) || (opt.Value == selected && selected != "")
		if isSelected {
			rst.BgColor(t.ListActiveBackground)
		}
		textColor := t.Foreground
		if isSelected {
			textColor = t.ListHighlightForeground
		}
		if opt.Disabled {
			textColor = t.MutedForeground
		} else {
			if hover != nil {
				ix := i
				row.OnHover(func(hovered bool, w *gpui.Window) {
					if hovered {
						if *hover != ix {
							*hover = ix
							w.Refresh()
						}
					} else if *hover == ix {
						*hover = -1
						w.Refresh()
					}
				})
				if *hover == i {
					rst.BgColor(t.ListHoverBackground)
				}
			}
			rst.CursorPointer()
			row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				if opt.Disabled {
					return
				}
				onPick(opt, w)
			})
		}
		if opt.Icon != "" {
			row.Child(icons.Svg(opt.Icon, float32(14), textColor))
		}
		row.Child(labelText(selOptionLabel(opt), textColor, t.FontSizeBase))
		if extra.Selected != nil && isSelected {
			check := elements.NewDiv()
			check.StyleRef().Flex1()
			check.StyleRef().Flex()
			check.StyleRef().JustifyEnd()
			check.Child(icons.Svg(icons.IconCheck, 14, t.PrimaryBackground))
			row.Child(check)
		}
		list.Child(row)
	}

	if extra.Empty != "" && len(options) == 0 {
		empty := elements.NewDiv()
		est := empty.StyleRef()
		est.Px_2()
		est.Py_2()
		est.W_Full()
		empty.Child(labelText(extra.Empty, t.MutedForeground, t.FontSizeSm))
		list.Child(empty)
	}

	if extra.Footer != nil {
		foot := elements.NewDiv()
		fst := foot.StyleRef()
		fst.Flex()
		fst.ItemsCenter()
		fst.W_Full()
		fst.Px_2()
		fst.Py_1()
		fst.SetBorderColor(t.Border)
		fst.BorderT(abs(1))
		fst.Mt_1()
		foot.Child(extra.Footer)
		list.Child(foot)
	}

	anchored := elements.NewAnchored(list).
		AnchorCorner(style.AnchorCornerTopLeft).
		Anchor(anchor).
		Offset(geometry.PointPixels(0, anchorH+4))
	return anchored
}

// Select is a dropdown picker (the kit select): a closed trigger button
// showing the selection plus a chevron, opening an anchored options list.
type Select struct {
	options     []SelectOption
	value       string
	open        bool
	openSet     bool
	forcedOpen  bool
	disabled    bool
	fill        bool
	size        Size
	width       float32
	placeholder string
	hover       int
	onChange    func(value string, w *gpui.Window)

	root *elements.Div
}

// NewSelect creates a select from the given options.
func NewSelect(options []SelectOption) *Select {
	return &Select{
		options:     options,
		size:        SizeMd,
		width:       180,
		placeholder: "Select...",
		hover:       -1,
	}
}

// Value pre-selects the option with the given value.
func (s *Select) Value(v string) *Select { s.value = v; return s }

// Text reports the label of the selected option ("" when none).
func (s *Select) Text() string {
	for _, opt := range s.options {
		if opt.Value == s.value {
			return selOptionLabel(opt)
		}
	}
	return ""
}

// SetValue selects the option with the given value.
func (s *Select) SetValue(v string) { s.value = v }

// Placeholder sets the text shown when nothing is selected.
func (s *Select) Placeholder(p string) *Select {
	if p == "" {
		p = "Select..."
	}
	s.placeholder = p
	return s
}

// OnChange registers the handler fired with the picked option value.
func (s *Select) OnChange(f func(value string, w *gpui.Window)) *Select {
	s.onChange = f
	return s
}

// Disabled implements Disableable.
func (s *Select) Disabled() bool { return s.disabled }

// SetDisabled implements Disableable.
func (s *Select) SetDisabled(v bool) { s.disabled = v }

// Size switches the size step.
func (s *Select) Size(size Size) *Select { s.size = size; return s }

// Width sets the trigger width in logical pixels (default 180).
func (s *Select) Width(v float32) *Select { s.width = v; return s }

// FillWidth makes the select grow inside row/field containers.
func (s *Select) FillWidth() *Select { s.fill = true; return s }

// Open overrides the open state (controlled mode): the popup renders
// exactly as set until another Open call changes it.
func (s *Select) Open(v bool) *Select { s.openSet = true; s.forcedOpen = v; return s }

// IsOpen reports the effective open state of the last render.
func (s *Select) IsOpen() bool {
	if s.openSet {
		return s.forcedOpen
	}
	return s.open
}

// ElementID implements gpui.Element.
func (s *Select) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Select) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Select) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Select) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Select) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	open := s.open
	if s.openSet {
		open = s.forcedOpen
	}

	d := elements.NewDiv()
	d.ID(idFor("select", s.placeholder))
	st := d.StyleRef()
	st.Relative()
	st.FlexCol()
	if s.fill {
		st.Flex1()
		st.MinW(px(0))
	} else {
		st.W(px(s.width))
	}

	trigger := elements.NewDiv()
	trigger.ID(idFor("select-trigger", s.placeholder))
	tst := trigger.StyleRef()
	tst.Flex()
	tst.ItemsCenter()
	tst.SetGapX(def(8))
	tst.W_Full()
	tst.H(px(s.size.height()))
	tst.Px(def(s.size.padding()))
	tst.Rounded(abs(s.size.radius()))
	tst.BgColor(t.Background)
	tst.SetBorderColor(t.InputBorder)
	tst.Border(abs(1))
	if s.disabled {
		tst.BgColor(t.MutedBackground)
	} else {
		tst.CursorPointer()
		trigger.Hover(func(h *style.StyleRefinement) { h.SetBorderColor(t.Ring) })
	}

	text := s.Text()
	color := t.Foreground
	if text == "" {
		text = s.placeholder
		color = t.MutedForeground
	}
	if s.disabled {
		color = t.MutedForeground
	}
	label := labelText(text, color, s.size.fontSize())
	lst := label.StyleRef()
	lst.Flex1()
	lst.Truncate()
	trigger.Child(label)
	trigger.Child(icons.Svg(icons.IconChevronDown, float32(s.size.iconSize()-2), t.MutedForeground))

	trigger.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if s.disabled {
			return
		}
		s.open = !s.open
		w.Refresh()
	})
	d.Child(trigger)

	if open {
		// The trigger registers itself as the anchor target before the
		// popup's Anchored element resolves its position during prepaint.
		elements.RegisterAnchor(w, s, trigger)
		d.Child(selBuildPopup(w, s, s.size.height(), s.width, s.options, s.value, &s.hover,
			func(opt SelectOption, w *gpui.Window) {
				s.value = opt.Value
				s.open = false
				s.hover = -1
				if s.onChange != nil {
					s.onChange(opt.Value, w)
				}
				w.Refresh()
			}))
	}

	// Presses outside the trigger (and outside the popup, whose rows pick
	// through their own handlers) dismiss the popup.
	d.OnMouseDownOut(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if !open || s.disabled {
			return
		}
		s.open = false
		s.hover = -1
		w.Refresh()
	})
	return d
}
