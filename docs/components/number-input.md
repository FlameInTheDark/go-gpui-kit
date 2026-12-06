# NumberInput

Numeric input with steppers.

Source: `component/number_input.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#numberinput--numeric-input-with-steppers) · Example: [`component/input_test.go`](../../component/input_test.go)

## Usage

```go
n := kit.NewNumberInput().Value(5).Min(0).Max(10).Step(2)
```

## Features and API

- `NewNumberInput() *NumberInput`
- Setters: `Value(float64)`, `Number() float64`, `Min`, `Max`, `Step`, `Precision(int)`, `OnChange`, plus the shared Input setters (size/width/disabled).
