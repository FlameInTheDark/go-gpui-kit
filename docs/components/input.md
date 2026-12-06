# Input

Single-line text input.

Source: `component/input.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#input--single-line-text-input) · Example: [`examples/input/main.go`](../../examples/input/main.go)

## Usage

```go
e.input = component.NewInput().Placeholder("Enter your name").Width(320).
	OnChange(func(_ string, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `type InputVariant int` — `InputOutlined`, `InputFilled`, `InputGhost`
- `NewInput() *Input`, `NewInputWith(value string) *Input`
- Setters: `Placeholder`, `Value(v)`, `Text() string`, `SetText(s)`, `Variant`, `Size`, `Width`, `FillWidth()`, `Flat()`, `Prefix(e)`, `Suffix(e)`, `Icon(name)`, `Clearable()`, `Masked()`, `ReadOnly()`, `Tooltip`, `Focus(h)`, `OnKeyDown`, `OnChange(func(value string, w))`, `OnPressEnter(func(w))`, `Disabled()/SetDisabled`
- Touch selection: a long press selects the word under the finger and leaves grab handles plus an edit menu (Cut/Copy/Paste/Select All as they apply) floating above it; drag a handle to move that end (handles swap when dragged past each other), click the selected text to bring the menu back, click elsewhere, type, or press Escape to drop the handles. Handles hide while another control holds focus.

```go
mail := component.NewInputWith("ada@example.com").
        Placeholder("you@example.com").
        Icon("mail").
        Clearable().
        OnChange(func(value string, w *gpui.Window) { current = value })

masked := component.NewInput().Placeholder("Password").Masked()
```
