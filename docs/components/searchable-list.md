# SearchableList

Filterable list.

Source: `component/searchable_list.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#searchablelist--filterable-list) · Example: [`component/input_test.go`](../../component/input_test.go)

## Usage

```go
sl := kit.NewSearchableList(items).Width(200).Height(100)
```

## Features and API

- `type ListItem struct { ID, Label, Icon, Description string; Disabled bool; Data any }`
- `NewSearchableList(items []ListItem) *SearchableList`
- Setters: `Placeholder(v)`, `OnSelect(func(item ListItem, w))`, `SelectedID(id)`, `Filter(v)`, `FilteredItems()`, `Width`, `Height`, `Size`
