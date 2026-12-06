# NavList

Sidebar navigation menu.

Source: `component/nav_list.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#navlist--sidebar-navigation-menu) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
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
```

## Features and API

- `type NavItem struct { ID, Label, Icon, Badge string; Disabled bool; Children []NavItem }`
- `NewNavList(items []NavItem) *NavList`
- Setters: `ActiveID(id)`, `Active()`, `SetActive(id)`, `OnChange(func(id string, w))`, `Size`, `Bordered()`
- One nesting level per `Children` depth; the active row gets an accent marker.
