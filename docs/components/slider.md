# Slider

Value slider.

Source: `component/slider.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#slider--value-slider) · Example: [`examples/brush/main.go`](../../examples/brush/main.go)

## Usage

```go
e.size = component.NewSlider(1, 40).Value(5).Step(1).Width(180).ShowValue()
```

## Features and API

- `NewSlider(min, max float32) *Slider`
- Setters: `Value(v)`, `Number() float32`, `SetValue(v)`, `Step(v)`, `OnChange(func(v float32, w))`, `Width`, `Height`, `ShowValue()`
