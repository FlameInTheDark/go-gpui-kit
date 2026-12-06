package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
)

// TestFormColumnsBuild lays a two-column form with a full-width field and a
// horizontal form out in one frame: every layout branch must build and paint.
func TestFormColumnsBuild(t *testing.T) {
	form := kit.NewForm(
		kit.NewField("First name", kit.NewInput().Placeholder("Ada")),
		kit.NewField("Last name", kit.NewInput().Placeholder("Lovelace")).Required(),
		kit.NewField("Email", kit.NewInput().Placeholder("ada@example.com")).ColSpan(2).Description("Private."),
		kit.NewField("Role", kit.NewSelect([]kit.SelectOption{{Value: "dev", Label: "Developer"}}).Value("dev")),
	).Columns(2).LabelWidth(110).SubmitLabel("Save")
	form.OnSubmit(func(w *gpui.Window) {})

	horizontal := kit.NewForm(
		kit.NewField("Name", kit.NewInput().Placeholder("Ada")).ItemsCenter(),
		kit.NewField("Email", kit.NewInput().Placeholder("ada@example.com")).ItemsEnd(),
	).Horizontal().LabelWidth(90)

	_, win, hw := dataOpenWindow(t, 640, 480, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Size_Full().P_4().FlexCol().Gap_5().Child(form).Child(horizontal)
	})
	win.Draw()
	img := hw.Image()
	if img == nil {
		t.Fatal("form frame missing")
	}
	blank := true
	for i := 0; i+3 < len(img.Pixels); i += 4 {
		if img.Pixels[i] != 0 || img.Pixels[i+1] != 0 || img.Pixels[i+2] != 0 {
			blank = false
			break
		}
	}
	if blank {
		t.Fatal("form rendered a blank frame")
	}
}

// hasBrightPixel reports whether the given band of the framebuffer contains a
// near-white pixel (a toast surface).
func hasBrightPixel(img *render.RenderImage, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := (y*img.Width + x) * 4
			if i+2 >= len(img.Pixels) {
				continue
			}
			if img.Pixels[i] > 200 && img.Pixels[i+1] > 200 && img.Pixels[i+2] > 200 {
				return true
			}
		}
	}
	return false
}

// TestNotificationsBuildAndClear adds one toast per variant and verifies the
// stack paints and that Clear drops every item.
func TestNotificationsBuildAndClear(t *testing.T) {
	ns := kit.NewNotifications().Placement("top-right")
	toasts := []*kit.Notification{
		kit.NewNotification("Heads up").Message("New version.").Variant(kit.AlertInfo),
		kit.NewSuccessNotification("Saved."),
		kit.NewWarningNotification("Slow."),
		kit.NewErrorNotification("Failed."),
	}
	for _, n := range toasts {
		n.Duration(0)
		ns.Add(n)
	}
	_, win, hw := dataOpenWindow(t, 640, 480, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Size_Full().Child(ns)
	})
	win.Draw()
	img := hw.Image()
	if img == nil {
		t.Fatal("notification frame missing")
	}
	if !hasBrightPixel(img, 380, 20, 630, 140) {
		t.Fatal("no toast surface painted in the top-right band")
	}

	ns.Clear()
	win.Draw()
	img = hw.Image()
	if hasBrightPixel(img, 380, 20, 630, 140) {
		t.Fatal("toast still painted in the top-right band after Clear")
	}
}
