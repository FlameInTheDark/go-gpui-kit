# Tabs

Tab bar + content.

Source: `component/tabs.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#tabs--tab-bar--content) · Example: [`examples/syntect/main.go`](../../examples/syntect/main.go)

## Usage

```go
e.tabs = component.NewTabs(tabs).Variant(component.TabsPills).
	OnChange(func(_ string, w *gpui.Window) { w.Refresh() })
```

## Features and API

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
