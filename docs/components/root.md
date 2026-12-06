# Root

Window root wrapper.

Source: `component/root.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#root--window-root-wrapper)

## Usage

```go
component.NewRoot(
	elements.NewDiv().Flex1().Child(component.NewLabel("Body")),
).WindowBorder().Rounded()
```
## Features and API

- `NewRoot(content gpui.Element) *Root` — `WindowBorder()`, `Rounded()`
