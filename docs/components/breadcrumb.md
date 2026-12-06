# Breadcrumb

Path trail.

Source: `component/breadcrumb.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#breadcrumb--path-trail) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
Left(kit.NewBreadcrumb("Home", "Projects", "go-gpui-kit").Separator("chevron"))
```

## Features and API

- `NewBreadcrumb(parts ...string) *Breadcrumb`
- Setters: `OnPart(func(index int, w))`, `Separator(s string)`, `Size(Size)`
