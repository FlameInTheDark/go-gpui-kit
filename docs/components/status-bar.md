# StatusBar

Bottom strip.

Source: `component/status_bar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#statusbar--bottom-strip) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
status := component.NewStatusBar().
	Left(statusButton(icons.IconPanelLeft, "Toggle Left Dock", func(win *gpui.Window) {
```

## Features and API

- `NewStatusBar() *StatusBar` — `Left(e)`, `Right(e)`, `Item(e)`, `RightItem(e)`, `Height(v)`, `Background(c)`
