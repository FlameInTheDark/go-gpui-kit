package component

import (
	"strings"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Label renders styled text (the kit Label): the base text element of the
// kit with theme-aware color, size and decoration presets.
type Label struct {
	text      string
	size      Size
	color     gc.Hsla
	hasColor  bool
	muted     bool
	secondary bool
	bold      bool
	semiBold  bool
	mono      bool
	title     bool
	descr     bool
	strike    bool
	underline bool
	truncate  bool
	align     string
	root      *elements.Div
}

// NewLabel creates a Label with the given text (base size, foreground).
func NewLabel(text string) *Label {
	return &Label{text: text, size: SizeMd}
}

// Size switches the font-size step.
func (l *Label) Size(s Size) *Label { l.size = s; return l }

// Color overrides the text color.
func (l *Label) Color(c gc.Hsla) *Label { l.color = c; l.hasColor = true; return l }

// Muted renders the text in MutedForeground.
func (l *Label) Muted() *Label { l.muted = true; return l }

// Secondary renders the text in SecondaryForeground.
func (l *Label) Secondary() *Label { l.secondary = true; return l }

// Bold renders the text with a bold weight.
func (l *Label) Bold() *Label { l.bold = true; return l }

// SemiBold renders the text with a semibold weight.
func (l *Label) SemiBold() *Label { l.semiBold = true; return l }

// Mono renders the text with a monospace font family.
func (l *Label) Mono() *Label { l.mono = true; return l }

// Title renders the text large and semibold (a section title).
func (l *Label) Title() *Label { l.title = true; return l }

// Description renders the text small and muted (a supporting line).
func (l *Label) Description() *Label { l.descr = true; return l }

// Strikethrough draws a line through the text.
func (l *Label) Strikethrough() *Label { l.strike = true; return l }

// Underline underlines the text.
func (l *Label) Underline() *Label { l.underline = true; return l }

// Truncate clips overflowing text with an ellipsis.
func (l *Label) Truncate() *Label { l.truncate = true; return l }

// TextAlign sets the horizontal alignment ("left", "center" or "right").
func (l *Label) TextAlign(align string) *Label { l.align = align; return l }

// ElementID implements gpui.Element.
func (l *Label) ElementID() gpui.ElementId {
	if l.root == nil {
		return gpui.ElementId{}
	}
	return l.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (l *Label) RequestLayout(w *gpui.Window) {
	l.root = l.build(w)
	if l.root == nil {
		return
	}
	w.RequestLayoutElement(l.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (l *Label) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if l.root == nil {
		return
	}
	if node, ok := w.NodeOf(l.root); ok {
		w.PrepaintElement(l.root, node)
		return
	}
	prepaintRoot(l.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (l *Label) Paint(w *gpui.Window) {
	if l.root == nil {
		return
	}
	w.PaintElement(l.root)
}

func (l *Label) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	color := t.Foreground
	size := l.size.fontSize()
	weight := font.FontWeight(0)

	switch {
	case l.title:
		size = t.FontSizeLg
		weight = font.FontWeight(600)
		color = t.Foreground
	case l.descr:
		size = t.FontSizeSm
		color = t.MutedForeground
	}
	if l.muted {
		color = t.MutedForeground
	}
	if l.secondary {
		color = t.SecondaryForeground
	}
	if l.hasColor {
		color = l.color
	}
	if l.bold {
		weight = font.FontWeight(700)
	} else if weight == 0 && l.semiBold {
		weight = font.FontWeight(600)
	}

	d := elements.NewDiv()
	d.ID(idFor("label", l.text))
	st := d.StyleRef()
	st.Flex()
	st.TextColor(color)
	st.TextSize(geometry.PixelsLength(geometry.Px(size)))
	if weight != 0 {
		st.FontWeight(weight)
	}
	if l.mono {
		st.FontFamily("monospace")
	}
	if l.strike {
		st.LineThrough()
	}
	if l.underline {
		st.Underline()
	}
	if l.truncate {
		st.Truncate()
	}
	switch l.align {
	case "left":
		st.TextAlignLeft()
	case "center":
		st.TextAlignCenter()
	case "right":
		st.TextAlignRight()
	}
	// A Text primitive does not break on a newline; it draws a missing-glyph
	// box instead. Split a multi-line label into one row per logical line so
	// paragraphs, notes and clamped previews keep their line structure.
	if strings.Contains(l.text, "\n") {
		st.FlexCol()
		st.W_Full()
		st.SetGap(def(0))
		for _, line := range strings.Split(l.text, "\n") {
			row := elements.NewDiv().Flex().FlexNone().MinW_0().W_Full()
			row.Child(elements.NewText(line))
			d.Child(row)
		}
		return d
	}
	d.Child(elements.NewText(l.text))
	return d
}
