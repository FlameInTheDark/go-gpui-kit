# Popover

Anchored floating panel.

Source: `component/popover.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#popover--anchored-floating-panel)

## Usage

```go
pop := component.NewPopover(
	component.NewButton("Options").Variant(component.ButtonOutline).IconRight("chevron-down"),
	elements.NewDiv().FlexCol().Gap_2().
		Child(component.NewLabel("Anchored to the trigger")).
		Child(component.NewSwitch().Label("Autosave")),
).Placement("bottom").Width(260)
```
## Features and API

- `NewPopover(trigger, content gpui.Element) *Popover`
- Setters: `Open(bool)`, `IsOpen()`, `SetOpen(bool)`, `OnOpenChange`, `Placement("bottom"|"top"|"left"|"right")`, `Offset(v)`, `Width(v)`, `TriggerOnClick(bool)`
- By default the popover toggles itself when the trigger is clicked.

```go
pop := component.NewPopover(
        component.NewButton("Options").Variant(component.ButtonOutline).IconRight("chevron-down"),
        elements.NewDiv().FlexCol().Gap_2().
                Child(component.NewLabel("Anchored to the trigger")).
                Child(component.NewSwitch().Label("Autosave")),
).Placement("bottom").Width(260)
```
