# Sidebar

Sidebar container.

Source: `component/sidebar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#sidebar--sidebar-container) · Example: [`examples/sidebar/main.go`](../../examples/sidebar/main.go)

## Usage

```go
e.sidebar = component.NewSidebar(
	component.NewSidebarGroup("Application").Child(e.menu),
).ID("sidebar-example").Width(240)
```

## Features and API

- `NewSidebar(content ...gpui.Element) *Sidebar` — content children are usually `SidebarGroup` values.
- Setters: `ID(id)`, `Side(e)` (`SideLeft`/`SideRight`), `Header(e)`, `Footer(e)`, `Width(v)`, `Collapsed(bool)`, `IsCollapsed()`, `Collapsible(SidebarCollapseIcon|SidebarCollapseOffcanvas|SidebarCollapseNone)`
- The default width is 255px and the icon-collapsed rail is 48px; both include the 1px content-facing border. Width changes animate over 200ms. In offcanvas mode the wrapper shrinks to zero and the content unmounts when the transition finishes.
- `SidebarHeader` / `SidebarFooter` — full-width padded rows with an accent hover/selected state: `NewSidebarHeader()`, `NewSidebarFooter()`, `Child`, `Children`, `Selected(bool)`.
- `SidebarGroup` — a labeled group whose label and suffix hide in the icon rail: `NewSidebarGroup(label)`, `Child`, `Children`, `Suffix(func(*gpui.Window) gpui.Element)`, `Collapsed(bool)`.
- `SidebarMenu` — a vertical menu with an 8px gap between rows: `NewSidebarMenu()`, `Child(*SidebarMenuItem)`, `Children(...)`, `Collapsed(bool)`. A row records keyboard focus when clicked; Up/Down/Home/End move, Right opens or enters a submenu, Left closes or returns to the parent, and Enter/Space activate the focused row. The menu exposes menu/menu-item roles with selected, expanded and disabled state, and paints a focus ring for keyboard navigation.
- `SidebarMenuItem` — `NewSidebarMenuItem(label)`, `Icon(name)`, `AccessibilityLabel(label)`, `Active(bool)`, `Disabled(bool)`, `OnClick(func(ev, w))`, `DefaultOpen(bool)`, `Open(bool)`, `IsOpen()`, `ClickToOpen(bool)`, `ClickToToggle(bool)`, `Child`/`Children` (submenu), `Suffix(f)`. Keep menu and item instances across frames so submenu and focus state persist.
- `SidebarToggleButton` — `NewSidebarToggleButton()`, `Collapsed(bool)`, `Side(Side)`, `AccessibilityLabel(label)`, `OnClick(func(ev, w))`; the icon points at the collapsing edge.

```go
menu := component.NewSidebarMenu().Children(
        component.NewSidebarMenuItem("Dashboard").Icon("layout-dashboard").Active(true),
        component.NewSidebarMenuItem("Inbox").Icon("inbox"),
        component.NewSidebarMenuItem("Projects").Icon("folder").
                DefaultOpen(true).ClickToToggle(true).
                Children(
                        component.NewSidebarMenuItem("Design"),
                        component.NewSidebarMenuItem("Engineering"),
                ),
)

sb := component.NewSidebar().
        ID("sidebar").
        Width(240).
        Header(component.NewSidebarHeader().Child(component.NewLabel("Acme Inc"))).
        Footer(component.NewSidebarFooter().Child(component.NewLabel("Jason Lee"))).
        Child(component.NewSidebarGroup("Application").Child(menu)).
        Collapsible(component.SidebarCollapseIcon)
```
