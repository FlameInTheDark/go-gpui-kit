# TextArea

Multi-line editor.

Source: `component/textarea.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#textarea--multi-line-editor) · Example: [`examples/html/main.go`](../../examples/html/main.go)

## Usage

```go
e.source = component.NewTextArea().Value(exampleHTML).Width(540)
```

## Features and API

- `NewTextArea() *TextArea`
- Setters: `Value(v)`, `Text()`, `SetText(s)`, `Placeholder`, `Rows(n)`, `MaxRows(n)`, `AutoGrow()`, `Variant(InputVariant)`, `Size`, `Width`, `FillWidth()`, `Flat()`, `ReadOnly()`, `Focus(h)`, `OnKeyDown`, `OnChange`
- Touch selection works like the single-line Input's: long press selects a word, handles drag either end, and the edit menu offers Cut/Copy/Paste/Select All as they apply.
