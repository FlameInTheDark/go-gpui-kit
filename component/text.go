package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/text"
	"unicode/utf8"
)

// richTextHighlight is one background highlight rule: every occurrence of
// match inside the text is drawn with the highlight color behind the glyphs.
type richTextHighlight struct {
	match string
	c     gc.Hsla
}

// RichText renders a styled rich-text block (the kit text): one string
// drawn with explicit color/size/weight refinements plus optional
// background highlights over matching runes. Highlights are compiled into
// explicit text runs (text.TextRun), so matched ranges carry their own
// per-run style exactly like the highlight pipeline.
type RichText struct {
	value      string
	color      gc.Hsla
	hasColor   bool
	size       float32
	hasSize    bool
	weight     int
	hasWeight  bool
	highlights []richTextHighlight

	root *elements.Div
}

// NewRichText creates a RichText from the given string.
func NewRichText(s string) *RichText { return &RichText{value: s} }

// WithTextColor overrides the base text color (default: theme Foreground).
func (r *RichText) WithTextColor(c gc.Hsla) *RichText { r.color = c; r.hasColor = true; return r }

// WithTextSize overrides the font size in logical pixels.
func (r *RichText) WithTextSize(px float32) *RichText { r.size = px; r.hasSize = true; return r }

// WithFontWeight overrides the font weight (400 normal, 700 bold).
func (r *RichText) WithFontWeight(w int) *RichText { r.weight = w; r.hasWeight = true; return r }

// WithHighlight draws c behind every occurrence of the given runes. Multiple
// WithHighlight calls stack; earlier rules win when matches overlap.
func (r *RichText) WithHighlight(runes string, c gc.Hsla) *RichText {
	if runes != "" {
		r.highlights = append(r.highlights, richTextHighlight{match: runes, c: c})
	}
	return r
}

// ElementID implements gpui.Element.
func (r *RichText) ElementID() gpui.ElementId {
	if r.root == nil {
		return gpui.ElementId{}
	}
	return r.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (r *RichText) RequestLayout(w *gpui.Window) { r.root = mountRoot(r.build(w), w) }

// Prepaint implements gpui.Element.
func (r *RichText) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(r.root, w, bounds)
}

// Paint implements gpui.Element.
func (r *RichText) Paint(w *gpui.Window) { r.root.Paint(w) }

func (r *RichText) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	base := t.Foreground
	if r.hasColor {
		base = r.color
	}

	d := elements.NewDiv()
	d.ID(idFor("rich-text", nil))
	st := d.StyleRef()
	st.TextColor(base)
	if r.hasSize {
		st.TextSize(geometry.PixelsLength(geometry.Px(r.size)))
	}
	if r.hasWeight {
		st.FontWeight(font.FontWeight(r.weight))
	}

	if len(r.highlights) == 0 {
		d.Child(elements.NewText(r.value))
		return d
	}
	d.Child(elements.NewText(r.value).WithRuns(r.buildRuns(w, base)))
	return d
}

// buildRuns compiles the highlight rules into per-run styles over the
// window's base text style. Run lengths are byte counts and always sum to
// len(value), as the Text element expects.
func (r *RichText) buildRuns(w *gpui.Window, base gc.Hsla) []text.TextRun {
	ts := w.TextStyle()
	f := ts.ToFont()
	if r.hasWeight {
		f.Weight = font.FontWeight(r.weight)
	}

	type span struct {
		start, end int
		c          gc.Hsla
	}
	var spans []span
	i := 0
	for i < len(r.value) {
		matched := false
		for _, h := range r.highlights {
			end := i + len(h.match)
			if end <= len(r.value) && r.value[i:end] == h.match {
				spans = append(spans, span{start: i, end: end, c: h.c})
				i = end
				matched = true
				break
			}
		}
		if !matched {
			// Advance one rune so multi-byte text never splits mid-rune.
			_, size := utf8.DecodeRuneInString(r.value[i:])
			if size < 1 {
				size = 1
			}
			i += size
		}
	}

	var runs []text.TextRun
	pos := 0
	emit := func(s string, c gc.Hsla, bg *gc.Hsla) {
		if s == "" {
			return
		}
		run := text.TextRun{Len: len(s), Font: f, Color: c}
		if bg != nil {
			run.BackgroundColor = bg
		}
		runs = append(runs, run)
	}
	for _, sp := range spans {
		if sp.start > pos {
			emit(r.value[pos:sp.start], base, nil)
		}
		c := sp.c
		emit(r.value[sp.start:sp.end], base, &c)
		pos = sp.end
	}
	if pos < len(r.value) {
		emit(r.value[pos:], base, nil)
	}
	return runs
}
