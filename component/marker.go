package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// MarkerVariant selects the visual treatment of a Marker.
type MarkerVariant int

// Marker variants.
const (
	// MarkerPlain is an inline row with no divider.
	MarkerPlain MarkerVariant = iota
	// MarkerSeparator centers the content between two semantic lines.
	MarkerSeparator
	// MarkerBorder draws a semantic bottom border under the row.
	MarkerBorder
)

// MarkerLoadingStyle selects the loading treatment of a Marker.
type MarkerLoadingStyle int

// Marker loading styles.
const (
	// MarkerSpinner shows a compact spinner beside the content.
	MarkerSpinner MarkerLoadingStyle = iota
	// MarkerShimmer pulses the content instead of adding an icon.
	MarkerShimmer
)

// MarkerAlignment places a Marker's children inside its full-width row.
type MarkerAlignment int

// Marker alignments.
const (
	// MarkerAlignStart keeps children at the leading edge.
	MarkerAlignStart MarkerAlignment = iota
	// MarkerAlignCenter centers children, like a system notice.
	MarkerAlignCenter
	// MarkerAlignEnd keeps children at the trailing edge.
	MarkerAlignEnd
)

// Marker is a compact row for conversation status, notifications and
// separators. It accepts arbitrary children plus optional icon and content
// slots; loading effects only affect the content slots, so icons and
// separators keep their appearance.
type Marker struct {
	id           string
	variant      MarkerVariant
	alignment    MarkerAlignment
	hasAlignment bool
	loading      bool
	loadingStyle MarkerLoadingStyle
	separator    gc.Hsla
	hasSeparator bool
	border       gc.Hsla
	hasBorder    bool
	color        gc.Hsla
	hasColor     bool
	icons        []*MarkerIcon
	contents     []*MarkerContent
	children     []gpui.Element
	lastPaintMS  int64
	root         *elements.Div
}

// NewMarker creates a plain marker row.
func NewMarker() *Marker { return &Marker{} }

// ID sets a stable identity for the marker (used for accessibility and
// animation state).
func (m *Marker) ID(id string) *Marker { m.id = id; return m }

// Variant sets the visual treatment (default MarkerPlain).
func (m *Marker) Variant(v MarkerVariant) *Marker { m.variant = v; return m }

// Alignment sets where the row places its children. Unset, a separator
// centers its content and every other variant starts at the leading edge.
func (m *Marker) Alignment(a MarkerAlignment) *Marker {
	m.alignment = a
	m.hasAlignment = true
	return m
}

// Loading enables or disables the configured loading effect.
func (m *Marker) Loading(v bool) *Marker { m.loading = v; return m }

// LoadingStyle selects the loading treatment (default MarkerSpinner).
func (m *Marker) LoadingStyle(s MarkerLoadingStyle) *Marker { m.loadingStyle = s; return m }

// Icon adds a configured icon slot.
func (m *Marker) Icon(i *MarkerIcon) *Marker {
	if i != nil {
		m.icons = append(m.icons, i)
	}
	return m
}

// Content adds a configured content slot.
func (m *Marker) Content(c *MarkerContent) *Marker {
	if c != nil {
		m.contents = append(m.contents, c)
	}
	return m
}

// Child adds an arbitrary element after the configured slots.
func (m *Marker) Child(e gpui.Element) *Marker {
	if e != nil {
		m.children = append(m.children, e)
	}
	return m
}

// Children adds arbitrary elements after the configured slots.
func (m *Marker) Children(es ...gpui.Element) *Marker {
	for _, e := range es {
		m.Child(e)
	}
	return m
}

// TextColor overrides the row text color (default muted foreground).
func (m *Marker) TextColor(c gc.Hsla) *Marker { m.color = c; m.hasColor = true; return m }

// SeparatorColor overrides the color of the separator lines.
func (m *Marker) SeparatorColor(c gc.Hsla) *Marker {
	m.separator = c
	m.hasSeparator = true
	return m
}

// BorderColor overrides the bottom border color of MarkerBorder.
func (m *Marker) BorderColor(c gc.Hsla) *Marker { m.border = c; m.hasBorder = true; return m }

// resolvedAlignment returns the explicit alignment or the variant default.
func (m *Marker) resolvedAlignment() MarkerAlignment {
	if m.hasAlignment {
		return m.alignment
	}
	if m.variant == MarkerSeparator {
		return MarkerAlignCenter
	}
	return MarkerAlignStart
}

// ElementID implements gpui.Element.
func (m *Marker) ElementID() gpui.ElementId {
	if m.root == nil {
		return gpui.ElementId{}
	}
	return m.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (m *Marker) RequestLayout(w *gpui.Window) { m.root = mountRoot(m.build(w), w) }

// Prepaint implements gpui.Element.
func (m *Marker) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(m.root, w, bounds)
}

// Paint implements gpui.Element.
func (m *Marker) Paint(w *gpui.Window) { m.root.Paint(w) }

func (m *Marker) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	m.lastPaintMS = w.NowMilliseconds()

	row := elements.NewDiv()
	row.ID(idFor("marker", m.id))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.W_Full()
	st.MinW_0()
	st.MinH(px(16))
	st.SetGap(def(8))
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	st.LineHeight(geometry.RelativeDefinite(1.5))

	textColor := t.MutedForeground
	if m.hasColor {
		textColor = m.color
	}
	st.TextColor(textColor)

	alignment := m.resolvedAlignment()
	switch alignment {
	case MarkerAlignCenter:
		st.JustifyCenter()
		st.TextAlignCenter()
	case MarkerAlignEnd:
		st.JustifyEnd()
		st.TextAlignRight()
	default:
		st.JustifyStart()
	}

	if m.variant == MarkerBorder {
		bc := t.Border
		if m.hasBorder {
			bc = m.border
		}
		st.BorderB(abs(1))
		st.SetBorderColor(bc)
		st.Pb(def(8))
	}

	lineColor := t.Border
	if m.hasSeparator {
		lineColor = m.separator
	}
	if m.variant == MarkerSeparator && alignment != MarkerAlignStart {
		row.Child(markerSeparatorLine(lineColor, false))
	}

	hasIcon := len(m.icons) > 0
	for _, icon := range m.icons {
		row.Child(icon.build(w))
	}
	if m.loading && m.loadingStyle == MarkerSpinner && !hasIcon {
		sp := NewSpinner().Size(12).Color(textColor)
		row.Child(NewMarkerIcon().Child(sp).build(w))
	}

	shimmer := m.loading && m.loadingStyle == MarkerShimmer
	for _, content := range m.contents {
		var child gpui.Element = content.build(w)
		if shimmer {
			child = m.shimmerContent(child, alignment)
		}
		row.Child(child)
	}
	for _, child := range m.children {
		row.Child(child)
	}

	if m.variant == MarkerSeparator && alignment != MarkerAlignEnd {
		row.Child(markerSeparatorLine(lineColor, true))
	}

	if shimmer {
		m.tick(w)
	}
	return row
}

// markerSeparatorLine builds one flex line beside a separator label. The
// trailing line has the inline margin; the leading line is mirrored.
func markerSeparatorLine(c gc.Hsla, trailing bool) gpui.Element {
	line := elements.NewDiv()
	ls := line.StyleRef()
	ls.Flex1()
	ls.MinW_0()
	ls.H(px(1))
	if trailing {
		ls.Ml(px(4))
	} else {
		ls.Mr(px(4))
	}
	ls.BgColor(c)
	return line
}

// shimmerContent wraps a content slot in an opacity pulse. The style system
// has no text-gradient primitive, so the animation matches the intended
// intent with the available paint properties.
func (m *Marker) shimmerContent(child gpui.Element, alignment MarkerAlignment) gpui.Element {
	key := m.id
	if key == "" {
		key = "content"
	}
	anim := elements.NewAnimation(1400).WithRepeat().WithAutoreverse().WithEasing(elements.EaseInOutQuad())
	return elements.WithAnimation(idFor("marker-shimmer", key), anim, child,
		func(child gpui.Element, t float32) gpui.Element {
			d := elements.NewDiv()
			ds := d.StyleRef()
			ds.Flex()
			ds.MinW_0()
			if alignment == MarkerAlignCenter {
				ds.JustifyCenter()
			} else if alignment == MarkerAlignEnd {
				ds.JustifyEnd()
			}
			ds.SetOpacity(0.6 + 0.4*t)
			d.Child(child)
			return d
		})
}

// tick keeps the window refreshing while a shimmer is visible.
func (m *Marker) tick(w *gpui.Window) {
	last := m.lastPaintMS
	ovlStartTicker(w, func(nowMS int64) bool {
		return nowMS-last < ovlTickStaleMS
	})
}

// MarkerIcon is a compact decorative icon slot inside a Marker.
type MarkerIcon struct {
	children []gpui.Element
}

// NewMarkerIcon creates an empty icon slot.
func NewMarkerIcon() *MarkerIcon { return &MarkerIcon{} }

// Child adds one element to the slot.
func (i *MarkerIcon) Child(e gpui.Element) *MarkerIcon {
	if e != nil {
		i.children = append(i.children, e)
	}
	return i
}

// Children adds elements to the slot.
func (i *MarkerIcon) Children(es ...gpui.Element) *MarkerIcon {
	for _, e := range es {
		i.Child(e)
	}
	return i
}

func (i *MarkerIcon) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	st := d.StyleRef()
	st.Flex()
	st.FlexNone()
	st.ItemsCenter()
	st.JustifyCenter()
	st.SetSizeUniform(px(16))
	for _, child := range i.children {
		d.Child(child)
	}
	return d
}

// MarkerContent is the independently styleable text or rich-content slot in
// a Marker.
type MarkerContent struct {
	children []gpui.Element
	shimmer  bool
}

// NewMarkerContent creates an empty content slot.
func NewMarkerContent() *MarkerContent { return &MarkerContent{} }

// Text adds text to the slot.
func (c *MarkerContent) Text(s string) *MarkerContent {
	c.children = append(c.children, elements.NewText(s))
	return c
}

// Child adds an arbitrary element to the slot.
func (c *MarkerContent) Child(e gpui.Element) *MarkerContent {
	if e != nil {
		c.children = append(c.children, e)
	}
	return c
}

// Children adds arbitrary elements to the slot.
func (c *MarkerContent) Children(es ...gpui.Element) *MarkerContent {
	for _, e := range es {
		c.Child(e)
	}
	return c
}

func (c *MarkerContent) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	st := d.StyleRef()
	st.MinW_0()
	for _, child := range c.children {
		d.Child(child)
	}
	return d
}
