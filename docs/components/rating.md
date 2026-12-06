# Rating

Star rating.

Source: `component/rating.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#rating--star-rating)

## Usage

```go
component.NewRating(5).Value(4).
	OnChange(func(v float32, w *gpui.Window) { /* rating changed */ })
```
## Features and API

- `NewRating(max int) *Rating` — `Value(float32)`, `Number()`, `SetValue`, `OnChange(func(v float32, w))`, `ReadOnly()`, `Icon(name string)`, `Size`
