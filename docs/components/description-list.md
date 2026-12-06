# DescriptionList

Label/value pairs.

Source: `component/description_list.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#descriptionlist--labelvalue-pairs) · Example: [`component/nav_test.go`](../../component/nav_test.go)

## Usage

```go
list := kit.NewDescriptionList().
	Item("Name", "go-gpui-kit").
	ItemElement("Icon", icons.Svg(icons.IconInbox, 14, gc.RGB(0x444444).Hsla())).
	Bordered()
```

## Features and API

- `NewDescriptionList() *DescriptionList`
- Setters: `Item(label, value string)`, `ItemElement(label string, value gpui.Element)`, `Horizontal()`, `Bordered()`
