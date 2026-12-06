# FocusTrap

Tab focus container.

Source: `component/focus_trap.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#focustrap--tab-focus-container) · Example: [`examples/focus_trap/main.go`](../../examples/focus_trap/main.go)

## Usage

```go
func main() {
	trap1 := component.NewFocusTrap(elements.NewDiv().FlexCol().Gap_3().
		Child(component.NewLabel("Focus Trap Area 1").SemiBold()).
		Child(buttons("Trap 1", 3)))
```

## Features and API

- `NewFocusTrap(content gpui.Element) *FocusTrap` — while active (default), Tab/Shift+Tab cycle focus inside the content and Escape fires `OnEscape` instead of bubbling
- Setters: `Active(bool)`, `OnEscape(func(w))`; `Focus() gpui.FocusHandle` returns the container handle
