# go-gpui-kit

A themed component library for [go-gpui](https://github.com/FlameInTheDark/go-gpui), the pure-Go UI toolkit: ready-made widgets (buttons, inputs, tables, dialogs, charts and more), a token-based theming system, and the full [Lucide](https://lucide.dev) icon set. No cgo required.

Requires **Go 1.27+**.

## Install

```sh
go get github.com/FlameInTheDark/go-gpui-kit
```

You will mostly import two packages:

| Package | What it is |
| --- | --- |
| `component` | the widgets — `Button`, `Input`, `Select`, `Tabs`, `Table`, `Dialog`, … |
| `theme` | colors and fonts every widget reads from; pick a theme once at startup |
| `icons` | Lucide icons by name, e.g. `icons.IconSearch` |

## Quick start

```go
package main

import (
	"log"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
)

func main() {
	theme.SetByName("Catppuccin Mocha") // pick a theme once

	// Create stateful components outside the render function, so their
	// state survives across frames.
	name := component.NewInput().Placeholder("Your name")
	greet := component.NewButton("Say hi").
		Variant(component.ButtonPrimary).
		OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			name.SetText("hi!")
			w.Refresh() // ask for a new frame
		})

	err := gpui.Run(gpui.WindowOptions{Title: "Demo"}, func(w *gpui.Window) gpui.Element {
		return gpui.Column(name, greet).
			Size_Full().ItemsCenter().JustifyCenter().Gap_2()
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

Components are configured with chained setters that return the component again, so calls read top to bottom:

```go
btn := component.NewButton("Save").
	Variant(component.ButtonPrimary).
	Icon("save").
	Size(component.SizeLg).
	Tooltip("Save changes")
```

## Theming

Components take all their colors from the active theme, so switching the theme restyles the whole app:

```go
theme.SetByName("Tokyo Night") // built-in theme, case-insensitive
theme.Set(theme.Dark())        // or construct one yourself
theme.Themes()                 // list every registered name
```

See [docs/usage.md](docs/usage.md) for custom and JSON-loaded themes.

## Icons

Every Lucide icon is a typed constant with ready-made rendering helpers:

```go
icons.Exists(icons.IconCheck)               // does this icon exist?
icons.SVG(icons.IconSearch)                 // raw SVG string
icons.Svg(icons.IconChevronDown, 16, color) // recolored element at a custom size
```

Most widget setters (e.g. `Button.Icon`) accept a plain icon name string instead.

## Examples and docs

Every folder under [`examples/`](examples/) is a standalone program:

```sh
go run ./examples/hello_world
```

- Component catalog, grouped by job, each linking to its page: [docs/COMPONENTS.md](docs/COMPONENTS.md)
- Theming, headless testing and contributor notes: [docs/usage.md](docs/usage.md)

## Releases

Releases are fully automated from the commit history ([Semantic Release](https://github.com/semantic-release/semantic-release)): merging to `main` with a [Conventional Commit](https://www.conventionalcommits.org/) — `feat:` bumps the minor version, `fix:` the patch, and a `BREAKING CHANGE:` footer the major — creates the tag, the GitHub release, and updates [`CHANGELOG.md`](CHANGELOG.md). The version lives in the release tag, not in code. Documentation and chore commits don't trigger a release. CI (`go vet`, `go test`, `go build` on Linux and Windows) must pass before anything is published.

## License

Apache-2.0 — see [LICENSE](LICENSE). The embedded Lucide icons are ISC-licensed (Lucide contributors, https://lucide.dev).
