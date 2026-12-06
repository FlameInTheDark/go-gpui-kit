package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/text"
)

// TextView renders a Markdown source document as themed paragraphs (the kit
// TextView). With Selectable(true), a long press selects the word under the
// finger and leaves grab handles plus an edit menu (Copy / Select All),
// exactly like the editable inputs; dragging a handle moves that end of
// the selection. Paragraphs are the selectable unit of layout: headings,
// lists, code blocks and tables render as plain paragraphs too, which is
// the simplification this port makes compared to the full renderer.
type TextView struct {
	src        string
	selectable bool

	paras   []tvPara
	docText string
	selA    int // ordered selection start (rune index into docText)
	selB    int // ordered selection end
	touch   touchSel

	frame     geometry.Bounds[geometry.Pixels]
	touchMenu *elements.Div
	root      *elements.Div

	// Geometry captured at paint time, indexed like paras.
	paraBounds []geometry.Bounds[geometry.Pixels]
	paraLays   []*text.LineLayout
}

type tvPara struct {
	text  string
	txt   *elements.Text
	start int // rune index of the paragraph's first character in docText
}

// NewTextView creates a TextView rendering src as paragraphs.
func NewTextView(src string) *TextView {
	return &TextView{src: src}
}

// Selectable enables long-press word selection with handles and an edit
// menu (on by default when set without a value is not used; call
// Selectable(true)).
func (tv *TextView) Selectable(v ...bool) *TextView {
	tv.selectable = true
	if len(v) > 0 {
		tv.selectable = v[0]
	}
	return tv
}

// Text returns the plain document text (paragraphs joined by blank lines).
func (tv *TextView) Text() string { return tv.docText }

// SelectedText returns the touch-selected text ("" when nothing selected).
func (tv *TextView) SelectedText() string {
	if !tv.touch.active || tv.selA >= tv.selB {
		return ""
	}
	return selectedRunesText(tv.docText, tv.selA, tv.selB)
}

// ElementID implements gpui.Element.
func (tv *TextView) ElementID() gpui.ElementId {
	if tv.root == nil {
		return gpui.ElementId{}
	}
	return tv.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (tv *TextView) RequestLayout(w *gpui.Window) { tv.root = mountRoot(tv.build(w), w) }

// Prepaint implements gpui.Element.
func (tv *TextView) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	tv.frame = bounds
	prepaintRoot(tv.root, w, bounds)
}

// Paint implements gpui.Element.
func (tv *TextView) Paint(w *gpui.Window) {
	tv.root.Paint(w)
	tv.paraBounds = tv.paraBounds[:0]
	tv.paraLays = tv.paraLays[:0]
	for i := range tv.paras {
		tv.paraBounds = append(tv.paraBounds, w.ElementBounds(tv.paras[i].txt))
		tv.paraLays = append(tv.paraLays, tv.paras[i].txt.Layout())
	}
}

// paraGeom returns the last painted bounds/layout for paragraph i.
func (tv *TextView) paraGeom(w *gpui.Window, i int) (geometry.Bounds[geometry.Pixels], *text.LineLayout, bool) {
	if i < 0 || i >= len(tv.paras) {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	if i < len(tv.paraLays) && tv.paraLays[i] != nil && i < len(tv.paraBounds) && tv.paraBounds[i].Size.Width.AsF32() > 0 {
		return tv.paraBounds[i], tv.paraLays[i], true
	}
	lay := tv.paras[i].txt.Layout()
	if lay == nil {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	return w.ElementBounds(tv.paras[i].txt), lay, true
}

// textViewParagraphs splits a Markdown source into plain paragraphs:
// consecutive non-empty lines joined with spaces, inline markup stripped.
func textViewParagraphs(src string) []string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	var paras []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, MarkdownInline(strings.Join(cur, " ")))
			cur = nil
		}
	}
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		// Block markers keep their paragraph but lose the marker through
		// the same inline stripping the simple renderer applies.
		trimmed = strings.TrimSpace(strings.TrimLeft(trimmed, "#>"))
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			trimmed = trimmed[2:]
		}
		cur = append(cur, trimmed)
	}
	flush()
	return paras
}

func (tv *TextView) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	paras := textViewParagraphs(tv.src)
	tv.paras = tv.paras[:0]
	tv.docText = strings.Join(paras, "\n\n")

	d := elements.NewDiv()
	d.ID(idFor("text-view", nil))
	st := d.StyleRef()
	st.FlexCol()
	st.SetGap(def(12))
	st.W_Full()
	st.WhitespaceNormal()
	st.Relative()
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase)))

	start := 0
	for _, p := range paras {
		txt := elements.NewText(p)
		tv.paras = append(tv.paras, tvPara{text: p, txt: txt, start: start})
		start += runeCount(p) + 2 // paragraph separator "\n\n"
		// Row wrapper (as in Label): a definite-width flex row so the
		// Text element wraps against the container width instead of
		// its max-content width.
		row := elements.NewDiv().Flex().FlexNone().MinW_0().W_Full()
		row.Child(txt)
		d.Child(row)
	}

	// Selection highlight quads from the previous frame's painted
	// geometry (run backgrounds paint on the wrong visual line when a
	// paragraph wraps).
	if tv.selectable && tv.touch.active && tv.selB > tv.selA {
		for i, para := range tv.paras {
			if i >= len(tv.paraLays) || tv.paraLays[i] == nil {
				continue
			}
			la := tv.selA - para.start
			lb := tv.selB - para.start
			if la < 0 {
				la = 0
			}
			if lb > runeCount(para.text) {
				lb = runeCount(para.text)
			}
			if lb <= la {
				continue
			}
			lh := tv.paraLays[i].Ascent.AsF32() + tv.paraLays[i].Descent.AsF32()
			if lh <= 0 {
				lh = textLineHeight(SizeMd)
			}
			for _, r := range wrappedSelectionRects(tv.paraBounds[i], tv.paraLays[i], para.text, la, lb, lh) {
				d.Child(selectionQuadDiv(t, tv.frame, r))
			}
		}
	}

	if tv.selectable {
		d.OnLongPress(func(ev platform.LongPressEvent, w *gpui.Window) { tv.touch.longPress(tv, w, ev) })
		d.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			tv.touch.pressInside(tv, w, ev.Position)
		})
		d.OnAnyMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			tv.touch.outsidePress(tv, w, ev, tv.touchMenu)
		})
		els, menu := tv.touch.overlay(tv, w, "textview")
		tv.touchMenu = menu
		for _, el := range els {
			d.Child(el)
		}
	}
	return d
}

// --- touch host ---

func (tv *TextView) touchText() string { return tv.docText }

func (tv *TextView) touchOffsetAt(w *gpui.Window, pos geometry.Point[geometry.Pixels]) (int, bool) {
	if len(tv.paras) == 0 {
		return 0, false
	}
	pi := tv.paraIndexAtY(w, pos.Y.AsF32())
	para := &tv.paras[pi]
	b, lay, ok := tv.paraGeom(w, pi)
	if !ok {
		return para.start, true
	}
	lh := lay.Ascent.AsF32() + lay.Descent.AsF32()
	if lh <= 0 {
		lh = textLineHeight(SizeMd)
	}
	local := geometry.PointPixels(pos.X.AsF32()-b.Origin.X.AsF32(), pos.Y.AsF32()-b.Origin.Y.AsF32())
	var byteIx int
	if lay.Wrapped != nil {
		byteIx, _, _ = lay.Wrapped.IndexForPosition(local, geometry.Px(lh))
	} else {
		byteIx = lay.ClosestIndexForX(local.X)
	}
	ix := para.start + byteToRune(para.text, byteIx)
	return clampInt(ix, 0, runeCount(tv.docText)), true
}

func (tv *TextView) paraIndexAtY(w *gpui.Window, y float32) int {
	best := 0
	bestDist := float32(1e9)
	for i := range tv.paras {
		b, _, ok := tv.paraGeom(w, i)
		if !ok {
			continue
		}
		top, bottom := b.Origin.Y.AsF32(), b.Origin.Y.AsF32()+b.Size.Height.AsF32()
		if y >= top-2 && y <= bottom+2 {
			return i
		}
		d := top - y
		if y > bottom {
			d = y - bottom
		}
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	return best
}

func (tv *TextView) touchInsideText(w *gpui.Window, pos geometry.Point[geometry.Pixels]) bool {
	for i := range tv.paras {
		b, _, ok := tv.paraGeom(w, i)
		if !ok {
			continue
		}
		x, y := pos.X.AsF32(), pos.Y.AsF32()
		if x >= b.Origin.X.AsF32()-2 && x <= b.Origin.X.AsF32()+b.Size.Width.AsF32()+1 &&
			y >= b.Origin.Y.AsF32()-2 && y <= b.Origin.Y.AsF32()+b.Size.Height.AsF32()+2 {
			return true
		}
	}
	return false
}

func (tv *TextView) touchCaretBox(w *gpui.Window, runeIx int) (float32, float32, float32, bool) {
	if len(tv.paras) == 0 {
		return 0, 0, 0, false
	}
	ix := clampInt(runeIx, 0, runeCount(tv.docText))
	pi := len(tv.paras) - 1
	for i := range tv.paras {
		if ix <= tv.paras[i].start+runeCount(tv.paras[i].text) {
			pi = i
			break
		}
	}
	para := &tv.paras[pi]
	b, lay, ok := tv.paraGeom(w, pi)
	if !ok {
		return 0, 0, 0, false
	}
	byteIx := runeToByte(para.text, clampInt(ix-para.start, 0, runeCount(para.text)))
	lh := lay.Ascent.AsF32() + lay.Descent.AsF32()
	if lh <= 0 {
		lh = textLineHeight(SizeMd)
	}
	var x, y float32
	if lay.Wrapped != nil {
		pt, ok := lay.Wrapped.PositionForIndex(byteIx, geometry.Px(lh))
		if !ok {
			return 0, 0, 0, false
		}
		x = b.Origin.X.AsF32() + pt.X.AsF32()
		y = b.Origin.Y.AsF32() + pt.Y.AsF32()
	} else {
		x = b.Origin.X.AsF32() + lay.XForIndex(byteIx).AsF32()
		y = b.Origin.Y.AsF32()
	}
	root := tv.frame
	visible := root.Size.Width.AsF32() > 0 &&
		x >= root.Origin.X.AsF32() && x <= root.Origin.X.AsF32()+root.Size.Width.AsF32() &&
		y >= root.Origin.Y.AsF32() && y < root.Origin.Y.AsF32()+root.Size.Height.AsF32()
	return x, y, lh, visible
}

func (tv *TextView) touchAnchorCursor() (int, int) { return tv.selA, tv.selB }

func (tv *TextView) touchSetSelection(w *gpui.Window, anchor, cursor int) {
	n := runeCount(tv.docText)
	anchor = clampInt(anchor, 0, n)
	cursor = clampInt(cursor, 0, n)
	tv.selA, tv.selB = orderedRange(anchor, cursor)
}

func (tv *TextView) touchRootBounds() geometry.Bounds[geometry.Pixels] { return tv.frame }

func (tv *TextView) touchFocus(w *gpui.Window) {}

func (tv *TextView) touchIsFocused(w *gpui.Window) bool { return true }

func (tv *TextView) touchDropSelection() {
	tv.selA = tv.selB
}

func (tv *TextView) touchMenuItems(w *gpui.Window) []touchMenuItem {
	sel := tv.SelectedText()
	copyable := sel != ""
	n := runeCount(tv.docText)
	canSelectAll := n > 0 && !(tv.selA == 0 && tv.selB == n)
	return touchEditMenuItems(false, copyable, canSelectAll,
		nil,
		func(w *gpui.Window) { // Copy
			CopyToClipboard(w, tv.SelectedText())
			tv.touch.menuOpen = false
			w.Refresh()
		},
		nil,
		func(w *gpui.Window) { // Select All
			tv.selA, tv.selB = 0, n
			w.Refresh()
		})
}
