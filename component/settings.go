package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// SettingGroup is a titled section inside a SettingPage (the
// SettingGroup): a description line, a stack of Setting rows and an optional
// footer, rendered on a bordered surface.
type SettingGroup struct {
	title       string
	description string
	items       []gpui.Element
	footer      gpui.Element
}

// NewSettingGroup creates an empty titled settings section.
func NewSettingGroup(title string) *SettingGroup {
	return &SettingGroup{title: title}
}

// Description sets the muted line under the group title.
func (g *SettingGroup) Description(s string) *SettingGroup {
	g.description = s
	return g
}

// Item appends one Setting row.
func (g *SettingGroup) Item(e gpui.Element) *SettingGroup {
	if e != nil {
		g.items = append(g.items, e)
	}
	return g
}

// Items appends several Setting rows.
func (g *SettingGroup) Items(es ...gpui.Element) *SettingGroup {
	for _, e := range es {
		if e != nil {
			g.items = append(g.items, e)
		}
	}
	return g
}

// Footer sets a custom element below the rows.
func (g *SettingGroup) Footer(e gpui.Element) *SettingGroup {
	g.footer = e
	return g
}

// build renders the group surface.
func (g *SettingGroup) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("setting-group", g.title))
	st := d.StyleRef()
	st.FlexCol()
	st.SetGap(def(4))
	st.P(def(14))
	st.W_Full()
	st.Rounded(abs(t.RadiusLg))
	st.SetBorderColor(t.Border)
	st.Border(abs(1))
	if !t.GroupBoxBackground.IsTransparent() {
		st.BgColor(t.GroupBoxBackground)
	}

	head := elements.NewDiv()
	head.ID(idFor("setting-group-head", g.title))
	hst := head.StyleRef()
	hst.FlexCol()
	hst.SetGap(def(2))
	if g.title != "" {
		head.Child(navKitText(g.title, t.GroupBoxForeground, 13, 600))
	}
	if g.description != "" {
		head.Child(labelText(g.description, t.MutedForeground, 12))
	}
	d.Child(head)

	for _, it := range g.items {
		sep := elements.NewDiv()
		sep.StyleRef().W_Full()
		sep.StyleRef().H(px(1))
		sep.StyleRef().BgColor(t.Border)
		d.Child(sep)
		d.Child(it)
	}

	if g.footer != nil {
		d.Child(g.footer)
	}
	return d
}

// SettingPage is one navigable page of a Settings view.
type SettingPage struct {
	title       string
	description string
	icon        string
	groups      []*SettingGroup
}

// NewSettingPage creates an empty page with the given title.
func NewSettingPage(title string) *SettingPage {
	return &SettingPage{title: title}
}

// Title replaces the page title.
func (p *SettingPage) Title(s string) *SettingPage { p.title = s; return p }

// Description sets the muted line under the page heading.
func (p *SettingPage) Description(s string) *SettingPage {
	p.description = s
	return p
}

// Icon sets the lucide icon shown in the sidebar and heading.
func (p *SettingPage) Icon(name string) *SettingPage { p.icon = name; return p }

// Group appends a settings section.
func (p *SettingPage) Group(g *SettingGroup) *SettingPage {
	if g != nil {
		p.groups = append(p.groups, g)
	}
	return p
}

// Groups appends several settings sections.
func (p *SettingPage) Groups(gs ...*SettingGroup) *SettingPage {
	for _, g := range gs {
		if g != nil {
			p.groups = append(p.groups, g)
		}
	}
	return p
}

// Settings is a full settings shell (the kit Settings): a page list in a
// left sidebar and the selected page's groups in a scrollable content pane.
type Settings struct {
	pages        []*SettingPage
	selected     int
	sidebarWidth float32
	height       float32
	onSelect     func(index int, w *gpui.Window)

	root *elements.Div
}

// NewSettings creates a settings shell with the given pages.
func NewSettings(pages ...*SettingPage) *Settings {
	return &Settings{pages: pages, sidebarWidth: 220, height: 440}
}

// Page appends a page.
func (s *Settings) Page(p *SettingPage) *Settings {
	if p != nil {
		s.pages = append(s.pages, p)
	}
	return s
}

// Pages appends several pages.
func (s *Settings) Pages(ps ...*SettingPage) *Settings {
	for _, p := range ps {
		if p != nil {
			s.pages = append(s.pages, p)
		}
	}
	return s
}

// SidebarWidth sets the navigation column width (default 220).
func (s *Settings) SidebarWidth(v float32) *Settings {
	if v > 0 {
		s.sidebarWidth = v
	}
	return s
}

// Height sets the shell height in logical pixels (default 440).
func (s *Settings) Height(v float32) *Settings {
	if v > 0 {
		s.height = v
	}
	return s
}

// Selected sets the active page index.
func (s *Settings) Selected(i int) *Settings {
	s.selected = s.clampIndex(i)
	return s
}

// SelectedIndex reports the active page index.
func (s *Settings) SelectedIndex() int { return s.clampIndex(s.selected) }

// OnSelect registers the page-change handler.
func (s *Settings) OnSelect(f func(index int, w *gpui.Window)) *Settings {
	s.onSelect = f
	return s
}

// clampIndex keeps an index inside the page list.
func (s *Settings) clampIndex(i int) int {
	if len(s.pages) == 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= len(s.pages) {
		return len(s.pages) - 1
	}
	return i
}

// ElementID implements gpui.Element.
func (s *Settings) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Settings) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Settings) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Settings) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Settings) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("settings", nil))
	rst := root.StyleRef()
	rst.Flex()
	rst.W_Full()
	rst.H(px(s.height))
	rst.Rounded(abs(t.RadiusLg))
	rst.SetBorderColor(t.Border)
	rst.Border(abs(1))
	rst.OverflowHidden()
	if !t.Background.IsTransparent() {
		rst.BgColor(t.Background)
	}

	// Sidebar.
	side := elements.NewDiv()
	side.ID(idFor("settings-sidebar", nil))
	sst := side.StyleRef()
	sst.FlexCol()
	sst.SetGap(def(2))
	sst.W(px(s.sidebarWidth))
	sst.H_Full()
	sst.P(def(10))
	sst.SetBorderColor(t.Border)
	sst.BorderR(abs(1))
	if !t.SidebarBackground.IsTransparent() {
		sst.BgColor(t.SidebarBackground)
	} else {
		sst.BgColor(t.MutedBackground)
	}

	heading := elements.NewDiv()
	hd := heading.StyleRef()
	hd.Px(def(8))
	hd.Py(def(6))
	heading.Child(navKitText("Settings", t.Foreground, 13, 600))
	side.Child(heading)

	for i, p := range s.pages {
		idx := i
		active := idx == s.clampIndex(s.selected)
		row := elements.NewDiv()
		row.ID(idFor("settings-page", p.title))
		rst2 := row.StyleRef()
		rst2.Flex()
		rst2.ItemsCenter()
		rst2.SetGap(def(8))
		rst2.H(px(32))
		rst2.Px(def(8))
		rst2.Rounded(abs(t.RadiusSm))
		rst2.CursorPointer()
		fg := t.SidebarForeground
		if fg.IsTransparent() {
			fg = t.Foreground
		}
		if active {
			if !t.SidebarAccentBackground.IsTransparent() {
				rst2.BgColor(t.SidebarAccentBackground)
			} else {
				rst2.BgColor(t.Selection)
			}
			if !t.SidebarAccentForeground.IsTransparent() {
				fg = t.SidebarAccentForeground
			}
		} else {
			row.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
		}
		if p.icon != "" {
			row.Child(icons.Svg(p.icon, 15, fg))
		}
		title := labelText(p.title, fg, t.FontSizeSm)
		title.StyleRef().Flex1()
		title.StyleRef().Truncate()
		row.Child(title)
		row.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			if s.clampIndex(s.selected) == idx {
				return
			}
			s.selected = idx
			if s.onSelect != nil {
				s.onSelect(idx, win)
			}
			win.Refresh()
		})
		side.Child(row)
	}
	root.Child(side)

	// Content pane.
	pane := elements.NewDiv()
	pane.ID(idFor("settings-content", nil))
	pst := pane.StyleRef()
	pst.FlexCol()
	pst.Flex1()
	pst.MinW(px(0))
	pst.H_Full()
	pst.P(def(20))

	content := elements.NewDiv()
	content.ID(idFor("settings-scroll", nil))
	cst := content.StyleRef()
	cst.FlexCol()
	cst.SetGap(def(16))
	cst.Flex1()
	cst.MinH(px(0))
	cst.W_Full()
	cst.OverflowYScroll()
	pane.Child(content)

	if len(s.pages) == 0 {
		content.Child(labelText("No settings pages", t.MutedForeground, t.FontSizeSm))
		root.Child(pane)
		return root
	}

	page := s.pages[s.clampIndex(s.selected)]
	header := elements.NewDiv()
	header.ID(idFor("settings-heading", page.title))
	hst := header.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.SetGap(def(8))
	hst.H(px(26))
	if page.icon != "" {
		header.Child(icons.Svg(page.icon, 18, t.Foreground))
	}
	header.Child(labelText(page.title, t.Foreground, 16))
	content.Child(header)
	if page.description != "" {
		content.Child(labelText(page.description, t.MutedForeground, 12))
	}
	for _, g := range page.groups {
		content.Child(g.build(w))
	}
	root.Child(pane)
	return root
}
