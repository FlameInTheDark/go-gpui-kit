package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ListEntry is one row of a List (the kit ListItem). It is named ListEntry
// because this package already defines ListItem for SearchableList.
//
// Entries are retained configuration objects: the List renders a fresh row
// tree from them on every frame, and clicking a row toggles the entry's
// selected flag in place (the Selected fluent setter seeds the initial
// state).
type ListEntry struct {
	label     string
	icon      icons.IconName
	secondary string
	sub       string
	disabled  bool
	selected  bool
	onClick   func(ev gpui.ClickEvent, w *gpui.Window)
}

// NewListEntry creates a selectable list row with the given label.
func NewListEntry(label string) *ListEntry { return &ListEntry{label: label} }

// Icon sets a leading lucide icon by registry name.
func (e *ListEntry) Icon(name icons.IconName) *ListEntry { e.icon = name; return e }

// SecondaryLabel sets the short caption rendered at the row end (count,
// shortcut, meta).
func (e *ListEntry) SecondaryLabel(s string) *ListEntry { e.secondary = s; return e }

// SubLabel sets the muted line rendered under the label.
func (e *ListEntry) SubLabel(s string) *ListEntry { e.sub = s; return e }

// Selected seeds the selected state of the row (rows toggle it on click).
func (e *ListEntry) Selected(v bool) *ListEntry { e.selected = v; return e }

// IsSelected reports the current selected state.
func (e *ListEntry) IsSelected() bool { return e.selected }

// Disabled marks the row as grayed out and inert.
func (e *ListEntry) Disabled() *ListEntry { e.disabled = true; return e }

// OnMouseClick registers the row click handler. Disabled rows never fire it.
func (e *ListEntry) OnMouseClick(f func(ev gpui.ClickEvent, w *gpui.Window)) *ListEntry {
	e.onClick = f
	return e
}

// List renders a vertical list of themed rows (the kit list/list_item):
// icon + label (+ sub label) with a secondary caption, hover highlight,
// striped even rows on demand and an accent fill for the selected row.
type List struct {
	entries  []*ListEntry
	size     Size
	bordered bool
	striped  bool
	onSelect func(ix int, e *ListEntry, w *gpui.Window)

	root *elements.Div
}

// NewList creates an empty List (rows are added with AddItems).
func NewList() *List { return &List{size: SizeMd} }

// AddItems appends rows to the list.
func (l *List) AddItems(items ...*ListEntry) *List {
	for _, it := range items {
		if it != nil {
			l.entries = append(l.entries, it)
		}
	}
	return l
}

// Size switches the row size step.
func (l *List) Size(s Size) *List { l.size = s; return l }

// Bordered draws a rounded border around the whole list.
func (l *List) Bordered() *List { l.bordered = true; return l }

// Striped paints the even rows with the ListEvenBackground token.
func (l *List) Striped() *List { l.striped = true; return l }

// OnSelect registers the handler fired with the row index and entry after
// any row click (before the entry's own OnMouseClick).
func (l *List) OnSelect(f func(ix int, e *ListEntry, w *gpui.Window)) *List {
	l.onSelect = f
	return l
}

// ElementID implements gpui.Element.
func (l *List) ElementID() gpui.ElementId {
	if l.root == nil {
		return gpui.ElementId{}
	}
	return l.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (l *List) RequestLayout(w *gpui.Window) { l.root = mountRoot(l.build(w), w) }

// Prepaint implements gpui.Element.
func (l *List) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(l.root, w, bounds)
}

// Paint implements gpui.Element.
func (l *List) Paint(w *gpui.Window) { l.root.Paint(w) }

func (l *List) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("list", nil))
	st := root.StyleRef()
	st.Flex()
	st.FlexCol()
	st.W_Full()
	st.SetGap(def(2))
	st.TextColor(t.Foreground)
	if l.bordered {
		st.SetBorderColor(t.Border)
		st.Border(abs(1))
		st.Rounded(abs(l.size.radius() + 2))
		st.P(def(4))
	}
	for i, e := range l.entries {
		root.Child(l.buildRow(i, e, t))
	}
	return root
}

func (l *List) buildRow(ix int, e *ListEntry, t *theme.Theme) *elements.Div {
	row := elements.NewDiv()
	row.ID(idFor("list-row", ix))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(8))
	st.H(px(l.size.height()))
	st.Px(def(l.size.padding()))
	st.Rounded(abs(l.size.radius()))
	st.W_Full()
	st.TextColor(t.Foreground)

	fg := t.Foreground
	switch {
	case e.disabled:
		fg = t.MutedForeground
		st.CursorNotAllowed()
		st.TextColor(fg)
	case e.selected:
		st.BgColor(t.ListActiveBackground)
		fg = t.ListHighlightForeground
		st.TextColor(fg)
	default:
		st.CursorPointer()
		if l.striped && ix%2 == 1 {
			st.BgColor(t.ListEvenBackground)
		}
		row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.ListHoverBackground) })
	}

	if e.icon != "" {
		row.Child(icons.Svg(e.icon, l.size.iconSize(), fg))
	} else {
		spacer := elements.NewDiv()
		spacer.StyleRef().W(px(l.size.iconSize()))
		row.Child(spacer)
	}

	if e.sub != "" {
		col := elements.NewDiv()
		col.StyleRef().Flex1().FlexCol()
		col.Child(navKitText(e.label, fg, l.size.fontSize(), 0))
		col.Child(labelText(e.sub, t.MutedForeground, l.size.fontSize()-2))
		row.Child(col)
	} else {
		label := navKitText(e.label, fg, l.size.fontSize(), 0)
		label.StyleRef().Flex1()
		row.Child(label)
	}

	if e.secondary != "" {
		row.Child(labelText(e.secondary, t.MutedForeground, l.size.fontSize()-1))
	}

	if !e.disabled {
		row.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
			e.selected = !e.selected
			if l.onSelect != nil {
				l.onSelect(ix, e, w)
			}
			if e.onClick != nil {
				e.onClick(ev, w)
			}
			w.Refresh()
		})
	}
	return row
}
