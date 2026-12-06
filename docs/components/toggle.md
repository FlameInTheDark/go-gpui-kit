# Toggle / ToggleGroup

Pressed-state buttons.

Source: `component/toggle.go`, `toggle_group.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#toggle--togglegroup--pressed-state-buttons) · Example: [`component/button_test.go`](../../component/button_test.go)

## Usage

```go
tg := kit.NewToggle("Bold").Icon("bold")
```

## Features and API

- `NewToggle(label string) *Toggle` — `Icon(name)`, `Size`, `OnChange(func(on bool, w))`, `Selected()/SetSelected()`
- `NewToggleGroup(toggles ...*Toggle) *ToggleGroup` — `Size`, `Vertical()`, `SingleSelect()`, `OnSelectionChange(func(selected []bool, w))`
