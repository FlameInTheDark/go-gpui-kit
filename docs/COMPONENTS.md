# Components

There are ~80 components. You don't need to know them all — find the job you're doing below, click the component name, and its page shows a usage example and every setter.

Every component works the same way:

- Create it **once, outside the render function** if it holds state (inputs, dialogs, tabs…), so its state survives between frames. Stateless ones (labels, badges) can be built inline.
- Configure it with chained setters that return the component: `NewButton("Save").Variant(...).Icon("save").OnClick(...)`.
- In a handler, change state, then call `w.Refresh()` to draw the next frame.
- Sizes are `SizeXs` … `SizeXl`. Anything disableable implements `Disableable` (`Disabled()` / `SetDisabled(bool)`); anything with an on/off state implements `Selectable`.

```go
save := component.NewButton("Save").
	Variant(component.ButtonPrimary).
	OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		name.SetText("hi!")
		w.Refresh()
	})
```

Not sure which of two similar components you want? The descriptions below say what each one is *for* — that's usually the deciding factor.

## Buttons & actions — things people click

| Component | Use it for | Start with |
| --- | --- | --- |
| [Button](components/button.md) | The main action on a screen. Primary, outline, danger and ghost styles, icons, loading state, icon-only buttons. | `NewButton(label)` |
| [ButtonGroup](components/button-group.md) | Several buttons joined together with shared corners, like undo/redo. | `NewButtonGroup(buttons...)` |
| [DropdownButton](components/dropdown-button.md) | A button that opens a small menu when clicked. | `NewDropdownButton(label)` |
| [Toggle / ToggleGroup](components/toggle.md) | Buttons that stay pressed-in while active, alone or as a group (like bold/italic in an editor). | `NewToggle(label)` |
| [Link](components/link.md) | A clickable piece of text that looks like a link. | `NewLink(text)` |
| [Clipboard](components/clipboard.md) | A copy-to-clipboard button, plus a `CopyToClipboard` helper function. | `ClipboardButton(...)` |

## Forms — letting people type and choose

### Typing and numbers

| Component | Use it for | Start with |
| --- | --- | --- |
| [Input](components/input.md) | A single-line text field. Placeholder, clear button, password masking, icons inside the field. | `NewInput()` |
| [InputGroup](components/input-group.md) | An input with fixed add-ons glued to either side, like `@` or `https://`. | `NewInputGroup()` |
| [TextArea](components/text-area.md) | A multi-line text field that can grow automatically as the user types. | `NewTextArea()` |
| [NumberInput](components/number-input.md) | Typing a number, with −/+ steppers and min/max limits. | `NewNumberInput()` |
| [OtpInput](components/otp-input.md) | One box per character, for verification codes. | `NewOtpInput(length)` |
| [Stepper](components/stepper.md) | A compact − value + control for small integers. | `NewStepper(min, max)` |

### Choosing from options

| Component | Use it for | Start with |
| --- | --- | --- |
| [Select](components/select.md) | Pick one option from a dropdown list. | `NewSelect(options)` |
| [Combobox](components/combobox.md) | Type freely *or* pick from a dropdown of suggestions. | `NewCombobox(options)` |
| [Checkbox](components/checkbox.md) | A tick box the user turns on or off, with a label. | `NewCheckbox(label)` |
| [Radio / RadioGroup](components/radio.md) | Pick exactly one of a few labelled options; the others turn off automatically. | `NewRadio(label)` |
| [Switch](components/switch.md) | An on/off switch for a setting, with an optional label. | `NewSwitch()` |
| [Slider](components/slider.md) | Drag along a track to choose a value like volume or brightness. | `NewSlider(min, max)` |
| [Rating](components/rating.md) | A star rating the user can set (or just display). | `NewRating(max)` |
| [Calendar](components/calendar.md) | A month grid for seeing and picking a date. | `NewCalendar()` |
| [ColorPicker](components/color-picker.md) | Picking a color by eye, with a hex readout. | `NewColorPicker()` |

### Putting a form together

| Component | Use it for | Start with |
| --- | --- | --- |
| [Field](components/form-field.md) | A label, help text and error message wrapped around any control. | `NewField(label, control)` |
| [Form](components/form-field.md) | A stack of fields with a submit button and one submit handler. | `NewForm(fields...)` |
| [Setting](components/setting.md) | One row in a settings screen: a label and description on the left, the control on the right. | `NewSetting(label)` |
| [Questionnaire](components/questionnaire.md) | A ready-made form of radio questions and text inputs that hands you a map of answers on submit. | `NewQuestionnaire(title)` |

## Navigation & layout — moving around, arranging the screen

| Component | Use it for | Start with |
| --- | --- | --- |
| [Tabs](components/tabs.md) | Switching between views with a tab bar (line, segmented or pills style). | `NewTabs(tabs)` |
| [Breadcrumb](components/breadcrumb.md) | Showing where you are in a hierarchy: `Home / Projects / Mine`. | `NewBreadcrumb(parts...)` |
| [Pagination](components/pagination.md) | Moving between numbered pages of results. | `NewPagination(totalPages)` |
| [NavList](components/nav-list.md) | A sidebar menu with nested items and a highlighted active entry. | `NewNavList(items)` |
| [Sidebar](components/sidebar.md) | The themed sidebar panel of an app, with header, footer, groups and a collapsible icon rail. | `NewSidebar(content...)` |
| [Accordion](components/accordion.md) | A stack of sections that expand one at a time — good for FAQs and settings groups. | `NewAccordion(items...)` |
| [Collapsible](components/collapsible.md) | A single section the user can expand and collapse. | `NewCollapsible(header, body)` |
| [Carousel](components/carousel.md) | Slides that swipe or page sideways, with optional auto-play and dots. | `NewCarousel(children...)` |
| [Scrollable](components/scrollable.md) | Makes any content scrollable, with themed scrollbars. | `NewScrollable(content)` |
| [GridLayout](components/grid.md) | Placing widgets into explicit rows and columns, with spans. | `NewGridLayout(cols)` |
| [GroupBox](components/group-box.md) | A titled bordered box around related controls. | `NewGroupBox(title)` |
| [Resizable](components/resizable.md) | Panels split by draggable dividers that the user can resize. | `NewResizablePanelGroup(panels...)` |
| [Dock](components/dock.md) | A full dockable workspace (like an IDE): panels you can drag, tab, split and save. | `NewDockArea()` |
| [TitleBar](components/title-bar.md) | Your own window title bar, with drag area and min/max/close buttons. | `NewTitleBar(title)` |
| [StatusBar](components/status-bar.md) | The strip along the bottom of a window showing status text and items. | `NewStatusBar()` |
| [Toolbar](components/toolbar.md) | A horizontal strip of actions above the content. | `NewToolbar(items...)` |

## Showing data — tables, lists, charts and small labels

| Component | Use it for | Start with |
| --- | --- | --- |
| [Table](components/table.md) | Rows and columns of data: sortable headers, row selection, drag-to-resize columns, fast scrolling for many rows. | `NewTable(cols, rows)` |
| [Tree](components/tree.md) | A folder-style tree you can expand and collapse. | `NewTree(roots)` |
| [VirtualList](components/virtual-list.md) | A very long list that only draws the rows on screen, so thousands of rows stay fast. | `NewVirtualList(count, rowHeight, render)` |
| [SearchableList](components/searchable-list.md) | A list with a search box on top that filters as you type. | `NewSearchableList(items)` |
| [Chart](components/chart.md) | Line, bar, pie and area charts drawn from your data series. | `NewChart(kind, series)` |
| [Plot](components/plot.md) | A scatter plot of points, with axes and grid. | `NewPlot()` |
| [Diff](components/diff.md) | Showing changes between two texts, git-diff style. | `NewDiff(lines)` |
| [DescriptionList](components/description-list.md) | Neat label/value pairs, like a details panel: `Name — Ada`. | `NewDescriptionList()` |
| [Badge](components/badge.md) | A small pill for counts and status, like the `3` on an inbox icon. | `NewBadge(label)` |
| [Tag](components/tag.md) | A removable chip, like a chosen filter or a file attachment label. | `NewTag(label)` |
| [Avatar / AvatarGroup](components/avatar-group.md) | A person's initials or photo in a circle, and a stacked row of them. | `NewAvatar(label)` |
| [Label](components/label.md) | Styled text: muted, mono, title, description… | `NewLabel(text)` |
| [Kbd](components/kbd.md) | A little chip showing a shortcut, like `Ctrl+S`. | `NewKbd(keys)` |
| [Icon](components/icon.md) | A single Lucide icon (or your own SVG/path) at any size and color. | `NewIcon(name)` |
| [Image](components/image.md) | An image, optionally rounded, bordered or grey-scaled. | `NewImage(img)` |
| [TextView](components/text-view.md) | Readable plain text (Markdown automatically simplified), optionally selectable by touch. | `NewTextView(src)` |

## Feedback — telling the user something, or that you're busy

| Component | Use it for | Start with |
| --- | --- | --- |
| [Alert](components/alert.md) | An inline message box: info, success, warning or error, optionally closable. | `NewAlert(message)` |
| [Notification / Notifications](components/notification.md) | Toast popups that appear and disappear on their own. Put one `Notifications` stack near the window root. | `NewNotification(title)` |
| [Progress](components/progress.md) | A progress bar, determinate (0–100%) or pulsing while the amount is unknown. | `NewProgress()` |
| [Spinner](components/spinner.md) | A small spinning loader. | `NewSpinner()` |
| [Skeleton](components/skeleton.md) | A static grey placeholder shaped like the content that is still loading. | `NewSkeleton()` |
| [Shimmer](components/shimmer.md) | The same placeholder, animated. | `NewShimmer()` |
| [Empty](components/empty.md) | The friendly "nothing here yet" block for empty lists and searches. | `NewEmpty(message)` |

## Popups, menus & dialogs — things that float over the window

| Component | Use it for | Start with |
| --- | --- | --- |
| [Dialog](components/dialog.md) | A modal window in the middle of the screen, with optional footer buttons. | `NewDialog(title)` |
| [AlertDialog](components/alert-dialog.md) | A confirmation dialog ("Delete this?") with confirm/cancel buttons built in. | `NewAlertDialog(title)` |
| [Sheet](components/sheet.md) | A panel that slides in from a screen edge, like a details drawer. | `NewSheet(content)` |
| [Popover](components/popover.md) | A small floating panel anchored to a button or element. | `NewPopover(trigger, content)` |
| [HoverCard](components/hover-card.md) | A preview card that appears when you hover something. | `NewHoverCard(trigger, content)` |
| [Tooltip](components/tooltip.md) | A small hint shown on hover. (Any element also has a plain text `.Tooltip("…")`.) | `NewTooltipText(trigger, text)` |
| [PopupMenu](components/popup-menu.md) | The building block for menus: items, checks, links, submenus, full keyboard support. | `NewPopupMenu()` |
| [DropdownMenu](components/dropdown-menu.md) | Anything that opens a `PopupMenu` when clicked. | `NewDropdownMenu(trigger, menu)` |
| [ContextMenu](components/context-menu.md) | A menu that opens on right-click (or long-press on touch). | `NewContextMenu(items)` |
| [AppMenuBar](components/app-menu-bar.md) | The menu bar at the top of the window: File / Edit / View… | `NewAppMenuBar(menus...)` |
| [Command](components/command.md) | A command palette: search box plus a list of actions, keyboard driven. | `NewCommand(items)` |

## Chat, code & the web — specialised surfaces

| Component | Use it for | Start with |
| --- | --- | --- |
| [Message / MessageScroller](components/message.md) | Chat messages in a list that follows new messages to the bottom. | `NewMessage(text)` |
| [Bubble](components/bubble.md) | One chat bubble, styled as user (right), assistant (left) or system (centered). | `NewBubble(text)` |
| [Attachment](components/attachment.md) | A file chip showing name, type icon and upload progress. | `NewAttachment(name)` |
| [Marker / MarkerBar](components/marker.md) | A compact conversation row, and the thin accent bar used beside list and nav items. | `NewMarker()` |
| [Editor](components/editor.md) | A code editor: syntax colors, line numbers, search/replace, folding, completion hooks. | `NewEditor(language, value)` |
| [WebView](components/web-view.md) | A real web page inside your app (native on Windows/Linux), with a readable fallback elsewhere. Read its page before relying on it — setup differs per platform. | `NewWebView(url)` |

## Utilities — plumbing behind the scenes

| Component | Use it for | Start with |
| --- | --- | --- |
| [History / HistoryBar](components/history.md) | A generic undo/redo stack for your own state, plus a ready-made undo/redo button bar. | `NewHistory[T]()` |
| [FocusTrap](components/focus-trap.md) | Keeps Tab-key focus inside a dialog or panel while it's active. | `NewFocusTrap(content)` |
| [Root](components/root.md) | A wrapper for the top of your element tree, with window border/rounding options. | `NewRoot(content)` |
