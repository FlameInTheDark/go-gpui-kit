# Link

Themed link.

Source: `component/basic.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#link--themed-link) · Example: [`examples/link_tooltip/main.go`](../../examples/link_tooltip/main.go)

## Usage

```go
func link(label, url string) gpui.Element {
	return component.NewTooltip(
		component.NewLink(label),
		component.NewLabel(url).Size(component.SizeSm),
	).Placement("top")
```

## Features and API

- `NewLink(text string) *Link` — `OnOpen(func(w))`
