# History / HistoryBar

Undo-redo stack.

Source: `component/history.go` · [All components](../COMPONENTS.md) · Example: [`component/dock_test.go`](../../component/dock_test.go)

## Usage

```go
func TestHistoryUndoRedo(t *testing.T) {
	h := kit.NewHistory[string]()
```

## Features and API

- `NewHistory[T any]() *History[T]` — `Push(state)`, `Undo() (T, bool)`, `Redo()`, `CanUndo()`, `CanRedo()`, `Len()`, `Limit(n)`, `Clear()`
- `NewHistoryBar[T any](h *History[T]) *HistoryBar[T]` — undo/redo button bar; `OnStateChange(func(state T, w))`
