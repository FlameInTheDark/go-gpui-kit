package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// iconResolver is the optional hook every Icon drawn from a name or
// asset path asks for the source to draw instead (upstream
// set_icon_resolver). It receives the icon name (named icons) or
// asset path (path icons) and returns a replacement, or "" to keep
// the original. Data icons are never resolved.
var iconResolver func(path string) string

// SetIconResolver installs the icon source resolver (nil clears it).
// The resolver runs on every Icon draw and should be cheap.
func SetIconResolver(fn func(path string) string) { iconResolver = fn }

// ResolveIconPath returns the path a named/path Icon should draw:
// the resolver's answer when one is set, or path itself.
func ResolveIconPath(path string) string {
	if iconResolver == nil || path == "" {
		return path
	}
	if r := iconResolver(path); r != "" {
		return r
	}
	return path
}

// Icon is a standalone icon element (upstream Icon): a named lucide
// icon, an asset path, or raw SVG bytes, sized and colored like the
// icons components draw inside their own controls. Size precedence
// matches upstream: an explicit StyleRef size wins, then Px, then
// the Size enum step, then the window text font size. Create it
// once and reuse it across frames if you keep references to it.
type Icon struct {
	name        icons.IconName
	path        string
	data        []byte
	size        *Size
	px          float32
	color       *gc.Hsla
	transform   *elements.Transformation
	customStyle *style.StyleRefinement
	inner       *elements.Svg
}

// NewIcon creates an Icon for a named (registry) icon.
func NewIcon(name icons.IconName) *Icon {
	return &Icon{name: name, customStyle: style.NewStyleRefinement()}
}

// IconFromPath creates an Icon drawn from an asset path (loaded
// through the window's asset source, like upstream's path source).
func IconFromPath(path string) *Icon {
	return &Icon{path: path, customStyle: style.NewStyleRefinement()}
}

// IconFromData creates an Icon from raw SVG bytes (copied).
func IconFromData(data []byte) *Icon {
	cp := append([]byte(nil), data...)
	return &Icon{data: cp, customStyle: style.NewStyleRefinement()}
}

// EmptyIcon creates an icon with no source (draws nothing, still
// occupies its resolved size).
func EmptyIcon() *Icon {
	return &Icon{customStyle: style.NewStyleRefinement()}
}

// Path sets the asset path source, replacing any previous source.
func (i *Icon) Path(path string) *Icon {
	i.path = path
	i.name = ""
	i.data = nil
	return i
}

// Data sets raw SVG bytes as the source, replacing any previous source.
func (i *Icon) Data(data []byte) *Icon {
	i.data = append([]byte(nil), data...)
	i.name = ""
	i.path = ""
	return i
}

// Name sets a named (registry) icon source, replacing any previous source.
func (i *Icon) Name(name icons.IconName) *Icon {
	i.name = name
	i.path = ""
	i.data = nil
	return i
}

// Size sets the icon size step (upstream Sizable): SizeXs 12px,
// SizeSm 14px, SizeMd 16px, SizeLg 24px, SizeXl 28px. It clears any
// explicit Px size.
func (i *Icon) Size(s Size) *Icon {
	i.size = &s
	i.px = 0
	return i
}

// Px sets an explicit pixel size, clearing any Size step.
func (i *Icon) Px(v float32) *Icon {
	if v > 0 {
		i.px = v
		i.size = nil
	}
	return i
}

// TextColor sets the icon color (upstream Styled::text_color).
func (i *Icon) TextColor(c gc.Hsla) *Icon {
	i.color = &c
	return i
}

// Color is an alias for TextColor.
func (i *Icon) Color(c gc.Hsla) *Icon { return i.TextColor(c) }

// Rotate rotates the icon by radians about its center, replacing any
// previous transformation.
func (i *Icon) Rotate(radians float32) *Icon {
	t := elements.SvgRotate(geometry.Radians(radians))
	i.transform = &t
	return i
}

// Transform applies a scale/translate/rotate transformation about the
// icon center, replacing any previous transformation.
func (i *Icon) Transform(t elements.Transformation) *Icon {
	i.transform = &t
	return i
}

// StyleRef returns the icon's style refinement, applied after the
// resolved size (an explicit style size wins over Px/Size).
func (i *Icon) StyleRef() *style.StyleRefinement {
	if i.customStyle == nil {
		i.customStyle = style.NewStyleRefinement()
	}
	return i.customStyle
}

func (i *Icon) resolvedPx(w *gpui.Window) float32 {
	if i.px > 0 {
		return i.px
	}
	if i.size != nil {
		return i.size.iconSize()
	}
	return themed(w).FontSizeBase
}

func (i *Icon) build(w *gpui.Window) *elements.Svg {
	th := themed(w)
	color := th.Foreground
	if i.color != nil {
		color = *i.color
	}
	pxSize := i.resolvedPx(w)

	var svg *elements.Svg
	switch {
	case i.data != nil:
		svg = elements.NewSvgFromData(i.data)
		svg.Recolor(color)
		svg.StyleRef().SetSizeUniform(px(pxSize))
	case i.path != "":
		svg = elements.NewSvg(ResolveIconPath(i.path))
		svg.Recolor(color)
		svg.StyleRef().SetSizeUniform(px(pxSize))
	default:
		name := i.name
		if resolved := ResolveIconPath(string(name)); icons.Exists(icons.IconName(resolved)) {
			name = icons.IconName(resolved)
		}
		svg = icons.Svg(name, pxSize, color)
	}
	if i.transform != nil {
		svg.Transformation(*i.transform)
	}
	svg.StyleRef().SetFlexShrink0()
	if i.customStyle != nil && !i.customStyle.IsEmpty() {
		merged := svg.StyleRef().Merge(i.customStyle)
		*svg.StyleRef() = *merged
	}
	return svg
}

// ElementID implements gpui.Element.
func (i *Icon) ElementID() gpui.ElementId {
	if i.inner == nil {
		return gpui.ElementId{}
	}
	return i.inner.ElementID()
}

// RequestLayout implements gpui.Element.
func (i *Icon) RequestLayout(w *gpui.Window) {
	i.inner = i.build(w)
	w.RequestLayoutElement(i.inner)
}

// Prepaint implements gpui.Element.
func (i *Icon) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if i.inner != nil {
		i.inner.Prepaint(w, bounds)
	}
}

// Paint implements gpui.Element.
func (i *Icon) Paint(w *gpui.Window) {
	if i.inner != nil {
		i.inner.Paint(w)
	}
}
