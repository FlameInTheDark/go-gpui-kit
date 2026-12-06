# Scrollable

Scroll container.

Source: `component/scrollable.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#scrollable--scroll-container) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return component.NewScrollable(column).Vertical()
```

## Features and API

- `NewScrollable(content gpui.Element) *Scrollable`
- Setters: `Height`, `Width`, `Vertical()`, `Horizontal()`, `Both()`, `ScrollbarWidth(w)`, `FollowBottom()`, `OnScroll(func(offset, w))`, `ScrollOffset()`, `Handle() *elements.ScrollHandle`
