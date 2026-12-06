# Radio / RadioGroup

Exclusive choice.

Source: `component/radio.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#radio--radiogroup--exclusive-choice) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
e.delivery = component.NewRadioGroup(
	component.NewRadio("Immediately"),
	component.NewRadio("Daily summary"),
).Vertical()
```

## Features and API

- `NewRadio(label string) *Radio` — `Checked`, `IsChecked`, `SetChecked`, `Selected()/SetSelected()`, `OnChange(func(checked bool, w))`, `Group(name)`, `Size`
- `NewRadioGroup(radios ...*Radio) *RadioGroup` — `Add(r)`, `Vertical()`, `OnChange(func(selected int, w))`, `SelectedIndex()`, `SetSelectedIndex(ix)`
