# PopupMenu

A floating menu surface with keyboard navigation: standard items, separators, labels, links, custom-element items and nested submenus. It is normally hosted by DropdownMenu, AppMenuBar or Popover, but can also be mounted directly while open.

Source: `component/popup_menu.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#popupmenu--popup-menu-surface) · Example: `examples/menu`

## Usage

```go
menu := component.NewPopupMenu().
    MenuWithIcon("Save", "save", SaveAction{}).          // typed action
    Item(component.NewPopupMenuItem("Rename").           // handler item
        Keystroke("F2").
        OnSelect(func(w *gpui.Window) { /* rename */ })).
    Separator().
    Item(component.NewPopupMenuItem("Delete").Danger(). // destructive
        OnSelect(func(w *gpui.Window) { /* delete */ }))

dropdown := component.NewButton("File").DropdownMenu(menu)
```

## Features and API

- **Items** (`PopupMenuItem`): `NewPopupMenuItem(label)`, `NewPopupMenuLink(label, href)` (opens through `Window.OpenURL`, shows the external-link affordance), `PopupMenuElementItem(el)`, `NewPopupMenuSubmenu(label, menu)`, `NewPopupMenuLabel(label)`, `PopupMenuSeparatorItem()`. Fluent setters: `Icon`, `Keystroke`, `Disabled(bool)`, `Checked(bool)`, `Checkable(bool)`, `Danger()`, `Action(any)` (typed action dispatched on activation), `OnClick(func(ev, w))`, `OnSelect(func(w))`, `AccessibilityLabel`, `Element`, `Submenu`.
- **Builders on the menu**: `Item`, `Items`, `Rebuild` (replace entries keeping identity), `Menu`, `MenuWithIcon`, `MenuWithIconAndDisabled`, `MenuWithCheck`, `MenuWithCheckAndDisabled`, `MenuWithDisabled`, `MenuWithEnable`, `Label`, `Link`, `LinkWithDisabled`, `LinkWithIcon`, `Separator` (no leading/doubled separators), `Submenu`, `SubmenuWithIcon`, `MenuElement`, `MenuElementWithDisabled`, `MenuElementWithIcon`, `MenuElementWithCheck`.
- **Activation order**: click handler first, then the typed action (dispatched after focusing the resolved action context), then the link target. Activating a submenu item focuses the submenu instead of dismissing.
- **Keyboard**: Up/Down move the highlight over clickable items only (wrapping), Right opens a submenu, Left returns to the parent menu, Enter activates, Escape dismisses the entire chain. Hovering highlights and shows submenus; submenu panels flip to the left when they would leave the window.
- **Checks**: `check_side` left (default) puts the check in the icon slot, replacing the icon; right shows a small check at the trailing edge. `MenuWithCheck` items stay checkable even while unchecked. When any item has a left icon/check, every row reserves the slot so labels stay aligned.
- **Sizing**: `MinW` (default 128), `MaxW` (default 500), `MaxH` (default half the window height capped at 450), `Scrollable(bool)` (vertical scroll past `MaxH`, selection scrolls into view), `Size(Size)` (Small rows are shorter).
- **Focus**: `ActionContext(handle)` (actions dispatch from it; submenus resolve the nearest parent's), `SetPreviousFocus(handle)` (restored on dismiss), `SetTriggerFocus(handle)`, `FocusHandle()`, `Focus(w)`. Dismissal restores focus unless the activation handler already moved it (e.g. opened a dialog).
- **State**: `Open(bool)` initial visibility, `IsOpen()`, `SetOpen(v)` silent show/hide, `OnDismiss(func(w))`, `SelectedIndex()`, `StyleRef()` refinement on the surface.
