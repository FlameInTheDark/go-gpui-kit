# Badge

Small pill.

Source: `component/badge.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#badge--small-pill) · Example: [`component/button_test.go`](../../component/button_test.go)

## Usage

```go
badge := kit.NewBadge("New").Variant(kit.BadgeDanger).Icon("bell").
	OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `type BadgeVariant int` — `BadgePrimary`, `BadgeSecondary`, `BadgeDanger`, `BadgeSuccess`, `BadgeWarning`, `BadgeInfo`, `BadgeOutline`
- `NewBadge(label string) *Badge`
- Setters: `Variant`, `Size`, `Icon(name string)`, `OnClick(func(gpui.ClickEvent, w))`
