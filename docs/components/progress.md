# Progress

Progress bar.

Source: `component/progress.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#progress--progress-bar) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Progress", "Determinate and loading progress.",
	component.NewProgress().Value(35).ShowPercent().Width(280),
	component.NewProgress().Value(70).Label("Uploading").Width(280),
	component.NewProgress().Loading(true).Width(280))
```

## Features and API

- `NewProgress() *Progress` — `Value(v float32)` in 0..100 (negative = indeterminate), `Number()`, `SetValue`, `Label(s)`, `ShowPercent()`, `Color(c)`, `TrackColor(c)`, `Size`, `Width`
