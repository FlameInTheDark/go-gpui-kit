package component

import (
	"strconv"
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/motion"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Side selects the physical edge a Sidebar sits against (the kit Side).
type Side int

const (
	// SideLeft places the sidebar on the start (left) edge.
	SideLeft Side = iota
	// SideRight places the sidebar on the end (right) edge.
	SideRight
)

// SidebarCollapse selects how a collapsed Sidebar releases its width (the
// SidebarCollapsible mode).
type SidebarCollapse int

const (
	// SidebarCollapseIcon collapses the sidebar to a 48px icon rail. Its
	// content switches to icon-only rows and keeps the full height.
	SidebarCollapseIcon SidebarCollapse = iota
	// SidebarCollapseOffcanvas slides the whole sidebar out of the layout: the
	// wrapper shrinks to zero width, then the content unmounts.
	SidebarCollapseOffcanvas
	// SidebarCollapseNone ignores Collapsed and keeps the sidebar expanded.
	SidebarCollapseNone
)

const (
	sidebarDefaultWidth   float32 = 255
	sidebarCollapsedWidth float32 = 48
	sidebarTransitionMS           = 200
	sidebarItemHeight     float32 = 28
	sidebarToggleSize     float32 = 24
	sidebarIconSize       float32 = 16
)

// Sidebar renders an application sidebar shell: a themed vertical column with
// an optional header and footer, a content-facing border and a scrollable
// content list.
//
// Content children are usually SidebarGroup values, optionally wrapping a
// SidebarMenu. A sidebar in icon-collapsed mode passes that state to every
// child that can adapt to it.
type Sidebar struct {
	id        string
	side      Side
	width     float32
	collapsed bool
	collapse  SidebarCollapse
	header    gpui.Element
	footer    gpui.Element
	children  []gpui.Element
	handle    *elements.ScrollHandle
	content   *elements.Div
	widthAnim *motion.Animated[float32]
	root      *elements.Div
}

// NewSidebar creates a Sidebar. Optional content elements (usually
// SidebarGroup values) are appended in order, so NewSidebar(group) is the same
// as NewSidebar().Child(group).
func NewSidebar(content ...gpui.Element) *Sidebar {
	return &Sidebar{
		id:       "sidebar",
		side:     SideLeft,
		width:    sidebarDefaultWidth,
		collapse: SidebarCollapseIcon,
		children: append([]gpui.Element(nil), content...),
		handle:   elements.NewScrollHandle(),
	}
}

// ID sets the stable element identity used for the sidebar and its children.
func (s *Sidebar) ID(id string) *Sidebar {
	if id != "" {
		s.id = id
	}
	return s
}

// Side places the sidebar on the left or right edge. The border switches to
// the content-facing edge.
func (s *Sidebar) Side(side Side) *Sidebar { s.side = side; return s }

// Header sets an element rendered at the top of the sidebar.
func (s *Sidebar) Header(e gpui.Element) *Sidebar { s.header = e; return s }

// Footer sets an element rendered at the bottom of the sidebar.
func (s *Sidebar) Footer(e gpui.Element) *Sidebar { s.footer = e; return s }

// Width sets the expanded sidebar width in logical pixels (default 255).
func (s *Sidebar) Width(v float32) *Sidebar {
	if v > 0 {
		s.width = v
	}
	return s
}

// Collapsed sets the collapsed state (see [SidebarCollapse]).
func (s *Sidebar) Collapsed(v bool) *Sidebar { s.collapsed = v; return s }

// IsCollapsed reports whether the sidebar is currently asking to collapse.
func (s *Sidebar) IsCollapsed() bool { return s.collapsed }

// Collapsible selects the collapsed behaviour (default [SidebarCollapseIcon]).
func (s *Sidebar) Collapsible(m SidebarCollapse) *Sidebar { s.collapse = m; return s }

// Scrollable is kept for compatibility. An application sidebar always scrolls
// its content vertically.
func (s *Sidebar) Scrollable() *Sidebar { return s }

// Child appends one content element.
func (s *Sidebar) Child(e gpui.Element) *Sidebar {
	if e != nil {
		s.children = append(s.children, e)
	}
	return s
}

// Children appends content elements.
func (s *Sidebar) Children(es ...gpui.Element) *Sidebar {
	for _, e := range es {
		s.Child(e)
	}
	return s
}

// ElementID implements gpui.Element.
func (s *Sidebar) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Sidebar) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Sidebar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Sidebar) Paint(w *gpui.Window) {
	s.root.Paint(w)
	s.paintScrollbar(w)
}

// sidebarAdaptive is implemented by sidebar content that adapts to icon
// collapse.
type sidebarAdaptive interface {
	SetCollapsed(bool)
}

// sidebarAddressable lets a parent give a child a unique element identity.
type sidebarAddressable interface {
	setSidebarID(string)
}

// sidebarSideAware lets content mirror the sidebar edge (for logical borders
// and caret direction).
type sidebarSideAware interface {
	setSidebarSide(Side)
}

func applySidebarChild(e gpui.Element, collapsed bool, side Side, id string) {
	if e == nil {
		return
	}
	if a, ok := e.(sidebarAddressable); ok {
		a.setSidebarID(id)
	}
	if a, ok := e.(sidebarSideAware); ok {
		a.setSidebarSide(side)
	}
	if c, ok := e.(sidebarAdaptive); ok {
		c.SetCollapsed(collapsed)
	}
}

func (s *Sidebar) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	if s.width <= 0 {
		s.width = sidebarDefaultWidth
	}
	collapsed := s.collapsed && s.collapse != SidebarCollapseNone
	iconCollapsed := collapsed && s.collapse == SidebarCollapseIcon
	offcanvasCollapsed := collapsed && s.collapse == SidebarCollapseOffcanvas

	shell := elements.NewDiv()
	shell.ID(gpui.NameElementId(s.id))
	st := shell.StyleRef()
	st.FlexCol()
	st.H_Full()
	st.Relative()
	st.OverflowHidden()
	st.SetFlexShrink0()
	st.BgColor(th.SidebarBackground)
	st.TextColor(th.SidebarForeground)
	st.SetBorderColor(th.SidebarBorder)
	if s.side == SideRight {
		st.BorderL(abs(1))
	} else {
		st.BorderR(abs(1))
	}
	if iconCollapsed {
		st.W(px(sidebarCollapsedWidth))
		st.Gap_2()
	} else {
		st.W(px(s.width))
	}

	if s.header != nil {
		if a, ok := s.header.(sidebarAddressable); ok {
			a.setSidebarID(s.id + "-header")
		}
		head := elements.NewDiv()
		head.ID(gpui.NameElementId(s.id + "-header-row"))
		hst := head.StyleRef()
		hst.Flex()
		hst.ItemsCenter()
		hst.Pt_3()
		hst.Px_3()
		hst.Gap_2()
		if iconCollapsed {
			hst.Pt_2()
			hst.Px_2()
		}
		head.Child(s.header)
		shell.Child(head)
	}

	s.content = elements.NewDiv()
	s.content.ID(gpui.NameElementId(s.id + "-content"))
	cst := s.content.StyleRef()
	cst.FlexCol()
	cst.Flex1()
	cst.MinH(px(0))
	cst.OverflowYScroll()
	cst.OverflowXHidden()
	cst.SetScrollbarWidth(abs(defaultScrollbarWidth))
	s.content.TrackScroll(s.handle)

	inner := elements.NewDiv()
	inner.ID(gpui.NameElementId(s.id + "-inner"))
	ist := inner.StyleRef()
	ist.FlexCol()
	ist.W_Full()
	ist.Px_3()
	if iconCollapsed {
		ist.P_2()
	}
	for i, child := range s.children {
		applySidebarChild(child, iconCollapsed, s.side, s.id+"-"+strconv.Itoa(i))
		row := elements.NewDiv()
		row.ID(gpui.NameElementId(s.id + "-item-" + strconv.Itoa(i)))
		rst := row.StyleRef()
		rst.W_Full()
		if i == 0 {
			rst.Pt_3()
		}
		if i == len(s.children)-1 {
			rst.Pb_3()
		}
		row.Child(child)
		inner.Child(row)
	}
	s.content.Child(inner)
	shell.Child(s.content)

	if s.footer != nil {
		if a, ok := s.footer.(sidebarAddressable); ok {
			a.setSidebarID(s.id + "-footer")
		}
		foot := elements.NewDiv()
		foot.ID(gpui.NameElementId(s.id + "-footer-row"))
		fst := foot.StyleRef()
		fst.Flex()
		fst.ItemsCenter()
		fst.Pb_3()
		fst.Px_3()
		fst.Gap_2()
		if iconCollapsed {
			fst.Pt_2()
			fst.Px_2()
		}
		foot.Child(s.footer)
		shell.Child(foot)
	}

	if s.collapse == SidebarCollapseNone {
		return shell
	}

	target := s.width
	switch s.collapse {
	case SidebarCollapseIcon:
		if iconCollapsed {
			target = sidebarCollapsedWidth
		}
	case SidebarCollapseOffcanvas:
		if collapsed {
			target = 0
		}
	}

	width, active := s.animateWidth(target, w)
	renderChild := !(offcanvasCollapsed && !active)

	alignEnd := s.side == SideRight
	if s.collapse == SidebarCollapseOffcanvas {
		alignEnd = s.side == SideLeft
	}

	wrapper := elements.NewDiv()
	wrapper.ID(gpui.NameElementId(s.id + "-anim"))
	wst := wrapper.StyleRef()
	wst.Flex()
	wst.H_Full()
	wst.OverflowHidden()
	wst.SetFlexShrink0()
	wst.W(px(width))
	if alignEnd {
		wst.JustifyEnd()
	}
	if renderChild {
		wrapper.Child(shell)
	}
	return wrapper
}

// animateWidth steps the wrapper width toward target and schedules frames while
// the transition runs. A sidebar starts at its current target so the first
// frame never animates in from an unrelated width.
func (s *Sidebar) animateWidth(target float32, w *gpui.Window) (float32, bool) {
	now := time.UnixMilli(w.NowMilliseconds())
	move := motion.New(sidebarTransitionMS * time.Millisecond).WithEasing(elements.EaseInOutCubic())
	if s.widthAnim == nil {
		s.widthAnim = motion.NewAnimated(target, move,
			func(from, to, progress float32) float32 { return from + (to-from)*progress },
			func(a, b float32) bool { return a == b })
		s.widthAnim.JumpTo(target)
	}
	s.widthAnim.Set(target, move, now)
	sample := s.widthAnim.Sample(now)
	if sample.IsActive {
		scheduleAnimationFrame(w)
	}
	return sample.Value, sample.IsActive
}

// paintScrollbar paints a thin overlay thumb while the content overflows.
func (s *Sidebar) paintScrollbar(w *gpui.Window) {
	if s.handle == nil || s.content == nil || s.handle.MaxTop().AsF32() <= 0 {
		return
	}
	b := w.ElementBounds(s.content)
	h := b.Size.Height.AsF32()
	if h <= 0 {
		return
	}
	th := themed(w)
	width := geometry.Px(defaultScrollbarWidth)
	contentH := s.handle.ContentSize().Height.AsF32()
	thumbH := h * (h / maxF32(contentH, h))
	if thumbH > h {
		thumbH = h
	}
	travel := h - thumbH
	progress := s.handle.Top().AsF32() / s.handle.MaxTop().AsF32()
	x := b.Origin.X.Add(b.Size.Width.Sub(width))
	if s.side == SideRight {
		x = b.Origin.X
	}
	track := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{X: x, Y: b.Origin.Y},
		Size:   geometry.Size[geometry.Pixels]{Width: width, Height: b.Size.Height},
	}
	w.PaintQuad(scrollbarQuadStyle(th.ScrollbarBackground.Opacity(0.5)), track)
	thumb := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.Point[geometry.Pixels]{
			X: x,
			Y: b.Origin.Y.Add(geometry.Px(clampF32(progress, 0, 1) * travel)),
		},
		Size: geometry.Size[geometry.Pixels]{Width: width, Height: geometry.Px(thumbH)},
	}
	w.PaintQuad(scrollbarQuadStyle(th.ScrollbarThumbBackground.Opacity(0.6)), thumb)
}

// SidebarHeader is the header block of a Sidebar (the SidebarHeader). It is a
// full-width row with header padding and a hover/selected accent state.
type SidebarHeader struct {
	id       string
	children []gpui.Element
	selected bool
	root     *elements.Div
}

// NewSidebarHeader creates an empty Sidebar header.
func NewSidebarHeader() *SidebarHeader { return &SidebarHeader{id: "sidebar-header"} }

// Child appends a header child.
func (h *SidebarHeader) Child(e gpui.Element) *SidebarHeader {
	if e != nil {
		h.children = append(h.children, e)
	}
	return h
}

// Children appends header children.
func (h *SidebarHeader) Children(es ...gpui.Element) *SidebarHeader {
	for _, e := range es {
		h.Child(e)
	}
	return h
}

// Selected paints the header with the accent background.
func (h *SidebarHeader) Selected(v bool) *SidebarHeader { h.selected = v; return h }

// SetCollapsed records the collapsed state. A sidebar header is rendered
// unchanged while the sidebar collapses; the flag is exposed for content that
// wants to adapt itself.
func (h *SidebarHeader) SetCollapsed(v bool) {}

// Collapsed records the collapsed state (builder form).
func (h *SidebarHeader) Collapsed(v bool) *SidebarHeader { return h }

func (h *SidebarHeader) setSidebarID(id string) {
	if id != "" {
		h.id = id
	}
}

// ElementID implements gpui.Element.
func (h *SidebarHeader) ElementID() gpui.ElementId {
	if h.root == nil {
		return gpui.ElementId{}
	}
	return h.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (h *SidebarHeader) RequestLayout(w *gpui.Window) { h.root = mountRoot(h.build(w), w) }

// Prepaint implements gpui.Element.
func (h *SidebarHeader) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(h.root, w, bounds)
}

// Paint implements gpui.Element.
func (h *SidebarHeader) Paint(w *gpui.Window) { h.root.Paint(w) }

func (h *SidebarHeader) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	d := elements.NewDiv()
	d.ID(gpui.NameElementId(h.id))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.Gap_2()
	st.P_2()
	st.W_Full()
	st.JustifyBetween()
	st.Rounded(abs(th.Radius))
	st.SetFlexShrink0()
	if h.selected {
		st.BgColor(th.SidebarAccentBackground)
		st.TextColor(th.SidebarAccentForeground)
	} else {
		d.Hover(func(hs *style.StyleRefinement) {
			hs.BgColor(th.SidebarAccentBackground)
			hs.TextColor(th.SidebarAccentForeground)
		})
	}
	d.Children(h.children...)
	return d
}

// SidebarFooter is the footer block of a Sidebar (the SidebarFooter). It is a
// full-width row with footer padding and a hover/selected accent state.
type SidebarFooter struct {
	id       string
	children []gpui.Element
	selected bool
	root     *elements.Div
}

// NewSidebarFooter creates an empty Sidebar footer.
func NewSidebarFooter() *SidebarFooter { return &SidebarFooter{id: "sidebar-footer"} }

// Child appends a footer child.
func (f *SidebarFooter) Child(e gpui.Element) *SidebarFooter {
	if e != nil {
		f.children = append(f.children, e)
	}
	return f
}

// Children appends footer children.
func (f *SidebarFooter) Children(es ...gpui.Element) *SidebarFooter {
	for _, e := range es {
		f.Child(e)
	}
	return f
}

// Selected paints the footer with the accent background.
func (f *SidebarFooter) Selected(v bool) *SidebarFooter { f.selected = v; return f }

// SetCollapsed records the collapsed state. A sidebar footer is rendered
// unchanged while the sidebar collapses.
func (f *SidebarFooter) SetCollapsed(v bool) {}

// Collapsed records the collapsed state (builder form).
func (f *SidebarFooter) Collapsed(v bool) *SidebarFooter { return f }

func (f *SidebarFooter) setSidebarID(id string) {
	if id != "" {
		f.id = id
	}
}

// ElementID implements gpui.Element.
func (f *SidebarFooter) ElementID() gpui.ElementId {
	if f.root == nil {
		return gpui.ElementId{}
	}
	return f.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (f *SidebarFooter) RequestLayout(w *gpui.Window) { f.root = mountRoot(f.build(w), w) }

// Prepaint implements gpui.Element.
func (f *SidebarFooter) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(f.root, w, bounds)
}

// Paint implements gpui.Element.
func (f *SidebarFooter) Paint(w *gpui.Window) { f.root.Paint(w) }

func (f *SidebarFooter) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	outer := elements.NewDiv()
	outer.ID(gpui.NameElementId(f.id))
	ost := outer.StyleRef()
	ost.Flex()
	ost.ItemsCenter()
	ost.Gap_2()
	ost.P_2()
	ost.W_Full()
	ost.JustifyBetween()
	ost.Rounded(abs(th.Radius))
	if f.selected {
		ost.BgColor(th.SidebarAccentBackground)
		ost.TextColor(th.SidebarAccentForeground)
	} else {
		outer.Hover(func(hs *style.StyleRefinement) {
			hs.BgColor(th.SidebarAccentBackground)
			hs.TextColor(th.SidebarAccentForeground)
		})
	}

	base := elements.NewDiv()
	base.ID(gpui.NameElementId(f.id + "-base"))
	bst := base.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.Gap_2()
	bst.W_Full()
	base.Children(f.children...)
	outer.Child(base)
	return outer
}

// SidebarGroup is a labeled group of sidebar items (the SidebarGroup). The
// label and suffix are hidden while the sidebar is icon-collapsed, but the
// children stay visible.
type SidebarGroup struct {
	id        string
	label     string
	suffix    func(*gpui.Window) gpui.Element
	collapsed bool
	side      Side
	children  []gpui.Element
	root      *elements.Div
}

// NewSidebarGroup creates a sidebar group with the given label.
func NewSidebarGroup(label string) *SidebarGroup {
	return &SidebarGroup{id: "sidebar-group", label: label}
}

// Suffix sets the element shown at the end of the group's header, such as a
// button that adds an item. The label shortens to make room for it.
func (g *SidebarGroup) Suffix(f func(*gpui.Window) gpui.Element) *SidebarGroup {
	g.suffix = f
	return g
}

// Child appends a group child.
func (g *SidebarGroup) Child(e gpui.Element) *SidebarGroup {
	if e != nil {
		g.children = append(g.children, e)
	}
	return g
}

// Children appends group children.
func (g *SidebarGroup) Children(es ...gpui.Element) *SidebarGroup {
	for _, e := range es {
		g.Child(e)
	}
	return g
}

// SetCollapsed switches the group between its full and icon-only rendering.
func (g *SidebarGroup) SetCollapsed(v bool) { g.collapsed = v }

// Collapsed switches the group between its full and icon-only rendering
// (builder form).
func (g *SidebarGroup) Collapsed(v bool) *SidebarGroup { g.collapsed = v; return g }

func (g *SidebarGroup) setSidebarID(id string) {
	if id != "" {
		g.id = id
	}
}

func (g *SidebarGroup) setSidebarSide(side Side) { g.side = side }

// ElementID implements gpui.Element.
func (g *SidebarGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *SidebarGroup) RequestLayout(w *gpui.Window) { g.root = mountRoot(g.build(w), w) }

// Prepaint implements gpui.Element.
func (g *SidebarGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *SidebarGroup) Paint(w *gpui.Window) { g.root.Paint(w) }

func (g *SidebarGroup) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(gpui.NameElementId(g.id))
	root.A11y(gpui.AccessibilityContainer, g.label)
	rst := root.StyleRef()
	rst.FlexCol()
	rst.Relative()
	rst.W_Full()

	if !g.collapsed {
		header := elements.NewDiv()
		header.ID(gpui.NameElementId(g.id + "-label"))
		hst := header.StyleRef()
		hst.Flex()
		hst.SetFlexShrink0()
		hst.Px_2()
		hst.Rounded(abs(th.Radius))
		hst.TextXs()
		hst.TextColor(th.SidebarForeground.Opacity(0.7))
		hst.H_8()
		if g.suffix != nil {
			hst.Gap_2()
			hst.JustifyBetween()
			label := elements.NewDiv()
			label.ID(gpui.NameElementId(g.id + "-label-text"))
			lst := label.StyleRef()
			lst.Flex1()
			lst.MinW_0()
			lst.OverflowHidden()
			lst.WhitespaceNowrap()
			lst.TextEllipsis()
			label.Child(elements.NewText(g.label))
			header.Child(label)

			suffix := elements.NewDiv()
			suffix.ID(gpui.NameElementId(g.id + "-suffix"))
			sst := suffix.StyleRef()
			sst.Flex()
			sst.SetFlexShrink0()
			sst.ItemsCenter()
			suffix.Child(g.suffix(w))
			header.Child(suffix)
		} else {
			header.Child(elements.NewText(g.label))
		}
		root.Child(header)
	}

	children := elements.NewDiv()
	children.ID(gpui.NameElementId(g.id + "-children"))
	cst := children.StyleRef()
	cst.FlexCol()
	cst.Gap_2()
	for i, child := range g.children {
		applySidebarChild(child, g.collapsed, g.side, g.id+"-"+strconv.Itoa(i))
		children.Child(child)
	}
	root.Child(children)
	return root
}

// SidebarMenu is a vertical menu for a Sidebar (the SidebarMenu). Rows have an
// 8px gap; nested submenus open and close independently. The menu owns one
// keyboard focus handle: clicking a row remembers it, and the arrow keys,
// Home/End, Enter and Space navigate and activate rows like the upstream menu.
type SidebarMenu struct {
	id        string
	collapsed bool
	side      Side
	items     []*SidebarMenuItem
	focus     gpui.FocusHandle
	focused   string
	root      *elements.Div
}

// NewSidebarMenu creates an empty SidebarMenu.
func NewSidebarMenu() *SidebarMenu {
	return &SidebarMenu{id: "sidebar-menu", focus: gpui.NewFocusHandle()}
}

// Child appends one menu item.
func (m *SidebarMenu) Child(item *SidebarMenuItem) *SidebarMenu {
	if item != nil {
		m.items = append(m.items, item)
	}
	return m
}

// Children appends menu items.
func (m *SidebarMenu) Children(items ...*SidebarMenuItem) *SidebarMenu {
	for _, item := range items {
		m.Child(item)
	}
	return m
}

// SetCollapsed switches the menu between its full and icon-only rendering.
func (m *SidebarMenu) SetCollapsed(v bool) {
	m.collapsed = v
	for _, item := range m.items {
		item.SetCollapsed(v)
	}
}

// Collapsed switches the menu between its full and icon-only rendering
// (builder form).
func (m *SidebarMenu) Collapsed(v bool) *SidebarMenu { m.SetCollapsed(v); return m }

func (m *SidebarMenu) setSidebarID(id string) {
	if id != "" {
		m.id = id
	}
}

func (m *SidebarMenu) setSidebarSide(side Side) {
	m.side = side
	for _, item := range m.items {
		item.setSidebarSide(side)
	}
}

// ElementID implements gpui.Element.
func (m *SidebarMenu) ElementID() gpui.ElementId {
	if m.root == nil {
		return gpui.ElementId{}
	}
	return m.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (m *SidebarMenu) RequestLayout(w *gpui.Window) { m.root = mountRoot(m.build(w), w) }

// Prepaint implements gpui.Element.
func (m *SidebarMenu) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(m.root, w, bounds)
}

// Paint implements gpui.Element.
func (m *SidebarMenu) Paint(w *gpui.Window) { m.root.Paint(w) }

func (m *SidebarMenu) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(gpui.NameElementId(m.id))
	st := root.StyleRef()
	st.FlexCol()
	st.Gap_2()
	st.W_Full()
	root.A11y(gpui.AccessibilityMenu, "")
	rows := m.navRows()
	current := m.currentRow(rows)
	if current >= 0 {
		root.TrackFocus(m.focus)
		ring := w.IsFocusVisible(m.focus)
		for i, item := range m.items {
			item.prepare(m, m.id+"-"+strconv.Itoa(i), m.collapsed, m.side, rows[current].id, ring)
			root.Child(item)
		}
		root.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
			m.navigate(ev, w)
		})
		return root
	}
	// No enabled row: build the rows without focus so the menu is inert.
	for i, item := range m.items {
		item.prepare(m, m.id+"-"+strconv.Itoa(i), m.collapsed, m.side, "", false)
		root.Child(item)
	}
	return root
}

// navRow is one visible, flattened menu row used for keyboard navigation.
type navRow struct {
	item     *SidebarMenuItem
	id       string
	parent   int
	hasSub   bool
	expanded bool
	disabled bool
	active   bool
}

// navRows flattens the menu in paint order, descending into open submenus.
func (m *SidebarMenu) navRows() []navRow {
	rows := make([]navRow, 0, len(m.items))
	var walk func(items []*SidebarMenuItem, parent int)
	walk = func(items []*SidebarMenuItem, parent int) {
		for _, item := range items {
			expanded := item.open && len(item.children) > 0 && !item.collapsed
			index := len(rows)
			rows = append(rows, navRow{
				item:     item,
				id:       item.id,
				parent:   parent,
				hasSub:   len(item.children) > 0,
				expanded: expanded,
				disabled: item.disabled,
				active:   item.active,
			})
			if expanded {
				walk(item.children, index)
			}
		}
	}
	walk(m.items, -1)
	return rows
}

// currentRow resolves the remembered row, then the active row, then the first
// enabled row. It returns -1 when every row is disabled.
func (m *SidebarMenu) currentRow(rows []navRow) int {
	if len(rows) == 0 {
		return -1
	}
	if m.focused != "" {
		for i, row := range rows {
			if row.id == m.focused && !row.disabled {
				return i
			}
		}
	}
	for i, row := range rows {
		if row.active && !row.disabled {
			return i
		}
	}
	for i, row := range rows {
		if !row.disabled {
			return i
		}
	}
	return -1
}

// navigate handles one keyboard event for the focused menu.
func (m *SidebarMenu) navigate(ev platform.KeyDownEvent, w *gpui.Window) {
	k := ev.Keystroke
	if k.Modifiers.Control || k.Modifiers.Alt || k.Modifiers.Platform ||
		k.Modifiers.Function || w.DefaultPrevented() {
		return
	}
	rows := m.navRows()
	current := m.currentRow(rows)
	if current < 0 {
		return
	}
	row := rows[current]
	target := -1
	switch k.Key {
	case "up":
		for i := current - 1; i >= 0; i-- {
			if !rows[i].disabled {
				target = i
				break
			}
		}
	case "down":
		for i := current + 1; i < len(rows); i++ {
			if !rows[i].disabled {
				target = i
				break
			}
		}
	case "home":
		for i := 0; i < len(rows); i++ {
			if !rows[i].disabled {
				target = i
				break
			}
		}
	case "end":
		for i := len(rows) - 1; i >= 0; i-- {
			if !rows[i].disabled {
				target = i
				break
			}
		}
	case "right":
		if row.expanded {
			for i := current + 1; i < len(rows) && rows[i].parent == current; i++ {
				if !rows[i].disabled {
					target = i
					break
				}
			}
		} else if row.hasSub {
			row.item.open = true
			w.Refresh()
		}
	case "left":
		if row.expanded {
			row.item.open = false
			w.Refresh()
		} else if row.parent >= 0 {
			target = row.parent
		}
	case "enter", "space":
		w.PreventDefault()
		w.StopPropagation()
		if !ev.IsHeld {
			row.item.activate(gpui.ClickEvent{}, w)
		}
		return
	default:
		return
	}
	w.PreventDefault()
	w.StopPropagation()
	if target >= 0 {
		m.focused = rows[target].id
		w.Focus(m.focus)
		w.Refresh()
	}
}

// SidebarMenuItem is one row of a SidebarMenu (the SidebarMenuItem). An item
// with children renders a caret and toggles its submenu; while the sidebar is
// icon-collapsed it shows only its icon and a tooltip with the label.
type SidebarMenuItem struct {
	id                 string
	icon               string
	label              string
	accessibilityLabel string
	active             bool
	disabled           bool
	collapsed          bool
	side               Side
	open               bool
	clickToOpen        bool
	clickToToggle      bool
	children           []*SidebarMenuItem
	suffix             func(*gpui.Window) gpui.Element
	onClick            func(gpui.ClickEvent, *gpui.Window)
	menu               *SidebarMenu
	focusedNow         bool
	root               *elements.Div
}

// NewSidebarMenuItem creates a menu item with the given label.
func NewSidebarMenuItem(label string) *SidebarMenuItem {
	return &SidebarMenuItem{id: "sidebar-item", label: label, side: SideLeft}
}

// Icon sets the leading lucide icon by name.
func (it *SidebarMenuItem) Icon(name string) *SidebarMenuItem { it.icon = name; return it }

// Label returns the item's visible label text.
func (it *SidebarMenuItem) Label() string { return it.label }

// IsActive reports whether the item is the current selection.
func (it *SidebarMenuItem) IsActive() bool { return it.active }

// AccessibilityLabel overrides the accessible name of the row. It defaults to
// the visible label.
func (it *SidebarMenuItem) AccessibilityLabel(label string) *SidebarMenuItem {
	it.accessibilityLabel = label
	return it
}

// Active marks the item as the current selection.
func (it *SidebarMenuItem) Active(v bool) *SidebarMenuItem { it.active = v; return it }

// SetActive marks the item as the current selection.
func (it *SidebarMenuItem) SetActive(v bool) { it.active = v }

// Disabled makes the item ignore clicks and draw with muted text.
func (it *SidebarMenuItem) Disabled(v bool) *SidebarMenuItem { it.disabled = v; return it }

// SetDisabled makes the item ignore clicks and draw with muted text.
func (it *SidebarMenuItem) SetDisabled(v bool) { it.disabled = v }

// OnClick registers the item click handler.
func (it *SidebarMenuItem) OnClick(f func(gpui.ClickEvent, *gpui.Window)) *SidebarMenuItem {
	it.onClick = f
	return it
}

// DefaultOpen sets the initial open state of a submenu.
func (it *SidebarMenuItem) DefaultOpen(v bool) *SidebarMenuItem {
	it.open = v
	return it
}

// Open pins the submenu open state (also used as the initial state).
func (it *SidebarMenuItem) Open(v bool) *SidebarMenuItem { it.open = v; return it }

// IsOpen reports whether the item's submenu is open.
func (it *SidebarMenuItem) IsOpen() bool { return it.open }

// ClickToOpen opens the submenu when the row itself is clicked (it stays open
// until the caret closes it).
func (it *SidebarMenuItem) ClickToOpen(v bool) *SidebarMenuItem { it.clickToOpen = v; return it }

// ClickToToggle toggles the submenu when the row itself is clicked. It has no
// effect when ClickToOpen is set.
func (it *SidebarMenuItem) ClickToToggle(v bool) *SidebarMenuItem {
	it.clickToToggle = v
	return it
}

// Child appends a submenu item.
func (it *SidebarMenuItem) Child(c *SidebarMenuItem) *SidebarMenuItem {
	if c != nil {
		it.children = append(it.children, c)
	}
	return it
}

// Children appends submenu items.
func (it *SidebarMenuItem) Children(cs ...*SidebarMenuItem) *SidebarMenuItem {
	for _, c := range cs {
		it.Child(c)
	}
	return it
}

// Suffix sets the element shown at the end of the row, before the caret.
func (it *SidebarMenuItem) Suffix(f func(*gpui.Window) gpui.Element) *SidebarMenuItem {
	it.suffix = f
	return it
}

// SetCollapsed switches the item between its full and icon-only rendering.
func (it *SidebarMenuItem) SetCollapsed(v bool) {
	it.collapsed = v
	for _, c := range it.children {
		c.SetCollapsed(v)
	}
}

// Collapsed switches the item between its full and icon-only rendering
// (builder form).
func (it *SidebarMenuItem) Collapsed(v bool) *SidebarMenuItem { it.SetCollapsed(v); return it }

func (it *SidebarMenuItem) setSidebarID(id string) {
	if id != "" {
		it.id = id
	}
}

func (it *SidebarMenuItem) setSidebarSide(side Side) {
	it.side = side
	for _, c := range it.children {
		c.setSidebarSide(side)
	}
}

// prepare records the identity and layout state assigned by the parent before
// the row is built. current is the row that paints the keyboard focus ring.
func (it *SidebarMenuItem) prepare(menu *SidebarMenu, id string, collapsed bool, side Side, current string, ring bool) {
	it.menu = menu
	it.id = id
	it.collapsed = collapsed
	it.side = side
	it.focusedNow = ring && current == id
	for i, c := range it.children {
		c.prepare(menu, id+"-"+strconv.Itoa(i), false, side, current, ring)
	}
}

// activate runs the row's click action: submenu open/toggle first, then the
// user handler (the MenuRow.activate order). It refreshes whether or not a
// user handler exists so submenu changes paint.
func (it *SidebarMenuItem) activate(ev gpui.ClickEvent, w *gpui.Window) {
	if it.disabled {
		return
	}
	if len(it.children) > 0 {
		if it.clickToOpen {
			it.open = true
		} else if it.clickToToggle {
			it.open = !it.open
		}
	}
	if it.onClick != nil {
		it.onClick(ev, w)
	}
	w.Refresh()
}

// ElementID implements gpui.Element.
func (it *SidebarMenuItem) ElementID() gpui.ElementId {
	if it.root == nil {
		return gpui.ElementId{}
	}
	return it.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (it *SidebarMenuItem) RequestLayout(w *gpui.Window) { it.root = mountRoot(it.build(w), w) }

// Prepaint implements gpui.Element.
func (it *SidebarMenuItem) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(it.root, w, bounds)
}

// Paint implements gpui.Element.
func (it *SidebarMenuItem) Paint(w *gpui.Window) { it.root.Paint(w) }

func (it *SidebarMenuItem) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	if it.id == "" {
		it.id = "sidebar-item"
	}
	hasSubmenu := len(it.children) > 0
	expanded := it.open && hasSubmenu && !it.collapsed
	iconColor := th.SidebarForeground
	if it.disabled {
		iconColor = th.MutedForeground
	} else if it.active {
		iconColor = th.SidebarAccentForeground
	}

	outer := elements.NewDiv()
	outer.ID(gpui.NameElementId(it.id))
	ost := outer.StyleRef()
	ost.FlexCol()
	ost.W_Full()

	row := elements.NewDiv()
	row.ID(gpui.NameElementId(it.id + "-row"))
	accessibleLabel := it.label
	if it.accessibilityLabel != "" {
		accessibleLabel = it.accessibilityLabel
	}
	row.A11y(gpui.AccessibilityMenuItem, accessibleLabel)
	row.AccessibilityID(it.id + "-row")
	row.AriaSelected(it.active)
	if hasSubmenu && !it.collapsed {
		row.AriaExpanded(expanded)
	}
	if it.focusedNow {
		row.AriaActiveDescendant(it.id + "-row")
	}
	if it.disabled {
		row.AriaDisabled(true)
	}
	rst := row.StyleRef()
	rst.Flex()
	rst.W_Full()
	rst.ItemsCenter()
	rst.SetFlexShrink0()
	rst.OverflowXHidden()
	rst.GapX_2()
	rst.Rounded(abs(th.Radius))
	rst.TextSm()
	if it.focusedNow {
		rst.Shadow([]style.BoxShadow{
			style.NewBoxShadow(0, 0, th.Ring).WithSpreadRadius(2),
		})
	}
	if it.active {
		rst.FontWeight(font.WeightMedium)
		rst.BgColor(th.SidebarAccentBackground)
		rst.TextColor(th.SidebarAccentForeground)
	} else if !it.disabled && !it.active {
		row.Hover(func(hs *style.StyleRefinement) {
			hs.BgColor(th.SidebarAccentBackground.Opacity(0.8))
			hs.TextColor(th.SidebarAccentForeground)
		})
	}
	if it.disabled {
		rst.TextColor(th.MutedForeground)
	}
	if it.icon != "" {
		row.Child(icons.Svg(icons.IconName(it.icon), sidebarIconSize, iconColor))
	}
	if it.collapsed {
		rst.P_2()
		rst.JustifyCenter()
	} else {
		rst.Px_2()
		rst.H(px(sidebarItemHeight))
		content := elements.NewDiv()
		content.ID(gpui.NameElementId(it.id + "-content"))
		cst := content.StyleRef()
		cst.Flex()
		cst.Flex1()
		cst.GapX_2()
		cst.JustifyBetween()
		cst.OverflowXHidden()

		label := elements.NewDiv()
		label.ID(gpui.NameElementId(it.id + "-label"))
		lst := label.StyleRef()
		lst.Flex()
		lst.Flex1()
		lst.OverflowXHidden()
		label.Child(elements.NewText(it.label))
		content.Child(label)
		if it.suffix != nil {
			content.Child(it.suffix(w))
		}
		row.Child(content)

		if hasSubmenu {
			row.Child(it.caret(w, th, expanded))
		}
	}
	if it.collapsed && it.icon != "" {
		row.Tooltip(it.label)
	}
	if !it.disabled {
		row.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
			if it.menu != nil {
				it.menu.focused = it.id
				w.Focus(it.menu.focus)
			}
			it.activate(ev, w)
		})
	}
	outer.Child(row)

	if expanded {
		submenu := elements.NewDiv()
		submenu.ID(gpui.NameElementId(it.id + "-submenu"))
		submenu.A11y(gpui.AccessibilityContainer, "")
		sst := submenu.StyleRef()
		sst.FlexCol()
		sst.Gap_1()
		sst.BorderL(abs(1))
		sst.SetBorderColor(th.SidebarBorder)
		sst.Ml(px(14))
		sst.Pl(def(10))
		sst.Py(def(2))
		for _, c := range it.children {
			submenu.Child(c)
		}
		outer.Child(submenu)
	}
	return outer
}

// caret builds the submenu toggle: a ghost icon button that stops click
// propagation so it never activates the row itself.
func (it *SidebarMenuItem) caret(w *gpui.Window, th *theme.Theme, open bool) *elements.Div {
	d := elements.NewDiv()
	d.ID(gpui.NameElementId(it.id + "-caret"))
	d.A11y(gpui.AccessibilityButton, "Toggle "+it.label+" submenu")
	d.AriaExpanded(open)
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.SetSize(px(20), px(20))
	st.SetFlexShrink0()
	st.Rounded(abs(th.Radius))
	st.CursorPointer()
	d.Hover(func(hs *style.StyleRefinement) {
		hs.BgColor(th.SidebarAccentBackground)
	})
	iconName := icons.IconChevronRight
	if it.side == SideRight {
		iconName = icons.IconChevronLeft
	}
	if open {
		iconName = icons.IconChevronDown
	}
	icon := icons.Svg(iconName, sidebarIconSize, th.SidebarForeground)
	d.Child(icon)
	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		w.StopPropagation()
		it.open = !it.open
		w.Refresh()
	})
	return d
}

// SidebarToggleButton toggles a sidebar between expanded and collapsed. The
// icon points at the collapsing edge: open when collapsed, closed when
// expanded.
type SidebarToggleButton struct {
	collapsed   bool
	side        Side
	accessLabel string
	focus       gpui.FocusHandle
	onClick     func(gpui.ClickEvent, *gpui.Window)
	root        *elements.Div
}

// NewSidebarToggleButton creates a sidebar toggle button.
func NewSidebarToggleButton() *SidebarToggleButton {
	return &SidebarToggleButton{side: SideLeft, focus: gpui.NewFocusHandle()}
}

// Collapsed selects the icon that reflects the next action.
func (b *SidebarToggleButton) Collapsed(v bool) *SidebarToggleButton {
	b.collapsed = v
	return b
}

// Side selects the edge drawn in the icon.
func (b *SidebarToggleButton) Side(side Side) *SidebarToggleButton { b.side = side; return b }

// AccessibilityLabel sets the accessible name of the icon-only toggle.
func (b *SidebarToggleButton) AccessibilityLabel(label string) *SidebarToggleButton {
	b.accessLabel = label
	return b
}

// OnClick registers the click handler.
func (b *SidebarToggleButton) OnClick(f func(gpui.ClickEvent, *gpui.Window)) *SidebarToggleButton {
	b.onClick = f
	return b
}

// ElementID implements gpui.Element.
func (b *SidebarToggleButton) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *SidebarToggleButton) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *SidebarToggleButton) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *SidebarToggleButton) Paint(w *gpui.Window) { b.root.Paint(w) }

func (b *SidebarToggleButton) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	name := icons.IconPanelLeftClose
	if b.collapsed {
		name = icons.IconPanelLeftOpen
	}
	if b.side == SideRight {
		if b.collapsed {
			name = icons.IconPanelRightOpen
		} else {
			name = icons.IconPanelRightClose
		}
	}
	d := elements.NewDiv()
	d.ID(gpui.NameElementId("sidebar-toggle"))
	d.A11y(gpui.AccessibilityButton, b.accessLabel)
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.SetSize(px(sidebarToggleSize), px(sidebarToggleSize))
	st.Rounded(abs(th.Radius))
	st.CursorPointer()
	d.TrackFocus(b.focus)
	d.FocusStyle(func(f *style.StyleRefinement) {
		f.Shadow([]style.BoxShadow{
			style.NewBoxShadow(0, 0, th.Ring).WithSpreadRadius(2),
		})
	})
	d.Hover(func(hs *style.StyleRefinement) {
		hs.BgColor(th.SidebarAccentBackground)
		hs.TextColor(th.SidebarAccentForeground)
	})
	d.Child(icons.Svg(name, sidebarIconSize, th.SidebarForeground))
	d.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
		if b.onClick != nil {
			b.onClick(ev, w)
		}
	})
	return d
}
