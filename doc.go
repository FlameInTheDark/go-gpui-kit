// Package kit is the root of go-gpui-kit, a themed component library for
// github.com/FlameInTheDark/go-gpui.
//
// The repository is organised in layers:
//
//	icons full lucide icon registry (icons.IconXxx names, icons.Svg
//	 rendering) — generated from the lucide icon set
//	theme theme tokens (theme.Theme), light/dark defaults, a
//	 Tailwind-style color palette, the kit JSON theme files
//	 and a global registry (theme.SetByName, theme.Themes, ...)
//	component ready-made components: Button, Input, Select, Tabs, Table,
//	 Dialog, Sidebar, Chart, Calendar, Dock and ~70 more. Every
//	 component is a struct implementing gpui.Element that rebuilds
//	 its element tree from current state on each frame, reads
//	 colors from theme.Active(w) and renders lucide icons.
//
// The root package itself intentionally carries no widgets; it exists so
// examples and applications can reference the kit under a single import
// path and to pin the library version:
//
//	kit.Version // "0.1.0"
//
// # Quick start
//
// Activate a theme once at startup (all components read the active theme
// per frame), then open a window with gpui.Run and return a tree of kit
// components from the render function. Stateful components must be created
// outside the render closure so their state survives across frames; event
// handlers mutate captured variables and call w.Refresh:
//
//	package main
//
//	import (
//	 "log"
//
//	 "github.com/FlameInTheDark/go-gpui"
//	 "github.com/FlameInTheDark/go-gpui-kit/component"
//	 "github.com/FlameInTheDark/go-gpui-kit/theme"
//
// )
//
//	func main {
//	 theme.SetByName("Catppuccin Mocha") // or theme.Set(theme.Dark)
//
//	 name: = component.NewInput.Placeholder("Your name")
//	 greet: = component.NewButton("Say hi").
//	 Variant(component.ButtonPrimary).
//	 OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
//	 name.SetText("hi!") // mutate state...
//	 w.Refresh //...then request a new frame
//	 })
//
//	 err: = gpui.Run(gpui.WindowOptions{Title: "Demo"}, func(w *gpui.Window) gpui.Element {
//	 return gpui.Column(name, greet).
//	 Size_Full.ItemsCenter.JustifyCenter.Gap_2
//	 })
//	 if err != nil {
//	 log.Fatal(err)
//	 }
//	}
//
// # Components
//
// Components share a common construction style:
// constructors use descriptive names (NewButton, NewTable, NewSelect, ...)
// and configuration is chained with fluent
// setters that return the component again:
//
//	btn: = component.NewButton("Save").Variant(component.ButtonPrimary).
//	 Icon("save").Size(component.SizeLg).Tooltip("Save changes")
//
// Sizes are component.SizeXs..SizeXl; shared capabilities are exposed as
// small interfaces (component.Disableable, component.Selectable) so generic
// code can disable or select any component that supports it.
//
// See README.md for the full component table, docs/COMPONENTS.md for the
// per-component reference and docs/usage.md for headless testing, theming
// and contributor notes. This module ships standalone commands under
// examples/; run any of them with go run ./examples/<name>.
package kit

// Version is the released version of go-gpui-kit.
const Version = "0.1.0"
