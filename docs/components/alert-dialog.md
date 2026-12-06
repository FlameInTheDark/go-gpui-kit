# AlertDialog

Confirmation dialog.

Source: `component/alert_dialog.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#alertdialog--confirmation-dialog)

## Usage

```go
dialog := component.NewAlertDialog("Delete this file?").
	Description("This cannot be undone.").
	ConfirmLabel("Delete").
	CancelLabel("Cancel").
	OnConfirm(func(w *gpui.Window) { /* delete, then refresh */ })
dialog.SetOpen(true)
```
## Features and API

- `NewAlertDialog(title string) *AlertDialog`
- Setters: `Description(s)`, `ConfirmLabel(s)`, `CancelLabel(s)`, `Variant(string)`, `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `Size(width)`, `Modal(v)`, `OnOpenChange`, `OnConfirm(func(w))`, `OnCancel(func(w))`
