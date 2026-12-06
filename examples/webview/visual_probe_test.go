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

// TestVisualProbe loads the example's start page (real network fetch) and
// writes screenshots. Set WEBVIEW_SHOTS to a directory.
func TestVisualProbe(t *testing.T) {
	dir := os.Getenv("WEBVIEW_SHOTS")
	if dir == "" {
		t.Skip("set WEBVIEW_SHOTS to a directory")
	}
	e := buildExample()

	hp := headless.New(geometry.SizePixels(900, 700))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[probeView](appl, platform.WindowOptions{Title: "webview-probe"},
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

	save("01-loading.png")
	// Poll until the fetch lands (or fails), drawing each round.
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) && e.view.Loading() {
		win.Draw()
		time.Sleep(50 * time.Millisecond)
	}
	win.Draw()
	t.Logf("loaded: url=%q title=%q err=%q", e.view.URL(), e.view.Title(), e.view.Error())
	save("02-loaded.png")
}
