# Sheet

Edge slide-over panel.

Source: `component/sheet.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#sheet--edge-slide-over-panel) · Example: [`examples/dialog_overlay/main.go`](../../examples/dialog_overlay/main.go)

## Usage

```go
e.sheet = component.NewSheet(component.NewLabel("Select this text, then drag the mouse out of the sheet over the paragraph behind it. The text behind must NOT get selected.")).
	Title("Selectable Sheet").
	Side("right").
	Width(360).
	Open(false).
	OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewSheet(content gpui.Element) *Sheet` — `Side("left"|"right"|…)`, `Width`, `Height`, `Title`, `Open`/`IsOpen`/`SetOpen`, `OnOpenChange`
