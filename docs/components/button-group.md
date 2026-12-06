# ButtonGroup

Joined buttons.

Source: `component/button_group.go` · [All components](../COMPONENTS.md) · Example: [`component/button_test.go`](../../component/button_test.go)

## Usage

```go
labeledGroup := kit.NewButtonGroup(kit.NewButton("One"), kit.NewButton("Two"), kit.NewButton("Three"))
```

## Features and API

- `NewButtonGroup(buttons ...*Button) *ButtonGroup` — renders the buttons in a row with shared edge corners.
