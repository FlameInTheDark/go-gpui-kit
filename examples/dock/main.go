// Command dock shows a workspace built from the dock area: a tabbed center,
// collapsible left, bottom and right docks, draggable and closable tabs,
// split drops, zoom and saved layouts.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	stdcolor "image/color"
	"os"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

const (
	layoutVersion = 6
	layoutFile    = "docks.json"
)

// centerPanels is the default center tab order.
var centerPanels = []string{
	"Button", "Input", "Select", "Label", "Dialog", "Popover", "Switch",
	"Progress", "Data Table", "Image", "Icon", "Tooltip", "Calendar",
	"Resizable", "Scrollbar", "Accordion", "Sidebar", "Form", "Notification",
}

// dockPanels lists every panel the add-panel menu may place.
var dockPanels = []string{
	"Button", "Input", "Select", "Label", "Dialog", "Popover", "Switch",
	"Progress", "Data Table", "Image", "Icon", "Tooltip", "Calendar",
	"Resizable", "Scrollbar", "Accordion", "Sidebar", "Form", "Notification",
	"List",
}

type example struct {
	area      *component.DockArea
	panels    map[string]component.PanelID
	copies    map[string]component.PanelID
	byName    map[string][]component.PanelID
	nextAdd   int
	status    string
	imageOnce image.Image
}

// register creates a new panel instance with the given title.
func (e *example) register(name string, closable bool) component.PanelID {
	return e.area.RegisterPanel(&component.DockPanel{
		Title:    name,
		Icon:     panelIcon(name),
		Closable: closable,
		Content: func(w *gpui.Window) gpui.Element {
			return e.body(w, name)
		},
		OnActivate: func(*gpui.Window) {
			e.status = name + " activated"
		},
		OnDeactivate: func(*gpui.Window) {
			if e.status == name+" activated" {
				e.status = name + " deactivated"
			}
		},
	})
}

// panel registers the primary instance of a named panel and returns its id.
// The primary copy is the one the add-panel menu and the reference layout put
// in the center; a placement that also shows the same title gets its own
// instance from instance so moving one never affects the other.
func (e *example) panel(name string, closable bool) component.PanelID {
	id := e.register(name, closable)
	e.panels[name] = id
	return id
}

// instance returns the panel instance a placement displays, creating it on the
// first call and reusing it on later layout resets.
func (e *example) instance(placement, name string) component.PanelID {
	key := placement + "|" + name
	if id, ok := e.copies[key]; ok {
		return id
	}
	id := e.register(name, name != "List")
	e.copies[key] = id
	e.byName[name] = append(e.byName[name], id)
	if p := e.area.Panel(id); p != nil {
		if primary := e.area.Panel(e.panels[name]); primary != nil {
			p.Hidden = primary.Hidden
		}
	}
	return id
}

// instances returns every registered copy of a titled panel.
func (e *example) instances(name string) []component.PanelID {
	var out []component.PanelID
	if id, ok := e.panels[name]; ok {
		out = append(out, id)
	}
	return append(out, e.byName[name]...)
}

func panelIcon(name string) string {
	switch name {
	case "Button", "Form":
		return string(icons.IconSquareMousePointer)
	case "Input":
		return string(icons.IconTextCursorInput)
	case "Select":
		return string(icons.IconListFilter)
	case "Label":
		return string(icons.IconType)
	case "Dialog":
		return string(icons.IconAppWindow)
	case "Popover":
		return string(icons.IconMessageSquare)
	case "Switch":
		return string(icons.IconToggleLeft)
	case "Progress":
		return string(icons.IconLoader)
	case "Data Table":
		return string(icons.IconTable)
	case "Image":
		return string(icons.IconImage)
	case "Icon":
		return string(icons.IconShapes)
	case "Tooltip":
		return string(icons.IconMessageCircle)
	case "Calendar":
		return string(icons.IconCalendar)
	case "Resizable":
		return string(icons.IconColumns2)
	case "Scrollbar":
		return string(icons.IconMoveVertical)
	case "Accordion":
		return string(icons.IconChevronsUpDown)
	case "Sidebar":
		return string(icons.IconPanelLeft)
	case "Notification":
		return string(icons.IconBell)
	case "List":
		return string(icons.IconList)
	default:
		return string(icons.IconFile)
	}
}

// storyPage frames a panel body with a heading and description.
func storyPage(w *gpui.Window, name, description string, content ...gpui.Element) gpui.Element {
	t := theme.Active(w)
	head := elements.NewDiv().FlexCol().Gap_1().W_Full().Children(
		component.NewLabel(name).SemiBold().Size(component.SizeLg),
		component.NewLabel(description).Muted().Size(component.SizeSm),
	)
	column := elements.NewDiv().FlexCol().Gap_4().P_5().W_Full().Children(
		append([]gpui.Element{head, elements.NewDiv().H(demo.Len(1)).W_Full().BgColor(t.Border)}, content...)...,
	)
	return component.NewScrollable(column).Vertical()
}

// body renders the content of one named panel.
func (e *example) body(w *gpui.Window, name string) gpui.Element {
	switch name {
	case "List":
		files := component.NewNavList([]component.NavItem{
			{ID: "src", Label: "src", Icon: string(icons.IconFolderOpen), Children: []component.NavItem{
				{ID: "button", Label: "button.story", Icon: string(icons.IconFileCode)},
				{ID: "input", Label: "input.story", Icon: string(icons.IconFileCode)},
				{ID: "select", Label: "select.story", Icon: string(icons.IconFileCode)},
			}},
			{ID: "docs", Label: "docs", Icon: string(icons.IconFolder), Children: []component.NavItem{
				{ID: "guide", Label: "guide.md", Icon: string(icons.IconFileText)},
			}},
			{ID: "mod", Label: "go.mod", Icon: string(icons.IconFile)},
		}).ActiveID("button")
		return storyPage(w, "List", "A navigable tree of stories and files.", files)

	case "Scrollbar":
		rows := make([]gpui.Element, 0, 40)
		for i := 0; i < 40; i++ {
			rows = append(rows, elements.NewDiv().W_Full().Px_3().Py_2().
				Child(component.NewLabel(fmt.Sprintf("Scrollable row %d", i+1)).Size(component.SizeSm)))
		}
		return storyPage(w, "Scrollbar", "A long body that scrolls inside its dock.",
			component.NewScrollable(elements.NewDiv().FlexCol().W_Full().Children(rows...)).Height(320))

	case "Accordion":
		return storyPage(w, "Accordion", "Collapsible sections, one open at a time.",
			component.NewAccordion(
				component.AccordionItem{ID: "one", Title: "First section", Content: component.NewLabel("The first section body.")},
				component.AccordionItem{ID: "two", Title: "Second section", Content: component.NewLabel("The second section body.")},
				component.AccordionItem{ID: "three", Title: "Third section", Content: component.NewLabel("The third section body.")},
			).OpenID("one"))

	case "Tooltip":
		button := component.NewButton("Hover me").Variant(component.ButtonOutline)
		return storyPage(w, "Tooltip", "Tooltips over a trigger.",
			component.NewTooltipText(button, "A tooltip anchored above the trigger."),
			component.NewLabel("Move the pointer over the button.").Muted().Size(component.SizeSm))

	case "Icon":
		var glyphs []gpui.Element
		for _, name := range []icons.IconName{
			icons.IconHouse, icons.IconSettings, icons.IconSearch, icons.IconHeart,
			icons.IconStar, icons.IconBell, icons.IconUser, icons.IconFolder,
			icons.IconImage, icons.IconTable, icons.IconCalendar, icons.IconTerminal,
		} {
			cell := elements.NewDiv().Flex().ItemsCenter().JustifyCenter().
				Size(demo.Len(44), demo.Len(44)).Rounded(demo.Px(6)).BgColor(theme.Active(w).MutedBackground).
				Child(icons.Svg(name, 20, theme.Active(w).Foreground))
			glyphs = append(glyphs, cell)
		}
		grid := elements.NewDiv().Flex().FlexWrap().Gap_2().W_Full().Children(glyphs...)
		return storyPage(w, "Icon", "A palette of vector glyphs.", grid)

	case "Image":
		return storyPage(w, "Image", "A cover-fitted bitmap with rounded corners.",
			component.NewImage(e.image()).Width(300).Height(180).Fit("cover").Rounded(8).Border(true).
				Caption("Generated placeholder"))

	case "Button":
		return storyPage(w, "Button", "Every button variant and size.",
			component.NewButton("Primary").Variant(component.ButtonPrimary),
			component.NewButton("Secondary").Variant(component.ButtonSecondary),
			component.NewButton("Outline").Variant(component.ButtonOutline),
			component.NewButton("Ghost").Variant(component.ButtonGhost),
			component.NewButton("Danger").Variant(component.ButtonDanger),
			demo.Row(
				component.NewButton("Small").Size(component.SizeSm),
				component.NewButton("Medium").Size(component.SizeMd),
				component.NewButton("Large").Size(component.SizeLg),
			))

	case "Input":
		return storyPage(w, "Input", "Single-line fields with placeholder, value and prefix.",
			component.NewInput().Placeholder("Type a name").FillWidth(),
			component.NewInput().Value("hello@example.com").FillWidth(),
			component.NewInput().Placeholder("Search").Prefix(icons.Svg(icons.IconSearch, 14, theme.Active(w).MutedForeground)).FillWidth())

	case "Select":
		return storyPage(w, "Select", "A dropdown selection control.",
			component.NewSelect([]component.SelectOption{
				{Value: "one", Label: "First option"},
				{Value: "two", Label: "Second option"},
				{Value: "three", Label: "Third option"},
			}).Value("one").FillWidth())

	case "Label":
		return storyPage(w, "Label", "Text styles from caption to title.",
			component.NewLabel("Title").Title(),
			component.NewLabel("Heading").SemiBold().Size(component.SizeXl),
			component.NewLabel("Body text with normal weight."),
			component.NewLabel("Muted supporting copy.").Muted(),
			component.NewLabel("Monospaced inline code").Mono(),
			component.NewLabel("Underlined link").Underline())

	case "Switch", "Checkbox":
		return storyPage(w, name, "Toggle controls.",
			component.NewSwitch().Label("Enabled"),
			component.NewSwitch().Checked(true).Label("Checked"),
			component.NewCheckbox("Accept terms"),
			component.NewCheckbox("Remember me").Checked(true))

	case "Progress":
		return storyPage(w, "Progress", "Determinate and loading progress.",
			component.NewProgress().Value(35).ShowPercent().Width(280),
			component.NewProgress().Value(70).Label("Uploading").Width(280),
			component.NewProgress().Loading(true).Width(280))

	case "Data Table":
		table := component.NewTable([]component.TableColumn{
			{ID: "name", Header: "Name", Sortable: true},
			{ID: "role", Header: "Role"},
			{ID: "status", Header: "Status", Align: "right"},
		}, []component.TableRow{
			{ID: "1", Cells: map[string]string{"name": "Ada", "role": "Engineer", "status": "Active"}},
			{ID: "2", Cells: map[string]string{"name": "Grace", "role": "Engineer", "status": "Active"}},
			{ID: "3", Cells: map[string]string{"name": "Linus", "role": "Maintainer", "status": "Away"}},
			{ID: "4", Cells: map[string]string{"name": "Margaret", "role": "Director", "status": "Active"}},
		}).Header(true).ZebraStripes(true)
		return storyPage(w, "Data Table", "Sortable, selectable rows.", table)

	case "Calendar":
		return storyPage(w, "Calendar", "A month grid with day selection.",
			component.NewCalendar().Month(12).Year(2026))

	case "Resizable":
		left := elements.NewDiv().Size_Full().BgColor(theme.Active(w).MutedBackground).
			Child(component.NewLabel("First panel"))
		right := elements.NewDiv().Size_Full().BgColor(theme.Active(w).PanelBackground).
			Child(component.NewLabel("Second panel"))
		return storyPage(w, "Resizable", "Nested resizable panels.",
			component.NewResizablePanelGroup(
				component.ResizablePanel{Content: left, Size: 200},
				component.ResizablePanel{Content: right},
			))

	case "Sidebar":
		nav := component.NewNavList([]component.NavItem{
			{ID: "inbox", Label: "Inbox", Icon: string(icons.IconInbox), Badge: "4"},
			{ID: "sent", Label: "Sent", Icon: string(icons.IconSend)},
			{ID: "drafts", Label: "Drafts", Icon: string(icons.IconFileText)},
			{ID: "settings", Label: "Settings", Icon: string(icons.IconSettings)},
		}).ActiveID("inbox")
		return storyPage(w, "Sidebar", "A navigation rail inside the dock.", nav)

	case "Form":
		return storyPage(w, "Form", "A labelled form layout.",
			component.NewForm(
				component.NewField("Name", component.NewInput().Placeholder("Ada Lovelace")),
				component.NewField("Email", component.NewInput().Placeholder("ada@example.com")),
				component.NewField("Newsletter", component.NewSwitch().Label("Send me updates")),
			))

	case "Dialog", "Popover", "Notification":
		return storyPage(w, name, "This story lives in a dock panel like any other.",
			e.notice(w, name),
			component.NewLabel("Drag this tab onto another group to move it, or onto an edge to split.").Muted().Size(component.SizeSm))
	}
	return storyPage(w, name, "A dock panel.")
}

// notice renders a small inline notice.
func (e *example) notice(w *gpui.Window, name string) gpui.Element {
	t := theme.Active(w)
	return elements.NewDiv().FlexCol().Gap_1().P_4().W_Full().Rounded(demo.Px(6)).
		BgColor(t.MutedBackground).Children(
		component.NewLabel(name+" panel").SemiBold(),
		component.NewLabel("Panels keep their state while the dock is collapsed.").Muted().Size(component.SizeSm),
	)
}

func (e *example) image() image.Image {
	if e.imageOnce != nil {
		return e.imageOnce
	}
	img := image.NewRGBA(image.Rect(0, 0, 300, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 300; x++ {
			img.SetRGBA(x, y, stdcolor.RGBA{
				R: uint8(40 + x*150/300),
				G: uint8(90 + y*120/180),
				B: uint8(180 - x*80/300),
				A: 255,
			})
		}
	}
	e.imageOnce = img
	return img
}

// defaultLayout mirrors the reference workspace: a 19-tab center, a left
// column of a list above scrollbar/accordion tabs, bottom tooltip/icon tabs
// and a right column of image above icon.
func (e *example) defaultLayout() {
	centerIDs := make([]component.PanelID, 0, len(centerPanels))
	for _, name := range centerPanels {
		centerIDs = append(centerIDs, e.panels[name])
	}
	e.area.SetCenter(component.VSplit().
		Child(component.TabsLayout().Panel(centerIDs...), 0).
		Tree(component.RootKindSplit))

	e.area.SetDock(component.DockLeft, component.VSplit().
		Child(component.TabsLayout().Panel(e.panels["List"]), 0).
		Child(component.TabsLayout().Panel(
			e.instance(component.DockLeft, "Scrollbar"),
			e.instance(component.DockLeft, "Accordion"),
		), 360).
		Tree(component.RootKindAny), 350)

	e.area.SetDock(component.DockBottom, component.VSplit().
		Child(component.TabsLayout().Panel(
			e.instance(component.DockBottom, "Tooltip"),
			e.instance(component.DockBottom, "Icon"),
		), 0).
		Tree(component.RootKindAny), 200)

	e.area.SetDock(component.DockRight, component.VSplit().
		Child(component.TabsLayout().Panel(e.instance(component.DockRight, "Image")), 0).
		Child(component.TabsLayout().Panel(e.instance(component.DockRight, "Icon")), 0).
		Tree(component.RootKindAny), 320)

	for _, placement := range []string{component.DockLeft, component.DockBottom, component.DockRight} {
		e.area.SetDockCollapsible(placement, true)
		e.area.SetDockSize(placement, e.area.DockSize(placement))
	}
	e.status = "Default layout loaded"
}

// addPanel creates a fresh panel and places it in the requested region.
func (e *example) addPanel(placement string, w *gpui.Window) {
	e.nextAdd++
	name := fmt.Sprintf("Panel %d", e.nextAdd)
	id := e.panel(name, true)
	e.area.AddPanel(id, placement, w)
	e.status = "Added " + name + " to " + placement
}

// saveLayout writes the current layout to layoutFile.
func (e *example) saveLayout() {
	data, err := marshalLayout(e.area.Dump())
	if err != nil {
		e.status = "Save failed: " + err.Error()
		return
	}
	if err := os.WriteFile(layoutFile, data, 0o644); err != nil {
		e.status = "Save failed: " + err.Error()
		return
	}
	e.status = "Layout saved to " + layoutFile
}

// loadLayout restores a saved layout, resetting when it is from another
// version.
func (e *example) loadLayout() {
	data, err := os.ReadFile(layoutFile)
	if err != nil {
		e.status = "No saved layout"
		return
	}
	state, err := unmarshalLayout(data)
	if err != nil {
		e.status = "Load failed: " + err.Error()
		return
	}
	if state.Version == nil || *state.Version != layoutVersion {
		e.defaultLayout()
		e.status = "Saved layout was from another version; reset"
		return
	}
	if err := e.area.Load(state); err != nil {
		e.status = "Load failed: " + err.Error()
		return
	}
	for _, placement := range []string{component.DockLeft, component.DockBottom, component.DockRight} {
		e.area.SetDockCollapsible(placement, true)
	}
	e.status = "Layout loaded from " + layoutFile
}

func newExample() *example {
	e := &example{
		panels: map[string]component.PanelID{},
		copies: map[string]component.PanelID{},
		byName: map[string][]component.PanelID{},
	}
	e.area = component.NewDockArea().Version(layoutVersion)
	for _, name := range dockPanels {
		if name == "List" {
			continue
		}
		e.panel(name, name == "Image")
	}
	e.panel("List", false)
	e.defaultLayout()
	return e
}

// togglePanel switches every instance of a titled panel's visibility without
// removing it from the layout.
func (e *example) togglePanel(name string, w *gpui.Window) {
	ids := e.instances(name)
	if len(ids) == 0 {
		return
	}
	hidden := true
	for _, id := range ids {
		if p := e.area.Panel(id); p == nil || !p.Hidden {
			hidden = false
			break
		}
	}
	for _, id := range ids {
		if p := e.area.Panel(id); p != nil {
			p.Hidden = !hidden
		}
	}
	if hidden {
		e.status = name + " shown"
	} else {
		e.status = name + " hidden"
	}
	if w != nil {
		w.Refresh()
	}
}

// hiddenLabel names a visibility toggle for the menu.
func (e *example) hiddenLabel(name string) string {
	hidden := true
	found := false
	for _, id := range e.instances(name) {
		p := e.area.Panel(id)
		if p == nil {
			continue
		}
		found = true
		if !p.Hidden {
			hidden = false
			break
		}
	}
	if found && hidden {
		return "Show " + name
	}
	return "Hide " + name
}

func (e *example) addMenu() *component.DropdownButton {
	items := []component.DropdownItem{
		{Label: "Add Panel to Center", Icon: string(icons.IconPanelTop), OnSelect: func(w *gpui.Window) {
			e.addPanel(component.DockCenter, w)
		}},
		{Label: "Add Panel to Left", Icon: string(icons.IconPanelLeft), OnSelect: func(w *gpui.Window) {
			e.addPanel(component.DockLeft, w)
		}},
		{Label: "Add Panel to Right", Icon: string(icons.IconPanelRight), OnSelect: func(w *gpui.Window) {
			e.addPanel(component.DockRight, w)
		}},
		{Label: "Add Panel to Bottom", Icon: string(icons.IconPanelBottom), OnSelect: func(w *gpui.Window) {
			e.addPanel(component.DockBottom, w)
		}},
		{Separator: true},
		{Label: "Show / Hide Dock Toggle Button", Icon: string(icons.IconPanelLeft), OnSelect: func(w *gpui.Window) {
			e.area.SetToggleButtonVisible(!e.area.ToggleButtonVisible())
			w.Refresh()
		}},
		{Label: e.hiddenLabel("Sidebar"), OnSelect: func(w *gpui.Window) {
			e.togglePanel("Sidebar", w)
		}},
		{Label: e.hiddenLabel("Dialog"), OnSelect: func(w *gpui.Window) {
			e.togglePanel("Dialog", w)
		}},
		{Label: e.hiddenLabel("Accordion"), OnSelect: func(w *gpui.Window) {
			e.togglePanel("Accordion", w)
		}},
		{Label: e.hiddenLabel("List"), OnSelect: func(w *gpui.Window) {
			e.togglePanel("List", w)
		}},
		{Separator: true},
		{Label: "Save Layout", Icon: string(icons.IconSave), OnSelect: func(*gpui.Window) {
			e.saveLayout()
		}},
		{Label: "Load Layout", Icon: string(icons.IconFolderOpen), OnSelect: func(w *gpui.Window) {
			e.loadLayout()
			w.Refresh()
		}},
		{Label: "Reset Layout", Icon: string(icons.IconRotateCcw), OnSelect: func(w *gpui.Window) {
			e.defaultLayout()
			w.Refresh()
		}},
	}
	return component.NewDropdownButton("Layout").Items(items...).
		Variant(component.ButtonOutline).Size(component.SizeXs)
}

func main() {
	e := newExample()

	demo.Run("Dock", 1280, 820, func(w *gpui.Window) gpui.Element {
		bar := elements.NewDiv().Flex().ItemsCenter().Gap_2().Px_3().Py_2().
			W_Full().BorderB(demo.Px(1)).Children(
			component.NewLabel("Examples").SemiBold().Size(component.SizeSm),
			elements.NewDiv().Flex1(),
			component.NewLabel("Drag tabs, split the edges, zoom with Shift+Escape.").Muted().Size(component.SizeXs),
			e.addMenu(),
		)

		status := component.NewStatusBar().
			Left(statusButton(icons.IconPanelLeft, "Toggle Left Dock", func(win *gpui.Window) {
				e.area.ToggleDock(component.DockLeft, win)
			})).
			Left(statusButton(icons.IconPanelBottom, "Toggle Bottom Dock", func(win *gpui.Window) {
				e.area.ToggleDock(component.DockBottom, win)
			})).
			Left(statusButton(icons.IconPanelRight, "Toggle Right Dock", func(win *gpui.Window) {
				e.area.ToggleDock(component.DockRight, win)
			})).
			Right(component.NewLabel(e.status).Muted().Size(component.SizeXs))

		page := elements.NewDiv().FlexCol().Size_Full().Children(bar, e.area, status)
		return demo.WindowPage(w, page)
	})
}

func statusButton(icon icons.IconName, tooltip string, onClick func(*gpui.Window)) gpui.Element {
	return component.NewButton("").Icon(string(icon)).Variant(component.ButtonGhost).
		Size(component.SizeXs).Tooltip(tooltip).
		OnPress(onClick)
}

// marshalLayout serializes a dock layout as pretty JSON.
func marshalLayout(state component.DockAreaState) ([]byte, error) {
	return json.MarshalIndent(state, "", "  ")
}

// unmarshalLayout reads a dock layout from JSON.
func unmarshalLayout(data []byte) (component.DockAreaState, error) {
	var state component.DockAreaState
	err := json.Unmarshal(data, &state)
	return state, err
}
