# AppMenuBar

The application menu bar for Windows and Linux: a row of headings, each opening a PopupMenu. Clicking a heading toggles its menu, hovering another heading while a menu is open switches to it, and Left/Right inside an open menu move between menus. Create it once outside render.

Source: `component/app_menu_bar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#appmenubar--application-menu-bar) · Example: `examples/menu`

## Usage

```go
file := component.NewAppMenuFromItems("File",
    component.NewPopupMenuItem("New").Keystroke("ctrl+n").OnSelect(func(w *gpui.Window) { /* new */ }),
    component.NewPopupMenuItem("Quit").Danger().OnSelect(func(w *gpui.Window) { /* quit */ }),
)
bar := component.NewAppMenuBar(file)

// Or read the window's application menu (Window.SetAppMenu):
window.SetAppMenu([]gpui.Menu{gpui.NewMenu("File", gpui.MenuHandler("Quit", quit))})
bar := component.NewAppMenuBar()
```

## Features and API

- `AppMenu{Name, Menu}` entries via `NewAppMenu(name, menu)` or `NewAppMenuFromItems(name, items...)` (which builds the PopupMenu for you).
- `NewAppMenuBar(menus...)` — with no menus it reads `Window.AppMenu()` (installed via `Window.SetAppMenu`) and converts entries to PopupMenuItems; labels, keystrokes, disabled/separator flags, typed actions and handlers carry over, and menus with more than 20 items become scrollable. Cached popups rebuild automatically when the window menu changes.
- `Menus(...)` replaces the entries with explicit ones (taking precedence over the window menu); `Reload()` drops cached popups so they rebuild from the current source.
- `SelectedIndex()` reports the open menu (-1 when closed).
- `SyncToWindow(w)` installs the bar's menus as the window application menu, converting popup items back to `gpui.Menu` (icons, checks and submenus have no `gpui.Menu` equivalent and are dropped; activation is preserved).
- Behavior mirrors upstream: heading press toggles on mouse-down (so it never starts a window drag), hover switches while activated, Left/Right in an open menu move across menus (wrapping), Escape or an outside press closes and restores the focus captured when the bar was activated; menu actions dispatch from that captured action context.
