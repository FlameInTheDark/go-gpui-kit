package component

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
	"github.com/FlameInTheDark/go-gpui/text"
)

// InputVariant selects the visual treatment of text input surfaces
// (the kit input appearance).
type InputVariant int

const (
	// InputOutlined draws the default bordered input surface.
	InputOutlined InputVariant = iota
	// InputFilled draws a muted surface with a subtle border.
	InputFilled
	// InputGhost draws no surface at all; only the focus ring marks it.
	InputGhost
)

// inputBgColor returns the surface background color for the variant. The
// bool reports whether a background should be painted at all (ghost keeps
// the parent surface visible).
// inputFill returns the field surface: light themes use the page
// background, dark themes tint the input color into it (the kit
// input_background).
func inputFill(t *theme.Theme) gc.Hsla {
	if t.IsDark() {
		return t.InputBorder.Opacity(0.3)
	}
	return t.Background
}

func inputBgColor(v InputVariant, t *theme.Theme) (gc.Hsla, bool) {
	switch v {
	case InputFilled:
		return t.MutedBackground, true
	case InputGhost:
		return gc.Hsla{}, false
	default:
		return inputFill(t), true
	}
}

// ---------------------------------------------------------------------------
// Shared text editing core (used by Input and TextArea).
// ---------------------------------------------------------------------------

// textEditing is the shared editing core of Input and TextArea: a string
// buffer plus a caret tracked as a rune index. Every mutation is
// rune-correct — multi-byte characters are never split. A selection is kept
// as an anchor rune index; surfaces that do not render selections leave
// selecting false.
type textEditing struct {
	value  string
	cursor int // caret position as a rune index, 0..runeCount(value)

	anchor    int  // selection anchor as a rune index
	selecting bool // true while anchor..cursor is an active selection
}

// runeCount counts the runes of s.
func runeCount(s string) int { return utf8.RuneCountInString(s) }

// runeToByte converts a rune index into a byte offset, clamped to the
// string length.
func runeToByte(s string, r int) int {
	if r <= 0 {
		return 0
	}
	i, n := 0, 0
	for i < len(s) {
		if n >= r {
			return i
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n++
	}
	return len(s)
}

// byteToRune converts a byte offset into a rune index, clamped to the
// string length.
func byteToRune(s string, b int) int {
	if b <= 0 {
		return 0
	}
	i, n := 0, 0
	for i < len(s) && i < b {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n++
	}
	return n
}

// clampCursor keeps the caret inside the buffer.
func (t *textEditing) clampCursor() {
	n := runeCount(t.value)
	if t.cursor < 0 {
		t.cursor = 0
	}
	if t.cursor > n {
		t.cursor = n
	}
}

// insert splices s at the caret and advances it by the rune count of s.
func (t *textEditing) insert(s string) {
	t.clampCursor()
	t.deleteSelection()
	b := runeToByte(t.value, t.cursor)
	t.value = t.value[:b] + s + t.value[b:]
	t.cursor += utf8.RuneCountInString(s)
}

// selection returns the active selection as half-open rune indices.
func (t *textEditing) selection() (start, end int, ok bool) {
	if !t.selecting {
		return 0, 0, false
	}
	a, b := t.anchor, t.cursor
	if a > b {
		a, b = b, a
	}
	return a, b, true
}

// clearSelection collapses any selection without changing the value.
func (t *textEditing) clearSelection() { t.selecting = false }

// selectAll selects the whole buffer with the caret at the end.
func (t *textEditing) selectAll() {
	t.cursor = runeCount(t.value)
	t.anchor = 0
	t.selecting = t.cursor > 0
}

// deleteSelection removes the selected runes and parks the caret at the
// selection start. It reports whether anything was removed.
func (t *textEditing) deleteSelection() bool {
	a, b, ok := t.selection()
	t.selecting = false
	if !ok || a == b {
		return false
	}
	ab := runeToByte(t.value, a)
	bb := runeToByte(t.value, b)
	t.value = t.value[:ab] + t.value[bb:]
	t.cursor = a
	return true
}

// deleteRunes removes the half-open rune range [from,to) and parks the caret
// at from.
func (t *textEditing) deleteRunes(from, to int) bool {
	n := runeCount(t.value)
	from = clampInt(from, 0, n)
	to = clampInt(to, from, n)
	if from == to {
		return false
	}
	ab := runeToByte(t.value, from)
	bb := runeToByte(t.value, to)
	t.value = t.value[:ab] + t.value[bb:]
	t.cursor = from
	t.selecting = false
	return true
}

// backspace deletes the rune before the caret and reports an edit.
func (t *textEditing) backspace() bool {
	t.clampCursor()
	if t.deleteSelection() {
		return true
	}
	if t.cursor == 0 {
		return false
	}
	return t.deleteRunes(t.cursor-1, t.cursor)
}

// del deletes the rune at the caret and reports an edit.
func (t *textEditing) del() bool {
	t.clampCursor()
	if t.deleteSelection() {
		return true
	}
	if t.cursor >= runeCount(t.value) {
		return false
	}
	return t.deleteRunes(t.cursor, t.cursor+1)
}

// set replaces the whole buffer and parks the caret at the end.
func (t *textEditing) set(s string) {
	t.value = s
	t.cursor = runeCount(s)
	t.selecting = false
}

func (t *textEditing) moveLeft() bool {
	t.clampCursor()
	if t.cursor > 0 {
		t.cursor--
		return true
	}
	return false
}

func (t *textEditing) moveRight() bool {
	t.clampCursor()
	if t.cursor < runeCount(t.value) {
		t.cursor++
		return true
	}
	return false
}

func (t *textEditing) moveHome() bool {
	t.clampCursor()
	if t.cursor != 0 {
		t.cursor = 0
		return true
	}
	return false
}

func (t *textEditing) moveEnd() bool {
	n := runeCount(t.value)
	t.clampCursor()
	if t.cursor != n {
		t.cursor = n
		return true
	}
	return false
}

// lineInfo locates the rune offset r inside the (newline-separated) lines
// of s: it returns the 0-based line index, the column in runes within the
// line, the rune index where the line starts and the line's rune length
// (excluding the newline).
func lineInfo(s string, r int) (line, col, start, length int) {
	rr := []rune(s)
	if r > len(rr) {
		r = len(rr)
	}
	if r < 0 {
		r = 0
	}
	start = 0
	for {
		end := start
		for end < len(rr) && rr[end] != '\n' {
			end++
		}
		length = end - start
		if r <= start+length || end >= len(rr) {
			col = r - start
			if col < 0 {
				col = 0
			}
			return
		}
		start = end + 1
		line++
	}
}

// lineStartOf returns the rune index where the given 0-based line starts.
func lineStartOf(s string, line int) int {
	rr := []rune(s)
	start := 0
	for l := 0; l < line; l++ {
		for start < len(rr) && rr[start] != '\n' {
			start++
		}
		if start >= len(rr) {
			return len(rr)
		}
		start++ // skip the newline
	}
	return start
}

// moveUp moves the caret one line up, keeping the column (clamped to the
// target line length).
func (t *textEditing) moveUp() bool {
	line, col, _, _ := lineInfo(t.value, t.cursor)
	if line == 0 {
		return false
	}
	ns := lineStartOf(t.value, line-1)
	end := ns
	rr := []rune(t.value)
	for end < len(rr) && rr[end] != '\n' {
		end++
	}
	if col > end-ns {
		col = end - ns
	}
	t.cursor = ns + col
	return true
}

// moveDown moves the caret one line down, keeping the column (clamped to
// the target line length).
func (t *textEditing) moveDown() bool {
	line, col, _, _ := lineInfo(t.value, t.cursor)
	last := strings.Count(t.value, "\n")
	if line >= last {
		return false
	}
	ns := lineStartOf(t.value, line+1)
	end := ns
	rr := []rune(t.value)
	for end < len(rr) && rr[end] != '\n' {
		end++
	}
	if col > end-ns {
		col = end - ns
	}
	t.cursor = ns + col
	return true
}

// handleKey applies a key-down event to the buffer. multiline enables
// newline insertion and line-wise Up/Down movement; canEdit gates all
// mutations (read-only surfaces still move the caret). allowSelection
// enables Shift selection and Ctrl+A. It reports whether the value changed,
// whether the caret moved and whether Enter was pressed on a single-line
// surface.
func (t *textEditing) handleKey(ev platform.KeyDownEvent, multiline, canEdit, allowSelection bool) (changed, moved, enter bool) {
	k := ev.Keystroke
	if k.IsModifierKey() {
		return false, false, false
	}
	shift := k.Modifiers.Shift
	ctrl := k.Modifiers.Control || k.Modifiers.Platform
	wordMod := k.Modifiers.Control || k.Modifiers.Platform || (macOS && k.Modifiers.Alt)

	if allowSelection && ctrl && strings.EqualFold(k.Key, "a") {
		t.selectAll()
		return false, true, false
	}
	if k.Key == "escape" {
		if t.selecting {
			t.clearSelection()
			return false, true, false
		}
		return false, false, false
	}

	rr := []rune(t.value)
	n := len(rr)
	t.clampCursor()
	old := t.cursor

	// A plain arrow or Home/End collapses a selection to the edge it moves
	// toward, as a text field does.
	if allowSelection && t.selecting && !shift {
		a, b, _ := t.selection()
		switch k.Key {
		case "left", "up", "home", "pageup":
			if t.cursor != a {
				t.cursor = a
				t.selecting = false
				return false, true, false
			}
		case "right", "down", "end", "pagedown":
			if t.cursor != b {
				t.cursor = b
				t.selecting = false
				return false, true, false
			}
		}
	}

	target := t.cursor
	hasTarget := false
	switch k.Key {
	case "backspace":
		if !canEdit {
			return false, false, false
		}
		if allowSelection && t.deleteSelection() {
			return true, false, false
		}
		if t.cursor == 0 {
			return false, false, false
		}
		from := t.cursor - 1
		if wordMod {
			from = wordLeftRunes(rr, t.cursor)
		}
		return t.deleteRunes(from, t.cursor), false, false
	case "delete":
		if !canEdit {
			return false, false, false
		}
		if allowSelection && t.deleteSelection() {
			return true, false, false
		}
		if t.cursor >= n {
			return false, false, false
		}
		to := t.cursor + 1
		if wordMod {
			to = wordRightRunes(rr, t.cursor)
		}
		return t.deleteRunes(t.cursor, to), false, false
	case "left":
		if wordMod {
			target = wordLeftRunes(rr, t.cursor)
		} else if t.cursor > 0 {
			target = t.cursor - 1
		}
		hasTarget = true
	case "right":
		if wordMod {
			target = wordRightRunes(rr, t.cursor)
		} else if t.cursor < n {
			target = t.cursor + 1
		}
		hasTarget = true
	case "home":
		if ctrl {
			target = 0
		} else {
			target = lineStartRune(rr, t.cursor)
		}
		hasTarget = true
	case "end":
		if ctrl {
			target = n
		} else {
			target = lineEndRune(rr, t.cursor)
		}
		hasTarget = true
	case "up":
		if multiline {
			target = t.lineTarget(-1)
		} else {
			target = 0
		}
		hasTarget = true
	case "down":
		if multiline {
			target = t.lineTarget(1)
		} else {
			target = n
		}
		hasTarget = true
	case "enter":
		if multiline {
			if !canEdit {
				return false, false, false
			}
			t.insert("\n")
			return true, false, false
		}
		return false, false, true
	case "tab", "pageup", "pagedown", "insert":
		return false, false, false
	}
	if hasTarget {
		target = clampInt(target, 0, n)
		t.cursor = target
		if allowSelection && shift {
			if !t.selecting {
				t.anchor = old
			}
			t.selecting = t.anchor != t.cursor
		} else {
			t.selecting = false
		}
		return false, t.cursor != old, false
	}
	if ctrl || k.Modifiers.Alt || k.Modifiers.Platform || k.Modifiers.Function {
		return false, false, false
	}
	ch := k.KeyChar
	if ch == "" && len(k.Key) == 1 {
		ch = k.Key
		if k.Modifiers.Shift {
			ch = strings.ToUpper(ch)
		}
	}
	if ch == "" {
		return false, false, false
	}
	if !multiline && ch == "\n" {
		return false, false, true
	}
	if !canEdit {
		return false, false, false
	}
	t.insert(ch)
	return true, false, false
}

// lineTarget returns the rune offset one line above (dir -1) or below
// (dir 1), keeping the caret's rune column when the target line is long
// enough.
func (t *textEditing) lineTarget(dir int) int {
	line, col, _, _ := lineInfo(t.value, t.cursor)
	rr := []rune(t.value)
	ns := lineStartOf(t.value, line+dir)
	end := lineEndRune(rr, ns)
	if col > end-ns {
		col = end - ns
	}
	return ns + col
}

// lineStartRune returns the start of the line containing i.
func lineStartRune(rr []rune, i int) int {
	if i > len(rr) {
		i = len(rr)
	}
	for i > 0 && rr[i-1] != '\n' {
		i--
	}
	return i
}

// lineEndRune returns the end (excluding the newline) of the line containing
// i.
func lineEndRune(rr []rune, i int) int {
	if i > len(rr) {
		i = len(rr)
	}
	for i < len(rr) && rr[i] != '\n' {
		i++
	}
	return i
}

// isWordRuneRune reports whether r is part of a word for word-wise editing.
func isWordRuneRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// wordLeftRunes returns the start of the word before i, skipping trailing
// punctuation and whitespace.
func wordLeftRunes(rr []rune, i int) int {
	if i > len(rr) {
		i = len(rr)
	}
	for i > 0 && !isWordRuneRune(rr[i-1]) {
		i--
	}
	for i > 0 && isWordRuneRune(rr[i-1]) {
		i--
	}
	return i
}

// wordRightRunes returns the end of the word after i, skipping leading
// punctuation and whitespace.
func wordRightRunes(rr []rune, i int) int {
	if i > len(rr) {
		i = len(rr)
	}
	for i < len(rr) && !isWordRuneRune(rr[i]) {
		i++
	}
	for i < len(rr) && isWordRuneRune(rr[i]) {
		i++
	}
	return i
}

// ---------------------------------------------------------------------------
// Input
// ---------------------------------------------------------------------------

// Input is a single-line text field (the kit input): themed border box,
// optional leading icon and suffix addons, caret rendering via
// elements.NewText.WithCaret, and full rune-correct keyboard editing
// (characters, Backspace/Delete, arrows, Home/End) while focused.
type Input struct {
	edit          textEditing
	placeholder   string
	variant       InputVariant
	size          Size
	width         float32
	fill          bool
	flat          bool
	paddingX      float32 // < 0 = size default
	gap           float32 // < 0 = size default (2)
	centerText    bool
	disabled      bool
	readOnly      bool
	masked        bool
	clearable     bool
	icon          icons.IconName
	focusBordered bool
	prefix        gpui.Element
	suffix        gpui.Element
	tooltip       string
	handle        gpui.FocusHandle

	// IME composition state, in byte offsets of edit.value. markedStart is -1
	// when no preedit is active.
	ime         *inputIME
	markedStart int
	markedEnd   int
	markSelA    int
	markSelB    int
	frame       geometry.Bounds[geometry.Pixels]

	// Touch selection (long-press word selection with handles and an
	// edit menu); txt is the current frame's text element, txtBounds and
	// txtLay are its geometry captured at paint time (the fresh build's
	// element has no bounds/layout yet during build).
	touch     touchSel
	touchMenu *elements.Div
	txt       *elements.Text
	txtBounds geometry.Bounds[geometry.Pixels]
	txtLay    *text.LineLayout

	onKeyDown    func(ev platform.KeyDownEvent, w *gpui.Window)
	onChange     func(value string, w *gpui.Window)
	onPressEnter func(w *gpui.Window)

	root *elements.Div
}

// NewInput creates an empty single-line input (default width 200).
func NewInput() *Input {
	return &Input{
		variant:       InputOutlined,
		size:          SizeMd,
		width:         200,
		paddingX:      -1,
		gap:           -1,
		focusBordered: true,
		handle:        gpui.NewFocusHandle(),
		markedStart:   -1,
	}
}

// NewInputWith creates a single-line input with the given initial value.
func NewInputWith(value string) *Input {
	in := NewInput()
	in.edit.set(value)
	return in
}

// Placeholder sets the hint text shown when the field is empty.
func (in *Input) Placeholder(s string) *Input { in.placeholder = s; return in }

// Value replaces the field text (caret parked at the end).
func (in *Input) Value(v string) *Input { in.SetText(v); return in }

// Text returns the current value.
func (in *Input) Text() string { return in.edit.value }

// SelectAll selects the whole value (used when a search field is refocused).
func (in *Input) SelectAll() *Input {
	in.edit.selectAll()
	return in
}

// Selection returns the selected text and whether anything is selected.
func (in *Input) Selection() (string, bool) {
	a, b, ok := in.edit.selection()
	if !ok || a == b {
		return "", false
	}
	return string([]rune(in.edit.value)[a:b]), true
}

// selectionRuns builds the text runs that paint the selection background.
func inputSelectionRuns(w *gpui.Window, display string, a, b int, t *theme.Theme) []text.TextRun {
	if a > b {
		a, b = b, a
	}
	base := w.TextStyle()
	base.Color = t.Foreground
	run := func(s string, bg *gc.Hsla) text.TextRun {
		return text.TextRun{Len: len(s), Font: base.ToFont(), Color: t.Foreground, BackgroundColor: bg}
	}
	ab := runeToByte(display, a)
	bb := runeToByte(display, b)
	sel := t.Selection
	runs := make([]text.TextRun, 0, 3)
	if ab > 0 {
		runs = append(runs, run(display[:ab], nil))
	}
	runs = append(runs, run(display[ab:bb], &sel))
	if bb < len(display) {
		runs = append(runs, run(display[bb:], nil))
	}
	return runs
}

// SetText replaces the field text (caret parked at the end).
func (in *Input) SetText(s string) *Input {
	in.touch.reset()
	in.edit.set(s)
	return in
}

// Variant switches the input appearance.
func (in *Input) Variant(v InputVariant) *Input { in.variant = v; return in }

// Size switches the size step (height, padding, font size).
func (in *Input) Size(s Size) *Input { in.size = s; return in }

// Width sets the fixed width in logical pixels; 0 lets the field stretch
// with its container.
func (in *Input) Width(w float32) *Input { in.width = w; return in }

// FillWidth makes the field grow horizontally inside row containers
// (flex-basis 0). Inside column containers prefer an explicit Width.
func (in *Input) FillWidth() *Input { in.fill = true; return in }

// Flat removes the border, radius and surface (used when the field is
// composed into an InputGroup that carries the border itself).
func (in *Input) Flat() *Input { in.flat = true; return in }

// FocusBordered controls whether focusing recolors the border with the focus
// ring. Fields composed into a surrounding surface disable it, like the
// original input's focus_bordered(false).
func (in *Input) FocusBordered(v bool) *Input { in.focusBordered = v; return in }

// Prefix adds an element rendered before the text.
func (in *Input) Prefix(e gpui.Element) *Input { in.prefix = e; return in }

// Suffix adds an element rendered after the text (and clear button).
func (in *Input) Suffix(e gpui.Element) *Input { in.suffix = e; return in }

// PaddingX overrides the horizontal padding (the size default is used when
// it is not set). Zero makes addons hug the frame.
func (in *Input) PaddingX(x float32) *Input { in.paddingX = x; return in }

// Gap overrides the gap between addons and the text.
func (in *Input) Gap(x float32) *Input { in.gap = x; return in }

// TextAlignCenter centers the value inside the field.
func (in *Input) TextAlignCenter() *Input { in.centerText = true; return in }

// Icon sets a leading lucide icon name (e.g. icons.IconSearch).
func (in *Input) Icon(name string) *Input { in.icon = icons.IconName(name); return in }

// Clearable shows an X button that empties the field when it has text.
func (in *Input) Clearable() *Input { in.clearable = true; return in }

// Masked renders the value as bullets (password fields). The underlying
// text is unchanged.
func (in *Input) Masked() *Input { in.masked = true; return in }

// ReadOnly makes the field non-editable (caret and focus still work).
func (in *Input) ReadOnly() *Input { in.readOnly = true; return in }

// Tooltip shows a tooltip when the pointer hovers the field.
func (in *Input) Tooltip(s string) *Input { in.tooltip = s; return in }

// Focus attaches a caller-provided focus handle; the input otherwise keeps
// the handle auto-created at construction.
func (in *Input) Focus(h gpui.FocusHandle) *Input {
	if h.IsValid() {
		in.handle = h
	}
	return in
}

// OnKeyDown registers a handler invoked before the built-in editing; call
// w.StopPropagation in the handler to consume a key and skip the
// built-in behavior.
func (in *Input) OnKeyDown(f func(ev platform.KeyDownEvent, w *gpui.Window)) *Input {
	in.onKeyDown = f
	return in
}

// OnChange registers a handler fired after every value edit.
func (in *Input) OnChange(f func(value string, w *gpui.Window)) *Input {
	in.onChange = f
	return in
}

// OnPressEnter registers a handler fired when Enter is pressed.
func (in *Input) OnPressEnter(f func(w *gpui.Window)) *Input {
	in.onPressEnter = f
	return in
}

// Disabled implements Disableable.
func (in *Input) Disabled() bool { return in.disabled }

// SetDisabled implements Disableable: a disabled input ignores keys and
// clicks and drops its focus ring.
func (in *Input) SetDisabled(v bool) { in.disabled = v }

// displayText returns the string shown in the field (bullets when masked).
func (in *Input) displayText() string {
	if in.masked {
		return strings.Repeat("•", runeCount(in.edit.value))
	}
	return in.edit.value
}

// ElementID implements gpui.Element.
func (in *Input) ElementID() gpui.ElementId {
	if in.root == nil {
		return gpui.ElementId{}
	}
	return in.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (in *Input) RequestLayout(w *gpui.Window) { in.root = mountRoot(in.build(w), w) }

// Prepaint implements gpui.Element.
func (in *Input) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	in.frame = bounds
	prepaintRoot(in.root, w, bounds)
}

// Paint implements gpui.Element.
func (in *Input) Paint(w *gpui.Window) {
	in.root.Paint(w)
	if in.txt != nil {
		in.txtBounds = w.ElementBounds(in.txt)
		in.txtLay = in.txt.Layout()
	}
}

// touchGeom returns the text element's last painted bounds and layout.
func (in *Input) touchGeom(w *gpui.Window) (geometry.Bounds[geometry.Pixels], *text.LineLayout, bool) {
	if in.txt == nil {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	if in.txtLay != nil && in.txtBounds.Size.Width.AsF32() > 0 {
		return in.txtBounds, in.txtLay, true
	}
	lay := in.txt.Layout()
	if lay == nil {
		return geometry.Bounds[geometry.Pixels]{}, nil, false
	}
	return w.ElementBounds(in.txt), lay, true
}

func (in *Input) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	focused := in.handle.IsValid() && w.Focused() == in.handle

	d := elements.NewDiv()
	d.ID(idFor("input", int(in.handle.FocusID())))
	st := d.StyleRef()
	st.Flex()
	st.Relative()
	st.ItemsCenter()
	if in.gap >= 0 {
		st.SetGap(def(in.gap))
	} else {
		st.SetGap(def(2))
	}
	st.H(px(in.size.height()))
	if in.paddingX >= 0 {
		st.Px(def(in.paddingX))
	} else {
		st.Px(def(in.size.padding()))
	}
	st.WhitespaceNowrap()
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(in.size.fontSize())))
	switch {
	case in.fill:
		st.Flex1()
		st.MinW(px(0))
	case in.width > 0:
		st.W(px(in.width))
	}
	if !in.flat {
		if in.disabled {
			st.BgColor(t.InputBorder.Opacity(0.2))
			st.SetBorderColor(t.InputBorder.Opacity(0.5))
			st.TextColor(t.MutedForeground)
		} else {
			if bg, ok := inputBgColor(in.variant, t); ok {
				st.BgColor(bg)
			}
			st.SetBorderColor(t.InputBorder)
		}
		st.Border(abs(1))
		st.Rounded(abs(in.size.radius()))
	}
	if !in.disabled && in.handle.IsValid() && in.focusBordered {
		d.FocusStyle(func(fs *style.StyleRefinement) {
			fs.SetBorderColor(t.Ring)
		})
	}
	if in.tooltip != "" {
		d.Tooltip(in.tooltip)
	}

	// Leading icon or prefix element.
	if in.icon != "" {
		d.Child(iconOf(w, in.icon, in.size.iconSize(), t.MutedForeground))
	}
	if in.prefix != nil {
		d.Child(in.prefix)
	}

	// The text area of the field: caret when focused, placeholder when
	// empty and unfocused, plain text otherwise.
	field := elements.NewDiv()
	fst := field.StyleRef()
	fst.Flex1()
	fst.MinW(px(0))
	fst.OverflowHidden()
	if in.centerText {
		fst.TextAlignCenter()
	}
	display := in.displayText()
	in.txt = nil
	switch {
	case focused && !in.disabled:
		txt := elements.NewText(display)
		in.txt = txt
		if a, b, ok := in.edit.selection(); ok && a != b {
			txt.WithRuns(inputSelectionRuns(w, display, a, b, t))
		}
		if in.markedStart >= 0 && in.markedEnd > in.markedStart {
			txt.WithMarkedRange([2]int{in.markedStart, in.markedEnd}, [2]int{in.markSelA, in.markSelB})
		}
		txt.WithCaret(runeToByte(display, in.edit.cursor), t.Caret)
		field.Child(txt)
	case display == "":
		if in.placeholder != "" {
			field.Child(labelText(in.placeholder, t.MutedForeground, in.size.fontSize()))
		}
	default:
		txt := elements.NewText(display)
		in.txt = txt
		field.Child(txt)
	}
	d.Child(field)

	// Clear button (skipped while disabled or read-only).
	if in.clearable && display != "" && !in.disabled && !in.readOnly {
		cs := in.size.iconSize()
		btn := elements.NewDiv()
		btn.ID(idFor("input-clear", int(in.handle.FocusID())))
		bst := btn.StyleRef()
		bst.Flex()
		bst.ItemsCenter()
		bst.JustifyCenter()
		bst.SetSize(px(cs), px(cs))
		bst.Rounded(abs(t.RadiusSm))
		bst.CursorPointer()
		btn.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.MutedBackground) })
		btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			if in.disabled || in.readOnly || in.edit.value == "" {
				return
			}
			in.edit.set("")
			if in.onChange != nil {
				in.onChange("", w)
			}
			w.Refresh()
		})
		btn.Child(iconOf(w, icons.IconX, cs, t.MutedForeground))
		d.Child(btn)
	}

	if in.suffix != nil {
		d.Child(in.suffix)
	}

	// Focus on click (the framework also focuses TrackFocus elements on
	// mouse-down; the explicit handler keeps the behavior deterministic).
	if !in.disabled && in.handle.IsValid() {
		d.TrackFocus(in.handle)
		d.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) { in.keyDown(ev, w) })
		d.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			in.touch.pressInside(in, w, ev.Position)
			w.Focus(in.handle)
		})
		d.OnLongPress(func(ev platform.LongPressEvent, w *gpui.Window) { in.touch.longPress(in, w, ev) })
		d.OnAnyMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			in.touch.outsidePress(in, w, ev, in.touchMenu)
		})
		if w.Focused() == in.handle && w.PlatformWindow() != nil {
			if in.ime == nil {
				in.ime = &inputIME{in: in}
			}
			in.ime.w = w
			w.PlatformWindow().SetInputHandler(in.ime)
		} else if in.ime != nil && w.PlatformWindow() != nil {
			// Hand back the handler the newly focused field installed, if any,
			// instead of discarding it.
			cur := w.PlatformWindow().TakeInputHandler()
			if cur == nil || cur == in.ime {
				w.PlatformWindow().SetInputHandler(nil)
			} else {
				w.PlatformWindow().SetInputHandler(cur)
			}
			in.ime = nil
		}
	}

	// Touch selection handles and edit menu float over the field.
	if !in.disabled && in.txt != nil {
		els, menu := in.touch.overlay(in, w, "input")
		in.touchMenu = menu
		for _, el := range els {
			d.Child(el)
		}
	}
	return d
}

// ---------------------------------------------------------------------------
// IME composition for single-line inputs
// ---------------------------------------------------------------------------

// inputIME adapts Input to the platform's IME contract.
type inputIME struct {
	in *Input
	w  *gpui.Window
}

func (h *inputIME) SelectedTextRange(ignoreDisabledInput bool) (start, end int, reversed bool, ok bool) {
	in := h.in
	if ignoreDisabledInput && (in.readOnly || in.disabled) {
		return 0, 0, false, false
	}
	a, b := in.edit.anchor, in.edit.cursor
	if !in.edit.selecting {
		a, b = in.edit.cursor, in.edit.cursor
	}
	ab := runeToByte(in.edit.value, a)
	bb := runeToByte(in.edit.value, b)
	return byteToUTF16(in.edit.value, ab), byteToUTF16(in.edit.value, bb), b < a, true
}

func (h *inputIME) MarkedTextRange() (start, end int, ok bool) {
	in := h.in
	if in.markedStart < 0 || in.markedEnd <= in.markedStart {
		return 0, 0, false
	}
	return byteToUTF16(in.edit.value, in.markedStart), byteToUTF16(in.edit.value, in.markedEnd), true
}

func (h *inputIME) TextForRange(start, end int) (string, bool) {
	a := utf16ToByte(h.in.edit.value, start)
	b := utf16ToByte(h.in.edit.value, end)
	if a > b {
		a, b = b, a
	}
	return h.in.edit.value[a:b], true
}

func (h *inputIME) ReplaceTextInRange(start, end int, newText string) {
	in := h.in
	if in.readOnly || in.disabled {
		return
	}
	a, b := in.imeRange(start, end)
	in.edit.value = in.edit.value[:a] + newText + in.edit.value[b:]
	in.edit.cursor = byteToRune(in.edit.value, a+len(newText))
	in.edit.anchor = in.edit.cursor
	in.edit.selecting = false
	in.clearInputMarked()
	in.notifyInputChange(h.w)
}

func (h *inputIME) ReplaceAndMarkTextInRange(start, end int, newText string, newSelectedStart, newSelectedEnd int) {
	in := h.in
	if in.readOnly || in.disabled {
		return
	}
	a, b := in.imeRange(start, end)
	in.edit.value = in.edit.value[:a] + newText + in.edit.value[b:]
	if newText == "" {
		in.edit.cursor = byteToRune(in.edit.value, a)
		in.edit.anchor = in.edit.cursor
		in.edit.selecting = false
		in.clearInputMarked()
		in.notifyInputChange(h.w)
		return
	}
	in.markedStart = a
	in.markedEnd = a + len(newText)
	sa := utf16ToByte(newText, newSelectedStart)
	sb := utf16ToByte(newText, newSelectedEnd)
	if sa > sb {
		sa, sb = sb, sa
	}
	in.markSelA = a + sa
	in.markSelB = a + sb
	in.edit.anchor = byteToRune(in.edit.value, in.markSelA)
	in.edit.cursor = byteToRune(in.edit.value, in.markSelB)
	in.edit.selecting = in.markSelA != in.markSelB
	if h.w != nil {
		h.w.Refresh()
	}
}

func (h *inputIME) UnmarkText() {
	in := h.in
	if in.markedStart < 0 {
		return
	}
	in.clearInputMarked()
	in.notifyInputChange(h.w)
}

func (h *inputIME) BoundsForRange(start, end int) (geometry.Bounds[geometry.Pixels], bool) {
	in := h.in
	a := utf16ToByte(in.edit.value, start)
	b := utf16ToByte(in.edit.value, end)
	if a > b {
		a, b = b, a
	}
	row := byteToRune(in.edit.value, a)
	lineH := in.size.fontSize() + 6
	x := in.frame.Origin.X.AsF32() + 8 + float32(row)*8
	y := in.frame.Origin.Y.AsF32() + in.frame.Size.Height.AsF32()/2 - lineH/2
	return geometry.BoundsPixels(x, y, float32(byteToRune(in.edit.value, b)-row)*8, lineH), true
}

func (h *inputIME) AcceptsTextInput() bool {
	in := h.in
	if !in.handle.IsValid() || in.disabled || in.readOnly {
		return false
	}
	return h.w == nil || h.w.Focused() == in.handle
}

func (h *inputIME) TextLength() int { return byteToUTF16(h.in.edit.value, len(h.in.edit.value)) }

// imeRange resolves the byte range an IME call replaces.
func (in *Input) imeRange(start, end int) (int, int) {
	if start >= 0 && end >= 0 && start <= end {
		a := utf16ToByte(in.edit.value, start)
		b := utf16ToByte(in.edit.value, end)
		if a > b {
			a, b = b, a
		}
		return a, b
	}
	if in.markedStart >= 0 {
		return in.markedStart, in.markedEnd
	}
	if a, b, ok := in.edit.selection(); ok {
		return runeToByte(in.edit.value, a), runeToByte(in.edit.value, b)
	}
	c := runeToByte(in.edit.value, in.edit.cursor)
	return c, c
}

func (in *Input) clearInputMarked() {
	in.markedStart = -1
	in.markedEnd = -1
	in.markSelA = 0
	in.markSelB = 0
}

func (in *Input) notifyInputChange(w *gpui.Window) {
	if in.onChange != nil {
		in.onChange(in.edit.value, w)
	}
	if w != nil {
		w.Refresh()
	}
}

// keyDown applies the built-in editing, then the user handler ordering:
// the user OnKeyDown handler runs first so it can consume keys with
// w.StopPropagation.
func (in *Input) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	if in.disabled {
		return
	}
	if in.onKeyDown != nil {
		in.onKeyDown(ev, w)
		if !w.Propagate() {
			return
		}
	}
	if ev.Keystroke.Key == "escape" && in.touch.active {
		in.touch.drop(in, w)
		return
	}
	changed, moved, enter := in.edit.handleKey(ev, false, !in.readOnly, true)
	if changed {
		in.touch.deactivate()
	}
	if changed && in.onChange != nil {
		in.onChange(in.edit.value, w)
	}
	if changed || moved || enter {
		w.Refresh()
	}
	if enter && in.onPressEnter != nil {
		in.onPressEnter(w)
	}
}
