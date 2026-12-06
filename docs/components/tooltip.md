# Tooltip

Hover tooltip.

Source: `component/tooltip_component.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#tooltip--hover-tooltip) · Example: [`examples/link_tooltip/main.go`](../../examples/link_tooltip/main.go)

## Usage

```go
func link(label, url string) gpui.Element {
	return component.NewTooltip(
		component.NewLink(label),
		component.NewLabel(url).Size(component.SizeSm),
	).Placement("top")
```

## Features and API

- `NewTooltip(trigger, content gpui.Element) *Tooltip` / `NewTooltipText(trigger gpui.Element, text string) *Tooltip`
- Setters: `Placement("bottom"|"top"|"left"|"right")`, `Offset(v)`, `Open(bool)`/`IsOpen()`/`SetOpen`, `OnOpenChange`, `OpenDelayMS(ms)` (default 500), `HideDelayMS(ms)` (default 300 grace), `KeyBinding(label)`, `MaxWidth(v)`
- Placement is side-based and centered on the trigger (top/bottom horizontally, left/right vertically), with a 0 default gap plus the surface's 12px inset. When the preferred side does not fit in the window the tooltip flips to the opposite side preserving the gap, then clamps to a 4px window margin. Showing fades/slides in over 150ms; hovering a new trigger within the 300ms grace period after another tooltip switches immediately; pressing the trigger dismisses it until the pointer leaves.
- Plain `Div.Tooltip(text)` exists on every element for simple text tooltips. `Button.Tooltip(text)` uses it by default; adding `Button.TooltipPlacement(side)` (and optional `Button.TooltipShowDelay(ms)`) routes the button's tooltip through this component.
