# Marker / MarkerBar

Conversation rows and accent rails.

Source: `component/marker.go`, `basic.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#marker--markerbar---conversation-rows-and-accent-rails) · Example: [`component/marker_test.go`](../../component/marker_test.go)

## Usage

```go
plain := kit.NewMarker().
	Content(kit.NewMarkerContent().Text("Plain status update"))
```

## Features and API

`Marker` is a compact conversation/system row (the compact conversation marker):

- `NewMarker() *Marker`
- Setters: `ID(id)`, `Variant(MarkerPlain|MarkerSeparator|MarkerBorder)`, `Alignment(MarkerAlignStart|MarkerAlignCenter|MarkerAlignEnd)`, `Loading(bool)`, `LoadingStyle(MarkerSpinner|MarkerShimmer)`, `Icon(*MarkerIcon)`, `Content(*MarkerContent)`, `Child(e)`, `Children(es...)`, `TextColor(c)`, `SeparatorColor(c)`, `BorderColor(c)`
- `NewMarkerIcon() *MarkerIcon` - `Child(e)`, `Children(es...)`
- `NewMarkerContent() *MarkerContent` - `Text(s)`, `Child(e)`, `Children(es...)`

`MarkerBar` is the 3px accent rail used by lists and navigation:

`basic.go`

- `NewMarkerBar(color string) *MarkerBar` - color kinds: `"primary"`, `"danger"`, `"success"`, `"warning"`, `"info"`, `"muted"`; `Color(kind)`
