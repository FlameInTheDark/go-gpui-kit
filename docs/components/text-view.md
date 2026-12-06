# TextView

Selectable rendered text.

Source: `component/text_view.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#textview--selectable-rendered-text) · Example: [`examples/touch_selection/main.go`](../../examples/touch_selection/main.go)

## Usage

```go
func (e *example) render(w *gpui.Window) gpui.Element {
	proseBefore := component.NewTextView(fillerText).Selectable(true)
```

## Features and API

- `NewTextView(src string) *TextView` — renders a Markdown source as plain paragraphs (inline markup stripped)
- Setters: `Selectable(bool...)` — enables long-press word selection with grab handles and a Copy/Select All edit menu
- `Text() string` — the plain document text; `SelectedText() string` — the current touch selection
