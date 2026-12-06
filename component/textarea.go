package component

import (
	"math"
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
	"github.com/FlameInTheDark/go-gpui/text"
)

// textLineHeight returns the approximate rendered line height for a size
// step: the default text style line height is geometry.Phi (~1.618) times
// the font size, rounded to whole pixels like TextStyle.LineHeightInPixels.
func textLineHeight(s Size) float32 {
	return float32(math.Round(float64(s.fontSize() * 1.618)))
}

// TextArea is a multi-line text field (the kit textarea): the same
// rune-correct editing core as Input with newline insertion, line-wise
// Up/Down caret movement, wrapping text (WhitespaceNormal) and a box that
// grows with its content.
type TextArea struct {
	edit        textEditing
	placeholder string
	rows        int
	maxRows     int
	autoGrow    bool
	variant     InputVariant
	size        Size
	width       float32
	fill        bool
	flat        bool
	disabled    bool
	readOnly    bool
	handle      gpui.FocusHandle

	// highlightLang enables syntax-colored runs per line ("go", "rust",
	// "json", "toml", ...); empty renders plain text.
	highlightLang string

	onKeyDown func(ev platform.KeyDownEvent, w *gpui.Window)
	onChange  func(value string, w *gpui.Window)

	// Touch selection state and per-frame line references (for mapping
	// points to rune offsets and caret boxes in touchSelection.go).
	touch     touchSel
	touchMenu *elements.Div
	frame     geometry.Bounds[geometry.Pixels]
	lh        float32
	lineRefs  []taLineRef
	// Geometry captured at paint time, indexed like lineRefs.
	lineBounds []geometry.Bounds[geometry.Pixels]
	lineLays   []*text.LineLayout

	root *elements.Div
}

// taLineRef is one rendered logical line of a TextArea.
type taLineRef struct {
	text  string
	txt   *elements.Text
	start int // rune index of the line's first character
}

// NewTextArea creates an empty multi-line text area (3 visible rows).
func NewTextArea() *TextArea {
	return &TextArea{
		rows:    3,
		variant: InputOutlined,
		size:    SizeMd,
		handle:  gpui.NewFocusHandle(),
	}
}

// Value replaces the text (caret parked at the end).
func (ta *TextArea) Value(v string) *TextArea { ta.SetText(v); return ta }

// Text returns the current value.
func (ta *TextArea) Text() string { return ta.edit.value }

// SetText replaces the text (caret parked at the end).
func (ta *TextArea) SetText(s string) *TextArea {
	ta.touch.reset()
	ta.edit.set(s)
	return ta
}

// Placeholder sets the hint text shown when the text area is empty.
func (ta *TextArea) Placeholder(s string) *TextArea { ta.placeholder = s; return ta }

// Rows sets the minimum number of visible lines (default 3).
func (ta *TextArea) Rows(n int) *TextArea {
	if n < 1 {
		n = 1
	}
	ta.rows = n
	return ta
}

// MaxRows clamps the AutoGrow height to at most n lines (0 = unclamped).
func (ta *TextArea) MaxRows(n int) *TextArea { ta.maxRows = n; return ta }

// AutoGrow makes the box height follow the content (one line per newline),
// clamped to MaxRows when set.
func (ta *TextArea) AutoGrow() *TextArea { ta.autoGrow = true; return ta }

// Variant switches the surface appearance.
func (ta *TextArea) Variant(v InputVariant) *TextArea { ta.variant = v; return ta }

// Size switches the size step (font size, padding).
func (ta *TextArea) Size(s Size) *TextArea { ta.size = s; return ta }

// Width sets a fixed width in logical pixels; 0 lets the box stretch with
// its container. Wrapped text fills the box width.
func (ta *TextArea) Width(w float32) *TextArea {
	ta.width = w
	ta.fill = false
	return ta
}

// FillWidth makes the box grow horizontally inside row containers.
func (ta *TextArea) FillWidth() *TextArea { ta.fill = true; return ta }

// Highlight colors the text with the built-in highlighter for the given
// language ("go", "rust", "json", "toml", ...). The runs are recomputed from
// the current value each frame, so editing keeps highlighting live.
func (ta *TextArea) Highlight(lang string) *TextArea { ta.highlightLang = lang; return ta }

// Flat removes the border, radius and surface (for InputGroup composition).
func (ta *TextArea) Flat() *TextArea { ta.flat = true; return ta }

// ReadOnly makes the text area non-editable.
func (ta *TextArea) ReadOnly() *TextArea { ta.readOnly = true; return ta }

// Focus attaches a caller-provided focus handle; the text area otherwise
// keeps the handle auto-created at construction.
func (ta *TextArea) Focus(h gpui.FocusHandle) *TextArea {
	if h.IsValid() {
		ta.handle = h
	}
	return ta
}

// OnKeyDown registers a handler invoked before the built-in editing; call
// w.StopPropagation to consume a key.
func (ta *TextArea) OnKeyDown(f func(ev platform.KeyDownEvent, w *gpui.Window)) *TextArea {
	ta.onKeyDown = f
	return ta
}

// OnChange registers a handler fired after every value edit (including
// newline insertion).
func (ta *TextArea) OnChange(f func(value string, w *gpui.Window)) *TextArea {
	ta.onChange = f
	return ta
}

// Disabled implements Disableable.
func (ta *TextArea) Disabled() bool { return ta.disabled }

// SetDisabled implements Disableable.
func (ta *TextArea) SetDisabled(v bool) { ta.disabled = v }

// minLines returns the line count that determines the box height: the
// content lines when AutoGrow, otherwise Rows, clamped to MaxRows.
func (ta *TextArea) minLines() int {
	lines := ta.rows
	if lines < 1 {
		lines = 1
	}
	if ta.autoGrow {
		if c := strings.Count(ta.edit.value, "\n") + 1; c > lines {
			lines = c
		}
		if ta.maxRows > 0 && lines > ta.maxRows {
			lines = ta.maxRows
		}
	}
	return lines
}

// ElementID implements gpui.Element.
func (ta *TextArea) ElementID() gpui.ElementId {
	if ta.root == nil {
		return gpui.ElementId{}
	}
	return ta.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (ta *TextArea) RequestLayout(w *gpui.Window) { ta.root = mountRoot(ta.build(w), w) }

// Prepaint implements gpui.Element.
func (ta *TextArea) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	ta.frame = bounds
	prepaintRoot(ta.root, w, bounds)
}

// Paint implements gpui.Element.
func (ta *TextArea) Paint(w *gpui.Window) {
	ta.root.Paint(w)
	ta.lineBounds = ta.lineBounds[:0]
	ta.lineLays = ta.lineLays[:0]
	for i := range ta.lineRefs {
		ta.lineBounds = append(ta.lineBounds, w.ElementBounds(ta.lineRefs[i].txt))
		ta.lineLays = append(ta.lineLays, ta.lineRefs[i].txt.Layout())
	}
}

// lineGeom returns the last painted bounds/layout for line i.
func (ta *TextArea) lineGeom(w *gpui.Window, i int) (geometry.Bounds[geometry.Pixels], *text.LineLayout, bool) {
	if i < 0 || i >= len(ta.lineRefs) {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	if i < len(ta.lineLays) && ta.lineLays[i] != nil && i < len(ta.lineBounds) && ta.lineBounds[i].Size.Width.AsF32() > 0 {
		return ta.lineBounds[i], ta.lineLays[i], true
	}
	lay := ta.lineRefs[i].txt.Layout()
	if lay == nil {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	return w.ElementBounds(ta.lineRefs[i].txt), lay, true
}

func (ta *TextArea) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	focused := ta.handle.IsValid() && w.Focused() == ta.handle
	pad := ta.size.padding()
	py := float32(math.Round(float64(pad) * 0.6))
	lh := textLineHeight(ta.size)
	ta.lh = lh

	d := elements.NewDiv()
	d.ID(idFor("textarea", int(ta.handle.FocusID())))
	st := d.StyleRef()
	st.FlexCol()
	st.Relative()
	st.SetGap(def(0))
	st.WhitespaceNormal() // descendants wrap at the box width
	st.Px(def(pad))
	st.Py(def(py))
	st.MinH(px(float32(ta.minLines())*lh + 2*py))
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(ta.size.fontSize())))
	switch {
	case ta.fill:
		st.Flex1()
		st.MinW(px(0))
	case ta.width > 0:
		st.W(px(ta.width))
	}
	if !ta.flat {
		if bg, ok := inputBgColor(ta.variant, t); ok {
			st.BgColor(bg)
		}
		st.SetBorderColor(t.InputBorder)
		st.Border(abs(1))
		st.Rounded(abs(ta.size.radius()))
	}
	if !ta.disabled && ta.handle.IsValid() {
		d.FocusStyle(func(fs *style.StyleRefinement) {
			fs.SetBorderColor(t.Ring)
		})
	}

	// Caret when focused, placeholder when empty and unfocused. Each logical
	// line is its own Text element: the Text primitive does not break on
	// newline, so a single Text would draw newlines as missing-glyph boxes.
	switch {
	case ta.edit.value == "" && ta.placeholder != "" && !(focused && !ta.disabled):
		d.Child(labelText(ta.placeholder, t.MutedForeground, ta.size.fontSize()))
	default:
		for _, line := range ta.lineElements(w, t, focused) {
			d.Child(line)
		}
	}

	// Touch selection highlight quads from the previous frame's painted
	// line geometry (run backgrounds paint on the wrong visual line
	// when a logical line wraps).
	if ta.touch.active && focused {
		if a, b, ok := ta.edit.selection(); ok {
			for i, ref := range ta.lineRefs {
				if i >= len(ta.lineLays) || ta.lineLays[i] == nil {
					continue
				}
				la := a - ref.start
				lb := b - ref.start
				if la < 0 {
					la = 0
				}
				if lb > runeCount(ref.text) {
					lb = runeCount(ref.text)
				}
				if lb <= la {
					continue
				}
				for _, r := range wrappedSelectionRects(ta.lineBounds[i], ta.lineLays[i], ref.text, la, lb, lh) {
					d.Child(selectionQuadDiv(t, ta.frame, r))
				}
			}
		}
	}

	if !ta.disabled && ta.handle.IsValid() {
		d.TrackFocus(ta.handle)
		d.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) { ta.keyDown(ev, w) })
		d.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			ta.touch.pressInside(ta, w, ev.Position)
			w.Focus(ta.handle)
		})
		d.OnLongPress(func(ev platform.LongPressEvent, w *gpui.Window) { ta.touch.longPress(ta, w, ev) })
		d.OnAnyMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			ta.touch.outsidePress(ta, w, ev, ta.touchMenu)
		})
	}

	// Touch selection handles and edit menu float over the text area.
	if !ta.disabled && len(ta.lineRefs) > 0 {
		els, menu := ta.touch.overlay(ta, w, "textarea")
		ta.touchMenu = menu
		for _, el := range els {
			d.Child(el)
		}
	}
	return d
}

// lineElements renders one row per logical line. The caret row carries the
// caret at the byte offset inside its own line, so Up/Down and column edits
// line up with the text. Rows are full width so WhitespaceNormal wrapping
// happens against the box width; a row wrapper keeps the caret's horizontal
// flex growth from stretching the line vertically in the column.
func (ta *TextArea) lineElements(w *gpui.Window, t *theme.Theme, focused bool) []gpui.Element {
	lines := strings.Split(ta.edit.value, "\n")

	caretLine, caretCol := -1, 0
	if focused && !ta.disabled {
		b := runeToByte(ta.edit.value, ta.edit.cursor)
		pos := 0
		for i, line := range lines {
			end := pos + len(line)
			if b <= end || i == len(lines)-1 {
				caretLine = i
				caretCol = b - pos
				if caretCol < 0 {
					caretCol = 0
				}
				if caretCol > len(line) {
					caretCol = len(line)
				}
				break
			}
			pos = end + 1 // skip the newline byte
		}
	}

	out := make([]gpui.Element, 0, len(lines))
	ta.lineRefs = make([]taLineRef, 0, len(lines))
	startRune := 0
	for i, line := range lines {
		txt := elements.NewText(line)
		ta.lineRefs = append(ta.lineRefs, taLineRef{text: line, txt: txt, start: startRune})
		startRune += runeCount(line) + 1 // + newline
		if ta.highlightLang != "" {
			txt.WithRuns(Highlight(line, ta.highlightLang, t))
		}
		if i == caretLine {
			txt.WithCaret(caretCol, t.Caret)
		}
		row := elements.NewDiv()
		rs := row.StyleRef()
		rs.Flex()
		rs.MinW_0()
		rs.W_Full()
		row.Child(txt)
		out = append(out, row)
	}
	return out
}

// keyDown applies the built-in editing after the user handler (which may
// consume keys with w.StopPropagation).
func (ta *TextArea) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	if ta.disabled {
		return
	}
	if ta.onKeyDown != nil {
		ta.onKeyDown(ev, w)
		if !w.Propagate() {
			return
		}
	}
	if ev.Keystroke.Key == "escape" && ta.touch.active {
		ta.touch.drop(ta, w)
		return
	}
	changed, moved, _ := ta.edit.handleKey(ev, true, !ta.readOnly, false)
	if changed {
		ta.touch.deactivate()
	}
	if changed && ta.onChange != nil {
		ta.onChange(ta.edit.value, w)
	}
	if changed || moved {
		w.Refresh()
	}
}
