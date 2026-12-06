# Calendar

Month grid.

Source: `component/calendar.go` (Go-side extra)` · Full API: [COMPONENTS.md](../COMPONENTS.md#calendar--month-grid) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Calendar", "A month grid with day selection.",
	component.NewCalendar().Month(12).Year(2026))
```

## Features and API

- `NewCalendar() *Calendar` — shows the current month, English weekday names.
- Setters: `Month(m int)`, `Year(y int)`, `SetDate(y, m, d)`, `Date() (y, m, d)`, `SelectedDay(d int)`, `OnSelect(func(y, m, d int, w))`, `Language(l string)`, `ShowHeader(bool...)`, `Width(v)`

```go
cal := component.NewCalendar().Width(300).
        OnSelect(func(y, m, d int, w *gpui.Window) {
                selected = fmt.Sprintf("%04d-%02d-%02d", y, m, d)
                w.Refresh()
        })
```
