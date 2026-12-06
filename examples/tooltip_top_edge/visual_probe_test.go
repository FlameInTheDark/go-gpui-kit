package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

type probeView struct{}

// TestVisualProbe hovers the top-edge trigger, waits out the show delay
// and writes a screenshot. Set TOOLTIP_SHOTS to a directory.
func TestVisualProbe(t *testing.T) {
	dir := os.Getenv("TOOLTIP_SHOTS")
	if dir == "" {
		t.Skip("set TOOLTIP_SHOTS to a directory")
	}
	hp := headless.New(geometry.SizePixels(520, 260))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[probeView](appl, platform.WindowOptions{Title: "tooltip-probe"},
		func(*core.Window, *app.Context[probeView]) probeView { return probeView{} })
	if err != nil {
		t.Fatal(err)
	}
	win := handle.Window
	var trigger core.Element
	win.SetRootView(handle.View.ID(), func(w *core.Window, _ *app.App) core.Element {
		root := buildRoot(w, &trigger)
		return root
	})
	win.Draw()

	b := win.ElementBounds(trigger)
	center := geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()/2, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	win.HandleInput(platform.MouseMoveEvent{Position: center})
	win.Draw()
	// Wait out the 500ms show delay (the headless clock advances per
	// frame, so keep drawing while real time passes), then settle so
	// the panel is placed from measured geometry.
	for i := 0; i < 70; i++ {
		time.Sleep(10 * time.Millisecond)
		win.Draw()
	}
	win.Draw()

	png, err := hp.LastWindow().PNG()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "01-top-edge-flipped.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
}
