# Scrollable

Scroll container.

Source: `component/scrollable.go` · [All components](../COMPONENTS.md) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return component.NewScrollable(column).Vertical()
```

## Features and API

- `NewScrollable(content gpui.Element) *Scrollable`
- Setters: `Height`, `Width`, `Vertical()`, `Horizontal()`, `Both()`, `ScrollbarWidth(w)`, `FollowBottom()`, `OnScroll(func(offset, w))`, `ScrollOffset()`, `Handle() *elements.ScrollHandle`
