# Image

Image element.

Source: `component/image.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#image--image-element) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Image", "A cover-fitted bitmap with rounded corners.",
	component.NewImage(e.image()).Width(300).Height(180).Fit("cover").Rounded(8).Border(true).
		Caption("Generated placeholder"))
```

## Features and API

- `NewImage(img image.Image) *Image`
- Setters: `Fit(mode string)`, `Width`, `Height`, `Rounded(v)`, `Grayscale(bool)`, `Border(bool)`, `Caption(s)`
