# Button

Push button.

Source: `component/button.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#button--push-button) · Example: [`examples/ai_recipes/main.go`](../../examples/ai_recipes/main.go)

## Usage

```go
page.Child(component.NewButton("About").Variant(component.ButtonOutline).Size(component.SizeSm).
	OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		e.dialog.SetOpen(true)
		w.Refresh()
	}))
```

## Features and API

- `type ButtonVariant int` — `ButtonPrimary`, `ButtonSecondary`, `ButtonDanger`, `ButtonOutline`, `ButtonGhost`, `ButtonLink`, `ButtonText`
- `NewButton(label string) *Button`
- Setters: `Variant`, `Size`, `Label(string)`, `Child(gpui.Element)`, `Icon(name)`, `IconRight(name)`, `OnClick(func(gpui.ClickEvent, w))`, `OnPress(func(w))`, `Selected(bool)`, `Loading(bool)`, `Tooltip(text)`, `ID(gpui.ElementId)`, `Compact()`, `Bold()`, `TextColor(c)`, `BgColor(c)`, `Border(bool)`, `Disabled() bool` / `SetDisabled(bool)`
- An empty label turns the button into an icon-only button; while `Loading` the icon area shows a pulsing loader and clicks are swallowed.

```go
save := component.NewButton("Save changes").
        Variant(component.ButtonPrimary).
        Icon("save").
        Size(component.SizeLg).
        Tooltip("Write the buffer to disk").
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
                saved = true
                w.Refresh()
        })

iconBtn := component.NewButton("").Icon("plus").Variant(component.ButtonOutline)
disabled := component.NewButton("Nope")
disabled.SetDisabled(true)

group := component.NewButtonGroup(b1, b2, b3) // joined corners
```
