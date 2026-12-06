# Empty

Empty state.

Source: `component/empty.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#empty--empty-state) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
empty := kit.NewEmpty("Nothing here").Description("Try adding an item")
```

## Features and API

- `NewEmpty(message string) *Empty` — `Icon(name)`, `Description(s)`, `Action(el)`, `Height(v)`
