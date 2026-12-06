# Combobox

Editable input with options popup.

Source: `component/combobox.go` · [All components](../COMPONENTS.md)

## Usage

```go
city := component.NewCombobox([]component.SelectOption{
	{Value: "berlin", Label: "Berlin"},
	{Value: "tokyo", Label: "Tokyo"},
}).Placeholder("Search cities")
```
## Features and API

- `NewCombobox(options []SelectOption) *Combobox`
- Setters: `Text()`, `SetText`, `Value(v)`, `OnChange(func(text string, w))`, `OnSelect(func(SelectOption, w))`, `Placeholder`, `Size`, `Width`, `Open(bool)`/`IsOpen()`
