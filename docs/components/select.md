# Select

Dropdown selection.

Source: `component/select.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#select--dropdown-selection) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Select", "A dropdown selection control.",
	component.NewSelect([]component.SelectOption{
		{Value: "one", Label: "First option"},
		{Value: "two", Label: "Second option"},
		{Value: "three", Label: "Third option"},
	}).Value("one").FillWidth())
```

## Features and API

- `type SelectOption struct { Value, Label, Icon string; Disabled bool }`
- `NewSelect(options []SelectOption) *Select`
- Setters: `Value(v)`, `Text() string`, `SetValue(v)`, `Placeholder`, `OnChange(func(value string, w))`, `Size`, `Width`, `Open(bool)`/`IsOpen()`

```go
city := component.NewSelect([]component.SelectOption{
        {Value: "berlin", Label: "Berlin"},
        {Value: "tokyo", Label: "Tokyo", Icon: "map-pin"},
        {Value: "offgrid", Label: "Off-grid", Disabled: true},
}).Placeholder("Choose a city").Width(230).
        OnChange(func(value string, w *gpui.Window) {
                chosen = value
                w.Refresh()
        })
```
