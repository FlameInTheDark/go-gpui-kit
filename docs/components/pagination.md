# Pagination

Page selector.

Source: `component/pagination.go` · [All components](../COMPONENTS.md) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
p := kit.NewPagination(9).OnChange(func(page int, w *gpui.Window) { pages = append(pages, page) })
```

## Features and API

- `NewPagination(totalPages int) *Pagination`
- Setters: `Page(v)`, `Current()`, `SetPage(v)`, `OnChange(func(page int, w))`, `SiblingCount(v)`, `Size`
