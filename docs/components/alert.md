# Alert

Inline alert banner.

Source: `component/alert.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#alert--inline-alert-banner)

## Usage

```go
component.NewAlert("Backend unavailable").
	Variant(component.AlertDanger).
	Title("Connection failed")
```
## Features and API

- `type AlertVariant int` — `AlertDefault`, `AlertInfo`, `AlertSuccess`, `AlertWarning`, `AlertDanger`
- `NewAlert(message string) *Alert`
- Setters: `Variant(AlertVariant)`, `Title(string)`, `Icon(name string)`, `Content(gpui.Element)`, `Action(gpui.Element)`, `OnClose(func(w))`
