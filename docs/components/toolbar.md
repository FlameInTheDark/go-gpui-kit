# Toolbar

Action strip.

Source: `component/toolbar.go` · [All components](../COMPONENTS.md) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
toolbar := kit.NewToolbar(
	elements.NewText("Save"),
	elements.NewText("hint"),
).BorderBottom()
```

## Features and API

- `NewToolbar(items ...gpui.Element) *Toolbar`
