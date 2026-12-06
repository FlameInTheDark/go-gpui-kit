# Carousel

Sliding child pages.

Source: `component/carousel.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#carousel--sliding-child-pages) · Example: [`component/extra_components_test.go`](../../component/extra_components_test.go)

## Usage

```go
carousel := kit.NewCarousel(page("one"), page("two"), page("three")).
	ShowDots(true).
	OnChange(func(ix int, w *gpui.Window) { changed = append(changed, ix) })
```

## Features and API

- `NewCarousel(children ...gpui.Element) *Carousel`
- Setters: `WithLoop(bool)`, `AutoScroll(intervalMS int)`, `ShowDots(bool)`, `OnChange(func(ix int, w))`, `ScrollTo(ix)`, `Current() int`, `Left()`, `Right()`
