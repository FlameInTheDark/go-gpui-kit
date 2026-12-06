# ContextMenu

A right-click menu backed by PopupMenu: wrap content and a right-press (or long-press touch) opens a keyboard-navigable menu at the pointer. Dismissing (activation, Escape, outside press) restores the focus held before opening, wheel input over the menu never scrolls the content behind it, and an empty menu never opens — the press falls through to an enclosing trigger. Create it once outside render, like every stateful kit component.

Source: `component/context_menu.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#contextmenu--right-click-menu) · Example: `examples/context_menu` (mirrors upstream's `dialog_overlay` right-click area, plus per-row file menus)

## Usage

```go
area := elements.NewDiv().FlexCol().ItemsCenter().JustifyCenter() // dashed hover area
menu := component.NewContextMenu([]component.MenuItem{
    {Label: "Open", Icon: "folder-open", Keystroke: "ctrl+o", OnSelect: pick},
    {Label: "Delete", Icon: "trash", Danger: true, OnSelect: pick},
    {Separator: true},
    {Label: "Open Recent", Children: []component.MenuItem{
        {Label: "main.go", OnSelect: pick},
    }},
    {Label: "Word Wrap", ShowCheck: true, Checked: true, OnSelect: pick},
    {Label: "Documentation", Href: "https://gpui-kit.com"},
}).Content(area)
```

## Features and API

- `MenuItem` converts to a PopupMenuItem: `Children` becomes a submenu (hover + keyboard Right/Enter, Left returns), `Element` renders custom row content, `Href` becomes a link item opening through `Window.OpenURL`, `Action` dispatches a typed action on activation (an `OnSelect` handler, when set, runs instead), `ShowCheck`/`Checked` draw the right-side check (unchecked checkable rows reserve the slot), `Danger` uses danger colors, `Selected` pre-highlights the row on open, `Disabled` rows are muted and skipped by keyboard. Leading/doubled/trailing separators are dropped like the upstream builder.
- Triggers: right-press at the pointer (propagation stopped only when the menu is non-empty), long-press touch (`TouchPhaseStarted`, unless already claimed), and Shift+F10 while the pointer is over the trigger (opens at its bottom-start corner). Nested triggers resolve innermost-first; an empty inner menu falls through to the outer one.
- Keyboard: Up/Down move over clickable items (wrapping), Right opens submenus, Left returns, Enter activates, Escape dismisses the whole chain and restores the pre-open focus.
- Placement: anchored at the press position with an 8px snap-to-window margin; `Anchor(corner)` changes the pinned corner (default TopLeft), `Width(px)` sets the menu width (default 200).
- `Open(bool)` initial state, `IsOpen()`, `SetOpen(v)` silent show/hide, `OnOpenChange(func(open, w))`.
- `Popup()` returns the cached PopupMenu — configure `Scrollable`, `CheckSide`, `MaxW`/`MaxH`, `ActionContext`, etc. through it; the item set rebuilds only when the MenuItems change.
- `Content(e)` / `Children(es...)` set the wrapped trigger element(s).
