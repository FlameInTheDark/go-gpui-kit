# Toolbar

Action strip.

Source: `component/toolbar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#toolbar--action-strip) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
toolbar := kit.NewToolbar(
	elements.NewText("Save"),
	elements.NewText("hint"),
).BorderBottom()
```

## Features and API

- `NewToolbar(items ...gpui.Element) *Toolbar`
