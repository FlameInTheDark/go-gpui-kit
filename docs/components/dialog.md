# Dialog

Modal dialog.

Source: `component/dialog.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#dialog--modal-dialog) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
e.dialog = component.NewDialog("About").
	Content(component.NewLabel("A complete go-gpui-kit window.")).
	Open(false).
	OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })
```

## Features and API

- `NewDialog(title string) *Dialog`
- Setters: `Content(gpui.Element)`, `Footer(gpui.Element)`, `Description(s)`, `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `Size(width float32)`, `Modal(bool)`, `OnOpenChange(func(open bool, w))`, `OnClose(func(w))`
- The dialog element is embedded permanently; while closed it renders nothing, while open it draws the dimming overlay + centered panel. A modal overlay dismisses on click.

```go
dlg := component.NewDialog("Delete chart?").
        Description("This cannot be undone.").
        Content(elements.NewText("Quarterly revenue (2026-Q1)")).
        Modal(true).Size(420)

cancel := component.NewButton("Cancel").Variant(component.ButtonGhost).
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { dlg.SetOpen(false); w.Refresh() })
del := component.NewButton("Delete").Variant(component.ButtonDanger).
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { dlg.SetOpen(false); w.Refresh() })
dlg.Footer(elements.NewDiv().Flex().JustifyEnd().Gap_2().Child(cancel).Child(del))

// Elsewhere: openBtn.OnClick → dlg.SetOpen(true); w.Refresh()
```
