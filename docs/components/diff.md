# Diff

Unified diff renderer.

Source: `component/diff.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#diff--unified-diff-renderer) · Example: [`examples/tig/main.go`](../../examples/tig/main.go)

## Usage

```go
if len(e.diff) > 0 {
	diff = component.NewDiff(e.diff).ShowLineNumbers().Width(760)
```

## Features and API

- `type DiffLine struct { Kind string; Text string }` — kinds `context`, `add`, `del`, `hunk` (`DiffHunk` et al.)
- `ParseUnifiedDiff(text string) []DiffLine`
- `NewDiff(lines []DiffLine) *Diff` — `ShowLineNumbers()`, `WordWrap()`, `FontSize(v)`, `Width`, `Height`, `Highlight(bool...)`
