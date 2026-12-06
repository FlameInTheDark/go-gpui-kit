# GroupBox

Titled section.

Source: `component/group_box.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#groupbox--titled-section) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
group := kit.NewGroupBox("Group").Description("Meta").
	Content(elements.NewText("body content"))
```

## Features and API

- `NewGroupBox(title string) *GroupBox` — `Content(e)`, `Description(s)`, `Padding(v)`, `Border(bool)`
