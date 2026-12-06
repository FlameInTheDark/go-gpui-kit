# Stepper

Numeric stepper.

Source: `component/stepper.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#stepper--numeric-stepper)

## Usage

```go
component.NewStepper(1, 10).Value(3).
	OnChange(func(v int, w *gpui.Window) { /* value changed */ })
```
## Features and API

- `NewStepper(min, max int) *Stepper` — `Value(int)`, `Number()`, `SetValue`, `Step(int)`, `OnChange(func(v int, w))`, `Size`
