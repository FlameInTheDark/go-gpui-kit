# Switch

On/off switch.

Source: `component/switch.go` · [All components](../COMPONENTS.md) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
e.enabled = component.NewSwitch().Label("Enable notifications").
	OnChange(func(_ bool, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewSwitch() *Switch` — `Checked`, `IsChecked`, `SetChecked`, `Selected()/SetSelected()`, `OnChange(func(checked bool, w))`, `Label(text)`, `OnColor(c)`, `Size`
