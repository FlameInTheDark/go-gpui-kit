# Form / Field

Labeled form rows.

Source: `component/form.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#form--field--labeled-form-rows) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
form := component.NewForm(
	component.NewField("Name", e.name),
	component.NewField("Preview", component.NewLabel(preview)),
	component.NewField("", e.remember),
	component.NewField("", e.enabled),
	component.NewField("Delivery", e.delivery),
	component.NewField("Changes", component.NewLabel(fmt.Sprintf("%d", e.changes)).Muted()),
)
```

## Features and API

- `NewField(label string, control gpui.Element) *Field` — `Description(s)`, `Required()`, `Error(s)`, `Horizontal()`
- `NewForm(fields ...*Field) *Form` — `OnSubmit(func(w))`, `SubmitLabel(s)`
