# Root

Window root wrapper.

Source: `component/root.go` · [All components](../COMPONENTS.md)

## Usage

```go
component.NewRoot(
	elements.NewDiv().Flex1().Child(component.NewLabel("Body")),
).WindowBorder().Rounded()
```
## Features and API

- `NewRoot(content gpui.Element) *Root` — `WindowBorder()`, `Rounded()`
