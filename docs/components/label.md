# Label

Styled text.

Source: `component/label.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#label--styled-text) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
Content(component.NewLabel("A complete go-gpui-kit window.")).
Open(false).
OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewLabel(text string) *Label`
- Setters: `Size`, `Color(c)`, `Muted()`, `Secondary()`, `Bold()`, `SemiBold()`, `Mono()`, `Title()`, `Description()`, `Strikethrough()`, `Underline()`, `Truncate()`, `TextAlign(align string)`
