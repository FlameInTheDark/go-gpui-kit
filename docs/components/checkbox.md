# Checkbox

Labeled checkbox.

Source: `component/checkbox.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#checkbox--labeled-checkbox) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
e.remember = component.NewCheckbox("Remember name").LabelRight().
	OnChange(func(_ bool, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewCheckbox(label string) *Checkbox`
- Setters: `Checked(bool)`, `IsChecked()`, `SetChecked(bool)`, `Selected()/SetSelected()` (Selectable), `OnChange(func(checked bool, w))`, `Size`, `LabelRight()`, `IndicatorSize(v)`
