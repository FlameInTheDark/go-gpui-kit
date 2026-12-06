# Components reference

Every component in `github.com/FlameInTheDark/go-gpui-kit/component` follows the same contract:

- A **constructor** named after the component (`NewButton`, `NewSelect`, …) returns the component struct.
- Configuration is chained with **fluent setters** that return the component again; plain accessors/mutators (`Disabled()`/`SetDisabled`, `IsOpen()`/`SetOpen`) come in pairs.
- Every struct implements `gpui.Element`; it rebuilds its element tree from current state on each frame and reads colors from `theme.Active(w)`.
- Components with a disabled state satisfy `Disableable` (`Disabled() bool`, `SetDisabled(bool)`); components with an on/off or selection state satisfy `Selectable` (`Selected() bool`, `SetSelected(bool)`).
- Sizes are `component.SizeXs`, `SizeSm`, `SizeMd` (default), `SizeLg`, `SizeXl`.
- Handlers receive the window and must call `w.Refresh()` after mutating state.

Stateful components must be created **once** (outside the render function) so their state survives frames; stateless ones can be built inline. The standalone commands under `examples/` show the pattern for every component below.

Snippets for the ten most-used components are inline: Button, Input, Select, Tabs, Dialog, Table, Sidebar, Chart, Calendar, Popover.

---

## Accordion — stack of collapsible items

`accordion.go` · single-open by default, optional multi-open. · Details: [components/accordion.md](components/accordion.md)

- `type AccordionItem struct { ID string; Title string; Content gpui.Element; Disabled bool }`
- `NewAccordion(items ...AccordionItem) *Accordion`
- Setters: `OpenID(id)`, `MultiOpen()`, `OnToggle(func(id string, open bool, w))`, `Size(Size)`, `Bordered()`

```go
faq := component.NewAccordion(
        component.AccordionItem{ID: "what", Title: "What is it?", Content: elements.NewText("…")},
        component.AccordionItem{ID: "why", Title: "Why fluent setters?", Content: elements.NewText("…")},
).OpenID("what").Bordered()
```

## Alert — inline alert banner

`alert.go` · Details: [components/alert.md](components/alert.md)

- `type AlertVariant int` — `AlertDefault`, `AlertInfo`, `AlertSuccess`, `AlertWarning`, `AlertDanger`
- `NewAlert(message string) *Alert`
- Setters: `Variant(AlertVariant)`, `Title(string)`, `Icon(name string)`, `Content(gpui.Element)`, `Action(gpui.Element)`, `OnClose(func(w))`

## AlertDialog — confirmation dialog

`alert_dialog.go` · Details: [components/alert-dialog.md](components/alert-dialog.md)

- `NewAlertDialog(title string) *AlertDialog`
- Setters: `Description(s)`, `ConfirmLabel(s)`, `CancelLabel(s)`, `Variant(string)`, `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `Size(width)`, `Modal(v)`, `OnOpenChange`, `OnConfirm(func(w))`, `OnCancel(func(w))`

## AppMenuBar — application menu bar

`app_menu_bar.go` · Details: [components/app-menu-bar.md](components/app-menu-bar.md) · Example: `examples/menu`

- `type AppMenu struct { Name string; Menu *PopupMenu }` — `NewAppMenu(name, menu)`, `NewAppMenuFromItems(name, items...)`
- `NewAppMenuBar(menus ...AppMenu) *AppMenuBar` — with no menus it reads the window's application menu (`Window.SetAppMenu`); `Menus(...)` sets explicit entries; `Reload()` drops cached popups; `SelectedIndex()`; `SyncToWindow(w)` converts back to `gpui.Menu`
- Heading click toggles its popup, hovering another heading while a menu is open switches, Left/Right inside an open menu move between menus, Escape/outside-press closes and restores focus

## Attachment — file chip

`attachment.go` · Details: [components/attachment.md](components/attachment.md)

- `NewAttachment(name string) *Attachment`
- Setters: `FileType(kind string)` (pdf/image/code/text/…), `Size(size string)`, `OnRemove(func(w))`, `OnOpen(func(w))`, `Uploading(fraction float32)`

## Avatar / AvatarGroup — initials or image circle

`avatar.go` · Details: [components/avatar.md](components/avatar.md) · Details: [components/avatar-group.md](components/avatar-group.md)

- `NewAvatar(label string) *Avatar` — `Image(image.Image)`, `Size(px)`, `Ring(bool)`, `BorderColor(c)`
- `NewAvatarGroup(avatars ...*Avatar) *AvatarGroup` — `Max(n)`, `Size(px)`

## Badge — small pill

`badge.go` · Details: [components/badge.md](components/badge.md)

- `type BadgeVariant int` — `BadgePrimary`, `BadgeSecondary`, `BadgeDanger`, `BadgeSuccess`, `BadgeWarning`, `BadgeInfo`, `BadgeOutline`
- `NewBadge(label string) *Badge`
- Setters: `Variant`, `Size`, `Icon(name string)`, `OnClick(func(gpui.ClickEvent, w))`

## Breadcrumb — path trail

`breadcrumb.go` · Details: [components/breadcrumb.md](components/breadcrumb.md)

- `NewBreadcrumb(parts ...string) *Breadcrumb`
- Setters: `OnPart(func(index int, w))`, `Separator(s string)`, `Size(Size)`

## Bubble — chat bubble

`bubble.go` · Details: [components/bubble.md](components/bubble.md)

- `type BubbleVariant int` — `BubbleUser` (right, primary fill), `BubbleAssistant` (left, muted), `BubbleSystem` (centered)
- `NewBubble(text string) *Bubble`
- Setters: `Variant`, `Author(string)`, `Timestamp(string)`, `MaxWidth(w)`, `Color(c)`

## Button — push button

`button.go` · Details: [components/button.md](components/button.md)

- `type ButtonVariant int` — `ButtonPrimary`, `ButtonSecondary`, `ButtonDanger`, `ButtonOutline`, `ButtonGhost`, `ButtonLink`, `ButtonText`
- `NewButton(label string) *Button`
- Setters: `Variant`, `Size`, `Label(string)`, `Child(gpui.Element)`, `Icon(name)`, `IconRight(name)`, `OnClick(func(gpui.ClickEvent, w))`, `OnPress(func(w))`, `Selected(bool)`, `Loading(bool)`, `Tooltip(text)`, `ID(gpui.ElementId)`, `Compact()`, `Bold()`, `TextColor(c)`, `BgColor(c)`, `Border(bool)`, `Disabled() bool` / `SetDisabled(bool)`
- An empty label turns the button into an icon-only button; while `Loading` the icon area shows a pulsing loader and clicks are swallowed.

```go
save := component.NewButton("Save changes").
        Variant(component.ButtonPrimary).
        Icon("save").
        Size(component.SizeLg).
        Tooltip("Write the buffer to disk").
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
                saved = true
                w.Refresh()
        })

iconBtn := component.NewButton("").Icon("plus").Variant(component.ButtonOutline)
disabled := component.NewButton("Nope")
disabled.SetDisabled(true)

group := component.NewButtonGroup(b1, b2, b3) // joined corners
```

## ButtonGroup — joined buttons

`button_group.go` · Details: [components/button-group.md](components/button-group.md)

- `NewButtonGroup(buttons ...*Button) *ButtonGroup` — renders the buttons in a row with shared edge corners.

## Calendar — month grid

`calendar.go` (Go-side extra) · Details: [components/calendar.md](components/calendar.md)

- `NewCalendar() *Calendar` — shows the current month, English weekday names.
- Setters: `Month(m int)`, `Year(y int)`, `SetDate(y, m, d)`, `Date() (y, m, d)`, `SelectedDay(d int)`, `OnSelect(func(y, m, d int, w))`, `Language(l string)`, `ShowHeader(bool...)`, `Width(v)`

```go
cal := component.NewCalendar().Width(300).
        OnSelect(func(y, m, d int, w *gpui.Window) {
                selected = fmt.Sprintf("%04d-%02d-%02d", y, m, d)
                w.Refresh()
        })
```

## Carousel — sliding child pages

`carousel.go` · Details: [components/carousel.md](components/carousel.md)

- `NewCarousel(children ...gpui.Element) *Carousel`
- Setters: `WithLoop(bool)`, `AutoScroll(intervalMS int)`, `ShowDots(bool)`, `OnChange(func(ix int, w))`, `ScrollTo(ix)`, `Current() int`, `Left()`, `Right()`

## Chart — line / bar / pie / area

`chart.go` · Details: [components/chart.md](components/chart.md)

- `type ChartType int` — `ChartLine`, `ChartBar`, `ChartPie`, `ChartArea`
- `type ChartPoint struct { Label string; Value float32 }`
- `type ChartSeries struct { Name string; Points []ChartPoint; Color gc.Hsla }` — unset `Color` cycles the theme's Chart1..Chart5 palette
- `NewChart(kind ChartType, series []ChartSeries) *Chart`
- Setters: `Width`, `Height`, `Padding`, `ShowGrid(bool...)`, `ShowAxes(bool...)`, `ShowLegend(bool...)`, `ShowValues(bool...)`, `MaxValue`, `GridLines(n)`

```go
chart := component.NewChart(component.ChartLine, []component.ChartSeries{
        {Name: "Revenue", Points: []component.ChartPoint{
                {Label: "Jan", Value: 12}, {Label: "Feb", Value: 18},
        }},
}).Width(340).Height(180).ShowLegend(true).ShowGrid(true)
```

## Checkbox — labeled checkbox

`checkbox.go` · Details: [components/checkbox.md](components/checkbox.md)

- `NewCheckbox(label string) *Checkbox`
- Setters: `Checked(bool)`, `IsChecked()`, `SetChecked(bool)`, `Selected()/SetSelected()` (Selectable), `OnChange(func(checked bool, w))`, `Size`, `LabelRight()`, `IndicatorSize(v)`

## Clipboard — copy button

`clipboard.go` · Details: [components/clipboard.md](components/clipboard.md)

- `CopyToClipboard(w *gpui.Window, text string)` — writes through the window's platform backend.
- `ClipboardButton(label string, getText func(w) string, onCopied func(w)) *elements.Div` — ghost icon button that swaps to a check + "Copied" label for ~2 s.

## Collapsible — single toggleable section

`collapsible.go` · Details: [components/collapsible.md](components/collapsible.md)

- `NewCollapsible(header string, body gpui.Element) *Collapsible`
- Setters: `Open(bool)`, `IsOpen()`, `SetOpen(bool)`, `OnToggle(func(open bool, w))`, `Chevron()`

## ColorPicker — saturation / hue / alpha picker

`color_picker.go` · Details: [components/color-picker.md](components/color-picker.md)

- `NewColorPicker() *ColorPicker`
- Setters: `Color(c)` (fluent), `SetColor(c)`, `Current() gc.Hsla`, `OnChange(func(c gc.Hsla, w))`, `ShowHex(bool...)`, `Width(v)`, `HexString() string`

## Combobox — editable input with options popup

`combobox.go` · Details: [components/combobox.md](components/combobox.md)

- `NewCombobox(options []SelectOption) *Combobox`
- Setters: `Text()`, `SetText`, `Value(v)`, `OnChange(func(text string, w))`, `OnSelect(func(SelectOption, w))`, `Placeholder`, `Size`, `Width`, `Open(bool)`/`IsOpen()`

## Command — command palette

`command.go` · Details: [components/command.md](components/command.md)

- `type CommandItem struct { ID, Title, Description, Icon, Group string; Keywords []string; Disabled bool; OnSelect func(w) }`
- `NewCommand(items []CommandItem) *Command`
- Setters: `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `OnOpenChange`, `Placeholder`, `Width`, `Height`, `Query()`, `SetQuery`, `FilteredItems()`
- Keyboard navigation (arrows, enter, escape) is built in.

## ContextMenu — right-click menu

`context_menu.go` · Details: [components/context-menu.md](components/context-menu.md) · Example: `examples/context_menu`

- `type MenuItem struct { Label, Icon, Keystroke, Href string; Element gpui.Element; Action any; Disabled, Danger, Selected, ShowCheck, Checked, Separator bool; Children []MenuItem; OnSelect func(w) }` — converts to a PopupMenuItem (`Children` = submenu, `Href` = link via `Window.OpenURL`, `Action` = typed action, `Element` = custom row content)
- `NewContextMenu(items []MenuItem) *ContextMenu` — backed by a cached PopupMenu (full keyboard navigation, focus capture/restore, outside/Escape dismissal, scroll containment); an empty menu never opens, so nested triggers fall through innermost-first
- Setters: `Content(e)` / `Children(es...)` — the wrapped content opens the menu on right-press or long-press touch; `Open(bool)`/`IsOpen()`/`SetOpen`, `OnOpenChange`, `Width`, `Anchor(style.AnchorCorner)`, `Popup()` (the cached PopupMenu for scrollable/check-side/etc.)

## DescriptionList — label/value pairs

`description_list.go` · Details: [components/description-list.md](components/description-list.md)

- `NewDescriptionList() *DescriptionList`
- Setters: `Item(label, value string)`, `ItemElement(label string, value gpui.Element)`, `Horizontal()`, `Bordered()`

## Dialog — modal dialog

`dialog.go` · Details: [components/dialog.md](components/dialog.md)

- `NewDialog(title string) *Dialog`
- Setters: `Content(gpui.Element)`, `Footer(gpui.Element)`, `Description(s)`, `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `Size(width float32)`, `Modal(bool)`, `OnOpenChange(func(open bool, w))`, `OnClose(func(w))`
- The dialog element is embedded permanently; while closed it renders nothing, while open it draws the dimming overlay + centered panel. A modal overlay dismisses on click.

```go
dlg := component.NewDialog("Delete chart?").
        Description("This cannot be undone.").
        Content(elements.NewText("Quarterly revenue (2026-Q1)")).
        Modal(true).Size(420)

cancel := component.NewButton("Cancel").Variant(component.ButtonGhost).
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { dlg.SetOpen(false); w.Refresh() })
del := component.NewButton("Delete").Variant(component.ButtonDanger).
        OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { dlg.SetOpen(false); w.Refresh() })
dlg.Footer(elements.NewDiv().Flex().JustifyEnd().Gap_2().Child(cancel).Child(del))

// Elsewhere: openBtn.OnClick → dlg.SetOpen(true); w.Refresh()
```

## Diff — unified diff renderer

`diff.go` · Details: [components/diff.md](components/diff.md)

- `type DiffLine struct { Kind string; Text string }` — kinds `context`, `add`, `del`, `hunk` (`DiffHunk` et al.)
- `ParseUnifiedDiff(text string) []DiffLine`
- `NewDiff(lines []DiffLine) *Diff` — `ShowLineNumbers()`, `WordWrap()`, `FontSize(v)`, `Width`, `Height`, `Highlight(bool...)`

## Dock — dockable panel tree

`dock.go`, `dock_layout.go`, `dock_state.go`, `dock_render.go` · Details: [components/dock.md](components/dock.md)

- `type DockArea` — a center region plus optional left, bottom and right docks,
  each a resizable tree of tab groups.
- `NewDockArea() *DockArea` — `Width`, `Height`, `Version`, `OnLayoutChanged`,
  `OnPanelRemoved`.
- Panels: `DockPanel{ID, Name, Title, Icon, Closable, Hidden, Content, OnActivate, OnDeactivate, Zoomable}`;
  `RegisterPanel(*DockPanel) PanelID`, `UnregisterPanel`, `Panel`, `Panels`.
- Regions: `Center`, `SetCenter`, `DockTree`, `SetDock`, `RemoveDock`,
  `SetDockSize`, `DockSize`, `IsDockOpen`, `IsDockCollapsible`,
  `SetDockCollapsible`, `IsDockLocked`, `SetDockLocked`, `ToggleDock`.
- Panels in regions: `AddPanel(panel, placement, w)`, `MovePanel`,
  `ClosePanel`, `CloseFocusedPanel`. Placement values are `DockCenter`,
  `DockLeft`, `DockBottom`, `DockRight`.
- Zoom: `ToggleZoom(node, w)`, `ToggleZoomActive(w)`, `ZoomedNode`,
  `FocusedNode`.
- Persistence: `Dump() DockAreaState`, `Load(DockAreaState) error`; the state
  types (`DockAreaState`, `DockState`, `PanelState`, `PanelInfo`) implement the
  persisted JSON schema.
- Layout algebra (`dock_layout.go`): `NodeID`, `PanelID`, `PaneNode`,
  `PaneTree`, `RootKind` (`RootKindSplit`, `RootKindAny`), `InsertTarget`,
  `TabsTarget`, `SplitTarget`, `Placement`; `InsertPanel`, `RemovePanel`,
  `MovePanel`, `Split`, `SetActive`, `SetSizes`, `AdoptSizes`, `Normalize`.
- Builder: `TabsLayout()`, `HSplit()`, `VSplit()` with `Panel(...)`,
  `Child(layout, size)`, `Build()` and `Tree(rootKind)`.
- Shortcuts: `shift-escape` toggles zoom; `ctrl-w` closes the focused group's
  displayed panel.
- Tab drags move a panel into another group or split it against an edge
  (left/right/top/bottom 35% zones); dropping on the strip past the last tab
  appends it. Overflowing tab strips pan with the mouse wheel. Split grips and
  dock grips resize.

## DropdownButton — button with popup menu

`dropdown_button.go` · Details: [components/dropdown-button.md](components/dropdown-button.md)

- `type DropdownItem struct { Label, Icon string; OnSelect func(w); Disabled, Separator bool }`
- `NewDropdownButton(label string) *DropdownButton`
- Setters: `Items(items ...DropdownItem)`, `Variant`, `Size`, `Open(bool)`/`IsOpen()`, `OnOpenChange`

## DropdownMenu — trigger with popup menu

`dropdown_menu.go` · Details: [components/dropdown-menu.md](components/dropdown-menu.md) · Example: `examples/menu`

- `NewDropdownMenu(trigger gpui.Element, menu *PopupMenu) *DropdownMenu` — clicking the trigger toggles the popup; `Button.DropdownMenu(menu)` is the upstream-shaped shorthand (the button's earlier `OnClick` handler is chained)
- Setters: `Anchor(style.AnchorCorner)` (default TopLeft, below the trigger), `Open(bool)` (controlled), `IsOpen()`, `OnOpenChange(func(open bool, w))`, `Menu()`, `Trigger()`
- Opening captures the focused handle and focuses the menu; activation/Escape/outside-press closes and restores focus

## Empty — empty state

`empty.go` · Details: [components/empty.md](components/empty.md)

- `NewEmpty(message string) *Empty` — `Icon(name)`, `Description(s)`, `Action(el)`, `Height(v)`

## Editor — code editor surface

`editor.go` · Details: [components/editor.md](components/editor.md)

- `NewEditor(language, value string) *Editor` — line-number gutter, syntax coloring, caret/selection, multi-cursor, columnar selection, folding, soft wrap, search/replace, completion/code-action/definition providers, diagnostics
- Setters: `LineNumbers(bool)`, `IndentGuides(bool)`, `SoftWrap(bool)`, `Folding(bool)`, `ShowWhitespaces(bool)`, `ReadOnly(bool)`, `TabSize(n)`, `ScrollBeyond(n)`, `Placeholder(s)`, `Language(s)`, `OnChange(func(value string, w))`
- Content/caret: `Text()`, `SetValue(v)`, `Value(v)`, `ApplyEdit(start, end, replacement)`, `CursorPosition()`, `SetCursorPosition(line, col)`, `Select(start, end)`, `Selection() (string, bool)`
- Search: `Search(query, caseInsensitive)`, `SearchNext()`, `SearchPrevious()`, `ReplaceSearch(replacement, w)`, `ReplaceAllSearch(replacement, w)`, `CloseSearch()`
- Folding: `FoldAll()`, `UnfoldAll()`, `SetFolded(line, bool)`, `Folded(line)`; providers: `SetCompletionProvider`, `SetCodeActionProvider`, `SetDefinitionProvider`, `SetInlineProvider`, `SetDiagnostics`/`Diagnostics()`
- `Focus(w)`, `FocusHandle()`; create once outside the render function (stateful)

## FocusTrap — Tab focus container

`focus_trap.go` · Details: [components/focus-trap.md](components/focus-trap.md)

- `NewFocusTrap(content gpui.Element) *FocusTrap` — while active (default), Tab/Shift+Tab cycle focus inside the content and Escape fires `OnEscape` instead of bubbling
- Setters: `Active(bool)`, `OnEscape(func(w))`; `Focus() gpui.FocusHandle` returns the container handle

## Form / Field — labeled form rows

`form.go` · Details: [components/form.md](components/form.md) · Details: [components/form-field.md](components/form-field.md)

- `NewField(label string, control gpui.Element) *Field` — `Description(s)`, `Required()`, `Error(s)`, `Horizontal()`
- `NewForm(fields ...*Field) *Form` — `OnSubmit(func(w))`, `SubmitLabel(s)`

## Grid — explicit cell grid

`grid_layout.go` · Details: [components/grid.md](components/grid.md)

- `type GridCellKey = [2]int` (row, col)
- `NewGridLayout(cols int) *GridLayout`
- Setters: `Rows(n)`, `ColWidths([]float32)`, `RowHeights([]float32)`, `Gap(v)`, `Cell(row, col int, e gpui.Element)`, `Cells(map[GridCellKey]gpui.Element)`, `HScroll()`, `VScroll()`

## GroupBox — titled section

`group_box.go` · Details: [components/group-box.md](components/group-box.md)

- `NewGroupBox(title string) *GroupBox` — `Content(e)`, `Description(s)`, `Padding(v)`, `Border(bool)`

## History / HistoryBar — undo-redo stack

`history.go` · Details: [components/history.md](components/history.md)

- `NewHistory[T any]() *History[T]` — `Push(state)`, `Undo() (T, bool)`, `Redo()`, `CanUndo()`, `CanRedo()`, `Len()`, `Limit(n)`, `Clear()`
- `NewHistoryBar[T any](h *History[T]) *HistoryBar[T]` — undo/redo button bar; `OnStateChange(func(state T, w))`

## HoverCard — hover-revealed card

`hover_card.go` · Details: [components/hover-card.md](components/hover-card.md)

- `NewHoverCard(trigger, content gpui.Element) *HoverCard`
- Setters: `Placement(s)`, `Offset(v)`, `OpenDelayMS(ms)`, `HideDelayMS(ms)`, `Open(bool)`/`IsOpen()`/`SetOpen`, `OnOpenChange`

## Icon — standalone icon element

`icon.go` · Details: [components/icon.md](components/icon.md)

- `NewIcon(name icons.IconName) *Icon`, `IconFromPath(path string) *Icon`, `IconFromData(data []byte) *Icon`, `EmptyIcon() *Icon` — named, asset-path, raw-SVG and empty sources (setters `Path`, `Data`, `Name` replace the source)
- Setters: `Size(Size)` (12/14/16/24/28px steps), `Px(v)` explicit pixels, `TextColor(c)`/`Color(c)`, `Rotate(radians)`, `Transform(elements.Transformation)`, `StyleRef()` refinement (explicit style size wins over Px/Size/theme font size)
- `SetIconResolver(func(path string) string)` / `ResolveIconPath(path)` — global source-resolution hook (named icons resolve by name, path icons by path; data icons are not resolved). Unlike upstream, kit-internal control icons do not go through the resolver.

## Image — image element

`image.go` · Details: [components/image.md](components/image.md)

- `NewImage(img image.Image) *Image`
- Setters: `Fit(mode string)`, `Width`, `Height`, `Rounded(v)`, `Grayscale(bool)`, `Border(bool)`, `Caption(s)`

## Input — single-line text input

`input.go` · Details: [components/input.md](components/input.md)

- `type InputVariant int` — `InputOutlined`, `InputFilled`, `InputGhost`
- `NewInput() *Input`, `NewInputWith(value string) *Input`
- Setters: `Placeholder`, `Value(v)`, `Text() string`, `SetText(s)`, `Variant`, `Size`, `Width`, `FillWidth()`, `Flat()`, `Prefix(e)`, `Suffix(e)`, `Icon(name)`, `Clearable()`, `Masked()`, `ReadOnly()`, `Tooltip`, `Focus(h)`, `OnKeyDown`, `OnChange(func(value string, w))`, `OnPressEnter(func(w))`, `Disabled()/SetDisabled`
- Touch selection: a long press selects the word under the finger and leaves grab handles plus an edit menu (Cut/Copy/Paste/Select All as they apply) floating above it; drag a handle to move that end (handles swap when dragged past each other), click the selected text to bring the menu back, click elsewhere, type, or press Escape to drop the handles. Handles hide while another control holds focus.

```go
mail := component.NewInputWith("ada@example.com").
        Placeholder("you@example.com").
        Icon("mail").
        Clearable().
        OnChange(func(value string, w *gpui.Window) { current = value })

masked := component.NewInput().Placeholder("Password").Masked()
```

## InputGroup — input with addons

`input_group.go` · Details: [components/input-group.md](components/input-group.md)

- `NewInputGroup() *InputGroup` — `Leading(e)`, `Trailing(e)`, `Field(e)`

## Kbd — keyboard shortcut chip

`basic.go` · Details: [components/kbd.md](components/kbd.md)

- `NewKbd(keys string) *Kbd` — `Keys(s)`

## Label — styled text

`label.go` · Details: [components/label.md](components/label.md)

- `NewLabel(text string) *Label`
- Setters: `Size`, `Color(c)`, `Muted()`, `Secondary()`, `Bold()`, `SemiBold()`, `Mono()`, `Title()`, `Description()`, `Strikethrough()`, `Underline()`, `Truncate()`, `TextAlign(align string)`

## Link — themed link

`basic.go` · Details: [components/link.md](components/link.md)

- `NewLink(text string) *Link` — `OnOpen(func(w))`

## Marker / MarkerBar - conversation rows and accent rails

`marker.go`, `basic.go` · Details: [components/marker.md](components/marker.md)

`Marker` is a compact conversation/system row (the compact conversation marker):

- `NewMarker() *Marker`
- Setters: `ID(id)`, `Variant(MarkerPlain|MarkerSeparator|MarkerBorder)`, `Alignment(MarkerAlignStart|MarkerAlignCenter|MarkerAlignEnd)`, `Loading(bool)`, `LoadingStyle(MarkerSpinner|MarkerShimmer)`, `Icon(*MarkerIcon)`, `Content(*MarkerContent)`, `Child(e)`, `Children(es...)`, `TextColor(c)`, `SeparatorColor(c)`, `BorderColor(c)`
- `NewMarkerIcon() *MarkerIcon` - `Child(e)`, `Children(es...)`
- `NewMarkerContent() *MarkerContent` - `Text(s)`, `Child(e)`, `Children(es...)`

`MarkerBar` is the 3px accent rail used by lists and navigation:

`basic.go`

- `NewMarkerBar(color string) *MarkerBar` - color kinds: `"primary"`, `"danger"`, `"success"`, `"warning"`, `"info"`, `"muted"`; `Color(kind)`

## Message / MessageScroller — chat rows

`message.go`, `message_scroller.go` · Details: [components/message.md](components/message.md)

- `NewMessage(text string) *Message` — `Author`, `AvatarLabel`, `Timestamp`, `Reactions([]string)`, `OnReaction(func(emoji, w))`, `Edited()`, `Actions([]gpui.Element)`, `MaxWidth`
- `NewMessageScroller() *MessageScroller` — `Add(e)`, `Count()`, `AtBottom()`, `ScrollToBottom()`, `Follow(bool)`, `Reverse(bool)`, `Spacing`, `Padding`, `OnScroll`, `List() *elements.List`

## NavList — sidebar navigation menu

`nav_list.go` · Details: [components/nav-list.md](components/nav-list.md)

- `type NavItem struct { ID, Label, Icon, Badge string; Disabled bool; Children []NavItem }`
- `NewNavList(items []NavItem) *NavList`
- Setters: `ActiveID(id)`, `Active()`, `SetActive(id)`, `OnChange(func(id string, w))`, `Size`, `Bordered()`
- One nesting level per `Children` depth; the active row gets an accent marker.

## Notification / Notifications — toasts

`notification.go` · Details: [components/notification.md](components/notification.md)

- `NewNotification(title string) *Notification` — `Message(s)`, `Variant(AlertVariant)`, `Icon(name)`, `Duration(ms)`, `OnClose(func(w))`, `Action(label, f)`
- `NewNotifications() *Notifications` — `Add(n)`, `Remove(n)`, `Count()`, `OnExpiry(f)`; embed the stack once near the window root.

## NumberInput — numeric input with steppers

`number_input.go` · Details: [components/number-input.md](components/number-input.md)

- `NewNumberInput() *NumberInput`
- Setters: `Value(float64)`, `Number() float64`, `Min`, `Max`, `Step`, `Precision(int)`, `OnChange`, plus the shared Input setters (size/width/disabled).

## OTP input — per-cell code entry

`otp_input.go` · Details: [components/otp-input.md](components/otp-input.md)

- `NewOtpInput(length int) *OtpInput`
- Setters: `Value(v string)`, `Text() string`, `Masked()`, `Size`, `Focus(h)`, `OnChange`, `OnKeyDown`

## Pagination — page selector

`pagination.go` · Details: [components/pagination.md](components/pagination.md)

- `NewPagination(totalPages int) *Pagination`
- Setters: `Page(v)`, `Current()`, `SetPage(v)`, `OnChange(func(page int, w))`, `SiblingCount(v)`, `Size`

## Plot — scatter plot

`plot.go` · Details: [components/plot.md](components/plot.md)

- `NewPlot() *Plot` — `Points([]ChartPoint)`, `XRange(min, max)`, `YRange(min, max)`, `PointSize(v)`, `Color(c)`, `ShowGrid(bool...)`, `ShowAxes(bool...)`, `Width`, `Height`

## PopupMenu — popup menu surface

`popup_menu.go` · Details: [components/popup-menu.md](components/popup-menu.md) · Example: `examples/menu`

- `type PopupMenuItem` — constructors `NewPopupMenuItem(label)`, `NewPopupMenuLink(label, href)`, `PopupMenuElementItem(el)`, `NewPopupMenuSubmenu(label, menu)`, `NewPopupMenuLabel(label)`, `PopupMenuSeparatorItem()`; setters `Icon`, `Keystroke`, `Disabled(bool)`, `Checked(bool)`, `Checkable(bool)`, `Danger()`, `Action(any)`, `OnClick(func(ev, w))`, `OnSelect(func(w))`, `AccessibilityLabel`, `Element`, `Submenu`
- `NewPopupMenu() *PopupMenu` — `Item(it)` / `Items(...)` / `Rebuild(...)`; builders `Menu(label, action)`, `MenuWithIcon[AndDisabled]`, `MenuWithCheck[AndDisabled]`, `MenuWithDisabled`, `MenuWithEnable`, `Label(s)`, `Link[WithDisabled|WithIcon]`, `Separator()` (deduped), `Submenu(label, menu)` / `SubmenuWithIcon`, `MenuElement[WithDisabled|WithIcon|WithCheck]`
- Setters: `MinW`/`MaxW`/`MaxH` (defaults 128 / 500 / half-window capped 450), `Scrollable(bool)`, `CheckSide(SideLeft|SideRight)`, `ExternalLinkIcon(bool)`, `Size(Size)`, `AccessibilityLabel`, `ActionContext(handle)`, `SetPreviousFocus`, `SetTriggerFocus`, `Open(bool)`/`IsOpen()`/`SetOpen`, `OnDismiss`, `FocusHandle()`, `SelectedIndex()`, `StyleRef()`
- Keyboard: Up/Down move (skipping separators/labels/disabled, wrapping), Right/Enter open submenus, Left returns, Enter activates, Escape dismisses the whole chain and restores focus; hover highlights; link items open via `Window.OpenURL`

```go
menu := component.NewPopupMenu().
        MenuWithIcon("Save", "save", SaveAction{}).
        Separator().
        Item(component.NewPopupMenuItem("Delete").Danger().OnSelect(func(w *gpui.Window) { /* ... */ }))
dropdown := component.NewButton("File").DropdownMenu(menu)
```

## Popover — anchored floating panel

`popover.go` · Details: [components/popover.md](components/popover.md)

- `NewPopover(trigger, content gpui.Element) *Popover`
- Setters: `Open(bool)`, `IsOpen()`, `SetOpen(bool)`, `OnOpenChange`, `Placement("bottom"|"top"|"left"|"right")`, `Offset(v)`, `Width(v)`, `TriggerOnClick(bool)`
- By default the popover toggles itself when the trigger is clicked.

```go
pop := component.NewPopover(
        component.NewButton("Options").Variant(component.ButtonOutline).IconRight("chevron-down"),
        elements.NewDiv().FlexCol().Gap_2().
                Child(component.NewLabel("Anchored to the trigger")).
                Child(component.NewSwitch().Label("Autosave")),
).Placement("bottom").Width(260)
```

## Progress — progress bar

`progress.go` · Details: [components/progress.md](components/progress.md)

- `NewProgress() *Progress` — `Value(v float32)` in 0..100 (negative = indeterminate), `Number()`, `SetValue`, `Label(s)`, `ShowPercent()`, `Color(c)`, `TrackColor(c)`, `Size`, `Width`

## Questionnaire — question form

`questionnaire.go` · Details: [components/questionnaire.md](components/questionnaire.md)

- `NewQuestionnaire(title string) *Questionnaire`
- Setters: `AddQuestion(id, label string, options ...string)` (radio row), `AddTextInput(id, label string)`, `OnSubmit(func(answers map[string]string, w))`, `SubmitLabel(s)`, `SetAnswer(id, value)`, `Answers() map[string]string`

## Radio / RadioGroup — exclusive choice

`radio.go` · Details: [components/radio.md](components/radio.md)

- `NewRadio(label string) *Radio` — `Checked`, `IsChecked`, `SetChecked`, `Selected()/SetSelected()`, `OnChange(func(checked bool, w))`, `Group(name)`, `Size`
- `NewRadioGroup(radios ...*Radio) *RadioGroup` — `Add(r)`, `Vertical()`, `OnChange(func(selected int, w))`, `SelectedIndex()`, `SetSelectedIndex(ix)`

## Rating — star rating

`rating.go` · Details: [components/rating.md](components/rating.md)

- `NewRating(max int) *Rating` — `Value(float32)`, `Number()`, `SetValue`, `OnChange(func(v float32, w))`, `ReadOnly()`, `Icon(name string)`, `Size`

## Resizable — panel splitters

`resizable.go` · Details: [components/resizable.md](components/resizable.md)

- `type ResizablePanel struct { ID string; Content gpui.Element; Size float32; Min, Max float32 }`
- `NewResizablePanelGroup(panels ...ResizablePanel) *ResizablePanelGroup`
- Setters: `Direction("h"|"v")`, `OnResize(func(sizes []float32, w))`, `HandleWidth(w)`, `Sizes()`, `SetSize(id, size)`

## Root — window root wrapper

`root.go` · Details: [components/root.md](components/root.md)

- `NewRoot(content gpui.Element) *Root` — `WindowBorder()`, `Rounded()`

## Scrollable — scroll container

`scrollable.go` · Details: [components/scrollable.md](components/scrollable.md)

- `NewScrollable(content gpui.Element) *Scrollable`
- Setters: `Height`, `Width`, `Vertical()`, `Horizontal()`, `Both()`, `ScrollbarWidth(w)`, `FollowBottom()`, `OnScroll(func(offset, w))`, `ScrollOffset()`, `Handle() *elements.ScrollHandle`

## SearchableList — filterable list

`searchable_list.go` · Details: [components/searchable-list.md](components/searchable-list.md)

- `type ListItem struct { ID, Label, Icon, Description string; Disabled bool; Data any }`
- `NewSearchableList(items []ListItem) *SearchableList`
- Setters: `Placeholder(v)`, `OnSelect(func(item ListItem, w))`, `SelectedID(id)`, `Filter(v)`, `FilteredItems()`, `Width`, `Height`, `Size`

## Select — dropdown selection

`select.go` · Details: [components/select.md](components/select.md)

- `type SelectOption struct { Value, Label, Icon string; Disabled bool }`
- `NewSelect(options []SelectOption) *Select`
- Setters: `Value(v)`, `Text() string`, `SetValue(v)`, `Placeholder`, `OnChange(func(value string, w))`, `Size`, `Width`, `Open(bool)`/`IsOpen()`

```go
city := component.NewSelect([]component.SelectOption{
        {Value: "berlin", Label: "Berlin"},
        {Value: "tokyo", Label: "Tokyo", Icon: "map-pin"},
        {Value: "offgrid", Label: "Off-grid", Disabled: true},
}).Placeholder("Choose a city").Width(230).
        OnChange(func(value string, w *gpui.Window) {
                chosen = value
                w.Refresh()
        })
```

## Setting — settings row

`setting.go` · Details: [components/setting.md](components/setting.md)

- `NewSetting(label string) *Setting` — `Description(desc)`, `Control(e)`, `Bordered()`, `Disabled()`
- `SettingsGroup(title string, rows ...gpui.Element) *elements.Div`

## Sheet — edge slide-over panel

`sheet.go` · Details: [components/sheet.md](components/sheet.md)

- `NewSheet(content gpui.Element) *Sheet` — `Side("left"|"right"|…)`, `Width`, `Height`, `Title`, `Open`/`IsOpen`/`SetOpen`, `OnOpenChange`

## Sidebar — sidebar container

`sidebar.go` · Details: [components/sidebar.md](components/sidebar.md)

- `NewSidebar(content ...gpui.Element) *Sidebar` — content children are usually `SidebarGroup` values.
- Setters: `ID(id)`, `Side(e)` (`SideLeft`/`SideRight`), `Header(e)`, `Footer(e)`, `Width(v)`, `Collapsed(bool)`, `IsCollapsed()`, `Collapsible(SidebarCollapseIcon|SidebarCollapseOffcanvas|SidebarCollapseNone)`
- The default width is 255px and the icon-collapsed rail is 48px; both include the 1px content-facing border. Width changes animate over 200ms. In offcanvas mode the wrapper shrinks to zero and the content unmounts when the transition finishes.
- `SidebarHeader` / `SidebarFooter` — full-width padded rows with an accent hover/selected state: `NewSidebarHeader()`, `NewSidebarFooter()`, `Child`, `Children`, `Selected(bool)`.
- `SidebarGroup` — a labeled group whose label and suffix hide in the icon rail: `NewSidebarGroup(label)`, `Child`, `Children`, `Suffix(func(*gpui.Window) gpui.Element)`, `Collapsed(bool)`.
- `SidebarMenu` — a vertical menu with an 8px gap between rows: `NewSidebarMenu()`, `Child(*SidebarMenuItem)`, `Children(...)`, `Collapsed(bool)`. A row records keyboard focus when clicked; Up/Down/Home/End move, Right opens or enters a submenu, Left closes or returns to the parent, and Enter/Space activate the focused row. The menu exposes menu/menu-item roles with selected, expanded and disabled state, and paints a focus ring for keyboard navigation.
- `SidebarMenuItem` — `NewSidebarMenuItem(label)`, `Icon(name)`, `AccessibilityLabel(label)`, `Active(bool)`, `Disabled(bool)`, `OnClick(func(ev, w))`, `DefaultOpen(bool)`, `Open(bool)`, `IsOpen()`, `ClickToOpen(bool)`, `ClickToToggle(bool)`, `Child`/`Children` (submenu), `Suffix(f)`. Keep menu and item instances across frames so submenu and focus state persist.
- `SidebarToggleButton` — `NewSidebarToggleButton()`, `Collapsed(bool)`, `Side(Side)`, `AccessibilityLabel(label)`, `OnClick(func(ev, w))`; the icon points at the collapsing edge.

```go
menu := component.NewSidebarMenu().Children(
        component.NewSidebarMenuItem("Dashboard").Icon("layout-dashboard").Active(true),
        component.NewSidebarMenuItem("Inbox").Icon("inbox"),
        component.NewSidebarMenuItem("Projects").Icon("folder").
                DefaultOpen(true).ClickToToggle(true).
                Children(
                        component.NewSidebarMenuItem("Design"),
                        component.NewSidebarMenuItem("Engineering"),
                ),
)

sb := component.NewSidebar().
        ID("sidebar").
        Width(240).
        Header(component.NewSidebarHeader().Child(component.NewLabel("Acme Inc"))).
        Footer(component.NewSidebarFooter().Child(component.NewLabel("Jason Lee"))).
        Child(component.NewSidebarGroup("Application").Child(menu)).
        Collapsible(component.SidebarCollapseIcon)
```

## Skeleton — loading placeholder

`skeleton.go` · Details: [components/skeleton.md](components/skeleton.md)

- `NewSkeleton() *Skeleton` — `Width`, `Height`, `Rounded(bool)`, `Circle()`, `Lines(n)`

## Shimmer — animated placeholder

`shimmer.go` · Details: [components/shimmer.md](components/shimmer.md)

- `NewShimmer() *Shimmer` — `Width`, `Height`, `Circle()`, `Duration(ms)`

## Slider — value slider

`slider.go` · Details: [components/slider.md](components/slider.md)

- `NewSlider(min, max float32) *Slider`
- Setters: `Value(v)`, `Number() float32`, `SetValue(v)`, `Step(v)`, `OnChange(func(v float32, w))`, `Width`, `Height`, `ShowValue()`

## Spinner — spinning loader

`spinner.go` · Details: [components/spinner.md](components/spinner.md)

- `NewSpinner() *Spinner` — `Size(v)`, `Color(c)`, `Speed(v)`

## StatusBar — bottom strip

`status_bar.go` · Details: [components/status-bar.md](components/status-bar.md)

- `NewStatusBar() *StatusBar` — `Left(e)`, `Right(e)`, `Item(e)`, `RightItem(e)`, `Height(v)`, `Background(c)`

## Stepper — numeric stepper

`stepper.go` · Details: [components/stepper.md](components/stepper.md)

- `NewStepper(min, max int) *Stepper` — `Value(int)`, `Number()`, `SetValue`, `Step(int)`, `OnChange(func(v int, w))`, `Size`

## Switch — on/off switch

`switch.go` · Details: [components/switch.md](components/switch.md)

- `NewSwitch() *Switch` — `Checked`, `IsChecked`, `SetChecked`, `Selected()/SetSelected()`, `OnChange(func(checked bool, w))`, `Label(text)`, `OnColor(c)`, `Size`

## Table — data table

`table.go` · Details: [components/table.md](components/table.md)

- `type TableColumn struct { ID, Header string; Width float32; Align string; Sortable bool; SortFunc func(a, b any) int; MinWidth, MaxWidth float32; NoResize, NoSelect bool }`
- `type TableRow struct { ID string; Cells map[string]string; Data any; Disabled bool; Elements map[string]func(*gpui.Window) gpui.Element }` — a non-nil `Elements` entry renders custom cell content instead of the text cell
- `NewTable(cols []TableColumn, rows []TableRow) *Table`
- Setters: `Sort(colID, desc)`, `SortColumn() (string, bool)`, `OnRowClick(func(row TableRow, w))`, `OnCellClick(func(rowIx, colIx int, row TableRow, w))`, `OnRowDoubleClick`, `OnCellDoubleClick`, `OnRowContextMenu(func(row TableRow, pos, w))`, `SelectedID(id)`, `Selected()`, `SelectedRow()`, `SetSelectedRow(ix)`, `RowHeight(h)`, `HeaderHeight(h)`, `Header(bool...)`, `ZebraStripes(bool...)`, `Bordered(bool...)`, `Scrollable(bool...)`, `Height`, `Width`, `Loading(bool)`, `LoadingRows(n)`
- Data updates: `Rows(rows)`, `Columns(cols)`; inspection: `Headers()`, `Dump()`, `ColumnWidth(ix)`
- Selection modes: `RowSelectable(bool...)` (default on), `ColSelectable(bool...)`, `CellSelectable(bool...)`, `LoopSelection(bool...)`; accessors `SelectedCol()`, `SetSelectedCol(ix)`, `SelectedCell()`, `SetSelectedCell(rowIx, colIx)`, `RightClickedRow()`
- Scrolling: `ScrollToRow(ix)`, `ScrollOffset()`; the table is focusable (`FocusHandle()`, `Focus(w)`) and clicking a row focuses it
- Sorting is toggled by clicking `Sortable` headers; cells are keyed by column ID.
- Keyboard (when focused): Up/Down move the row (or cell cursor), Left/Right move the column/cell, Home/End jump to the first/last row, PageUp/PageDown move by a page, Tab moves cell-by-cell in cell mode, Escape clears the selection. Disabled rows and `NoSelect` columns are skipped.
- Columns with a fixed `Width` can be drag-resized by their header's right edge (clamped to `MinWidth`/`MaxWidth`, defaults 20/1200) unless `ColResizable(false)` or the column's `NoResize` is set.
- In cell mode a narrow row-header column appears for selecting whole rows.
- The scrollable body renders only the visible rows (plus overdraw) inside a tracked scroll viewport with an overlay scrollbar; nested inside another scroller, the table consumes the wheel until it reaches its own limits, then the outer scroller takes over.

```go
table := component.NewTable(
        []component.TableColumn{
                {ID: "symbol", Header: "Symbol", Sortable: true, Width: 90},
                {ID: "price", Header: "Price", Sortable: true, Align: "right"},
        },
        []component.TableRow{
                {ID: "t1", Cells: map[string]string{"symbol": "AAPL", "price": "182.31"}},
        },
).ZebraStripes(true).Bordered(true).Scrollable(true).Height(210).
        OnRowClick(func(row component.TableRow, w *gpui.Window) {
                table.SelectedID(row.ID)
                w.Refresh()
        })
```

## Tabs — tab bar + content

`tabs.go` · Details: [components/tabs.md](components/tabs.md)

- `type Tab struct { ID, Label, Icon, Badge string; Closable, Disabled bool }`
- Variants: `TabsLine` (default), `TabsSegmented`, `TabsPills`
- `NewTabs(tabs []Tab) *Tabs`
- Setters: `ActiveID(id)`, `Active()`, `SetActive(id)`, `OnChange(func(id string, w))`, `OnClose(func(id string, w))`, `Content(func(id string) gpui.Element)`, `Variant(v string)`, `Size`, `FullWidth()`

```go
tabs := component.NewTabs([]component.Tab{
        {ID: "preview", Label: "Preview", Icon: "eye"},
        {ID: "code", Label: "Code", Icon: "code"},
        {ID: "history", Label: "History", Icon: "clipboard", Badge: "3"},
}).Content(func(id string) gpui.Element {
        return elements.NewDiv().FlexCol().Gap_2().Child(elements.NewText("tab " + id))
}).OnChange(func(_ string, w *gpui.Window) { w.Refresh() })
```

## Tag — removable chip

`tag.go` · Details: [components/tag.md](components/tag.md)

- `NewTag(label string) *Tag` — `Icon(name)`, `Variant(BadgeVariant)`, `Color(c)`, `Size`, `OnRemove(func(w))`

## TextArea — multi-line editor

`textarea.go` · Details: [components/text-area.md](components/text-area.md)

- `NewTextArea() *TextArea`
- Setters: `Value(v)`, `Text()`, `SetText(s)`, `Placeholder`, `Rows(n)`, `MaxRows(n)`, `AutoGrow()`, `Variant(InputVariant)`, `Size`, `Width`, `FillWidth()`, `Flat()`, `ReadOnly()`, `Focus(h)`, `OnKeyDown`, `OnChange`
- Touch selection works like the single-line Input's: long press selects a word, handles drag either end, and the edit menu offers Cut/Copy/Paste/Select All as they apply.

## TextView — selectable rendered text

`text_view.go` · Details: [components/text-view.md](components/text-view.md)

- `NewTextView(src string) *TextView` — renders a Markdown source as plain paragraphs (inline markup stripped)
- Setters: `Selectable(bool...)` — enables long-press word selection with grab handles and a Copy/Select All edit menu
- `Text() string` — the plain document text; `SelectedText() string` — the current touch selection

## TitleBar — window title bar

`title_bar.go` · Details: [components/title-bar.md](components/title-bar.md)

- `NewTitleBar(title string) *TitleBar` — legacy centered-title form; create once outside the render function (drag state lives on the component). Pair with client-side decorations (`TitleBarWindowOptions()`)
- Content: `Left(e)` / `Right(e)` slots, or `Child(e)` / `Children(...)` for upstream-style arbitrary children (space-between layout; children replace the slots)
- Caption controls: minimize / maximize-or-restore / close at the end edge (34px cells, `window-*` icons), filtered by platform control support and hidden under server-side decorations. `OnClose(func(w))`, `OnMinimize(func(w))`, `OnMaximize(func(w))` replace the defaults
- Dragging (on by default; `Draggable()` kept for explicitness): press arms unless a control took the press, first move starts the native window drag, double-click toggles maximize, right-click shows the window menu on client-decorated windows
- `Height(v)` (default `TitleBarHeight` = 34), `BorderBottom()` (always painted), `StyleRef()` refinement applied after the defaults
- Helpers: `TitleBarOptions()`, `TitleBarWindowOptions()`

## Toggle / ToggleGroup — pressed-state buttons

`toggle.go`, `toggle_group.go` · Details: [components/toggle.md](components/toggle.md)

- `NewToggle(label string) *Toggle` — `Icon(name)`, `Size`, `OnChange(func(on bool, w))`, `Selected()/SetSelected()`
- `NewToggleGroup(toggles ...*Toggle) *ToggleGroup` — `Size`, `Vertical()`, `SingleSelect()`, `OnSelectionChange(func(selected []bool, w))`

## Toolbar — action strip

`toolbar.go` · Details: [components/toolbar.md](components/toolbar.md)

- `NewToolbar(items ...gpui.Element) *Toolbar`

## Tooltip — hover tooltip

`tooltip_component.go` · Details: [components/tooltip.md](components/tooltip.md)

- `NewTooltip(trigger, content gpui.Element) *Tooltip` / `NewTooltipText(trigger gpui.Element, text string) *Tooltip`
- Setters: `Placement("bottom"|"top"|"left"|"right")`, `Offset(v)`, `Open(bool)`/`IsOpen()`/`SetOpen`, `OnOpenChange`, `OpenDelayMS(ms)` (default 500), `HideDelayMS(ms)` (default 300 grace), `KeyBinding(label)`, `MaxWidth(v)`
- Placement is side-based and centered on the trigger (top/bottom horizontally, left/right vertically), with a 0 default gap plus the surface's 12px inset. When the preferred side does not fit in the window the tooltip flips to the opposite side preserving the gap, then clamps to a 4px window margin. Showing fades/slides in over 150ms; hovering a new trigger within the 300ms grace period after another tooltip switches immediately; pressing the trigger dismisses it until the pointer leaves.
- Plain `Div.Tooltip(text)` exists on every element for simple text tooltips. `Button.Tooltip(text)` uses it by default; adding `Button.TooltipPlacement(side)` (and optional `Button.TooltipShowDelay(ms)`) routes the button's tooltip through this component.

## Tree — recursive tree view

`tree.go` · Details: [components/tree.md](components/tree.md)

- `type TreeNode struct { ID, Label, Icon string; Children []*TreeNode; Data any; Expanded, Disabled bool }` — the tree toggles `Expanded` itself
- `NewTree(roots []*TreeNode) *Tree`
- Setters: `OnChange(func(id string, w))`, `OnExpand(func(id string, expanded bool, w))`, `SelectedID(id)`, `Selected(id)`, `Indent(v)`, `IconSize(v)`, `ShowGuides()`

## VirtualList — virtualized list

`virtual_list.go` · Details: [components/virtual-list.md](components/virtual-list.md)

- `NewVirtualList(count int, rowHeight float32, render func(ix int, w *gpui.Window) gpui.Element) *VirtualList`
- Setters: `SetCount(n)`, `ScrollTo(ix)`, `WithScrollbar()`, `Height(h)`, `OnScroll(func(top, visible, total int))`, `FollowBottom()`

## WebView — web page view

`webview.go`, `html.go` · Details: [components/web-view.md](components/web-view.md)

- `NewWebView(url string) *WebView` — loads the URL (http/https; scheme-less input gets https://, localhost gets http://). On Windows (WebView2) and Linux/X11 (WebKitGTK) the page runs in a native controller hosted by go-gpui (scripts, `window.ipc.postMessage`, native history/scroll/focus); on other platforms and headlessly it fetches the page and renders it with the kit HTML renderer in an internal scroll viewport
- Native deployment (nothing is shipped in these repositories and nothing is downloaded at runtime — you decide):
  - Windows: the Evergreen WebView2 Runtime must be installed (in-box on Windows 11). go-gpui loads `WebView2Loader.dll` from `$GO_GPUI_WEBVIEW2_CLIENT_DLL`, else from next to your executable, else from `$WEBVIEW2_BROWSER_EXECUTABLE_FOLDER`. To enable the native view, copy Microsoft's redistributable x64 `WebView2Loader.dll` (from the `Microsoft.Web.WebView2` NuGet package, `build\native\x64\WebView2Loader.dll`, or the WebView2 SDK) next to your `.exe` in your own build/packaging. Without it the component uses the rendered fallback. Also set `GPUI_DISABLE_DIRECT_COMPOSITION=true` before opening windows that host a webview
  - Linux: install GTK 3 + WebKitGTK 4.1 runtime libraries (e.g. Debian/Ubuntu: `libwebkit2gtk-4.1-0`, `libgtk-3-0`). The X11 backend embeds the page; the auto backend prefers X11 (XWayland covers Wayland desktops). On a pure Wayland session there is no cross-client embedding (same limitation as upstream), so the rendered fallback is used
- Navigation: `LoadURL(url)`, `LoadHTML(html)`, `Back()`, `Forward()`, `Reload()`, `CanGoBack()`, `CanGoForward()`, `URL()`, `Title()`, `Loading()`, `Error()`
- Page bridge (native only): `EvaluateScript(script, cb)` (cb receives the JSON-encoded result), `PostMessage(text) error`, `OnMessage(func(message, source string, w))` for `window.ipc.postMessage(text)`, `OnNavigationStarting(func(url string) bool)` policy hook (false cancels; `window.open` navigates the same view when allowed)
- `SetZoom(z)` / `Zoom()` — native page zoom, or scaled fallback text sizes
- `SetTheme(WebViewTheme)` / `Theme()` — `WebViewThemeAuto|Light|Dark|System` (`String()` gives the upstream spelling); the fallback applies Light/Dark palettes, the native view follows the system appearance
- `Show()` / `Hide()` / `SetVisible(bool)` / `Visible()`, `Bounds()`, `Focus(w)`, `FocusHandle()`, `NativeElement()` (the raw native element, nil when unavailable), `Close()`
- `OnLoad(func(url string, w))` — fires when a document finishes loading, including back/forward cache hits
- `HTML(w, src)` renders an HTML fragment/document as themed elements (headings, paragraphs with styled inline runs and clickable links, lists, quotes, code blocks, rules, tables, images); `HTMLTitle(src)` extracts the document title
- Only http/https (and about:blank) load; other schemes are refused (error page in the fallback, no-navigation + `Error()` natively). The fallback renders readable text layout — scripts do not run and CSS is ignored there. On Windows the native page draws above GPUI content in its bounds, so overlays do not appear over it (the upstream Windows limitation); set `GPUI_DISABLE_DIRECT_COMPOSITION=true` before opening windows that host a webview
