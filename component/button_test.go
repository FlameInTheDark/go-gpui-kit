package component_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// ctrlView is the empty view type used to open test windows.
type ctrlView struct{}

// ctrlWin bundles the window handles a test needs: the headless platform
// window (input, framebuffer) and the gpui window (scene, drawing).
type ctrlWin struct {
	hp *headless.Platform
	hw *headless.Window
	w  *gpui.Window
}

// ctrlOpenWindow opens a headless window whose root is built by build. The
// render callback runs on every draw, so components must be created outside
// it (captured by closure) to keep their state across frames.
func ctrlOpenWindow(t *testing.T, size geometry.Size[geometry.Pixels], build func(w *gpui.Window, cx *app.App) gpui.Element) ctrlWin {
	t.Helper()
	hp := headless.New(size)
	appl := gpui.NewApplication(hp)
	handle, err := gpui.OpenWindow[ctrlView](appl, platform.WindowOptions{Title: "ctrl"},
		func(w *gpui.Window, cx *app.Context[ctrlView]) ctrlView { return ctrlView{} })
	if err != nil {
		t.Fatal(err)
	}
	handle.Window.SetRootView(handle.View.ID(), build)
	handle.Window.Draw()
	return ctrlWin{hp: hp, hw: hp.LastWindow(), w: handle.Window}
}

// ctrlClick dispatches a left click at pos on the headless window.
func ctrlClick(hw *headless.Window, pos geometry.Point[geometry.Pixels]) {
	hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
	hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
}

// ctrlNonWhite counts framebuffer pixels that are not the clear color.
func ctrlNonWhite(hw *headless.Window) int {
	img := hw.Image()
	if img == nil {
		return 0
	}
	n := 0
	for i := 0; i+3 < len(img.Pixels); i += 4 {
		if img.Pixels[i] != 255 || img.Pixels[i+1] != 255 || img.Pixels[i+2] != 255 {
			n++
		}
	}
	return n
}

func TestCtrlButtonRendersAndClicks(t *testing.T) {
	clicked := 0
	pressed := 0
	btn := kit.NewButton("Click me").
		OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { clicked++; w.Refresh() }).
		OnPress(func(w *gpui.Window) { pressed++ })
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
		})

	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if win.hw.Image() == nil {
		t.Fatal("button produced no image")
	}
	if ctrlNonWhite(win.hw) == 0 {
		t.Fatal("button painted nothing")
	}
	// The button sits at the top-left under the container padding.
	ctrlClick(win.hw, geometry.PointPixels(50, 32))
	if clicked != 1 {
		t.Fatalf("clicked = %d, want 1", clicked)
	}
	if pressed != 1 {
		t.Fatalf("pressed = %d, want 1", pressed)
	}
	win.hw.Close()
}

func TestCtrlButtonDisabledIgnoresClicks(t *testing.T) {
	clicked := 0
	btn := kit.NewButton("Nope").OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { clicked++ })
	btn.SetDisabled(true)
	if !btn.Disabled() {
		t.Fatal("Disabled() should report true after SetDisabled(true)")
	}
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
		})

	if win.hw == nil {
		t.Fatal("no headless window")
	}
	ctrlClick(win.hw, geometry.PointPixels(50, 32))
	if clicked != 0 {
		t.Fatalf("disabled button fired onClick %d times", clicked)
	}
	win.hw.Close()
}

func TestCtrlButtonGroupRendersAllLabels(t *testing.T) {
	// Text glyphs are painted as monochrome sprites: the labeled group must
	// produce strictly more sprites than the unlabeled one.
	labeledGroup := kit.NewButtonGroup(kit.NewButton("One"), kit.NewButton("Two"), kit.NewButton("Three"))
	bareGroup := kit.NewButtonGroup(kit.NewButton(""), kit.NewButton(""), kit.NewButton(""))
	labeled := ctrlOpenWindow(t, geometry.SizePixels(300, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().Child(labeledGroup)
		})
	unlabeled := ctrlOpenWindow(t, geometry.SizePixels(300, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().Child(bareGroup)
		})

	nLabeled := len(labeled.w.RenderedScene().MonoSprites)
	nUnlabeled := len(unlabeled.w.RenderedScene().MonoSprites)
	if nLabeled < 8 {
		t.Fatalf("labeled group sprites = %d, want >= 8 (three labels)", nLabeled)
	}
	if nLabeled <= nUnlabeled {
		t.Fatalf("labeled sprites = %d, want > unlabeled sprites = %d", nLabeled, nUnlabeled)
	}
	labeled.hw.Close()
	unlabeled.hw.Close()
}

func TestCtrlBadgeAvatarRender(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 0x40, G: 0x80, B: 0xC0, A: 0xFF})
		}
	}
	badge := kit.NewBadge("New").Variant(kit.BadgeDanger).Icon("bell").
		OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { w.Refresh() })
	tag := kit.NewTag("v1.2.3").Icon("git-branch").OnRemove(func(w *gpui.Window) { w.Refresh() })
	label := kit.NewLabel("Hello").Muted().Mono()
	avatars := kit.NewAvatarGroup(kit.NewAvatar("A"), kit.NewAvatar("B"), kit.NewAvatar("C")).Max(2).Size(24)
	win := ctrlOpenWindow(t, geometry.SizePixels(300, 160),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
				Child(badge).
				Child(tag).
				Child(kit.NewAvatar("Ada Lovelace")).
				Child(kit.NewAvatar("Grace Hopper").Image(img).Ring(true)).
				Child(avatars).
				Child(label)
		})

	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if win.hw.Image() == nil || win.hw.Image().Width == 0 {
		t.Fatal("no rendered image")
	}
	if len(win.w.PaintedQuads()) == 0 {
		t.Fatal("no quads painted")
	}
	win.hw.Close()
}

func TestCtrlDropdownOpensAndSelects(t *testing.T) {
	selected := ""
	opened := false
	dd := kit.NewDropdownButton("Menu").
		Items(
			kit.DropdownItem{Label: "Cut", Icon: "scissors", OnSelect: func(w *gpui.Window) { selected = "Cut" }},
			kit.DropdownItem{Separator: true},
			kit.DropdownItem{Label: "Copy", OnSelect: func(w *gpui.Window) { selected = "Copy" }},
			kit.DropdownItem{Label: "Gone", Disabled: true},
		).
		OnOpenChange(func(open bool, w *gpui.Window) { opened = open })
	win := ctrlOpenWindow(t, geometry.SizePixels(300, 200),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().Child(dd)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	// Click the trigger; the popup opens below the button.
	ctrlClick(win.hw, geometry.PointPixels(50, 32))
	if !opened {
		t.Fatal("OnOpenChange did not report open")
	}
	if !dd.IsOpen() {
		t.Fatal("IsOpen should be true after opening")
	}
	// Click the first item ("Cut") inside the popup below the button.
	ctrlClick(win.hw, geometry.PointPixels(50, 62))
	if selected != "Cut" {
		t.Fatalf("selected = %q, want Cut", selected)
	}
	if opened || dd.IsOpen() {
		t.Fatal("popup did not close after selection")
	}
	win.hw.Close()
}

func TestCtrlToggleChangesState(t *testing.T) {
	var last bool
	tg := kit.NewToggle("Bold").Icon("bold")
	tg.OnChange(func(on bool, w *gpui.Window) { last = on })
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().Child(tg)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	ctrlClick(win.hw, geometry.PointPixels(50, 32))
	if !last || !tg.Selected() {
		t.Fatalf("toggle did not turn on: last=%v selected=%v", last, tg.Selected())
	}
	ctrlClick(win.hw, geometry.PointPixels(50, 32))
	if last || tg.Selected() {
		t.Fatalf("toggle did not turn off: last=%v selected=%v", last, tg.Selected())
	}
	win.hw.Close()
}

// ctrlMaxPathAlpha returns the largest path fill alpha in the last frame.
// The loading spinner is an SVG icon wrapped in the button's animated
// opacity, so its progress is visible here.
func ctrlMaxPathAlpha(w *gpui.Window) float32 {
	var best float32
	for _, p := range w.RenderedScene().Paths {
		if c, ok := p.Color.AsSolid(); ok && c.A > best {
			best = c.A
		}
	}
	return best
}

// TestCtrlButtonLoaderAnimationSurvivesRebuild is the regression for the
// loading-button spinner freezing: the loader animation used to be keyed by
// the Button's pointer address, which changes on every rebuild in a
// declarative render function, so the animation state restarted at t=0 each
// frame. The build callback here constructs a fresh Button per draw, exactly
// like an example page does; the opacity must still advance.
func TestCtrlButtonLoaderAnimationSurvivesRebuild(t *testing.T) {
	win := ctrlOpenWindow(t, geometry.SizePixels(200, 100),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().P_4().Size_Full().
				Child(kit.NewButton("Save").Loading(true))
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	first := ctrlMaxPathAlpha(win.w)
	if first <= 0 {
		t.Fatal("loading button painted no icon paths")
	}
	time.Sleep(200 * time.Millisecond)
	win.w.Draw()
	second := ctrlMaxPathAlpha(win.w)
	if second <= 0 {
		t.Fatal("loading button painted no icon paths after rebuild")
	}
	if d := second - first; d < 0.05 && d > -0.05 {
		t.Fatalf("loader opacity did not advance across rebuilt frames: first=%.3f second=%.3f", first, second)
	}
	win.hw.Close()
}
