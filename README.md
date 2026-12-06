# go-gpui-kit

go-gpui-kit is a themed component library for [FlameInTheDark/go-gpui](https://github.com/FlameInTheDark/go-gpui). It adds themed widgets, a lucide icon registry and a token-based theme system on top of the pure-Go toolkit. No cgo required.

Every component is a struct implementing `gpui.Element` that rebuilds its element tree from current state on each frame, reads its colors from the active `theme.Theme`, and renders icons from the embedded lucide set. Stateful components are created once outside the render function; handlers mutate captured state and call `w.Refresh()`.

**Requires Go 1.27+.**

## Install

```sh
go get github.com/FlameInTheDark/go-gpui-kit
```

The module ships four packages:

| Package | Import path | Contents |
| --- | --- | --- |
| `kit` (root) | `github.com/FlameInTheDark/go-gpui-kit` | package docs and `kit.Version` |
| `icons` | `.../go-gpui-kit/icons` | lucide icon names + SVG rendering |
| `theme` | `.../go-gpui-kit/theme` | theme tokens, palette, JSON themes, registry |
| `component` | `.../go-gpui-kit/component` | the component library |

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
        // Activate any registered theme (case-insensitive); see theme.Themes().
        theme.SetByName("Catppuccin Mocha")

        name := component.NewInput().Placeholder("Your name")
        greet := component.NewButton("Say hi").
                Variant(component.ButtonPrimary).
                OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
                        name.SetText("hi!")
                        w.Refresh()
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

Components are configured with fluent setters that return the component again:

```go
btn := component.NewButton("Save").Variant(component.ButtonPrimary).
        Icon("save").Size(component.SizeLg).Tooltip("Save changes")
```

Shared capabilities are exposed as small interfaces — `component.Disableable` and `component.Selectable` — so generic code can disable or toggle any component that supports them. Sizes are `component.SizeXs` … `component.SizeXl`.

- **Examples:** every folder under `examples/` is a standalone command, for example `go run ./examples/hello_world`; `-theme "Default Dark"` switches the palette and `-themes` lists all registered names. See the [examples table](docs/usage.md#examples) in the usage guide for the full command list.
- **Reference:** [docs/COMPONENTS.md](docs/COMPONENTS.md) is the per-component API reference; [docs/usage.md](docs/usage.md) covers headless testing, theming and contributor notes.

## Components

| Component | Constructor | Description |
| --- | --- | --- |
| Button | `NewButton(label)` | themed push button; variants Primary/Secondary/Danger/Outline/Ghost/Link/Text, sizes, icons, loading, tooltip |
| Carousel | `NewCarousel(children...)` | swipeable/arrow-navigated child carousel with dots and optional auto-scroll + loop |
| ButtonGroup | `NewButtonGroup(buttons...)` | joined buttons with shared corners |
| DropdownButton | `NewDropdownButton(label)` | button with an anchored popup menu |
| Toggle | `NewToggle(label)` | icon/label pressed state (toggle button) |
| ToggleGroup | `NewToggleGroup(toggles...)` | row of toggles |
| Input | `NewInput()` / `NewInputWith(value)` | single-line text input; outlined/filled/ghost, prefix/suffix icons, clearable, masked |
| TextArea | `NewTextArea()` | multi-line editor with auto-grow |
| NumberInput | `NewNumberInput()` | numeric input with steppers and bounds |
| OtpInput | `NewOtpInput(length)` | one-cell-per-character code input |
| Select | `NewSelect(options)` | dropdown list selection with searchable popup |
| Combobox | `NewCombobox(options)` | editable text + popup options |
| Checkbox | `NewCheckbox(label)` | labeled checkbox |
| Radio / RadioGroup | `NewRadio(label)` / `NewRadioGroup(radios...)` | mutually exclusive choice |
| Switch | `NewSwitch()` | on/off switch with optional label |
| Slider | `NewSlider(min, max)` | draggable value slider with optional value display |
| Stepper | `NewStepper(min, max)` | +/- numeric stepper |
| Rating | `NewRating(max)` | star (or custom icon) rating |
| Progress | `NewProgress()` | determinate/indeterminate bar with label |
| Spinner | `NewSpinner()` | spinning loader (canvas) |
| Skeleton | `NewSkeleton()` | static loading placeholder |
| Shimmer | `NewShimmer()` | animated loading placeholder |
| Tabs | `NewTabs(tabs)` | tab bar + per-tab content; line/segmented/pills |
| Table | `NewTable(cols, rows)` | data table: sortable headers, zebra stripes, row selection, virtualized scrolling |
| NavList | `NewNavList(items)` | sidebar navigation menu with nested items |
| Tree | `NewTree(roots)` | recursive tree view with expand/collapse |
| SearchableList | `NewSearchableList(items)` | filterable virtualized list with search box |
| VirtualList | `NewVirtualList(count, rowHeight, render)` | virtualized variable-content list |
| WebView | `NewWebView(url)` | native page view (WebView2 on Windows, WebKitGTK on Linux/X11; script/IPC/history); rendered HTML fallback elsewhere |
| Scrollable | `NewScrollable(content)` | scroll container with themed scrollbars |
| Dialog | `NewDialog(title)` | modal/non-modal dialog with overlay |
| AlertDialog | `NewAlertDialog(title)` | confirmation dialog variant |
| Sheet | `NewSheet(content)` | edge-anchored slide-over panel |
| Popover | `NewPopover(trigger, content)` | anchored floating panel |
| Tooltip | `NewTooltip(trigger, content)` / `NewTooltipText(trigger, text)` | hover tooltip |
| ContextMenu | `NewContextMenu(items)` | right-click menu |
| PopupMenu | `NewPopupMenu()` | popup menu surface: items, checks, links, submenus, keyboard navigation |
| DropdownMenu | `NewDropdownMenu(trigger, menu)` / `Button.DropdownMenu(menu)` | trigger with an anchored popup menu |
| AppMenuBar | `NewAppMenuBar(menus...)` | application menu bar (explicit menus or the window app menu) |
| Alert | `NewAlert(message)` | inline alert; Default/Info/Success/Warning/Danger |
| Notification / Notifications | `NewNotification(title)` / `NewNotifications()` | toast stack with expiry |
| Badge | `NewBadge(label)` | small pill; Primary/Secondary/Danger/Success/Warning/Info/Outline |
| Tag | `NewTag(label)` | removable chip with optional color |
| Avatar / AvatarGroup | `NewAvatar(label)` / `NewAvatarGroup(avatars...)` | initials/image circle with ring, stacked group |
| Kbd | `NewKbd(keys)` | keyboard shortcut chip |
| Label | `NewLabel(text)` | styled text: muted/secondary/mono/title/description |
| Link | `NewLink(text)` | themed link with activation handler |
| Marker | `NewMarker()` | conversation status row: variants, alignment, icon/content slots, spinner/shimmer loading |
| MarkerBar | `NewMarkerBar(color)` | 3px accent rail (primary/danger/success/warning/info/muted) |
| Separator | `NewSeparator()` | divider rule |
| Breadcrumb | `NewBreadcrumb(parts...)` | path breadcrumbs |
| Calendar | `NewCalendar()` | month grid with navigation and selection |
| ColorPicker | `NewColorPicker()` | saturation/hue/alpha picker with hex readout |
| Chart | `NewChart(kind, series)` | line/bar/pie/area chart on a canvas |
| Plot | `NewPlot()` | scatter plot with grid and axes |
| Accordion | `NewAccordion(items...)` | stack of collapsible items (single/multi open) |
| Collapsible | `NewCollapsible(header, body)` | one toggleable section |
| Form / Field | `NewForm(fields...)` / `NewField(label, control)` | labeled form rows with descriptions/errors |
| GroupBox | `NewGroupBox(title)` | titled bordered section |
| DescriptionList | `NewDescriptionList()` | label/value pairs, vertical or horizontal |
| GridLayout | `NewGridLayout(cols)` | explicit cell grid with spans and scroll |
| Resizable | `NewResizablePanelGroup(panels...)` | draggable panel splitters |
| Dock | `NewDock(root)` | dockable panel tree with tabs |
| TitleBar | `NewTitleBar(title)` | window title bar (draggable, controls) |
| Sidebar | `NewSidebar(content...)` | themed sidebar container with icon, offcanvas or no collapse |
| StatusBar | `NewStatusBar()` | bottom status strip |
| Toolbar | `NewToolbar(items...)` | horizontal action strip |
| Command | `NewCommand(items)` | command palette (search + actions) |
| Message / MessageScroller | `NewMessage(text)` / `NewMessageScroller()` | chat message row and tail-following scroller |
| Bubble | `NewBubble(text)` | chat bubble (user/assistant/system) |
| Attachment | `NewAttachment(name)` | file chip with type icon and progress |
| Icon | `NewIcon(name)` | standalone named/path/data icon element with size, color and transform |
| Image | `NewImage(img)` | rounded image element |
| Diff | `NewDiff(lines)` | unified diff renderer (+ `ParseUnifiedDiff`) |
| History / HistoryBar | `NewHistory[T]()` / `NewHistoryBar(h)` | generic undo/redo stack + bar |
| Pagination | `NewPagination(totalPages)` | page selector |
| HoverCard | `NewHoverCard(trigger, content)` | hover-revealed card |
| FocusTrap | `NewFocusTrap(content)` | keeps keyboard focus inside content |
| Root | `NewRoot(content)` | window root wrapper |
| Empty | `NewEmpty(message)` | empty-state block |
| Questionnaire | `NewQuestionnaire(title)` | form of radio questions and text inputs collecting named answers |

## Theming

`theme.Theme` is a flat token struct (Background, Foreground, Border, PrimaryBackground, DangerBackground, SidebarBackground, Chart1..Chart5, radii and font sizes, …). All colors are `color.Hsla`.

```go
// Activate a built-in or embedded theme by name (case-insensitive).
theme.SetByName("Tokyo Night")

// Or set a constructed one.
theme.Set(theme.Dark())

// Per-application override (all windows of one app).
theme.SetForApp(app, theme.Light())

// Read the theme in effect for a window (components call this per frame).
t := theme.Active(w)

// Subscribe to switches; the returned func unsubscribes.
unsubscribe := theme.OnChange(func(t *theme.Theme) { ... })
```

Registry API: `theme.Set`, `theme.SetByName`, `theme.Register`, `theme.Get`, `theme.Themes`, `theme.Global`, `theme.ForApp`, `theme.SetForApp`, `theme.Active`, `theme.OnChange`, `theme.Init`.

Built-in names (registered at package init):

- `Default Light`, `Default Dark` — the default light and dark themes
- `Aurora Light`
- `Ayu Light`, `Ayu Dark`
- `Catppuccin Latte`, `Catppuccin Frappe`, `Catppuccin Macchiato`, `Catppuccin Mocha`
- `Everforest Light`, `Everforest Dark`
- `Flexoki Light`, `Flexoki Dark`
- `Gruvbox Light`, `Gruvbox Dark`
- `Solarized Light`, `Solarized Dark`
- `Tokyo Night`, `Tokyo Storm`, `Tokyo Moon`

Custom themes: build a `&theme.Theme{Name: "Mine", Mode: theme.ModeDark, ...}` (unset tokens are resolved from the palette by `theme.Set`/`theme.Register`), or load a JSON theme file:

```go
themes, err := theme.ParseFile(data) // []byte of the JSON document
if err != nil { ... }
for _, t := range themes {
        theme.Register(t) // or theme.Set(t) to activate immediately
}
```

`theme.ParseDefaultFile` also accepts the bare `{"name", "mode", "colors"}` dialect, and `theme.TokenNames()` lists every settable token key.

## Icons

The full lucide registry (1,800+ icons) is generated into the `icons` package. Names are typed constants:

```go
import "github.com/FlameInTheDark/go-gpui-kit/icons"

icons.Exists(icons.IconCheck)          // bool
icons.SVG(icons.IconSearch)            // raw SVG string at the default size
icons.Inner(icons.IconStar, 16)        // inner markup at a custom size
el := icons.Svg(icons.IconChevronDown, 16, color) // *elements.Svg, recolored
icons.Register(icons.IconName("my-icon"), svgData) // add custom icons
```

Note that `icons.Svg` takes the color explicitly — icons do not inherit text color. Component setters that accept icon names (`Button.Icon`, `NavItem.Icon`, …) take plain strings and convert internally.

## Testing your components

The kit ships a headless platform, so component behavior can be tested without a display — open a headless window, dispatch input, and assert on the framebuffer or scene:

```go
hp := headless.New(geometry.SizePixels(200, 100))
appl := gpui.NewApplication(hp)
handle, err := gpui.OpenWindow[testView](appl, platform.WindowOptions{Title: "t"},
        func(w *gpui.Window, cx *app.Context[testView]) testView { return testView{} })
// ... build the root view, draw, click the headless window, assert.
```

See [docs/usage.md](docs/usage.md) for the full, verified pattern used by `component/button_test.go`.

## Component coverage

Status legend: **Done** = implemented in `component/`; **Adapted** = same feature shipped under a different structure; **Partial** = subset of the full feature set. Components are mapped to Go files below.

| Component | Go file(s) | Status |
| --- | --- | --- |
| accordion | accordion.go | Done |
| alert | alert.go | Done |
| attachment | attachment.go | Done |
| avatar | avatar.go | Done |
| badge | badge.go | Done |
| breadcrumb | breadcrumb.go | Done |
| bubble | bubble.go | Done |
| button | button.go, button_group.go | Done |
| carousel | carousel.go | Done |
| chart | chart.go | Done |
| checkbox | checkbox.go | Done |
| clipboard | clipboard.go | Done |
| collapsible | collapsible.go | Done |
| color_picker | color_picker.go | Done |
| combobox | combobox.go | Done |
| command | command.go | Done |
| description_list | description_list.go | Done |
| dialog | dialog.go, alert_dialog.go, sheet.go | Done |
| diff | diff.go | Done |
| dock | dock.go | Done |
| empty | empty.go | Done |
| form | form.go | Done |
| global_state | — | Adapted (a per-app theme registry provides shared state) |
| grid_layout | grid_layout.go | Done |
| group_box | group_box.go | Done |
| highlighter | highlighter.go | Adapted (built-in tokenizer for go/json/js/python/md; `Highlight` + `CodeBlock`) |
| history | history.go | Done |
| hover_card | hover_card.go | Done |
| input | input.go, textarea.go, number_input.go, otp_input.go, input_group.go | Done |
| kbd | basic.go (Kbd) | Done |
| label | label.go | Done |
| link | basic.go (Link) | Done |
| list | virtual_list.go, searchable_list.go | Adapted |
| live_region | live_region.go | Done |
| marker | marker.go | Done |
| menu | context_menu.go, dropdown_button.go | Adapted |
| message | message.go, message_scroller.go | Done |
| native_menu | — | Adapted (use go-gpui `Window.SetAppMenu` / menubar package) |
| notification | notification.go | Done |
| pagination | pagination.go | Done |
| plot | plot.go | Done |
| popover | popover.go | Done |
| progress | progress.go | Done |
| questionnaire | questionnaire.go | Done |
| radio | radio.go | Done |
| rating | rating.go | Done |
| resizable | resizable.go | Done |
| root | root.go | Done |
| scroll | scrollable.go | Adapted |
| searchable_list | searchable_list.go | Done |
| select | select.go | Done |
| separator | basic.go (Separator) | Done |
| setting | setting.go | Done |
| sheet | sheet.go | Done |
| shimmer | shimmer.go | Done |
| sidebar | sidebar.go | Done |
| skeleton | skeleton.go | Done |
| slider | slider.go | Done |
| speech | — | N/A (platform speech APIs are not implemented) |
| spinner | spinner.go | Done |
| status_bar | status_bar.go | Done |
| stepper | stepper.go | Done |
| switch | switch.go | Done |
| tab | tabs.go | Done |
| table | table.go | Done |
| tag | tag.go | Done |
| text | — | Adapted (go-gpui `elements.Text` + Label) |
| theme | theme package | Done |
| toolbar | toolbar.go | Done |
| tooltip | tooltip_component.go | Done |
| tree | tree.go | Done |
| virtual_list | virtual_list.go | Done |

Additional components: `calendar.go`, `nav_list.go`, `toggle.go`, `toggle_group.go`, `focus_trap.go`, `image.go`.

## License

Apache-2.0; see [LICENSE-APACHE](LICENSE-APACHE). The embedded lucide icon set is ISC-licensed (Lucide contributors, https://lucide.dev).
