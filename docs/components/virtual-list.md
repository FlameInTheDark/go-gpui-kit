# VirtualList

Virtualized list.

Source: `component/virtual_list.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#virtuallist--virtualized-list) · Example: [`component/dock_test.go`](../../component/dock_test.go)

## Usage

```go
vl := kit.NewVirtualList(50, 20, func(ix int, w *gpui.Window) gpui.Element {
	rendered[ix] = true
	d := elements.NewDiv()
	d.StyleRef().W_Full()
	d.StyleRef().BgColor(color.RGB(0x333333).Hsla())
	return d.Child(elements.NewText("row"))
})
```

## Features and API

- `NewVirtualList(count int, rowHeight float32, render func(ix int, w *gpui.Window) gpui.Element) *VirtualList`
- Setters: `SetCount(n)`, `ScrollTo(ix)`, `WithScrollbar()`, `Height(h)`, `OnScroll(func(top, visible, total int))`, `FollowBottom()`
