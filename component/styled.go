// Package component provides the go-gpui-kit component library: the Go
// recreation of the kit (the kit) component set on top of
// go-gpui. Every component is a struct implementing gpui.Element that
// rebuilds its element tree from current state on each frame, reads colors
// from the active theme (github.com/FlameInTheDark/go-gpui-kit/theme) and
// renders lucide icons via the icons package.
package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Size enumerates the standard component size steps (the kit Sizing).
type Size int

// Component sizes.
const (
	SizeXs Size = iota
	SizeSm
	SizeMd
	SizeLg
	SizeXl
)

// padding returns the horizontal padding for the size step (the kit
// Size.input_px / button px).
func (s Size) padding() float32 {
	switch s {
	case SizeXs:
		return 4
	case SizeSm:
		return 8
	case SizeLg:
		return 12
	case SizeXl:
		return 16
	default:
		return 10
	}
}

// height returns the control height for the size step (the kit
// Size.input_h: h-5 / h-6 / h-8 / h-11).
func (s Size) height() float32 {
	switch s {
	case SizeXs:
		return 20
	case SizeSm:
		return 24
	case SizeLg:
		return 44
	case SizeXl:
		return 48
	default:
		return 32
	}
}

// buttonHeight returns the button height for the size step. Buttons are
// shorter than inputs at the Large step (the kit Button uses h-8 for both
// Medium and Large).
func (s Size) buttonHeight() float32 {
	switch s {
	case SizeXs:
		return 20
	case SizeSm:
		return 24
	case SizeLg:
		return 32
	case SizeXl:
		return 40
	default:
		return 32
	}
}

// fontSize returns the label font size for the size step (the kit text_xs /
// text_sm / text_base at a 16px rem).
func (s Size) fontSize() float32 {
	switch s {
	case SizeXs:
		return 12
	case SizeSm:
		return 14
	case SizeLg:
		return 16
	case SizeXl:
		return 18
	default:
		return 14
	}
}

// iconSize returns the icon side length for the size step (the kit Icon
// Size.XSmall..Large: size_3 / size_3p5 / size_4 / size_6).
func (s Size) iconSize() float32 {
	switch s {
	case SizeXs:
		return 12
	case SizeSm:
		return 14
	case SizeLg:
		return 24
	case SizeXl:
		return 28
	default:
		return 16
	}
}

// radius returns the corner radius for the size step. the kit uses the
// theme's base radius for every control size.
func (s Size) radius() float32 {
	return 6
}

// Disableable is implemented by components with a disabled state.
type Disableable interface {
	// Disabled reports whether the component ignores interaction.
	Disabled() bool
	// SetDisabled enables or disables the component.
	SetDisabled(v bool)
}

// Selectable is implemented by components with an on/off or selection state.
type Selectable interface {
	// Selected reports the current on/checked state.
	Selected() bool
	// SetSelected sets the on/checked state.
	SetSelected(v bool)
}

// themed returns the active theme for the window.
func themed(w *gpui.Window) *theme.Theme { return theme.Active(w) }

// px builds a geometry.Length from a logical pixel count.
func px(v float32) geometry.Length { return geometry.LengthFromPixels(geometry.Px(v)) }

// abs builds an AbsoluteLength from a logical pixel count (borders, radii).
func abs(v float32) geometry.AbsoluteLength { return geometry.PixelsLength(geometry.Px(v)) }

// def builds a DefiniteLength from a logical pixel count (padding, gap).
func def(v float32) geometry.DefiniteLength { return geometry.PixelsDefinite(geometry.Px(v)) }

// labelText renders a styled label: a Div carrying the text with explicit
// color and font size (Text inherits font styling from its parent Div).
func labelText(s string, c gc.Hsla, size float32) *elements.Div {
	d := elements.NewDiv()
	d.StyleRef().TextColor(c)
	d.StyleRef().TextSize(geometry.PixelsLength(geometry.Px(size)))
	return d.Child(elements.NewText(s))
}

// focusRing returns a refinement painting the 2px focus ring outside the
// element (as an outset shadow, so layout does not shift); apply inside a
// FocusStyle refinement.
func focusRing(w *gpui.Window) *style.StyleRefinement {
	t := themed(w)
	r := style.NewStyleRefinement()
	r.Shadow([]style.BoxShadow{
		style.NewBoxShadow(0, 0, t.Ring).WithSpreadRadius(2),
	})
	return r
}

// surface returns the base refinement for popover/dialog surfaces.
func surface(w *gpui.Window) *style.StyleRefinement {
	t := themed(w)
	r := style.NewStyleRefinement()
	r.BgColor(t.PopoverBackground)
	r.SetBorderColor(t.Border)
	r.Border(abs(1))
	r.Rounded(abs(t.RadiusLg))
	return r
}

// iconOf renders an icon element in c at the given size.
func iconOf(w *gpui.Window, name icons.IconName, size float32, c gc.Hsla) *elements.Svg {
	if size <= 0 {
		size = 16
	}
	return icons.Svg(name, size, c)
}

// overlayDim builds a full-screen dimming layer for modal overlays.
// overlayDim builds the dimming layer (full-window when wrapped by
// fullWindowOverlay).
func overlayDim(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv().Size_Full()
	d.StyleRef().BgColor(t.Overlay)
	return d
}

// fullWindowOverlay sizes a modal layer to the whole window and returns it
// wrapped in an Anchored + Deferred so it covers the viewport and paints
// above the rest of the tree regardless of where the component sits in the
// layout (a modal appended to a flex column would otherwise inherit a
// zero-size containing block and render nothing).
func fullWindowOverlay(w *gpui.Window, layer *elements.Div) gpui.Element {
	size := w.LogicalContentSize()
	st := layer.StyleRef()
	st.W(px(size.Width.AsF32()))
	st.H(px(size.Height.AsF32()))
	anchored := elements.NewAnchored(layer).
		Position(geometry.PointPixels(0, 0)).
		AnchorCorner(style.AnchorCornerTopLeft)
	return elements.NewDeferred(anchored)
}

// centerModalPanel lays out the overlay's single panel like the upstream
// dialog layer: horizontally centered, and either vertically centered or
// offset from the top edge by a tenth of the viewport height.
func centerModalPanel(w *gpui.Window, overlay *elements.Div, centered bool, marginTop *float32) {
	ost := overlay.StyleRef()
	ost.Flex()
	ost.JustifyCenter()
	if centered {
		ost.ItemsCenter()
		return
	}
	ost.ItemsStart()
	if vp := w.LogicalContentSize(); vp.Height.AsF32() > 0 {
		top := vp.Height.AsF32() / 10
		if marginTop != nil {
			top = *marginTop
		}
		ost.Pt(def(top))
	}
}

// idFor derives a stable element id from a component name plus a key.
func idFor(name string, key any) gpui.ElementId {
	switch k := key.(type) {
	case nil:
		return gpui.NameElementId(name)
	case string:
		if k == "" {
			return gpui.NameElementId(name)
		}
		return gpui.NameElementId(name + "-" + k)
	case int:
		return gpui.NameElementId(name + "-" + strconvInt(k))
	default:
		return gpui.NameElementId(name)
	}
}

func strconvInt(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// mountRoot registers a component's inner root with the window walk
// (wrapper elements forward request_layout to their child so the
// child joins the element table). Calling this instead of
// root.RequestLayout(w) keeps NodeOf/ElementBounds working for delegated
// elements: without it the root has no element bounds at paint time and
// every descendant content mask collapses to zero.
func mountRoot(root *elements.Div, w *gpui.Window) *elements.Div {
	w.RequestLayoutElement(root)
	return root
}

// prepaintRoot records the root's node and bounds in the frame tables and
// forwards the prepaint call (see mountRoot). RecordDelegated keeps the id
// path untouched: the wrapper already carries the root's id, and pushing it
// twice would change element-state hash keys between prepaint and paint.
func prepaintRoot(root *elements.Div, w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if node, ok := w.NodeOf(root); ok {
		w.RecordDelegated(root, node, bounds)
	}
	root.Prepaint(w, bounds)
}
