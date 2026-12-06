# Tree

Recursive tree view.

Source: `component/tree.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#tree--recursive-tree-view) · Example: [`examples/editor/main.go`](../../examples/editor/main.go)

## Usage

```go
e.tree = component.NewTree(roots).
	Indent(16).
	IconSize(14).
	OnChange(func(id string, w *gpui.Window) {
```

## Features and API

- `type TreeNode struct { ID, Label, Icon string; Children []*TreeNode; Data any; Expanded, Disabled bool }` — the tree toggles `Expanded` itself
- `NewTree(roots []*TreeNode) *Tree`
- Setters: `OnChange(func(id string, w))`, `OnExpand(func(id string, expanded bool, w))`, `SelectedID(id)`, `Selected(id)`, `Indent(v)`, `IconSize(v)`, `ShowGuides()`
