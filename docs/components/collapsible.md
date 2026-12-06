# Collapsible

Single toggleable section.

Source: `component/collapsible.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#collapsible--single-toggleable-section) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
c := kit.NewCollapsible("Details", body).
	OnToggle(func(open bool, w *gpui.Window) { states = append(states, open) })
```

## Features and API

- `NewCollapsible(header string, body gpui.Element) *Collapsible`
- Setters: `Open(bool)`, `IsOpen()`, `SetOpen(bool)`, `OnToggle(func(open bool, w))`, `Chevron()`
