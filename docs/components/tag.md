# Tag

Removable chip.

Source: `component/tag.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#tag--removable-chip) · Example: [`component/button_test.go`](../../component/button_test.go)

## Usage

```go
tag := kit.NewTag("v1.2.3").Icon("git-branch").OnRemove(func(w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewTag(label string) *Tag` — `Icon(name)`, `Variant(BadgeVariant)`, `Color(c)`, `Size`, `OnRemove(func(w))`
