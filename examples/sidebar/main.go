// Command sidebar demonstrates the three collapsed behaviours of the kit
// Sidebar: icon rail, offcanvas, and none. It mirrors the upstream sidebar
// example: an Acme Inc header, an Application group menu, a user footer and a
// main panel with the collapse-mode controls.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
)

type example struct {
	collapsed bool
	mode      component.SidebarCollapse
	active    string
	items     []*component.SidebarMenuItem
	menu      *component.SidebarMenu
	sidebar   *component.Sidebar
}

// navItem builds one menu row wired to switch the content view. The active
// row is highlighted and the main header follows the selection.
func (e *example) navItem(label, icon string) *component.SidebarMenuItem {
	item := component.NewSidebarMenuItem(label)
	if icon != "" {
		item.Icon(icon)
	}
	item.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		e.active = label
		for _, other := range e.items {
			other.SetActive(other.Label() == label)
		}
		w.Refresh()
	})
	e.items = append(e.items, item)
	return item
}

// sectionDescription is the content shown for the selected menu row.
func (e *example) sectionDescription() string {
	switch e.active {
	case "Inbox":
		return "Recent messages and notifications."
	case "Calendar":
		return "Upcoming events and schedules."
	case "Projects":
		return "Track the work in progress across teams."
	case "Design":
		return "Design project workspace."
	case "Engineering":
		return "Engineering project workspace."
	case "Marketing":
		return "Marketing project workspace."
	case "Settings":
		return "Manage workspace and account preferences."
	default:
		return "Overview of your workspace."
	}
}

// modeDescription explains the current collapse behaviour.
func (e *example) modeDescription() string {
	switch e.mode {
	case component.SidebarCollapseIcon:
		return "The sidebar collapses to icon width, matching shadcn's collapsible=\"icon\" behavior."
	case component.SidebarCollapseOffcanvas:
		return "The sidebar releases its layout width when collapsed and keeps hidden controls out of keyboard navigation, matching shadcn's collapsible=\"offcanvas\" behavior."
	default:
		return "The sidebar ignores the collapsed state and remains expanded, matching shadcn's collapsible=\"none\" behavior."
	}
}

func newExample() *example {
	e := &example{
		mode:   component.SidebarCollapseIcon,
		active: "Dashboard",
	}
	projects := e.navItem("Projects", icons.IconFolder).
		DefaultOpen(true).
		ClickToToggle(true).
		Children(
			e.navItem("Design", ""),
			e.navItem("Engineering", ""),
			e.navItem("Marketing", ""),
		)
	e.menu = component.NewSidebarMenu().Children(
		e.navItem("Dashboard", icons.IconLayoutDashboard).Active(true),
		e.navItem("Inbox", icons.IconInbox),
		e.navItem("Calendar", icons.IconCalendar),
		projects,
		e.navItem("Settings", icons.IconSettings),
	)
	e.sidebar = component.NewSidebar(
		component.NewSidebarGroup("Application").Child(e.menu),
	).ID("sidebar-example").Width(240)
	return e
}

// text is a one-line text block.
func text(s string) *elements.Div {
	d := elements.NewDiv()
	d.Child(elements.NewText(s))
	return d
}

func (e *example) render(w *gpui.Window) gpui.Element {
	t := theme.Active(w)
	iconCollapsed := e.collapsed && e.mode == component.SidebarCollapseIcon
	showToggle := e.mode != component.SidebarCollapseNone

	logo := elements.NewDiv()
	logo.ID(core.NameElementId("sidebar-logo"))
	lst := logo.StyleRef()
	lst.Flex()
	lst.ItemsCenter()
	lst.JustifyCenter()
	lst.SetSize(geometry.LengthFromPixels(geometry.Px(32)), geometry.LengthFromPixels(geometry.Px(32)))
	lst.SetFlexShrink0()
	lst.Rounded(geometry.PixelsLength(geometry.Px(t.Radius)))
	lst.BgColor(t.SidebarPrimaryBackground)
	lst.TextColor(t.SidebarPrimaryForeground)
	logoColor := t.SidebarPrimaryForeground
	if iconCollapsed {
		lst.SetSize(geometry.LengthFromPixels(geometry.Px(16)), geometry.LengthFromPixels(geometry.Px(16)))
		lst.BgColor(gc.TransparentBlack())
		lst.TextColor(t.Foreground)
		logoColor = t.Foreground
	}
	logo.Child(icons.Svg(icons.IconGalleryVerticalEnd, 16, logoColor))

	header := component.NewSidebarHeader().Child(logo)
	if !iconCollapsed {
		brand := elements.NewDiv()
		bst := brand.StyleRef()
		bst.FlexCol()
		bst.Flex1()
		bst.OverflowHidden()
		bst.MinW_0()
		inc := text("Acme Inc")
		inc.StyleRef().WhitespaceNowrap()
		enterprise := text("Enterprise")
		enterprise.StyleRef().TextXs()
		brand.Children(inc, enterprise)
		header.Child(brand)
	}

	footRow := elements.NewDiv()
	fst := footRow.StyleRef()
	fst.Flex()
	fst.ItemsCenter()
	fst.Gap_2()
	footRow.Child(icons.Svg(icons.IconCircleUser, 16, t.SidebarForeground))
	if !iconCollapsed {
		label := text("Jason Lee")
		label.StyleRef().WhitespaceNowrap()
		footRow.Child(label)
	}
	footer := component.NewSidebarFooter().Child(footRow)

	side := e.sidebar.
		Header(header).
		Footer(footer).
		Collapsed(e.collapsed).
		Collapsible(e.mode)

	modeButton := func(label string, mode component.SidebarCollapse) gpui.Element {
		return component.NewButton(label).
			Size(component.SizeSm).
			Selected(e.mode == mode).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.mode = mode
				w.Refresh()
			})
	}

	titleRow := elements.NewDiv()
	tst := titleRow.StyleRef()
	tst.Flex()
	tst.ItemsCenter()
	tst.Gap_3()
	if showToggle {
		titleRow.Child(component.NewSidebarToggleButton().
			Side(component.SideLeft).
			Collapsed(iconCollapsed).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.collapsed = !e.collapsed
				w.Refresh()
			}))
	}
	heading := elements.NewDiv()
	hst := heading.StyleRef()
	hst.FlexCol()
	hst.MinW_0()
	title := text(e.active)
	title.StyleRef().FontWeight(font.WeightBold)
	subtitle := text("Sidebar collapsible modes")
	subtitle.StyleRef().TextSm()
	subtitle.StyleRef().TextColor(t.MutedForeground)
	heading.Children(title, subtitle)
	titleRow.Child(heading)

	modeRow := elements.NewDiv()
	mst := modeRow.StyleRef()
	mst.Flex()
	mst.ItemsCenter()
	mst.Gap_2()
	modeLabel := text("Mode:")
	modeLabel.StyleRef().TextSm()
	modeRow.Children(
		modeLabel,
		modeButton("Icon", component.SidebarCollapseIcon),
		modeButton("Offcanvas", component.SidebarCollapseOffcanvas),
		modeButton("None", component.SidebarCollapseNone),
	)

	section := text(e.sectionDescription())
	section.StyleRef().FontWeight(font.WeightMedium)
	modeNote := text(e.modeDescription())
	modeNote.StyleRef().TextSm()
	modeNote.StyleRef().TextColor(t.MutedForeground)
	modeNote.StyleRef().WhitespaceNormal()

	descPanel := elements.NewDiv()
	dst := descPanel.StyleRef()
	dst.FlexCol()
	dst.Flex1()
	dst.Gap_2()
	dst.Rounded(geometry.PixelsLength(geometry.Px(t.Radius)))
	dst.Border_1()
	dst.SetBorderColor(t.Border)
	dst.P_5()
	dst.MinW_0()
	descPanel.Children(section, modeNote)

	main := elements.NewDiv()
	mainst := main.StyleRef()
	mainst.FlexCol()
	mainst.H_Full()
	mainst.Flex1()
	mainst.MinW_0()
	mainst.Gap_4()
	mainst.P_4()
	main.Children(titleRow, modeRow, descPanel)

	root := elements.NewDiv()
	root.StyleRef().Flex()
	root.StyleRef().Size_Full()
	root.StyleRef().BgColor(t.Background)
	root.Children(side, main)
	return root
}

func main() {
	e := newExample()
	demo.Run("Sidebar", 900, 620, e.render)
}
