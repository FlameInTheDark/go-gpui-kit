# InputGroup

Input with addons.

Source: `component/input_group.go` · [All components](../COMPONENTS.md)

## Usage

```go
url := component.NewInputGroup().
	Leading(component.NewLabel("https://")).
	Field(component.NewInput().Placeholder("example.com"))
```
## Features and API

- `NewInputGroup() *InputGroup` — `Leading(e)`, `Trailing(e)`, `Field(e)`
