package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// TestCtrlColorPickerAreaFollowsHue guards the saturation/lightness map: after
// the picked hue changes the map must be regenerated and repainted, not served
// from a stale atlas tile that happened to share the old buffer's address.
func TestCtrlColorPickerAreaFollowsHue(t *testing.T) {
	picker := kit.NewColorPicker().Width(240).Color(gc.RGB(0x6366f1).Hsla())
	win := ctrlOpenWindow(t, geometry.SizePixels(280, 240),
		func(_ *gpui.Window, _ *app.App) gpui.Element {
			return elements.NewDiv().Child(picker)
		})

	// Area spans x 12..228, y 12..162 (12px picker padding). The top-right
	// corner is nearly pure hue at full saturation.
	sample := func() [4]byte { return buttonPixel(win, 224, 18) }

	indigo := sample()
	if !(indigo[2] > indigo[0] && indigo[2] > indigo[1]) {
		t.Fatalf("indigo hue map = %v, want a blue-dominant map", indigo)
	}

	picker.SetColor(gc.RGB(0xc33892).Hsla())
	win.w.Draw()
	magenta := sample()
	if !(magenta[0] > magenta[1] && magenta[2] > magenta[1] && magenta[0] > magenta[2]) {
		t.Fatalf("magenta hue map = %v, want a magenta-dominant map (R > B > G)", magenta)
	}
}
