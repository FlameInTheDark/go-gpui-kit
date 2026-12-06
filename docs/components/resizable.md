# Resizable

Panel splitters.

Source: `component/resizable.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#resizable--panel-splitters) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Resizable", "Nested resizable panels.",
	component.NewResizablePanelGroup(
		component.ResizablePanel{Content: left, Size: 200},
		component.ResizablePanel{Content: right},
	))
```

## Features and API

- `type ResizablePanel struct { ID string; Content gpui.Element; Size float32; Min, Max float32 }`
- `NewResizablePanelGroup(panels ...ResizablePanel) *ResizablePanelGroup`
- Setters: `Direction("h"|"v")`, `OnResize(func(sizes []float32, w))`, `HandleWidth(w)`, `Sizes()`, `SetSize(id, size)`
