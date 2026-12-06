package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ListItem is one row of a SearchableList.
type ListItem struct {
	ID          string
	Label       string
	Icon        string
	Description string
	Disabled    bool
	Data        any
}

// SearchableList is a search input on top of a virtualized, filterable item
// list (the kit searchable-list). Typing filters the rows by a
// case-insensitive substring match on Label and Description; clicking a row
// selects it and fires OnSelect.
type SearchableList struct {
	items       []ListItem
	filter      string
	placeholder string
	selectedID  string
	width       float32
	height      float32
	size        Size
	disabled    bool

	onSelect func(item ListItem, w *gpui.Window)

	field    *Input
	list     *elements.List
	filtered []ListItem

	root *elements.Div
}

// NewSearchableList creates a searchable list for the given items.
func NewSearchableList(items []ListItem) *SearchableList {
	s := &SearchableList{
		items: items,
		size:  SizeMd,
		width: 240,
	}
	s.field = NewInput().Size(SizeSm).FillWidth().Icon(icons.IconSearch)
	s.field.OnChange(func(v string, w *gpui.Window) {
		s.filter = v
		w.Refresh()
	})
	s.list = elements.NewList(0, s.renderRow).WithScrollbar()
	lst := s.list.StyleRef()
	lst.W_Full()
	lst.Flex1()
	return s
}

// Placeholder sets the search input hint text.
func (s *SearchableList) Placeholder(v string) *SearchableList {
	s.placeholder = v
	s.field.Placeholder(v)
	return s
}

// OnSelect registers the row activation handler.
func (s *SearchableList) OnSelect(f func(item ListItem, w *gpui.Window)) *SearchableList {
	s.onSelect = f
	return s
}

// SelectedID marks the row with the given ID as selected.
func (s *SearchableList) SelectedID(id string) *SearchableList { s.selectedID = id; return s }

// Filter sets the controlled filter text (it also updates the search
// input's display).
func (s *SearchableList) Filter(v string) *SearchableList {
	s.filter = v
	s.field.SetText(v)
	return s
}

// FilteredItems returns the items matching the current filter.
func (s *SearchableList) FilteredItems() []ListItem { return s.filterItems(s.filter) }

// Width sets the fixed width of the whole component (default 240).
func (s *SearchableList) Width(w float32) *SearchableList { s.width = w; return s }

// Height sets the viewport height of the rows area (default 200).
func (s *SearchableList) Height(h float32) *SearchableList { s.height = h; return s }

// Size switches the size step (row height, font size).
func (s *SearchableList) Size(v Size) *SearchableList { s.size = v; return s }

// Disabled implements Disableable.
func (s *SearchableList) Disabled() bool { return s.disabled }

// SetDisabled implements Disableable.
func (s *SearchableList) SetDisabled(v bool) { s.disabled = v }

// filterItems returns the items whose Label or Description contains the
// filter as a case-insensitive substring.
func (s *SearchableList) filterItems(filter string) []ListItem {
	f := strings.ToLower(strings.TrimSpace(filter))
	if f == "" {
		return s.items
	}
	out := make([]ListItem, 0, len(s.items))
	for _, it := range s.items {
		if strings.Contains(strings.ToLower(it.Label), f) ||
			strings.Contains(strings.ToLower(it.Description), f) {
			out = append(out, it)
		}
	}
	return out
}

// ElementID implements gpui.Element.
func (s *SearchableList) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *SearchableList) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *SearchableList) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *SearchableList) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *SearchableList) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	if s.field.Text() != s.filter {
		s.field.SetText(s.filter)
	}
	s.field.SetDisabled(s.disabled)
	s.filtered = s.filterItems(s.filter)
	s.list.SetItemCount(len(s.filtered))

	vh := s.height
	if vh <= 0 {
		vh = 200
	}

	d := elements.NewDiv()
	d.ID(idFor("searchable-list", nil))
	st := d.StyleRef()
	st.FlexCol()
	st.SetGap(def(4))
	st.P(def(4))
	if s.width > 0 {
		st.W(px(s.width))
	}

	searchRow := elements.NewDiv()
	searchRow.ID(idFor("searchable-list-search", nil))
	srch := searchRow.StyleRef()
	srch.Flex()
	srch.W_Full()
	searchRow.Child(s.field)
	d.Child(searchRow)

	listBox := elements.NewDiv()
	listBox.ID(idFor("searchable-list-rows", nil))
	lbst := listBox.StyleRef()
	lbst.FlexCol()
	lbst.W_Full()
	lbst.H(px(vh))
	lbst.MinH(px(0))
	if len(s.filtered) == 0 && strings.TrimSpace(s.filter) != "" {
		listBox.Child(labelText("No matches", t.MutedForeground, s.size.fontSize()))
	} else {
		listBox.Child(s.list)
	}
	d.Child(listBox)
	return d
}

// renderRow builds one list row for the virtualized list.
func (s *SearchableList) renderRow(ix int, w *gpui.Window) gpui.Element {
	if ix < 0 || ix >= len(s.filtered) {
		return elements.NewDiv()
	}
	t := themed(w)
	item := s.filtered[ix]
	selected := item.ID == s.selectedID

	row := elements.NewDiv()
	row.ID(idFor("searchable-row", ix))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(2))
	st.W_Full()
	st.MinW(px(0))
	rowH := s.size.height()
	if item.Description != "" {
		// A description needs a second line of text; the plain size height
		// clips it against the label.
		rowH += s.size.fontSize() + 6
	}
	st.H(px(rowH))
	st.Px(def(s.size.padding()))
	st.Rounded(abs(s.size.radius()))
	if selected {
		st.BgColor(t.ListActiveBackground)
		st.SetBorderColor(t.ListActiveBorder)
		st.Border(abs(1))
	}
	labelColor := t.Foreground
	if selected {
		labelColor = t.ListHighlightForeground
	}
	if item.Disabled || s.disabled {
		labelColor = t.MutedForeground
	}

	if !item.Disabled && !s.disabled {
		st.CursorPointer()
		row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.ListHoverBackground) })
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			s.selectedID = item.ID
			if s.onSelect != nil {
				s.onSelect(item, w)
			}
			w.Refresh()
		})
	}

	if item.Icon != "" {
		row.Child(iconOf(w, icons.IconName(item.Icon), s.size.iconSize(), labelColor))
	}

	textCol := elements.NewDiv()
	tst := textCol.StyleRef()
	tst.FlexCol()
	tst.SetGap(def(0))
	tst.MinW(px(0))
	textCol.Child(labelText(item.Label, labelColor, s.size.fontSize()))
	if item.Description != "" {
		textCol.Child(labelText(item.Description, t.MutedForeground, s.size.fontSize()-2))
	}
	row.Child(textCol)
	return row
}
