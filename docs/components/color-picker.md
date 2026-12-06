# ColorPicker

Saturation / hue / alpha picker.

Source: `component/color_picker.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#colorpicker--saturation--hue--alpha-picker) · Example: [`component/color_picker_test.go`](../../component/color_picker_test.go)

## Usage

```go
func TestCtrlColorPickerAreaFollowsHue(t *testing.T) {
	picker := kit.NewColorPicker().Width(240).Color(gc.RGB(0x6366f1).Hsla())
```

## Features and API

- `NewColorPicker() *ColorPicker`
- Setters: `Color(c)` (fluent), `SetColor(c)`, `Current() gc.Hsla`, `OnChange(func(c gc.Hsla, w))`, `ShowHex(bool...)`, `Width(v)`, `HexString() string`
