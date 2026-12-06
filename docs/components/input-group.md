# InputGroup

Input with addons.

Source: `component/input_group.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#inputgroup--input-with-addons)

## Usage

```go
url := component.NewInputGroup().
	Leading(component.NewLabel("https://")).
	Field(component.NewInput().Placeholder("example.com"))
```
## Features and API

- `NewInputGroup() *InputGroup` — `Leading(e)`, `Trailing(e)`, `Field(e)`
