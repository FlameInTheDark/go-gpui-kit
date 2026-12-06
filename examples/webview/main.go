// Command webview is a browser-style shell over the kit WebView: an
// address bar, back/forward buttons and a more menu (Reload / About),
// mirroring the upstream gpui-kit webview example. On Windows the page
// runs in a native WebView2 controller (pages really load, scripts
// run) — place WebView2Loader.dll next to the built executable for
// that (see docs/COMPONENTS.md); on Linux/X11 it embeds WebKitGTK;
// elsewhere it renders with the kit HTML renderer.
package main

import (
	"os"
	"runtime"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	view    *component.WebView
	address *component.Input
	about   *component.Dialog
}

func buildExample() *example {
	e := &example{}
	e.view = component.NewWebView("https://gpui-kit.com").OnLoad(func(url string, w *gpui.Window) {
		e.address.SetText(url)
	})
	e.address = component.NewInput().Value("https://gpui-kit.com").FillWidth().
		OnPressEnter(func(w *gpui.Window) {
			e.view.LoadURL(e.address.Text())
			w.Refresh()
		})
	e.about = component.NewDialog("About").
		Content(component.NewLabel("A WebView embedded in a GPUI Kit window.")).
		Footer(component.NewButton("OK").Variant(component.ButtonPrimary).
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.about.SetOpen(false)
				w.Refresh()
			})).
		Open(false).
		OnOpenChange(func(_ bool, w *gpui.Window) { w.Refresh() })
	return e
}

func (e *example) render(w *gpui.Window) gpui.Element {
	t := theme.Active(w)

	back := component.NewButton("").Icon(icons.IconChevronLeft).
		Variant(component.ButtonGhost).Size(component.SizeSm).
		OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.view.Back()
			win.Refresh()
		})
	if !e.view.CanGoBack() {
		back.SetDisabled(true)
	}
	forward := component.NewButton("").Icon(icons.IconChevronRight).
		Variant(component.ButtonGhost).Size(component.SizeSm).
		OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			e.view.Forward()
			win.Refresh()
		})
	if !e.view.CanGoForward() {
		forward.SetDisabled(true)
	}

	more := component.NewDropdownButton("").
		Icon(icons.IconEllipsis).
		Variant(component.ButtonGhost).Size(component.SizeSm).
		Items(
			component.DropdownItem{Label: "Reload", OnSelect: func(win *gpui.Window) {
				e.view.Reload()
				win.Refresh()
			}},
			component.DropdownItem{Separator: true},
			component.DropdownItem{Label: "About", OnSelect: func(win *gpui.Window) {
				e.about.SetOpen(true)
				win.Refresh()
			}},
		)

	toolbar := elements.NewDiv().Flex().ItemsCenter().Gap_2().W_Full().Children(back, forward, e.address, more)

	frame := elements.NewDiv().Flex1().MinH(demo.Len(0)).Border(demo.Px(1)).OverflowHidden()
	frame.StyleRef().SetBorderColor(t.Border)
	frame.Child(e.view)

	page := elements.NewDiv().FlexCol().Gap_3().P_2().Size_Full()
	page.Child(toolbar)
	page.Child(frame)

	root := elements.NewDiv().FlexCol().Size_Full()
	root.Children(page, e.about)
	return demo.WindowPage(w, root)
}

func main() {
	// Required on Windows for the native WebView2 child view to render:
	// presentation must not go through DirectComposition (the same
	// switch the upstream example sets).
	if runtime.GOOS == "windows" {
		os.Setenv("GPUI_DISABLE_DIRECT_COMPOSITION", "true")
	}
	e := buildExample()
	demo.Run("Web view", 900, 700, func(w *gpui.Window) gpui.Element {
		return e.render(w)
	})
}
