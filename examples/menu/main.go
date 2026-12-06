// Command menu shows the kit menu family: an AppMenuBar with File/Edit/Help
// menus, a Button with a DropdownMenu popup, and a standalone PopupMenu
// hosted in the page. Every selection updates the status line; arrow keys
// navigate open menus, Enter activates, Escape dismisses.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

func main() {
	status := "Nothing selected yet - open a menu."

	pick := func(label string) func(w *gpui.Window) {
		return func(w *gpui.Window) {
			status = "Selected: " + label
			w.Refresh()
		}
	}

	// --- AppMenuBar: headings across the top, each opening a PopupMenu. ---
	recent := component.NewPopupMenu().
		Item(component.NewPopupMenuItem("main.go").OnSelect(pick("Recent: main.go"))).
		Item(component.NewPopupMenuItem("menu.go").OnSelect(pick("Recent: menu.go"))).
		Item(component.NewPopupMenuItem("popup_menu.go").OnSelect(pick("Recent: popup_menu.go")))
	fileMenu := component.NewAppMenuFromItems("File",
		component.NewPopupMenuItem("New").Icon(icons.IconFilePlus).Keystroke("ctrl+n").OnSelect(pick("File > New")),
		component.NewPopupMenuItem("Open…").Icon(icons.IconFolderOpen).Keystroke("ctrl+o").OnSelect(pick("File > Open")),
		component.NewPopupMenuSubmenu("Open Recent", recent),
	)
	fileMenu.Menu.Separator()
	fileMenu.Menu.
		Item(component.NewPopupMenuItem("Save").Icon(icons.IconSave).Keystroke("ctrl+s").OnSelect(pick("File > Save"))).
		Item(component.NewPopupMenuItem("Save As…").OnSelect(pick("File > Save As"))).
		Separator().
		Item(component.NewPopupMenuItem("Quit").Icon(icons.IconTrash).Danger().OnSelect(pick("File > Quit")))
	editMenu := component.NewAppMenuFromItems("Edit",
		component.NewPopupMenuItem("Cut").Icon(icons.IconScissors).Keystroke("ctrl+x").OnSelect(pick("Edit > Cut")),
		component.NewPopupMenuItem("Copy").Icon(icons.IconCopy).Keystroke("ctrl+c").OnSelect(pick("Edit > Copy")),
		component.NewPopupMenuItem("Paste").Icon(icons.IconClipboardPaste).Keystroke("ctrl+v").OnSelect(pick("Edit > Paste")),
	)
	editMenu.Menu.Separator()
	editMenu.Menu.
		Item(component.NewPopupMenuItem("Word Wrap").Checked(true).Checkable(true).OnSelect(pick("Edit > Word Wrap (toggled)"))).
		Item(component.NewPopupMenuItem("Find…").Keystroke("ctrl+f").OnSelect(pick("Edit > Find")))
	helpMenu := component.NewAppMenuFromItems("Help",
		component.NewPopupMenuItem("About").Icon(icons.IconInfo).OnSelect(pick("Help > About")),
		component.NewPopupMenuLink("Documentation", "https://gpui-kit.com"),
	)
	menuBar := component.NewAppMenuBar(fileMenu, editMenu, helpMenu)

	// --- DropdownMenu: a button whose click opens a PopupMenu below it. ---
	actionsMenu := component.NewPopupMenu().
		Item(component.NewPopupMenuItem("Rename").OnSelect(pick("Actions > Rename"))).
		Item(component.NewPopupMenuItem("Duplicate").OnSelect(pick("Actions > Duplicate"))).
		Separator().
		Item(component.NewPopupMenuItem("Delete").Icon(icons.IconTrash).Danger().OnSelect(pick("Actions > Delete")))
	actions := component.NewButton("Actions").DropdownMenu(actionsMenu)

	// --- Standalone PopupMenu hosted in the page flow. For floating use,
	// host one in a Popover or wrap it with component.NewDropdownMenu. ---
	viewMenu := component.NewPopupMenu().
		Item(component.NewPopupMenuItem("List").Checked(true).Checkable(true).OnSelect(pick("View > List"))).
		Item(component.NewPopupMenuItem("Grid").OnSelect(pick("View > Grid"))).
		Item(component.NewPopupMenuItem("Compact").Disabled(true).OnSelect(pick("View > Compact"))).
		CheckSide(component.SideRight)
	viewMenu.SetOpen(false)
	toggleView := component.NewButton("Toggle view menu").OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		viewMenu.SetOpen(!viewMenu.IsOpen())
		if viewMenu.IsOpen() {
			viewMenu.Focus(w)
		}
		w.Refresh()
	})

	demo.Run("Menus", 720, 520, func(w *gpui.Window) gpui.Element {
		page := elements.NewDiv().FlexCol().Size_Full().Gap_4().P_4()
		page.Child(menuBar)

		rule := elements.NewDiv().W_Full().H(demo.Len(1))
		rule.StyleRef().BgColor(theme.Active(w).Border)
		page.Child(rule)

		body := elements.NewDiv().FlexCol().ItemsStart().Gap_4().P_2()
		body.Child(component.NewLabel("Last action").SemiBold())
		body.Child(component.NewLabel(status))
		body.Child(component.NewLabel("Try it: click File, hover Edit to switch, arrows + Enter inside a menu.").Muted())
		body.Child(actions)
		body.Child(toggleView)
		if viewMenu.IsOpen() {
			body.Child(viewMenu)
		}
		page.Child(body)
		return demo.WindowPage(w, page)
	})
}
