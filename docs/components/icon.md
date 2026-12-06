# Icon

A standalone icon element: a named lucide icon, an asset path, or raw SVG bytes, sized and colored like the icons components draw inside their own controls.

Source: `component/icon.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#icon--standalone-icon-element)

## Usage

```go
check := component.NewIcon(icons.IconCheck).Size(component.SizeLg)
raw := component.IconFromData([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 12h16" stroke="currentColor"/></svg>`)).
    Px(20).
    Rotate(1.5708)
```

## Features and API

- Constructors: `NewIcon(name icons.IconName)`, `IconFromPath(path string)`, `IconFromData(data []byte)` (copied), `EmptyIcon()`. The fluent setters `Path`, `Data` and `Name` replace the source.
- Sizing precedence matches upstream: an explicit `StyleRef()` size wins, then `Px(v)`, then the `Size(...)` step (`SizeXs` 12px, `SizeSm` 14px, `SizeMd` 16px, `SizeLg` 24px, `SizeXl` 28px), then the window text font size.
- `TextColor(c)` / `Color(c)` sets the icon color (default: theme foreground); the glyph is recolored as a monochrome mask.
- `Rotate(radians)` and `Transform(elements.Transformation)` apply scale/translate/rotate about the element center; each replaces the previous transformation.
- `StyleRef()` exposes the full style refinement (size, flex shrink, opacity, ...), applied after the resolved size.
- `SetIconResolver(fn)` / `ResolveIconPath(path)` install the global source-resolution hook: named icons resolve by name, path icons by asset path, empty answers keep the original, and data icons are never resolved. (Kit-internal control icons draw through `icons.Svg` directly and do not go through the resolver.)
