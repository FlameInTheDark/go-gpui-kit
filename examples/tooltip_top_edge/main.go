// Command tooltip_top_edge pins a tooltip trigger to the top edge so a
// top-placed tooltip has to flip below it, keeping the same visual gap.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func buildRoot(w *gpui.Window, triggerOut *gpui.Element) gpui.Element {
	t := theme.Active(w)
	trigger := component.NewButton("Hover for tooltip").
		Variant(component.ButtonPrimary).
		Tooltip("This tooltip should appear below the trigger near the top edge.").
		TooltipPlacement("top")
	if triggerOut != nil {
		*triggerOut = trigger
	}

	root := elements.NewDiv().Relative().Size_Full()
	root.StyleRef().BgColor(t.Background)
	// Keep the trigger pinned to the top edge to exercise tooltip flipping.
	root.Child(elements.NewDiv().Absolute().Top(demo.Len(8)).Left(demo.Len(24)).Child(trigger))
	root.Child(elements.NewDiv().Absolute().Top(demo.Len(64)).Left(demo.Len(24)).
		MaxW(demo.Len(420)).
		Child(component.NewLabel("Hover the top button. The tooltip should flip below the trigger without changing the original visual gap.").Muted()))
	return root
}

func main() {
	demo.Run("Tooltip at the top edge", 520, 260, func(w *gpui.Window) gpui.Element {
		return buildRoot(w, nil)
	})
}
