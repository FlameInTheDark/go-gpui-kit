package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/keymap"
	"github.com/FlameInTheDark/go-gpui/platform"
)

func TestTimeFieldStepping(t *testing.T) {
	var got [3]int
	tf := kit.NewTimeField().Time(9, 30, 15).Precision(kit.TimePrecisionSecond).
		Width(150).OnChange(func(h, m, s int, w *gpui.Window) { got = [3]int{h, m, s} })
	_, _, hw := dataOpenWindow(t, 220, 100, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Flex().P_4().Child(tf)
	})
	// Click the hour segment then step up.
	dataClick(hw, 30, 28)
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "up"}})
	if got != [3]int{10, 30, 15} {
		t.Fatalf("after up: callback %v value %v", got, valueOf(tf))
	}
	// Move to the minute segment and type 45.
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "right"}})
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "4", KeyChar: "4"}})
	hw.DispatchInput(platform.KeyDownEvent{Keystroke: keymap.Keystroke{Key: "5", KeyChar: "5"}})
	if got != [3]int{10, 45, 15} {
		t.Fatalf("after typing: callback %v value %v", got, valueOf(tf))
	}
}

func valueOf(tf *kit.TimeField) [3]int {
	h, m, s := tf.Value()
	return [3]int{h, m, s}
}
