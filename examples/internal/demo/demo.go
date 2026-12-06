// Package demo contains the small amount of shared window and layout code
// used by the standalone examples in this tree. Each example remains its own
// main package and executable.
package demo

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/platform/auto"
	"github.com/FlameInTheDark/go-gpui/platform/headless"
)

// activePlatform is the native platform backing the running window, set by
// Run. Examples that need platform services such as file dialogs read it
// through Platform.
var activePlatform platform.Platform

// Platform returns the platform of the running example window, or nil when
// the example renders headlessly (for example with -screenshot).
func Platform() platform.Platform { return activePlatform }

// RenderFunc builds the example's element tree for one frame.
type RenderFunc func(*gpui.Window) gpui.Element

// Run opens a window with the example and blocks until it closes. The
// -theme flag selects any registered kit theme; -themes lists them. With
// -screenshot the example renders a single headless frame to a PNG instead
// of opening a window, which is useful for visual checks and CI.
func Run(title string, width, height float32, render RenderFunc) {
	RunWithOptions(title, width, height, nil, render)
}

// RunWithOptions is Run with a hook to adjust the window options before
// the window opens (for example WindowDecorations for a custom title
// bar). configure may be nil. The headless -screenshot path ignores
// the window options, as before.
func RunWithOptions(title string, width, height float32, configure func(*platform.WindowOptions), render RenderFunc) {
	themeName := flag.String("theme", "Default Light", "theme name (see -themes)")
	listThemes := flag.Bool("themes", false, "print the registered theme names and exit")
	shotPath := flag.String("screenshot", "", "render one headless frame to this PNG file and exit")
	flag.Parse()
	if *listThemes {
		for _, name := range theme.Themes() {
			fmt.Println(name)
		}
		return
	}
	if !theme.SetByName(*themeName) {
		log.Printf("theme %q is not registered; falling back to Default Light", *themeName)
		theme.SetByName("Default Light")
	}

	if *shotPath != "" {
		if err := writeScreenshot(*shotPath, width, height, render); err != nil {
			log.Fatal(err)
		}
		return
	}

	bounds := platform.WindowedBounds(geometry.BoundsPixels(0, 0, width, height))
	opts := platform.WindowOptions{
		Title:        title,
		WindowBounds: &bounds,
	}
	if configure != nil {
		configure(&opts)
	}
	p, err := auto.New()
	if err != nil {
		log.Fatal(err)
	}
	activePlatform = p
	appl := core.NewApplication(p)
	_, err = core.OpenView(appl, opts, func(*core.Window, *app.Context[struct{}]) struct{} { return struct{}{} },
		func(_ *struct{}, w *core.Window, _ *app.Context[struct{}]) gpui.Element {
			return render(w)
		})
	if err != nil {
		log.Fatal(err)
	}
	appl.Run()
}

// writeScreenshot renders one frame on the headless platform and saves it as
// a PNG at path.
func writeScreenshot(path string, width, height float32, render RenderFunc) error {
	hp := headless.New(geometry.SizePixels(width, height))
	appl := core.NewApplication(hp)
	handle, err := core.OpenWindow[struct{}](appl, platform.WindowOptions{Title: "screenshot"},
		func(*core.Window, *app.Context[struct{}]) struct{} { return struct{}{} })
	if err != nil {
		return err
	}
	handle.Window.SetRootView(handle.View.ID(), func(w *core.Window, _ *app.App) gpui.Element {
		return render(w)
	})
	handle.Window.Draw()
	png, err := hp.LastWindow().PNG()
	if err != nil {
		return err
	}
	if len(png) == 0 {
		return fmt.Errorf("headless render produced no image")
	}
	return os.WriteFile(path, png, 0o644)
}

// WindowPage is a full-window column with the active background and
// foreground. Most examples build their root with it.
func WindowPage(w *gpui.Window, content ...gpui.Element) gpui.Element {
	t := theme.Active(w)
	root := elements.NewDiv().FlexCol().Size_Full()
	st := root.StyleRef()
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	return root.Children(content...)
}

// Center centers its children in the available space.
func Center(content ...gpui.Element) gpui.Element {
	return elements.NewDiv().FlexCol().Size_Full().ItemsCenter().
		JustifyCenter().Gap_2().Children(content...)
}

// Stack stacks content vertically with a consistent gap.
func Stack(items ...gpui.Element) gpui.Element {
	return elements.NewDiv().FlexCol().Gap_4().W_Full().Children(items...)
}

// Row lays content out horizontally and wraps when it runs out of room.
func Row(items ...gpui.Element) gpui.Element {
	return elements.NewDiv().Flex().FlexWrap().ItemsCenter().Gap_3().
		W_Full().Children(items...)
}

// Section wraps demo content under a title and description.
func Section(title, description string, content ...gpui.Element) gpui.Element {
	body := elements.NewDiv().FlexCol().ItemsCenter().JustifyCenter().
		Gap_3().W_Full().Children(content...)
	box := component.NewGroupBox(title).Outline().Content(body)
	if description != "" {
		box.Description(description)
	}
	return box
}

// MaxWidth constrains an element to the given logical pixel width.
func MaxWidth(e gpui.Element, width float32) gpui.Element {
	wrap := elements.NewDiv().Child(e)
	wrap.StyleRef().W(geometry.LengthFromPixels(geometry.Px(width)))
	return wrap
}

// Px converts a float to an absolute pixel length.
func Px(v float32) geometry.AbsoluteLength {
	return geometry.PixelsLength(geometry.Px(v))
}

// Len converts a float to a definite/resolved length for width, height and
// position setters.
func Len(v float32) geometry.Length {
	return geometry.LengthFromPixels(geometry.Px(v))
}

// Def converts a float to a definite pixel length.
func Def(v float32) geometry.DefiniteLength {
	return geometry.PixelsDefinite(geometry.Px(v))
}
