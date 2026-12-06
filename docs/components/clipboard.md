# Clipboard

Copy button.

Source: `component/clipboard.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#clipboard--copy-button) · Example: [`component/extra_components_test.go`](../../component/extra_components_test.go)

## Usage

```go
func TestExtraClipboardCopies(t *testing.T) {
	btn := kit.ClipboardButton("Copy snippet", func(w *gpui.Window) string { return "snippet text" }, nil)
```

## Features and API

- `CopyToClipboard(w *gpui.Window, text string)` — writes through the window's platform backend.
- `ClipboardButton(label string, getText func(w) string, onCopied func(w)) *elements.Div` — ghost icon button that swaps to a check + "Copied" label for ~2 s.
