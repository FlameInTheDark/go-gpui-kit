// Command app_assets shows icons loaded from the kit's bundled asset source.

package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func main() {
	demo.Run("App assets", 500, 320, func(w *gpui.Window) gpui.Element {
		c := theme.Active(w).Foreground
		return demo.WindowPage(w, demo.Center(
			elements.NewDiv().FlexCol().ItemsCenter().Gap_2().Children(
				icons.Svg(icons.IconInbox, 48, c),
				icons.Svg(icons.IconBot, 48, c),
			),
		))
	})
}
