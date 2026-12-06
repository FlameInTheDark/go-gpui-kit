package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

type probeView struct{}

// TestVisualProbe writes screenshots of the touch-selection states for
// manual comparison during development. Set TOUCH_SHOTS to a directory.
func TestVisualProbe(t *testing.T) {
	dir := os.Getenv("TOUCH_SHOTS")
	if dir == "" {
		t.Skip("set TOUCH_SHOTS to a directory")
	}
	e := buildExample()

	hp := headless.New(geometry.SizePixels(640, 760))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[probeView](appl, platform.WindowOptions{Title: "touch-probe"},
		func(*core.Window, *app.Context[probeView]) probeView { return probeView{} })
	if err != nil {
		t.Fatal(err)
	}
	win := handle.Window
	win.SetRootView(handle.View.ID(), func(w *core.Window, _ *app.App) core.Element {
		return e.render(w)
	})
	win.Draw()

	save := func(name string) {
		win.Draw()
		png, err := hp.LastWindow().PNG()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), png, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	longPress := func(pos geometry.Point[geometry.Pixels]) {
		// Injected long presses do not move the tracked mouse position,
		// and hover checks need it on the target first.
		win.SetMousePosition(pos)
		win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseStarted, StartPosition: pos, Position: pos})
		win.HandleInput(platform.LongPressEvent{Phase: platform.TouchPhaseEnded, StartPosition: pos, Position: pos})
		win.Draw()
	}

	save("01-initial.png")

	ib := win.ElementBounds(e.input)
	longPress(geometry.PointPixels(ib.Origin.X.AsF32()+48, ib.Origin.Y.AsF32()+18))
	save("02-input-selected.png")

	ab := win.ElementBounds(e.textarea)
	longPress(geometry.PointPixels(ab.Origin.X.AsF32()+48, ab.Origin.Y.AsF32()+18))
	save("03-textarea-selected.png")

	tb := win.ElementBounds(e.prose)
	longPress(geometry.PointPixels(tb.Origin.X.AsF32()+48, tb.Origin.Y.AsF32()+14))
	save("04-textview-selected.png")
}
