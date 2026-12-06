# Setting

Settings row.

Source: `component/setting.go` · [All components](../COMPONENTS.md) · Example: [`component/extra_components_test.go`](../../component/extra_components_test.go)

## Usage

```go
row := kit.NewSetting("Dark mode").Description("Use the dark theme").Control(toggle).Bordered()
```

## Features and API

- `NewSetting(label string) *Setting` — `Description(desc)`, `Control(e)`, `Bordered()`, `Disabled()`
- `SettingsGroup(title string, rows ...gpui.Element) *elements.Div`
