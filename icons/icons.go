// Package icons provides the lucide icon registry for go-gpui-kit plus
// helpers to render icons as go-gpui elements.
//
// The full lucide set (1830 icons) is embedded; custom SVGs can be added
// with Register. Icons are Lucide, ISC licensed (see NOTICE-LUCIDE).
package icons

import (
	"fmt"
	"sync"

	"github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
)

// DefaultSize is the side length used when Svg is given size <= 0.
var DefaultSize = float32(16)

var (
	mu    sync.RWMutex
	extra = map[string]string{}
)

// Exists reports whether name resolves to a built-in or registered icon.
func Exists(name IconName) bool {
	if _, ok := iconData[name]; ok {
		return true
	}
	mu.RLock()
	defer mu.RUnlock()
	_, ok := extra[name]
	return ok
}

// Register adds or replaces a custom icon. svg must be a complete SVG
// document or the inner content of one; it is stored verbatim.
func Register(name IconName, svg string) {
	mu.Lock()
	defer mu.Unlock()
	extra[name] = svg
}

// WrapFormat is the prefix of the canonical lucide SVG document; the two
// verbs are the width and height.
const WrapFormat = `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`

// FilledWrapFormat is the wrapper for solid icons whose inner content is a
// bare shape (lucide's "-fill" variants): the shape is filled with
// currentColor and has no stroke.
const FilledWrapFormat = `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 24 24" fill="currentColor" stroke="none">`

// Inner returns the full SVG document for name at the given size. Unknown
// names fall back to the "info" icon so a missing icon is visible, not
// silent.
func Inner(name IconName, size int) string {
	return fmt.Sprintf(WrapFormat, size, size) + innerFor(name) + "</svg>"
}

// InnerFilled returns the solid-fill document for name at the given size.
func InnerFilled(name IconName, size int) string {
	return fmt.Sprintf(FilledWrapFormat, size, size) + innerFor(name) + "</svg>"
}

func innerFor(name IconName) string {
	inner, ok := iconData[name]
	if !ok {
		mu.RLock()
		inner, ok = extra[name]
		mu.RUnlock()
	}
	if !ok {
		inner = iconData[IconInfo]
	}
	return inner
}

// SVG returns the full SVG document for name at DefaultSize.
func SVG(name IconName) string { return Inner(name, int(DefaultSize)) }

// Svg renders name as a go-gpui SVG element of size x size logical pixels,
// recolored to c (pass the theme foreground color explicitly; SVG elements
// do not inherit text color). size <= 0 selects DefaultSize.
func Svg(name IconName, size float32, c color.Hsla) *elements.Svg {
	if size <= 0 {
		size = DefaultSize
	}
	s := elements.NewSvgFromData([]byte(Inner(name, int(size))))
	s.Recolor(c)
	s.StyleRef().SetSizeUniform(geometry.LengthFromPixels(geometry.Px(size)))
	return s
}

// SvgFilled renders a solid "-fill" icon (bare shape geometry) as a filled
// go-gpui SVG of size x size logical pixels, recolored to c. Use it for the
// lucide fill variants, whose inner content has no stroke and would
// otherwise render as an outline.
func SvgFilled(name IconName, size float32, c color.Hsla) *elements.Svg {
	if size <= 0 {
		size = DefaultSize
	}
	s := elements.NewSvgFromData([]byte(InnerFilled(name, int(size))))
	s.Recolor(c)
	s.StyleRef().SetSizeUniform(geometry.LengthFromPixels(geometry.Px(size)))
	return s
}
