# Usage guide

How-to notes for four jobs: running the examples, testing components headlessly, building and loading themes, and the wrapper-element contract every new component must follow.

## Examples

`examples/` is a set of standalone commands, one per example: no gallery and no shared story registry. Each folder is its own `package main`, so every example can be run, built or copied on its own:

```sh
go run ./examples/hello_world
go run ./examples/dock
go run ./examples/system_monitor
```

Every command accepts `-theme "<name>"` to pick a palette at startup and `-themes` to print the registered names. `-screenshot <file.png>` renders one frame on the headless platform and exits, which makes the layout checkable without a display. The helper in `examples/internal/demo` only provides the shared window setup and small layout helpers; it has no component knowledge beyond that.

| Example | Command | What it shows |
| --- | --- | --- |
| AI recipes | `go run ./examples/ai_recipes` | A settings form in a complete application window |
| App assets | `go run ./examples/app_assets` | Icons rendered from the kit's bundled assets |
| Brush | `go run ./examples/brush` | Freehand canvas drawing with colour, size and opacity |
| Context menu | `go run ./examples/context_menu` | Right-click/long-press/Shift+F10 menus on an area and per-row file menus |
| Dialog overlay | `go run ./examples/dialog_overlay` | Modal dialog, sheet and right-click menu over a page |
| Dock | `go run ./examples/dock` | Explorer / editor / output dock with resizable splits |
| Editor | `go run ./examples/editor` | File tree, editable code pane and status bar |
| Focus trap | `go run ./examples/focus_trap` | Tab focus cycling inside two independent traps |
| FPS monitor | `go run ./examples/fps_monitor` | Animated canvas curves with an FPS readout |
| Hello world | `go run ./examples/hello_world` | The smallest label and button window |
| HTML | `go run ./examples/html` | HTML source next to a styled text preview |
| Input | `go run ./examples/input` | A stateful text field and its reflected value |
| Large text | `go run ./examples/large-text` | A two-thousand-line document and go-to-line |
| Link tooltip | `go run ./examples/link_tooltip` | Selectable report links with destination tooltips |
| Markdown | `go run ./examples/markdown` | Live source/preview Markdown document |
| Markdown table | `go run ./examples/markdown_table` | A wide table switching between wrap and scroll |
| Menu | `go run ./examples/menu` | AppMenuBar, a button DropdownMenu and a standalone PopupMenu |
| Sidebar | `go run ./examples/sidebar` | Icon, offcanvas and fixed collapsed behaviours |
| Speech | `go run ./examples/speech` | A notepad fed by a scripted dictation demo |
| Stream markdown | `go run ./examples/stream-markdown` | A Markdown document appended in timed chunks |
| Syntect | `go run ./examples/syntect` | Snippets highlighted in four languages |
| System monitor | `go run ./examples/system_monitor` | Live CPU/memory charts and a process table |
| Table in scrollable | `go run ./examples/table_in_scrollable` | A scrollable table inside a scrollable page |
| Text max lines | `go run ./examples/text_max_lines` | Whole-line clamping driven by a slider |
| Text selection | `go run ./examples/text_selection` | Selectable chat bubbles above a text input |
| Tig | `go run ./examples/tig` | Git history and unified diff, with a sample fallback |
| Tooltip top edge | `go run ./examples/tooltip_top_edge` | Tooltip flipping below a trigger at the top edge |
| Touch selection | `go run ./examples/touch_selection` | Word-level long-press selection and edit menu |
| Web view | `go run ./examples/webview` | Browser chrome over a set of built-in pages |
| Window title | `go run ./examples/window_title` | A custom title bar above the page content |

Notes on adapted commands: the Markdown, stream-markdown and HTML examples use the small renderer in `examples/internal/demo/markdown.go` (headings, paragraphs, lists, quotes, fenced code, tables and rules) rather than a full parser. The editor and large-text examples use the text area for the editable pane; there is no language server, tree-sitter or soft-wrap control. Speech runs a scripted recognizer that appends words on a timer and animates a waveform, with a session log. Touch selection implements word-level selection on a custom word row: drag across words or long-press one, then copy the run from the edit menu. Tig reads `git log` / `git show` from the current directory and falls back to a sample history outside a repository.

## Testing components without a display

go-gpui ships a headless platform (`platform/headless`); the kit's own tests use it, and your components can too. The verified pattern below is the one `component/button_test.go` uses — components open in a real window with real layout, hit-testing and painting, just without a native shell.

Key rules:

- **Create stateful components outside the render callback.** The callback runs on every draw; a component created inside it would reset every frame. Capture the component in a closure instead.
- **Draw once, then drive the headless window.** `handle.Window.Draw()` produces a frame; `hp.LastWindow()` returns the `*headless.Window` for input and framebuffer access.
- **Clicks go through `DispatchInput`.** Positions are window coordinates — account for container padding when aiming at a component.
- **Always `hw.Close()`** at the end of a test.
- Assertions can use the framebuffer (`hw.Image()` → `img.Pixels`, `img.Width`, `img.Height`), the painted scene (`win.w.RenderedScene().MonoSprites`, `win.w.PaintedQuads()`), or plain handler counters.

```go
package component_test

import (
        "testing"

        kit "github.com/FlameInTheDark/go-gpui-kit/component"
        "github.com/FlameInTheDark/go-gpui/app"
        "github.com/FlameInTheDark/go-gpui/elements"
        "github.com/FlameInTheDark/go-gpui/geometry"
        "github.com/FlameInTheDark/go-gpui/gpui"
        "github.com/FlameInTheDark/go-gpui/platform"
        "github.com/FlameInTheDark/go-gpui/platform/headless"
)

type testView struct{}

func TestButtonRendersAndClicks(t *testing.T) {
        clicked := 0
        btn := kit.NewButton("Click me").
                OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
                        clicked++
                        w.Refresh()
                })

        hp := headless.New(geometry.SizePixels(200, 100))
        appl := gpui.NewApplication(hp)
        handle, err := gpui.OpenWindow[testView](appl, platform.WindowOptions{Title: "t"},
                func(w *gpui.Window, cx *app.Context[testView]) testView { return testView{} })
        if err != nil {
                t.Fatal(err)
        }
        handle.Window.SetRootView(handle.View.ID(),
                func(w *gpui.Window, cx *app.App) gpui.Element {
                        return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
                })
        handle.Window.Draw()

        hw := hp.LastWindow()
        if hw == nil {
                t.Fatal("no headless window")
        }
        // The button sits at the top-left under the container padding.
        pos := geometry.PointPixels(50, 32)
        hw.DispatchInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
        hw.DispatchInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: pos, ClickCount: 1})
        if clicked != 1 {
                t.Fatalf("clicked = %d, want 1", clicked)
        }
        hw.Close()
}
```

More things you can assert:

- **Rendered output:** count non-background pixels in `hw.Image().Pixels` to check that a component painted at all, or compare the sprite counts of two scenes (this is how the button-group test proves labels render).
- **Disabled behavior:** `btn.SetDisabled(true)`, redraw, click, and assert the handler did not fire.
- **Component state:** after interacting, query accessors (`dd.IsOpen()`, `tg.Selected()`, `tabs.Active()`).
- **Snapshots:** `hw.PNG()` writes the current framebuffer to a file.

External test packages (`package component_test`) are preferred: they exercise the public API exactly like library users do.

## Theming guide

### How theming works

Every component calls `theme.Active(w)` on each frame — it returns the per-app theme when one was pinned with `theme.SetForApp`, otherwise the global default. Nothing else needs to be wired up: switching a theme and refreshing redraws the whole UI with new tokens.

`theme.Theme` is a flat struct of `color.Hsla` tokens (Background, Foreground, Border, PrimaryBackground/Hover/Active, DangerBackground, SidebarBackground, TabBarBackground, Chart1..Chart5, RadiusSm..RadiusXl, FontSizeXs..FontSizeXl, …). `theme.TokenNames()` lists every token key used by the JSON dialect.

### Built-in themes

The registry is populated at package init with `Light()`, `Dark()` and every JSON file embedded from `theme/themes/`:

- `Default Light`, `Default Dark`
- `Aurora Light`
- `Ayu Light`, `Ayu Dark`
- `Catppuccin Latte`, `Catppuccin Frappe`, `Catppuccin Macchiato`, `Catppuccin Mocha`
- `Everforest Light`, `Everforest Dark`
- `Flexoki Light`, `Flexoki Dark`
- `Gruvbox Light`, `Gruvbox Dark`
- `Solarized Light`, `Solarized Dark`
- `Tokyo Night`, `Tokyo Storm`, `Tokyo Moon`

Activate by name (case-insensitive):

```go
if !theme.SetByName("Tokyo Night") {
        log.Println("theme not registered")
}
```

Registry functions: `Set(t)` (activate + register), `SetByName(name)`, `Register(t)`, `Get(name)`, `Themes()`, `Global()`, `Active(w)`, `SetForApp(a, t)` / `ForApp(a)`, `OnChange(f)` (returns an unsubscribe func), `Init()`.

### Writing a custom Theme in code

Build the struct, then activate it. Unset (transparent) tokens are filled in by `Resolve()` — called for you by `Set`/`Register` — using the Tailwind-style palette:

```go
t := theme.Dark()                 // start from a complete base...
t.Name = "Slate"
t.Mode = theme.ModeDark
t.Background = gc.RGB(0x0f172a).Hsla()
t.PrimaryBackground = gc.RGB(0x38bdf8).Hsla()
theme.Set(t)                      // activates and registers under t.Name
```

`theme.Light()` / `theme.Dark()` return fresh complete defaults, so mutating them is safe. `t.IsDark()` reports the mode; several components branch on it.

### Loading themes from JSON

`theme.ParseFile` parses a theme document (a top-level `name` plus a `themes` array, each entry carrying a `mode` and a `colors` map of token key → color). `theme.ParseDefaultFile` additionally accepts the bare `{"name", "mode", "colors"}` dialect. Colors accept hex (`#181825`, `#181825AA`), palette names (`red-600`, `neutral-200/60`) and the gradient syntax used by button tokens.

```go
data, err := os.ReadFile("themes/my-theme.json")
if err != nil {
        log.Fatal(err)
}
themes, err := theme.ParseFile(data)
if err != nil {
        log.Fatal(err) // bad JSON or unknown token/palette key
}
for _, t := range themes {
        theme.Register(t)   // adds to the registry without activating
}
theme.SetByName("My Theme") // or theme.Set(themes[0]) to activate now
```

A JSON file may contain several themes (light + dark variants live in one document). After loading custom themes, `theme.Themes()` lists everything registered and `theme.Init()` re-registers the built-ins if you ever need to reset.

## The wrapper-element contract (contributors)

Every component is a **wrapper element**: a struct implementing `gpui.Element` that owns an inner root `*elements.Div` built fresh from current state on every frame. The build only reads struct fields and `theme.Active(w)`; handlers mutate fields and call `w.Refresh()`.

The four `gpui.Element` methods must delegate through the window walk helpers — **not** by calling `root.RequestLayout(w)` / `root.Prepaint(w)` / `root.Paint(w)` directly:

```go
func (x *Widget) ElementID() gpui.ElementId {
        if x.root == nil {
                return gpui.ElementId{}
        }
        return x.root.ElementID()
}

func (x *Widget) RequestLayout(w *gpui.Window) {
        x.root = mountRoot(x.build(w), w) // registers the root in the window walk
}

func (x *Widget) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
        prepaintRoot(x.root, w, bounds)
}

func (x *Widget) Paint(w *gpui.Window) {
        x.root.Paint(w)
}
```

### Why the helpers are mandatory

The window tracks every element it lays out in internal tables (per-id nodes, bounds, element state). Those tables are filled during the walk that `RequestLayout` triggers — but **only for elements the walk visits**. A wrapper's inner root div is not part of the tree the wrapper's parent walked into; if you call `root.RequestLayout(w)` directly, the root never joins the walk and:

1. `w.NodeOf(root)` finds no node and `ElementBounds(root)` returns **zero bounds** at prepaint/paint time;
2. every descendant's content mask is computed from those zero bounds and **collapses to zero** — the component silently paints nothing (no error, no log line);
3. element-state keys (focus, hover, scroll offsets, input handles) are hashed from id paths that now differ between the layout, prepaint and paint phases, so interactive state "forgets" itself between frames.

`mountRoot(root, w)` calls `w.RequestLayoutElement(root)`, which registers the freshly built root as a proper layout node so both the wrapper and its root div are recorded. `prepaintRoot(root, w, bounds)` records the root's node and bounds in the frame tables (`w.RecordDelegated`) and then forwards the prepaint call. `RecordDelegated` deliberately keeps the id path untouched: the wrapper already carries the root's id, and pushing it twice would change element-state hash keys between prepaint and paint — the third pitfall above.

Some components (button.go and friends) use the equivalent explicit form — `w.RequestLayoutElement(root)` in `RequestLayout`, then `w.NodeOf(root)` + `w.PrepaintElement(root, node)` in `Prepaint` and `w.PaintElement(root)` in `Paint` — with `prepaintRoot` as the fallback when no node is found. Both shapes satisfy the same contract: **the inner root must appear in the window's element tables in all three phases**, and the id path must be identical between them.

Checklist for a new component:

1. Struct implements `gpui.Element` with the four methods above (or the node-based equivalent).
2. `build(w)` reads only struct fields + `theme.Active(w)`; no window mutation besides `Div` methods.
3. Handlers check `disabled`, mutate fields, then `w.Refresh()`.
4. Disabled components gray out (MutedForeground), skip hover styles and swallow clicks; expose `Disabled()/SetDisabled` (satisfying `Disableable`).
5. Open/checked state exposes both the fluent form (`Open(v)`) and accessors (`IsOpen()`, `SetOpen(v)`).
6. Reuse the shared helpers in `styled.go` — `themed`, `px`/`abs`/`def`, `idFor`, `focusRing`, `surface`, `iconOf`, `labelText` — instead of redefining them.
