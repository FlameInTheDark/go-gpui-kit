# HoverCard

Hover-revealed card.

Source: `component/hover_card.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#hovercard--hover-revealed-card)

## Usage

```go
component.NewHoverCard(
	component.NewLabel("Hover me"),
	component.NewLabel("Details that appear on hover"),
)
```
## Features and API

- `NewHoverCard(trigger, content gpui.Element) *HoverCard`
- Setters: `Placement(s)`, `Offset(v)`, `OpenDelayMS(ms)`, `HideDelayMS(ms)`, `Open(bool)`/`IsOpen()`/`SetOpen`, `OnOpenChange`
