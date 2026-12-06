# DropdownButton

Button with popup menu.

Source: `component/dropdown_button.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#dropdownbutton--button-with-popup-menu) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return component.NewDropdownButton("Layout").Items(items...).
	Variant(component.ButtonOutline).Size(component.SizeXs)
```

## Features and API

- `type DropdownItem struct { Label, Icon string; OnSelect func(w); Disabled, Separator bool }`
- `NewDropdownButton(label string) *DropdownButton`
- Setters: `Items(items ...DropdownItem)`, `Variant`, `Size`, `Open(bool)`/`IsOpen()`, `OnOpenChange`
