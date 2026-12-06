# Pagination

Page selector.

Source: `component/pagination.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#pagination--page-selector) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
p := kit.NewPagination(9).OnChange(func(page int, w *gpui.Window) { pages = append(pages, page) })
```

## Features and API

- `NewPagination(totalPages int) *Pagination`
- Setters: `Page(v)`, `Current()`, `SetPage(v)`, `OnChange(func(page int, w))`, `SiblingCount(v)`, `Size`
