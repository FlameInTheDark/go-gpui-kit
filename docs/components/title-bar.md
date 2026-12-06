# TitleBar

Window title bar.

Source: `component/title_bar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#titlebar--window-title-bar) · Example: [`examples/window_title/main.go`](../../examples/window_title/main.go)

## Usage

```go
bar := component.NewTitleBar("App with Custom title bar").
	Left(component.NewLabel("App with Custom title bar")).
	Right(component.NewLabel("Right Item").Muted()).
	Draggable().
	BorderBottom()
```

## Features and API

- `NewTitleBar(title string) *TitleBar` — legacy centered-title form; create once outside the render function (drag state lives on the component). Pair with client-side decorations (`TitleBarWindowOptions()`)
- Content: `Left(e)` / `Right(e)` slots, or `Child(e)` / `Children(...)` for upstream-style arbitrary children (space-between layout; children replace the slots)
- Caption controls: minimize / maximize-or-restore / close at the end edge (34px cells, `window-*` icons), filtered by platform control support and hidden under server-side decorations. `OnClose(func(w))`, `OnMinimize(func(w))`, `OnMaximize(func(w))` replace the defaults
- Dragging (on by default; `Draggable()` kept for explicitness): press arms unless a control took the press, first move starts the native window drag, double-click toggles maximize, right-click shows the window menu on client-decorated windows
- `Height(v)` (default `TitleBarHeight` = 34), `BorderBottom()` (always painted), `StyleRef()` refinement applied after the defaults
- Helpers: `TitleBarOptions()`, `TitleBarWindowOptions()`
