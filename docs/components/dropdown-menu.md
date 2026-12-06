# DropdownMenu

A trigger plus an anchored PopupMenu: clicking the trigger toggles the menu below it, a press outside closes it, and Escape/activation dismiss through the PopupMenu (focus returns to whatever held it before opening). Create it once outside render; the menu instance is reused across opens.

Source: `component/dropdown_menu.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#dropdownmenu--trigger-with-popup-menu) · Example: `examples/menu`

## Usage

```go
menu := component.NewPopupMenu().
    Item(component.NewPopupMenuItem("Cut").OnSelect(func(w *gpui.Window) { /* cut */ })).
    Item(component.NewPopupMenuItem("Copy").OnSelect(func(w *gpui.Window) { /* copy */ }))

// Upstream-shaped shorthand for buttons:
fileButton := component.NewButton("File").DropdownMenu(menu)

// Or wrap any trigger element:
custom := component.NewDropdownMenu(myTrigger, menu).Anchor(style.AnchorCornerTopRight)
```

## Features and API

- `NewDropdownMenu(trigger, menu)` wraps any element; `(*Button).DropdownMenu(menu)` does the same for buttons. For a Button trigger the toggle is chained into the button's own click handler (the framework delivers clicks to the innermost clickable), preserving any `OnClick` handler registered before wrapping — register the button's handler first if both must run.
- `Anchor(corner)` sets the menu corner pinned to the trigger (default `AnchorCornerTopLeft`, below the trigger). The menu flips/clamps at the window edges (`SnapToWindow`).
- `Open(bool)` switches to controlled mode (`IsOpen()` reports the controlled value); internally the dropdown toggles itself.
- `OnOpenChange(func(open bool, w))` fires on every open/close transition with the new state.
- `Menu()` / `Trigger()` return the hosted parts.
- Opening captures the currently focused handle (also recorded as the menu's previous/trigger focus) and focuses the menu, so keyboard navigation works immediately and dismissal restores focus.
