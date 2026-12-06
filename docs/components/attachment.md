# Attachment

File chip.

Source: `component/attachment.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#attachment--file-chip) · Example: [`component/data_test.go`](../../component/data_test.go)

## Usage

```go
att := kit.NewAttachment("report.pdf").FileType("pdf").Size("2.4 MB").
	OnOpen(func(w *gpui.Window) { opened++ }).
	OnRemove(func(w *gpui.Window) { removed++ })
```

## Features and API

- `NewAttachment(name string) *Attachment`
- Setters: `FileType(kind string)` (pdf/image/code/text/…), `Size(size string)`, `OnRemove(func(w))`, `OnOpen(func(w))`, `Uploading(fraction float32)`
