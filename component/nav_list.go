package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// NavItem is one entry of the NavList (the kit sidebar menu item).
type NavItem struct {
	// ID is the stable identity used for activation and callbacks.
	ID string
	// Label is the row caption.
	Label string
	// Icon is an optional lucide icon name rendered before the label.
	Icon string
	// Badge is an optional short counter rendered at the row end.
	Badge string
	// Disabled rows are grayed out and cannot be activated.
	Disabled bool
	// Children render indented below the item (one level per nesting).
	Children []NavItem
}

// NavList renders a vertical navigation menu (the kit sidebar menu): rows of
// icon + label with an active accent row and indented children.
type NavList struct {
	items     []NavItem
	activeID  string
	onChange  func(id string, w *gpui.Window)
	size      Size
	bordered  bool
	collapsed bool
	root      *elements.Div
}

// NewNavList creates a NavList from the given items.
func NewNavList(items []NavItem) *NavList { return &NavList{items: items, size: SizeMd} }

// ActiveID selects the item with the given id (fluent form of SetActive).
func (n *NavList) ActiveID(id string) *NavList { n.activeID = id; return n }

// Active returns the id of the active item.
func (n *NavList) Active() string { return n.activeID }

// SetActive activates the item with the given id.
func (n *NavList) SetActive(id string) { n.activeID = id }

// OnChange registers the handler fired after the active item changes.
func (n *NavList) OnChange(f func(id string, w *gpui.Window)) *NavList { n.onChange = f; return n }

// Size sets the row size step.
func (n *NavList) Size(s Size) *NavList { n.size = s; return n }

// Bordered draws a rounded border around the whole menu.
func (n *NavList) Bordered() *NavList { n.bordered = true; return n }

// Collapsed renders icon-only rows: labels, badges and nested children are
// hidden, the icon is centered in a full-width row and the caption moves to a
// tooltip. A collapsed [Sidebar] sets this automatically.
func (n *NavList) Collapsed(v bool) *NavList { n.collapsed = v; return n }

// SetCollapsed implements the optional content interface used by [Sidebar]:
// a collapsed sidebar switches its NavList content to icon-only rows.
func (n *NavList) SetCollapsed(v bool) { n.collapsed = v }

// ElementID implements gpui.Element.
func (n *NavList) ElementID() gpui.ElementId {
	if n.root == nil {
		return gpui.ElementId{}
	}
	return n.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (n *NavList) RequestLayout(w *gpui.Window) { n.root = mountRoot(n.build(w), w) }

// Prepaint implements gpui.Element.
func (n *NavList) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(n.root, w, bounds)
}

// Paint implements gpui.Element.
func (n *NavList) Paint(w *gpui.Window) { n.root.Paint(w) }

func (n *NavList) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("nav-list", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.SetGap(def(2))
	st.TextColor(th.SidebarForeground)
	if n.bordered {
		st.SetBorderColor(th.SidebarBorder)
		st.Border(abs(1))
		st.Rounded(abs(n.size.radius() + 2))
		st.P(def(4))
	}
	var rows []gpui.Element
	n.walk(n.items, 0, th, &rows)
	root.Children(rows...)
	return root
}

func (n *NavList) walk(items []NavItem, level int, th *theme.Theme, out *[]gpui.Element) {
	for _, item := range items {
		*out = append(*out, n.buildRow(item, level, th))
		if !n.collapsed && len(item.Children) > 0 {
			n.walk(item.Children, level+1, th, out)
		}
	}
}

func (n *NavList) buildRow(item NavItem, level int, th *theme.Theme) *elements.Div {
	active := item.ID != "" && item.ID == n.activeID
	row := elements.NewDiv()
	row.ID(idFor("nav-row", item.ID))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(8))
	st.H(px(n.size.height()))
	st.Rounded(abs(n.size.radius()))
	st.Px(def(8 + float32(level)*16))
	st.Pr(def(8))
	st.CursorPointer()
	st.TextColor(th.SidebarForeground)
	if n.collapsed {
		// The implementation collapsed menu item: a centered icon in a full-width row,
		// no label, badge or indent; the caption is shown as a tooltip.
		st.JustifyCenter()
		st.SetGap(def(0))
		st.Px(def(0))
		st.Pr(def(0))
		if item.Label != "" {
			row.Tooltip(item.Label)
		}
	}

	fg := th.SidebarForeground
	switch {
	case item.Disabled:
		fg = th.MutedForeground
		st.CursorNotAllowed()
	case active:
		st.BgColor(th.SidebarAccentBackground)
		fg = th.SidebarAccentForeground
	default:
		row.Hover(func(hs *style.StyleRefinement) {
			hs.BgColor(th.SidebarAccentBackground.Opacity(0.8))
			hs.TextColor(th.SidebarAccentForeground)
		})
	}
	st.TextColor(fg)

	if item.Icon != "" {
		row.Child(icons.Svg(icons.IconName(item.Icon), n.size.iconSize(), fg))
	} else if !n.collapsed {
		spacer := elements.NewDiv()
		spacer.StyleRef().W(px(n.size.iconSize()))
		row.Child(spacer)
	}
	if !n.collapsed {
		weight := 0
		if active {
			weight = 500
		}
		row.Child(navKitText(item.Label, fg, n.size.fontSize(), weight))
		if item.Badge != "" {
			space := elements.NewDiv()
			space.StyleRef().Flex1()
			row.Child(space)
			row.Child(tabsBadge(item.Badge, th, n.size))
		}
	}
	if !item.Disabled && item.ID != "" {
		id := item.ID
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			n.activeID = id
			if n.onChange != nil {
				n.onChange(id, w)
			}
			w.Refresh()
		})
	}
	return row
}
