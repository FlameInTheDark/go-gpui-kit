package component

import (
	"math"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
	"github.com/FlameInTheDark/go-gpui/text"
	"github.com/rivo/uniseg"
)

// macOS selects the platform-specific word-movement modifiers the editor
// uses (the original binds Alt on macOS and Ctrl elsewhere).
const macOS = runtime.GOOS == "darwin"

// CompletionItem is one entry offered by an editor completion provider.
type CompletionItem struct {
	Label         string
	Detail        string
	Documentation string
	Deprecated    bool
	// Insert is the text that replaces the typed prefix. When empty the
	// label is used.
	Insert string
	// InsertAtCaret places Insert at the caret instead of replacing the typed
	// prefix. Providers use it when their insert text is only the remainder of
	// a word, matching LSP insert-text semantics.
	InsertAtCaret bool
}

// CompletionProvider returns the completion candidates for a typed prefix.
// The language is the editor's current highlight language.
type CompletionProvider func(prefix, language string) []CompletionItem

// editorSelection is one caret and anchor pair in the document. It backs the
// additional cursors created with Ctrl+Alt+Up/Down.
type editorSelection struct {
	caret        int
	anchor       int
	preferredCol int
}

// Editor is a code editor surface: a line-number gutter, syntax-colored
// lines, a caret and selection, indent guides, optional whitespace markers
// and folding, soft wrapping, scrolling and rune-correct keyboard editing.
type Editor struct {
	value  string
	caret  int // byte offset of the caret
	anchor int // byte offset of the selection anchor

	// preferredCol is the goal column of a run of vertical moves; -1 means the
	// next vertical move starts from the caret's current column.
	preferredCol int
	// extraSel holds the additional carets and selections created with
	// Ctrl+Alt+Up/Down. The primary caret stays in caret/anchor.
	extraSel []editorSelection

	// blockActive marks an in-progress columnar (Alt-drag) selection. The
	// anchor is the display row and rune column where the drag started.
	blockActive bool
	blockRow    int
	blockCol    int
	// wordSelOK keeps the word picked by a double click inside the selection
	// while the pointer drags, so dragging back over it cannot shrink below
	// one whole word.
	wordSelOK bool
	wordSelA  int
	wordSelB  int
	language  string

	// Whole-document syntax cache. hlSpans covers e.hlValue byte-for-byte;
	// hlStarts holds each span's start offset. Lexing the whole document (not
	// each row) lets multi-line comments and strings color correctly.
	hlLang   string
	hlValue  string
	hlSpans  []hlSpan
	hlStarts []int

	placeholder     string
	lineNumbers     bool
	indentGuides    bool
	softWrap        bool
	showWhitespaces bool
	folding         bool
	readOnly        bool
	tabSize         int
	scrollBeyond    int
	surrounding     int
	fontFamily      string
	fontSize        float32
	lineHeight      float32
	padding         float32

	handle   gpui.FocusHandle
	scroller *Scrollable
	// lastLayout is the most recent display layout, kept so commands outside
	// a paint can resolve viewport-relative offsets (search anchoring).
	lastLayout *editorLayout
	onChange   func(value string, w *gpui.Window)
	provider   CompletionProvider
	inlineFn   InlineProvider
	actionsFn  CodeActionProvider
	defFn      DefinitionProvider
	onOpenURL  func(url string, w *gpui.Window) bool

	completions []CompletionItem
	compOpen    bool
	compIndex   int
	compStart   int
	compQuery   string

	folded map[int]bool
	// foldPill is the marker painted for the most recent collapsed block. It
	// is kept so tests and hit testing can locate its on-screen rectangle.
	foldPill     *elements.Div
	undo         []editorSnapshot
	redo         []editorSnapshot
	typingRun    bool
	backRun      bool
	deleteRun    bool
	skipUndo     bool
	drag         bool
	hover        string
	hoverOK      bool
	hoverLine    int
	hoverStart   int
	hoverEnd     int
	hoverRect    geometry.Bounds[geometry.Pixels]
	hoverPopup   geometry.Bounds[geometry.Pixels]
	inline       string
	diagnostic   []Diagnostic
	diagOK       bool
	diagMessage  string
	diagSeverity DiagnosticSeverity
	diagStart    int
	diagEnd      int
	diagLine     int
	diagRect     geometry.Bounds[geometry.Pixels]
	diagPopup    geometry.Bounds[geometry.Pixels]

	// defHover marks the symbol the platform modifier points at. The source
	// paints it with the link color and a thin underline while the modifier
	// is held and a provider resolves it.
	defHoverOK    bool
	defHoverStart int
	defHoverEnd   int
	defHoverLine  int

	actions      []CodeAction
	actionOpen   bool
	actionX      float32
	actionY      float32
	actionStart  int
	actionEnd    int
	actionIndex  int
	actionAnchor int

	ctxOpen   bool
	ctxX      float32
	ctxY      float32
	ctxIndex  int
	ctxItems  []editorMenuItem
	ctxLine   int
	ctxColumn float32
	ctxWord   string

	// Right-click state. The caret moves on the press (only when the press
	// falls outside the active selection) and the menu opens on the release,
	// matching the original input.
	ctxPending    bool
	ctxPendingPos geometry.Point[geometry.Pixels]

	onOpenFile func(w *gpui.Window)
	onSearch   func(replace bool, w *gpui.Window)

	searchQuery       string
	searchMatches     []searchMatch
	searchIndex       int
	searchInsensitive bool
	searchActive      bool

	autoPairs []autoPair

	// emojiFamily is a monochrome symbol family used for emoji clusters. The
	// text shaper's default emoji face can be a color (COLR/CBDT) font whose
	// glyphs have no outline the rasterizer can draw; symbol fonts carry the
	// same pictographs as ordinary outlines.
	emojiFamily string

	// IME composition state. markedStart/markedEnd are the byte range of the
	// preedit (start == end == -1 when inactive); markSelA/markSelB is the
	// converted clause inside it. imeBase is the document snapshot the whole
	// composition replaces, so committing with UnmarkText is one undo step.
	ime         *editorIME
	imeBase     *editorSnapshot
	markedStart int
	markedEnd   int
	markSelA    int
	markSelB    int

	lastWidth  float32
	lastHeight float32
	charW      float32
	caretRow   int
	root       *elements.Div

	// frameOrigin is the editor's window-space origin from the last paint.
	// Popup bounds are recorded relative to the editor root so a window-wide
	// press can be classified as inside or outside the open menus.
	frameOrigin geometry.Point[geometry.Pixels]
	menuRects   []geometry.Bounds[geometry.Pixels]

	// Caret blink state. The caret is solid while the user is active and
	// toggles on a 530ms timer while the editor is focused and idle.
	blinkOn    bool
	blinkArmed bool
}

// autoPair records a bracket pair inserted automatically so that typing the
// closer skips over it and Backspace removes both halves.
type autoPair struct {
	openStart  int
	openLen    int
	closeStart int
	closeLen   int
}

// DiagnosticSeverity classifies an editor diagnostic.
type DiagnosticSeverity int

const (
	// DiagnosticError is a hard error.
	DiagnosticError DiagnosticSeverity = iota
	// DiagnosticWarning is a warning.
	DiagnosticWarning
	// DiagnosticInfo is informational.
	DiagnosticInfo
	// DiagnosticHint is a hint.
	DiagnosticHint
)

// Diagnostic marks a byte range [Start,End) of the document with a message.
type Diagnostic struct {
	Start    int
	End      int
	Message  string
	Severity DiagnosticSeverity
}

// CodeAction is one entry in the editor's code-action menu. Apply receives
// the selected text and returns the replacement (an empty replacement
// deletes the selection). Start and End optionally name the byte range the
// action replaces; providers use them for quick fixes whose target is wider
// than the selection (for example a misspelled word under a collapsed
// caret).
type CodeAction struct {
	Title string
	Apply func(selected string) string
	Start int
	End   int
}

// CodeActionProvider returns the actions offered for the selected range. The
// selection may be empty when the caret is collapsed.
type CodeActionProvider func(selected, language string, start, end int) []CodeAction

// editorMenuItem is one row of the editor's context menu. A separator row
// has separator set and no action.
type editorMenuItem struct {
	label     string
	separator bool
	enabled   bool
	action    func(w *gpui.Window)
}

// InlineProvider returns ghost text to show after the caret for the given
// text between the start of the line and the caret.
type InlineProvider func(beforeCaret, language string) string

// DefinitionTarget is where a go-to-definition request resolves.
type DefinitionTarget struct {
	// Offset moves the caret to this byte offset (negative to ignore).
	Offset int
	// URL is opened in the system handler when non-empty.
	URL string
}

// DefinitionProvider resolves the symbol under a definition click.
type DefinitionProvider func(word, language string) (DefinitionTarget, bool)

type editorSnapshot struct {
	value  string
	caret  int
	anchor int
}

// NewEditor creates an editor with the given highlight language and value.
func NewEditor(language, value string) *Editor {
	e := &Editor{
		value:        value,
		language:     language,
		lineNumbers:  true,
		indentGuides: true,
		tabSize:      4,
		fontFamily:   "Monospace",
		fontSize:     14,
		lineHeight:   20,
		padding:      4,
		handle:       gpui.NewFocusHandle(),
		scroller:     NewScrollable(nil),
		folded:       map[int]bool{},
		markedStart:  -1,
		markedEnd:    -1,
		blinkOn:      true,
	}
	e.scroller.mode = scrollBoth
	e.scroller.scrollbarWidth = 8
	e.scroller.OnScroll(func(_ geometry.Point[geometry.Pixels], w *gpui.Window) {
		// A wheel scroll moves the squiggle out from under the pointer, so the
		// diagnostic card steps aside until the pointer rests on it again.
		if e.diagOK {
			e.clearDiagState()
			w.Refresh()
		}
	})
	return e
}

// Placeholder sets the hint shown when the document is empty.
func (e *Editor) Placeholder(s string) *Editor { e.placeholder = s; return e }

// Language sets the syntax highlight language.
func (e *Editor) Language(s string) *Editor { e.language = s; return e }

// GetLanguage returns the current syntax language.
func (e *Editor) GetLanguage() string { return e.language }

// Value replaces the document and parks the caret at the start.
func (e *Editor) Value(v string) *Editor { e.SetValue(v); return e }

// Text returns the current document.
func (e *Editor) Text() string { return e.value }

// SetValue replaces the document, resets the caret, folds and history.
func (e *Editor) SetValue(v string) {
	e.value = v
	e.caret = 0
	e.anchor = 0
	e.preferredCol = -1
	e.extraSel = nil
	e.folded = map[int]bool{}
	e.lastLayout = nil
	e.autoPairs = nil
	e.undo = nil
	e.redo = nil
	e.resetUndoRuns()
	e.inline = ""
	e.closeCompletions()
	e.closeActions()
	e.clearHoverState()
	e.clearDiagState()
	e.clearDefHoverState()
	e.scroller.Handle().SetTop(geometry.Px(0))
	e.scroller.Handle().SetLeft(geometry.Px(0))
}

// SetCursorPosition moves the caret to a zero-based line and column and
// scrolls it into view.
func (e *Editor) SetCursorPosition(line, col int) {
	e.resetUndoRuns()
	starts := lineStartsOf(e.value)
	if len(starts) == 0 {
		return
	}
	if line < 0 {
		line = 0
	}
	if line >= len(starts) {
		line = len(starts) - 1
	}
	start := starts[line]
	end := lineEndOf(e.value, start)
	s := e.value[start:end]
	r := []rune(s)
	if col < 0 {
		col = 0
	}
	if col > len(r) {
		col = len(r)
	}
	e.caret = start + len(string(r[:col]))
	e.anchor = e.caret
	e.preferredCol = -1
	e.extraSel = nil
	e.closeCompletions()
	e.clearHoverState()
	e.clearDefHoverState()
	e.scrollCaretIntoView()
}

// CursorPosition returns the one-based line and column plus the byte offset.
func (e *Editor) CursorPosition() (line, col, offset int) {
	start := e.lineStartAt(e.caret)
	r := []rune(e.value[start:e.caret])
	return len(strings.Split(e.value[:start], "\n")), len(r) + 1, e.caret
}

// Selection returns the selected text and whether the selection is non-empty.
func (e *Editor) Selection() (string, bool) {
	a, b := e.caret, e.anchor
	if a > b {
		a, b = b, a
	}
	if a == b {
		return "", false
	}
	return e.value[a:b], true
}

// Select sets the selection to the byte range [start,end) and moves the caret
// to its end. Offsets outside the document are clamped.
func (e *Editor) Select(start, end int) {
	e.resetUndoRuns()
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > len(e.value) {
		start = len(e.value)
	}
	if end > len(e.value) {
		end = len(e.value)
	}
	e.anchor = start
	e.caret = end
	e.preferredCol = -1
	e.extraSel = nil
	e.drag = false
	e.closeCompletions()
	e.closeActions()
	e.updateInline()
	e.scrollCaretIntoView()
}

// ApplyEdit replaces the byte range [start,end) with replacement and moves
// the caret to the end of the inserted text (used by code actions).
func (e *Editor) ApplyEdit(start, end int, replacement string) {
	if start < 0 || end > len(e.value) || start > end {
		return
	}
	e.pushUndo()
	e.value = e.value[:start] + replacement + e.value[end:]
	e.caret = start + len(replacement)
	e.anchor = e.caret
	e.afterChange(nil)
}

// OnChange registers a handler fired after every document edit.
func (e *Editor) OnChange(f func(value string, w *gpui.Window)) *Editor {
	e.onChange = f
	return e
}

// SetCompletionProvider installs the completion source.
func (e *Editor) SetCompletionProvider(p CompletionProvider) *Editor {
	e.provider = p
	return e
}

// SetInlineProvider installs the ghost-text (inline completion) source.
func (e *Editor) SetInlineProvider(p InlineProvider) *Editor {
	e.inlineFn = p
	e.updateInline()
	return e
}

// SetCodeActionProvider installs the source of the selection action menu.
func (e *Editor) SetCodeActionProvider(p CodeActionProvider) *Editor {
	e.actionsFn = p
	return e
}

// SetDefinitionProvider installs the go-to-definition resolver used by
// Ctrl/Cmd-click.
func (e *Editor) SetDefinitionProvider(p DefinitionProvider) *Editor {
	e.defFn = p
	return e
}

// SetDiagnostics replaces the diagnostics painted as underlines.
func (e *Editor) SetDiagnostics(list []Diagnostic) {
	e.diagnostic = list
}

// Diagnostics returns the current diagnostics.
func (e *Editor) Diagnostics() []Diagnostic { return e.diagnostic }

// SetOpenURL installs the handler used by Ctrl/Cmd-click on a symbol.
func (e *Editor) SetOpenURL(f func(url string, w *gpui.Window) bool) *Editor {
	e.onOpenURL = f
	return e
}

// SetOpenFileHandler installs the handler run by Ctrl/Cmd+O. The demo uses
// it to show a native file dialog; MVC hosts can open their own picker.
func (e *Editor) SetOpenFileHandler(f func(w *gpui.Window)) *Editor {
	e.onOpenFile = f
	return e
}

// SetSearchHandler installs the handler run by Ctrl/Cmd+F and Ctrl/Cmd+H.
// The demo opens its search panel; replace reports whether the replace row
// should be shown.
func (e *Editor) SetSearchHandler(f func(replace bool, w *gpui.Window)) *Editor {
	e.onSearch = f
	return e
}

// searchMatch is one byte range found by the editor search.
type searchMatch struct {
	start int
	end   int
}

// Search updates the active query and highlights every match. A changed query
// anchors the active occurrence to the top of the viewport, the same rule the
// built-in search panel applies; an unchanged query keeps the current match.
// An empty query clears the search.
func (e *Editor) Search(query string, caseInsensitive bool) int {
	changed := query != e.searchQuery || caseInsensitive != e.searchInsensitive
	e.searchQuery = query
	e.searchInsensitive = caseInsensitive
	e.searchActive = query != ""
	if changed {
		e.recomputeSearchAt(e.visibleTopOffset())
	} else {
		e.recomputeSearchKeep()
	}
	return len(e.searchMatches)
}

// CloseSearch clears the query, matches and highlights.
func (e *Editor) CloseSearch() {
	e.searchQuery = ""
	e.searchMatches = nil
	e.searchIndex = 0
	e.searchActive = false
}

// SearchStatus reports the 1-based current match and the total match count.
func (e *Editor) SearchStatus() (current, total int) {
	if len(e.searchMatches) == 0 {
		return 0, 0
	}
	return e.searchIndex + 1, len(e.searchMatches)
}

// SearchNext makes the following match current and reveals it. Navigation only
// scrolls; the caret stays where the user left it.
func (e *Editor) SearchNext() bool {
	if len(e.searchMatches) == 0 {
		return false
	}
	if e.searchIndex < len(e.searchMatches)-1 {
		e.searchIndex++
	} else {
		e.searchIndex = 0
	}
	e.revealSearchMatch(e.searchMatches[e.searchIndex].end)
	return true
}

// SearchPrevious makes the preceding match current and reveals it.
func (e *Editor) SearchPrevious() bool {
	if len(e.searchMatches) == 0 {
		return false
	}
	if e.searchIndex == 0 {
		e.searchIndex = len(e.searchMatches) - 1
	} else {
		e.searchIndex--
	}
	e.revealSearchMatch(e.searchMatches[e.searchIndex].start)
	return true
}

// RecomposeSearch refreshes matches after the document changed without moving
// the caret. A changed document restarts at the first occurrence, as the
// original matcher does when it rescans its text.
func (e *Editor) RecomposeSearch() {
	if e.searchActive {
		e.rebuildSearchMatches()
		e.searchIndex = 0
	}
}

// visibleTopOffset returns the byte offset of the first display row visible in
// the viewport, or zero before the first paint.
func (e *Editor) visibleTopOffset() int {
	layout := e.lastLayout
	if layout == nil || len(layout.rows) == 0 || e.scroller == nil {
		return 0
	}
	top := e.scroller.Handle().Top().AsF32()
	idx := int(math.Floor(float64((top - editorPadY) / e.lineHeight)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(layout.rows) {
		idx = len(layout.rows) - 1
	}
	return layout.rows[idx].segStart
}

// asciiFold lowercases ASCII letters only. Match offsets stay valid because
// the fold never changes a byte's length, which is also how the original
// matcher's ASCII case folding behaves.
func asciiFold(s string) string {
	b := []byte(s)
	changed := false
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
			changed = true
		}
	}
	if !changed {
		return s
	}
	return string(b)
}

// rebuildSearchMatches rescans the document for the current query, leaving the
// current match index for the caller to resolve.
func (e *Editor) rebuildSearchMatches() {
	e.searchMatches = e.searchMatches[:0]
	if e.searchQuery != "" {
		hay, needle := e.value, e.searchQuery
		if e.searchInsensitive {
			hay = asciiFold(hay)
			needle = asciiFold(needle)
		}
		for from := 0; from <= len(hay); {
			i := strings.Index(hay[from:], needle)
			if i < 0 {
				break
			}
			start := from + i
			e.searchMatches = append(e.searchMatches, searchMatch{start: start, end: start + len(needle)})
			from = start + len(needle)
			if len(needle) == 0 {
				break
			}
		}
	}
}

// recomputeSearchAt rebuilds the matches and makes the first match that ends at
// or after anchor current. An anchor past every match keeps the last one,
// matching the matcher's scan.
func (e *Editor) recomputeSearchAt(anchor int) {
	e.rebuildSearchMatches()
	if len(e.searchMatches) == 0 {
		e.searchIndex = 0
		return
	}
	e.searchIndex = len(e.searchMatches) - 1
	for i, m := range e.searchMatches {
		if m.end >= anchor {
			e.searchIndex = i
			break
		}
	}
}

// recomputeSearchKeep rebuilds the matches and keeps the current occurrence
// when it still exists.
func (e *Editor) recomputeSearchKeep() {
	e.rebuildSearchMatches()
	if len(e.searchMatches) == 0 {
		e.searchIndex = 0
		return
	}
	if e.searchIndex >= len(e.searchMatches) || e.searchIndex < 0 {
		e.searchIndex = 0
	}
}

// revealSearchMatch scrolls the view to an offset without moving the caret.
func (e *Editor) revealSearchMatch(offset int) {
	e.scrollRowIntoView(e.displayRowForOffset(offset))
}

// ReplaceSearch replaces the current match with replacement. The caret lands
// after the inserted text while the next occurrence becomes current, and the
// view follows that occurrence, as the search panel does.
func (e *Editor) ReplaceSearch(replacement string, w *gpui.Window) bool {
	if e.readOnly || e.searchIndex < 0 || e.searchIndex >= len(e.searchMatches) {
		return false
	}
	// The replaced occurrence disappears, so the occurrence that slips into
	// its index is the one navigation would have reached next. At the last
	// match the scan wraps to the first.
	keepIndex := e.searchIndex
	if keepIndex >= len(e.searchMatches)-1 {
		keepIndex = 0
	}
	m := e.searchMatches[e.searchIndex]
	e.pushUndo()
	e.autoPairs = nil
	e.value = e.value[:m.start] + replacement + e.value[m.end:]
	e.caret = m.start + len(replacement)
	e.anchor = e.caret
	e.afterChange(w)
	if len(e.searchMatches) > 0 {
		if keepIndex >= len(e.searchMatches) {
			keepIndex = len(e.searchMatches) - 1
		}
		e.searchIndex = keepIndex
		e.revealSearchMatch(e.searchMatches[keepIndex].end)
	} else {
		e.searchIndex = 0
	}
	return true
}

// ReplaceAllSearch replaces every match and returns how many were replaced.
func (e *Editor) ReplaceAllSearch(replacement string, w *gpui.Window) int {
	if e.readOnly || len(e.searchMatches) == 0 {
		return 0
	}
	matches := append([]searchMatch(nil), e.searchMatches...)
	keepIndex := e.searchIndex
	e.pushUndo()
	e.autoPairs = nil
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		e.value = e.value[:m.start] + replacement + e.value[m.end:]
	}
	// Replacing the whole document leaves the caret at its end; the view then
	// returns to the top, matching the panel's replace-all.
	e.caret = len(e.value)
	e.anchor = e.caret
	e.afterChange(w)
	if len(e.searchMatches) > 0 {
		if keepIndex >= len(e.searchMatches) {
			keepIndex = len(e.searchMatches) - 1
		}
		e.searchIndex = keepIndex
	} else {
		e.searchIndex = 0
	}
	e.scrollRowIntoView(0)
	return len(matches)
}

// LineNumbers toggles the gutter line numbers.
func (e *Editor) LineNumbers(v bool) *Editor { e.lineNumbers = v; return e }

// IndentGuides toggles the vertical indent guide lines.
func (e *Editor) IndentGuides(v bool) *Editor { e.indentGuides = v; return e }

// SoftWrap toggles wrapping long lines at the viewport width.
func (e *Editor) SoftWrap(v bool) *Editor { e.softWrap = v; return e }

// ShowWhitespaces toggles visible space and tab markers.
func (e *Editor) ShowWhitespaces(v bool) *Editor { e.showWhitespaces = v; return e }

// Folding toggles brace folding in the gutter.
func (e *Editor) Folding(v bool) *Editor { e.folding = v; return e }

// Folded reports whether the block opening at line is collapsed.
func (e *Editor) Folded(line int) bool { return e.folded[line] }

// SetFolded collapses or expands the block that opens at line. It reports
// false when no foldable block starts on that line or folding is disabled.
func (e *Editor) SetFolded(line int, folded bool) bool {
	if !e.folding {
		return false
	}
	if _, ok := e.detectedFolds()[line]; !ok {
		return false
	}
	if folded {
		e.folded[line] = true
	} else {
		delete(e.folded, line)
	}
	return true
}

// FoldAll collapses every foldable block.
func (e *Editor) FoldAll() {
	if !e.folding {
		return
	}
	for line := range e.detectedFolds() {
		e.folded[line] = true
	}
}

// UnfoldAll expands every collapsed block.
func (e *Editor) UnfoldAll() {
	for line := range e.folded {
		delete(e.folded, line)
	}
}

// ReadOnly prevents document edits while keeping the caret movable.
func (e *Editor) ReadOnly(v bool) *Editor { e.readOnly = v; return e }

// TabSize sets the number of spaces per tab stop (default 4).
func (e *Editor) TabSize(n int) *Editor {
	if n > 0 {
		e.tabSize = n
	}
	return e
}

// ScrollBeyond sets the number of blank rows kept below the last line. A
// negative value restores the default (half the viewport, at least 3 rows).
func (e *Editor) ScrollBeyond(n int) *Editor {
	if n < 0 {
		n = -1
	}
	e.scrollBeyond = n
	return e
}

// CursorSurrounding sets the scroll margin kept around the caret in lines. A
// negative value restores the default (3 rows, or 1 on small viewports).
func (e *Editor) CursorSurrounding(n int) *Editor {
	if n < 0 {
		n = -1
	}
	e.surrounding = n
	return e
}

// visibleRowCount estimates how many display rows fit in the viewport.
func (e *Editor) visibleRowCount() int {
	vh := e.lastHeight
	if vh <= 0 {
		vh = 600
	}
	n := int(vh / e.lineHeight)
	if n < 1 {
		n = 1
	}
	return n
}

// scrollBeyondRows resolves the trailing blank rows below the document.
func (e *Editor) scrollBeyondRows() int {
	if e.scrollBeyond >= 0 {
		return e.scrollBeyond
	}
	rows := e.visibleRowCount() / 2
	if rows < 3 {
		rows = 3
	}
	return rows
}

// surroundingRows resolves the scroll margin around the caret.
func (e *Editor) surroundingRows() int {
	visible := e.visibleRowCount()
	if e.surrounding >= 0 {
		if e.surrounding > visible/2 {
			return visible / 2
		}
		return e.surrounding
	}
	rows := 3
	if visible < 24 {
		rows = 1
	}
	if rows > visible/2 {
		rows = visible / 2
	}
	return rows
}

// FocusHandle returns the editor's focus handle.
func (e *Editor) FocusHandle() gpui.FocusHandle { return e.handle }

// Focus focuses the editor through the window.
func (e *Editor) Focus(w *gpui.Window) { w.Focus(e.handle) }

// ElementID implements gpui.Element.
func (e *Editor) ElementID() gpui.ElementId {
	if e.root == nil {
		return gpui.ElementId{}
	}
	return e.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (e *Editor) RequestLayout(w *gpui.Window) { e.root = mountRoot(e.build(w), w) }

// Prepaint implements gpui.Element.
func (e *Editor) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	e.frameOrigin = bounds.Origin
	if bounds.Size.Width > 0 {
		e.lastWidth = bounds.Size.Width.AsF32()
	}
	if bounds.Size.Height > 0 {
		e.lastHeight = bounds.Size.Height.AsF32()
	}
	prepaintRoot(e.root, w, bounds)
}

// Paint implements gpui.Element.
func (e *Editor) Paint(w *gpui.Window) { e.root.Paint(w) }

// ---------------------------------------------------------------------------
// layout
// ---------------------------------------------------------------------------

type editorRow struct {
	line     int
	key      int
	segStart int
	segEnd   int
	display  string
	mapping  []int // original segment bytes -> display bytes
	caret    int   // display caret byte or -1
	extra    []int // additional display caret bytes
}

type editorLayout struct {
	rows       []editorRow
	totalRows  int
	folds      map[int]int
	gutterW    float32
	charW      float32
	activeRow  int
	contentW   float32
	lineCount  int
	lineStarts []int
}

const editorPadY float32 = 6

func (e *Editor) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	if e.lastWidth <= 0 {
		e.lastWidth = 800
	}
	if e.lastHeight <= 0 {
		e.lastHeight = 600
	}
	fontID, ok := w.TextSystem().FontID(font.New(e.fontFamily))
	e.charW = 8
	if ok {
		line := w.TextSystem().LayoutLine("0000000000", geometry.Px(e.fontSize),
			[]text.FontRun{{Len: 10, FontID: fontID}})
		if line.Width.AsF32() > 0 {
			e.charW = line.Width.AsF32() / 10
		}
	}
	layout := e.computeLayout(t, w)
	e.lastLayout = layout
	e.emojiFamily = monochromeEmojiFamily(w)
	e.menuRects = e.menuRects[:0]

	root := elements.NewDiv()
	root.ID(idFor("editor", int(e.handle.FocusID())))
	root.StyleRef().Flex()
	root.StyleRef().Size_Full()
	root.StyleRef().Relative()
	root.StyleRef().BgColor(t.EditorBackground)
	root.StyleRef().TextColor(t.EditorForeground)
	root.StyleRef().FontFamily(e.fontFamily)
	root.StyleRef().TextSize(geometry.PixelsLength(geometry.Px(e.fontSize)))
	root.StyleRef().LineHeight(def(e.lineHeight))
	root.StyleRef().WhitespaceNowrap()

	if e.lineNumbers || e.folding {
		root.Child(e.buildGutter(t, layout))
	}
	root.Child(e.buildBody(t, layout, w))

	if e.compOpen && len(e.completions) > 0 {
		root.Child(e.buildCompletions(w, t, layout))
		if e.compIndex >= 0 && e.compIndex < len(e.completions) && e.completions[e.compIndex].Documentation != "" {
			root.Child(e.buildCompletionDoc(w, t, layout))
		}
	}
	if e.actionOpen && len(e.actions) > 0 {
		root.Child(e.buildActions(t))
	}
	if e.ctxOpen && len(e.ctxItems) > 0 {
		root.Child(e.buildContextMenu(t))
	}
	if e.hoverOK && e.hover != "" {
		root.Child(e.buildHoverPopover(w, t))
	}
	if e.diagOK {
		root.Child(e.buildDiagnosticPopover(w, t))
	}
	if e.value == "" && e.placeholder != "" {
		ph := elements.NewDiv()
		ph.StyleRef().Absolute()
		ph.StyleRef().Left(px(layout.gutterW + e.padding))
		ph.StyleRef().Top(px(editorPadY))
		ph.Child(labelText(e.placeholder, t.MutedForeground, e.fontSize))
		root.Child(ph)
	}

	if e.handle.IsValid() {
		root.TrackFocus(e.handle)
		root.OnKeyDown(func(ev platform.KeyDownEvent, win *gpui.Window) { e.keyDown(ev, win) })
		if w.Focused() == e.handle && w.PlatformWindow() != nil {
			// The platform calls the installed handler directly for IME
			// composition, which is how marked text reaches the editor.
			if e.ime == nil {
				e.ime = &editorIME{e: e}
			}
			e.ime.w = w
			w.PlatformWindow().SetInputHandler(e.ime)
		} else if e.ime != nil && w.PlatformWindow() != nil {
			// Give any handler installed by the newly focused field back
			// instead of discarding it.
			cur := w.PlatformWindow().TakeInputHandler()
			if cur == nil || cur == e.ime {
				w.PlatformWindow().SetInputHandler(nil)
			} else {
				w.PlatformWindow().SetInputHandler(cur)
			}
			e.ime = nil
		}
	}
	e.armCaretBlink(w)
	e.addDismissHandlers(root)
	return root
}

// armCaretBlink schedules the caret blink tick while the editor holds focus.
// Hosts that cannot deliver timers on the UI thread keep a solid caret; the
// headless renderer is one of them, so screenshots stay deterministic.
func (e *Editor) armCaretBlink(w *gpui.Window) {
	if !w.CanScheduleTimers() || e.blinkArmed || w.Focused() != e.handle {
		return
	}
	e.blinkArmed = true
	w.ScheduleAfter(530*time.Millisecond, func(win *gpui.Window) {
		e.blinkArmed = false
		if win.Focused() != e.handle {
			e.blinkOn = true
			return
		}
		e.blinkOn = !e.blinkOn
		win.Refresh()
	})
}

func (e *Editor) gutterWidth(layout *editorLayout) float32 {
	if !e.lineNumbers {
		if e.folding {
			return 20
		}
		return 0
	}
	digits := len(itoa(layout.lineCount))
	w := float32(digits)*layout.charW + 24
	if e.folding {
		w += 16
	}
	if w < 48 {
		w = 48
	}
	return w
}

func (e *Editor) buildGutter(t *theme.Theme, layout *editorLayout) *elements.Div {
	g := elements.NewDiv()
	g.ID(idFor("editor-gutter", nil))
	st := g.StyleRef()
	st.W(px(layout.gutterW))
	st.H_Full()
	st.SetFlexShrink0()
	st.Relative()
	st.OverflowHidden()
	st.BgColor(t.EditorBackground)
	st.SetBorderColor(t.Border)
	st.BorderR(abs(1))

	top := e.scroller.Handle().Top().AsF32()
	visibleH := e.lastHeight
	if visibleH <= 0 {
		visibleH = 600
	}
	first := int(math.Floor(float64((top - editorPadY) / e.lineHeight)))
	last := int(math.Ceil(float64((top + visibleH) / e.lineHeight)))
	if first < 0 {
		first = 0
	}
	for idx := first; idx < len(layout.rows) && idx <= last; idx++ {
		row := layout.rows[idx]
		y := editorPadY + float32(idx)*e.lineHeight - top
		if y+e.lineHeight < 0 || y > visibleH {
			continue
		}
		g.Child(e.buildGutterRow(t, layout, row, y))
	}
	return g
}

func (e *Editor) buildGutterRow(t *theme.Theme, layout *editorLayout, row editorRow, y float32) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("editor-line-no", row.key))
	st := d.StyleRef()
	st.Absolute()
	st.Left(px(0))
	st.Top(px(y))
	st.W(px(layout.gutterW))
	st.H(px(e.lineHeight))
	st.Flex()
	st.ItemsCenter()
	st.JustifyEnd()
	st.Pr(def(10))
	if row.line == e.activeLine() {
		st.BgColor(t.EditorActiveLineBackground)
	}

	if e.folding && row.segStart == layout.lineStarts[row.line] {
		if _, ok := layout.folds[row.line]; ok {
			open := !e.folded[row.line]
			btn := elements.NewDiv()
			btn.ID(idFor("editor-fold", row.line))
			bst := btn.StyleRef()
			bst.Absolute()
			bst.Left(px(2))
			bst.Top(px(0))
			bst.W(px(16))
			bst.H(px(e.lineHeight))
			bst.Flex()
			bst.ItemsCenter()
			bst.JustifyCenter()
			bst.Rounded(abs(3))
			bst.CursorPointer()
			btn.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.MutedBackground) })
			name := icons.IconChevronRight
			if open {
				name = icons.IconChevronDown
			}
			btn.Child(icons.Svg(name, 12, t.MutedForeground))
			line := row.line
			btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.folded[line] = !e.folded[line]
				w.Refresh()
			})
			d.Child(btn)
		}
	}

	number := ""
	if e.lineNumbers {
		number = itoa(row.line + 1)
		if e.softWrap && row.segStart > layout.lineStarts[row.line] {
			number = ""
		}
	}
	lbl := elements.NewText(number)
	lbl.WithTextColor(t.EditorLineNumber)
	if row.line == e.activeLine() {
		lbl.WithTextColor(t.EditorActiveLineNumber)
	}
	d.Child(lbl)
	return d
}

func (e *Editor) buildBody(t *theme.Theme, layout *editorLayout, w *gpui.Window) *elements.Div {
	body := elements.NewDiv()
	body.ID(idFor("editor-body", nil))
	bst := body.StyleRef()
	bst.Flex1()
	bst.MinW_0()
	bst.H_Full()
	bst.BgColor(t.EditorBackground)

	content := elements.NewDiv()
	content.ID(idFor("editor-content", nil))
	cst := content.StyleRef()
	cst.Relative()
	cst.W(px(layout.contentW))
	cst.H(px(editorPadY*2 + float32(layout.totalRows)*e.lineHeight))
	cst.FlexNone()

	top := e.scroller.Handle().Top().AsF32()
	left := e.scroller.Handle().Left().AsF32()
	visibleH := e.lastHeight
	if visibleH <= 0 {
		visibleH = 600
	}
	first := int(math.Floor(float64((top - editorPadY) / e.lineHeight)))
	last := int(math.Ceil(float64((top + visibleH) / e.lineHeight)))
	if first < 0 {
		first = 0
	}
	for idx := first; idx < len(layout.rows) && idx <= last; idx++ {
		row := layout.rows[idx]
		y := editorPadY + float32(idx)*e.lineHeight
		content.Child(e.buildCodeRow(w, t, layout, row, y, left))
	}

	// Inline (ghost) completion, painted above the rows so a multi-line
	// suggestion stays visible.
	if e.inline != "" && e.caretDisplayRow() == layout.activeRow && e.handle.IsValid() && caretVisible(w, e) {
		gx := e.padding + e.caretXInRow(w, layout)
		gy := editorPadY + float32(layout.activeRow)*e.lineHeight
		ghost := elements.NewDiv()
		ghost.StyleRef().Absolute()
		ghost.StyleRef().Left(px(gx))
		ghost.StyleRef().Top(px(gy))
		ghost.StyleRef().FlexCol()
		for _, line := range strings.Split(e.inline, "\n") {
			txt := elements.NewText(line)
			txt.WithTextColor(t.MutedForeground)
			ghost.Child(txt)
		}
		content.Child(ghost)
	}

	content.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
		if !e.drag || !ev.Dragging() {
			return
		}
		b := w.ElementBounds(content)
		if b.Size.Height.AsF32() <= 0 {
			return
		}
		if e.blockActive {
			e.dragBlock(layout, ev.Position, b, w)
		} else {
			e.dragCaret(layout, ev.Position, b, w)
		}
		w.Refresh()
	})
	content.OnMouseUp(func(platform.MouseUpEvent, *gpui.Window) {
		e.drag = false
		e.blockActive = false
		e.wordSelOK = false
	})

	e.scroller.content = content
	e.scroller.mode = scrollBoth
	e.scroller.scrollbarWidth = 8
	e.scroller.ContentWidth(layout.contentW)
	body.Child(e.scroller)
	return body
}

func (e *Editor) buildCodeRow(w *gpui.Window, t *theme.Theme, layout *editorLayout, row editorRow, y float32, _ float32) *elements.Div {
	lineRow := elements.NewDiv()
	lineRow.ID(idFor("editor-row", row.key))
	rst := lineRow.StyleRef()
	rst.Absolute()
	rst.Left(px(0))
	rst.Top(px(y))
	rst.W(px(layout.contentW))
	rst.H(px(e.lineHeight))
	rst.Flex()
	rst.ItemsCenter()
	rst.OverflowHidden()
	if row.line == e.activeLine() {
		rst.BgColor(t.EditorActiveLineBackground)
	}

	cell := elements.NewDiv()
	cell.ID(idFor("editor-cell", row.key))
	cst := cell.StyleRef()
	cst.Flex1()
	cst.MinW_0()
	cst.H_Full()
	cst.Relative()
	cst.Pl(def(e.padding))
	cst.TextColor(t.EditorForeground)

	if e.indentGuides {
		e.addIndentGuides(cell, row, t)
	}

	txt := elements.NewText(row.display)
	runs := e.completionRuns(row, t)
	runs = e.emojiRuns(runs, row.display)
	runs = e.whitespaceRuns(runs, row.display, t)
	runs = e.searchRuns(runs, row, t)
	runs = e.hoverRuns(runs, row, t)
	runs = e.definitionRuns(runs, row, t)
	runs = e.documentColorRuns(runs, row)
	for _, q := range e.selectionQuads(w, row, t) {
		sel := elements.NewDiv()
		sst := sel.StyleRef()
		sst.Absolute()
		sst.Left(px(q.x))
		sst.Top(px(0))
		sst.W(px(q.w))
		sst.H(px(e.lineHeight))
		sst.BgColor(t.Selection)
		cell.Child(sel)
	}
	txt.WithRuns(runs)
	caretOn := e.caretOn(w)
	if row.caret >= 0 && caretOn {
		txt.WithCaret(row.caret, t.Caret)
	}
	cell.Child(txt)
	e.addImeMarked(cell, w, row)
	if len(row.extra) > 0 && caretOn {
		lay := e.shapedRow(w, row)
		for _, idx := range row.extra {
			idx = clampInt(idx, 0, len(row.display))
			x := float32(0)
			if lay != nil {
				x = lay.XForIndex(idx).AsF32()
			} else {
				x = float32(utf8.RuneCountInString(row.display[:idx])) * e.charW
			}
			bar := elements.NewDiv()
			bst := bar.StyleRef()
			bst.Absolute()
			bst.Left(px(x))
			bst.Top(px(0))
			bst.W(px(1.5))
			bst.H(px(e.lineHeight))
			bst.BgColor(t.Caret)
			cell.Child(bar)
		}
	}
	e.addDiagnostics(cell, w, row, t)
	e.addFoldPill(cell, w, layout, row, t)

	cell.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		e.blinkOn = true
		w.Focus(e.handle)
		if (ev.Modifiers.Control || ev.Modifiers.Platform) && !ev.Modifiers.Alt && ev.Button != platform.ButtonRight {
			e.definitionClick(row, ev, cell, w)
			return
		}
		e.closeActions()
		if ev.Button == platform.ButtonRight {
			e.prepareContext(row, ev, cell, w)
			return
		}
		e.closeContext()
		if ev.ClickCount == 1 && ev.Modifiers.Alt && !ev.Modifiers.Control && !ev.Modifiers.Platform {
			b := w.ElementBounds(cell)
			e.blockRow = row.key
			e.blockCol = e.displayColumnForX(w, row, ev.Position.X.AsF32()-b.Origin.X.AsF32()-e.padding)
			e.blockActive = true
			e.drag = true
			if ev.Modifiers.Shift {
				// Alt+Shift starts a block from a fresh caret.
				e.setCaretFromEvent(ev.Position, row, cell, w)
				e.anchor = e.caret
				e.extraSel = nil
			} else {
				// Alt+click adds a cursor; if the drag continues the block
				// selection replaces the carets on release.
				start := e.displayByteForX(w, row, ev.Position.X.AsF32()-b.Origin.X.AsF32()-e.padding)
				off := e.offsetAtDisplayByte(row, start)
				if !e.selectionContains(off) {
					e.extraSel = append(e.extraSel, editorSelection{caret: off, anchor: off, preferredCol: -1})
				}
			}
			w.Refresh()
			return
		}
		e.blockActive = false
		e.wordSelOK = false
		e.extraSel = nil
		if ev.ClickCount >= 3 {
			e.selectLine(row)
			e.drag = true
			w.Refresh()
			return
		}
		if ev.ClickCount == 2 {
			e.selectWord(row, ev, cell, w)
			w.Refresh()
			return
		}
		e.drag = true
		e.setCaretFromEvent(ev.Position, row, cell, w)
		// A plain press collapses the selection at the clicked position; a
		// shift press keeps the existing anchor and extends the selection.
		if !ev.Modifiers.Shift {
			e.anchor = e.caret
		}
		w.Refresh()
	})
	cell.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
		b := w.ElementBounds(cell)
		if b.Size.Width.AsF32() > 0 {
			e.updateHover(row, ev, b, w)
		}
	})
	cell.OnMouseUp(func(ev platform.MouseUpEvent, w *gpui.Window) {
		e.drag = false
		e.blockActive = false
		e.wordSelOK = false
	})
	lineRow.Child(cell)
	return lineRow
}

// buildHoverPopover renders the symbol documentation card as a window-level
// overlay pinned to the hovered word: above it when it fits, below otherwise.
func (e *Editor) buildHoverPopover(w *gpui.Window, t *theme.Theme) gpui.Element {
	box := elements.NewDiv().FlexCol().
		MaxW(px(512)).
		MaxH(px(320)).
		OverflowYScroll().
		WhitespaceNormal().
		P(def(8)).
		Rounded(abs(t.Radius)).
		BgColor(t.PopoverBackground).
		BorderColor(t.Border).
		Border_1().
		ShadowMd()
	box.StyleRef().TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	// A pointer listener gives the card a hitbox so moves and clicks over it
	// do not reach the editor row underneath.
	box.OnMouseMove(func(platform.MouseMoveEvent, *gpui.Window) {})
	box.Child(Markdown(w, e.hover))

	// Estimate the card height for the above/below choice. The card is a
	// fixed 512 px wide, so long prose lines wrap to extra rows.
	lines := strings.Split(e.hover, "\n")
	rows := 0
	for _, line := range lines {
		n := utf8.RuneCountInString(line)
		rows++
		for n > 64 {
			rows++
			n -= 64
		}
	}
	estH := float32(rows)*20 + 16
	if estH > 320 {
		estH = 320
	}
	triggerTop := e.hoverRect.Origin.Y.AsF32()
	triggerBottom := triggerTop + e.lineHeight
	width := float32(512)
	viewport := w.LogicalContentSize()
	if vw := viewport.Width.AsF32(); vw > 0 && width > vw-16 {
		width = vw - 16
	}
	box.StyleRef().W(px(width))
	x := e.hoverRect.Origin.X.AsF32()
	if maxX := viewport.Width.AsF32() - 8 - width; maxX > 8 && x > maxX {
		x = maxX
	}
	if x < 8 {
		x = 8
	}

	corner := style.AnchorCornerTopLeft
	y := triggerBottom
	if estH <= triggerTop-8 {
		corner = style.AnchorCornerBottomLeft
		y = triggerTop
	}
	top := y
	if corner == style.AnchorCornerBottomLeft {
		top = y - estH
	}
	e.hoverPopup = geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(x, top),
		Size:   geometry.SizePixels(width, estH),
	}
	anchored := elements.NewAnchored(box).
		Position(geometry.PointPixels(x, y)).
		AnchorCorner(corner).
		SnapToWindowWithMargin(geometry.AllEdges(geometry.Px(8)))
	return elements.NewDeferred(anchored)
}

// buildDiagnosticPopover renders the message of the diagnostic under the
// pointer as a severity-colored card anchored to the squiggle: above it when
// it fits, below otherwise.
func (e *Editor) buildDiagnosticPopover(w *gpui.Window, t *theme.Theme) gpui.Element {
	color := diagnosticColor(t, e.diagSeverity)
	viewport := w.LogicalContentSize()
	fontSize := geometry.Px(t.FontSizeSm)

	// The card measures its content, so a short message stays narrow.
	width := float32(0)
	rows := 0
	for _, line := range strings.Split(e.diagMessage, "\n") {
		lineW := float32(utf8.RuneCountInString(line)) * 7
		if lay := w.TextSystem().LayoutLine(line, fontSize, nil); lay != nil {
			lineW = lay.Width.AsF32()
		}
		if lineW > width {
			width = lineW
		}
		rows++
	}
	width += 24
	if width < 120 {
		width = 120
	}
	maxWidth := float32(512)
	if vw := viewport.Width.AsF32(); vw > 0 && maxWidth > vw-16 {
		maxWidth = vw - 16
	}
	if width > maxWidth {
		width = maxWidth
	}
	contentW := width - 24
	if contentW < 1 {
		contentW = 1
	}
	for _, line := range strings.Split(e.diagMessage, "\n") {
		lineW := float32(utf8.RuneCountInString(line)) * 7
		if lay := w.TextSystem().LayoutLine(line, fontSize, nil); lay != nil {
			lineW = lay.Width.AsF32()
		}
		for lineW > contentW {
			rows++
			lineW -= contentW
		}
	}
	estH := float32(rows)*20 + 20
	if estH > 320 {
		estH = 320
	}

	triggerTop := e.diagRect.Origin.Y.AsF32()
	triggerBottom := triggerTop + e.diagRect.Size.Height.AsF32()
	x := e.diagRect.Origin.X.AsF32()
	if maxX := viewport.Width.AsF32() - 8 - width; maxX > 8 && x > maxX {
		x = maxX
	}
	if x < 8 {
		x = 8
	}
	corner := style.AnchorCornerTopLeft
	y := triggerBottom
	if estH <= triggerTop-8 {
		corner = style.AnchorCornerBottomLeft
		y = triggerTop
	}
	top := y
	if corner == style.AnchorCornerBottomLeft {
		top = y - estH
	}
	if maxTop := viewport.Height.AsF32() - 8 - estH; maxTop > 8 && top > maxTop {
		top = maxTop
	}
	if top < 8 {
		top = 8
	}
	e.diagPopup = geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(x, top),
		Size:   geometry.SizePixels(width, estH),
	}

	bg := t.Background.Blend(color.Opacity(0.2))
	box := elements.NewDiv().FlexCol().
		W(px(width)).
		MaxH(px(320)).
		OverflowYScroll().
		WhitespaceNormal().
		Px(def(12)).
		Py(def(10)).
		Rounded(abs(t.Radius)).
		BgColor(bg).
		BorderColor(color).
		Border_1().
		ShadowMd()
	box.StyleRef().TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	box.StyleRef().TextColor(color)
	// A pointer listener gives the card a hitbox so moves and clicks over it
	// do not reach the editor row underneath.
	box.OnMouseMove(func(platform.MouseMoveEvent, *gpui.Window) {})
	box.Child(Markdown(w, e.diagMessage))

	anchored := elements.NewAnchored(box).
		Position(geometry.PointPixels(x, y)).
		AnchorCorner(corner).
		SnapToWindowWithMargin(geometry.AllEdges(geometry.Px(8)))
	return elements.NewDeferred(anchored)
}

// addDismissHandlers closes the hover card and the completion, code-action and
// context menus when a press lands outside them. The section handlers mirror
// the original popovers' window-wide mouse handling, so a click anywhere in the
// window (including another panel) dismisses the open surface.
func (e *Editor) addDismissHandlers(root *elements.Div) {
	root.OnAnyMouseUp(func(ev platform.MouseUpEvent, w *gpui.Window) {
		if ev.Button == platform.ButtonRight && e.ctxPending {
			e.ctxPending = false
			e.openContext(w)
		}
	})
	root.OnAnyMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		changed := false
		if e.hoverOK && !geometry.BoundsContains(e.hoverKeepRegion(), ev.Position) {
			e.clearHoverState()
			changed = true
		}
		if (e.compOpen || e.actionOpen || e.ctxOpen) && !e.pressInsideMenus(ev.Position) {
			e.closeCompletions()
			e.closeActions()
			e.closeContext()
			changed = true
		}
		if changed && w != nil {
			w.Refresh()
		}
	})
	if e.hoverOK {
		root.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
			if e.hoverOK && !geometry.BoundsContains(e.hoverKeepRegion(), ev.Position) {
				e.clearHoverState()
				w.Refresh()
			}
		})
	}
	root.OnHover(func(hovered bool, w *gpui.Window) {
		if !hovered {
			// Leaving the editor drops the Ctrl-hover underline, the way the
			// original clears its hover state when the pointer exits the input.
			if e.defHoverOK {
				e.clearDefHoverState()
				if w != nil {
					w.Refresh()
				}
			}
			// The hover card is a deferred overlay, so the editor loses hover
			// when the pointer moves onto it even though the card must stay
			// open.
			if e.hoverOK && !geometry.BoundsContains(e.hoverKeepRegion(), w.MousePosition()) {
				e.clearHoverState()
				w.Refresh()
			}
		}
	})
}

// addMenuRect records a menu's root-relative bounds for outside-press
// dismissal.
func (e *Editor) addMenuRect(x, y, w, h float32) {
	e.menuRects = append(e.menuRects, geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(x, y),
		Size:   geometry.SizePixels(w, h),
	})
}

// pressInsideMenus reports whether a window-space point falls inside one of the
// open menu rectangles recorded during the last build.
func (e *Editor) pressInsideMenus(p geometry.Point[geometry.Pixels]) bool {
	x := p.X.AsF32() - e.frameOrigin.X.AsF32()
	y := p.Y.AsF32() - e.frameOrigin.Y.AsF32()
	for _, r := range e.menuRects {
		if x >= r.Origin.X.AsF32() && x <= r.Origin.X.AsF32()+r.Size.Width.AsF32() &&
			y >= r.Origin.Y.AsF32() && y <= r.Origin.Y.AsF32()+r.Size.Height.AsF32() {
			return true
		}
	}
	return false
}

// hoverKeepRegion unions the hovered word and the popover, padded a little so
// small geometry estimates do not flicker the card closed.
func (e *Editor) hoverKeepRegion() geometry.Bounds[geometry.Pixels] {
	a := e.hoverRect
	b := e.hoverPopup
	padding := float32(4)
	x0 := min(a.Origin.X.AsF32(), b.Origin.X.AsF32()) - padding
	y0 := min(a.Origin.Y.AsF32(), b.Origin.Y.AsF32()) - padding
	x1 := max(a.Origin.X.AsF32()+a.Size.Width.AsF32(), b.Origin.X.AsF32()+b.Size.Width.AsF32()) + padding
	y1 := max(a.Origin.Y.AsF32()+a.Size.Height.AsF32(), b.Origin.Y.AsF32()+b.Size.Height.AsF32()) + padding
	return geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(x0, y0),
		Size:   geometry.SizePixels(x1-x0, y1-y0),
	}
}

// caretVisible reports whether the editor currently holds keyboard focus.
func caretVisible(w *gpui.Window, e *Editor) bool {
	return w.Focused() == e.handle
}

// caretOn reports whether the caret is painted this frame: always while the
// editor is unfocused (the caret is simply not drawn then anyway) and on the
// visible half of the blink cycle while it is focused.
func (e *Editor) caretOn(w *gpui.Window) bool {
	if w == nil {
		return true
	}
	return w.Focused() != e.handle || e.blinkOn
}

// caretColumnDisplay returns the caret column in display cells.
func (e *Editor) caretColumnDisplay(layout *editorLayout) int {
	row := e.rowForOffset(layout, e.caret)
	if row == nil {
		return 0
	}
	i := clampInt(row.caret, 0, len(row.display))
	return utf8.RuneCountInString(row.display[:i])
}

// caretXInRow returns the caret's horizontal offset in the active display
// row, measured with the shaped glyphs so wide characters line up.
func (e *Editor) caretXInRow(w *gpui.Window, layout *editorLayout) float32 {
	row := e.rowForOffset(layout, e.caret)
	if row == nil {
		return 0
	}
	if lay := e.shapedRow(w, *row); lay != nil && row.caret >= 0 {
		return lay.XForIndex(clampInt(row.caret, 0, len(row.display))).AsF32()
	}
	return float32(e.caretColumnDisplay(layout)) * e.charW
}

// dragCaret moves the caret while a selection drag is in progress.
func (e *Editor) dragCaret(layout *editorLayout, pos geometry.Point[geometry.Pixels], b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	if len(layout.rows) == 0 {
		return
	}
	relY := pos.Y.AsF32() - b.Origin.Y.AsF32() - editorPadY
	idx := int(math.Floor(float64(relY / e.lineHeight)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(layout.rows) {
		idx = len(layout.rows) - 1
	}
	row := layout.rows[idx]
	relX := pos.X.AsF32() - b.Origin.X.AsF32() - e.padding
	e.setCaretAt(row, relX, w)
	if e.wordSelOK {
		// Keep the double-clicked word inside the drag selection: the moving
		// end may not cross into the word, so the selection never shrinks
		// below the word that started it.
		a, z := e.anchor, e.caret
		if a > z {
			a, z = z, a
		}
		if a > e.wordSelA {
			a = e.wordSelA
		}
		if z < e.wordSelB {
			z = e.wordSelB
		}
		if e.caret >= e.anchor {
			e.anchor, e.caret = a, z
		} else {
			e.anchor, e.caret = z, a
		}
	}
}

// dragBlock extends a columnar (Alt-drag) selection to the pointer.
func (e *Editor) dragBlock(layout *editorLayout, pos geometry.Point[geometry.Pixels], b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	if len(layout.rows) == 0 {
		return
	}
	relY := pos.Y.AsF32() - b.Origin.Y.AsF32() - editorPadY
	idx := int(math.Floor(float64(relY / e.lineHeight)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(layout.rows) {
		idx = len(layout.rows) - 1
	}
	row := layout.rows[idx]
	relX := pos.X.AsF32() - b.Origin.X.AsF32() - e.padding
	col := e.displayColumnForX(w, row, relX)
	e.buildBlockSelection(layout, e.blockRow, e.blockCol, idx, col)
	e.scrollCaretIntoView()
}

// buildBlockSelection replaces the selections with one per display row,
// spanning the same rune column range on every row. Short rows clip to their
// own end while the others keep the full block width.
func (e *Editor) buildBlockSelection(layout *editorLayout, r1, c1, r2, c2 int) {
	if r1 > r2 {
		r1, r2 = r2, r1
	}
	if c1 > c2 {
		c1, c2 = c2, c1
	}
	if len(layout.rows) == 0 {
		return
	}
	r1 = clampInt(r1, 0, len(layout.rows)-1)
	r2 = clampInt(r2, 0, len(layout.rows)-1)
	sels := make([]editorSelection, 0, r2-r1+1)
	for idx := r1; idx <= r2; idx++ {
		row := layout.rows[idx]
		a := e.offsetAtDisplayColumn(row, c1)
		z := e.offsetAtDisplayColumn(row, c2)
		sels = append(sels, editorSelection{caret: z, anchor: a, preferredCol: -1})
	}
	e.setSelections(sels)
	e.preferredCol = -1
}

// setCaretFromEvent resolves the caret offset for a pointer press inside a
// rendered code cell.
func (e *Editor) setCaretFromEvent(pos geometry.Point[geometry.Pixels], row editorRow, cell *elements.Div, w *gpui.Window) {
	b := w.ElementBounds(cell)
	e.setCaretAt(row, pos.X.AsF32()-b.Origin.X.AsF32()-e.padding, w)
}

// setCaretAt moves the caret to the column nearest x in a display row.
func (e *Editor) setCaretAt(row editorRow, x float32, w *gpui.Window) {
	e.resetUndoRuns()
	disp := e.displayByteForX(w, row, x)
	e.caret = e.offsetAtDisplayByte(row, disp)
	e.preferredCol = -1
	e.closeCompletions()
	e.closeActions()
	e.updateInline()
	e.scrollCaretIntoView()
}

// shapedRow shapes a display row exactly as it is painted (same runs, font
// and size), so byte-to-x and x-to-byte mapping agree with the glyphs,
// including wide CJK and emoji clusters.
func (e *Editor) shapedRow(w *gpui.Window, row editorRow) *text.LineLayout {
	if w == nil || w.TextSystem() == nil {
		return nil
	}
	t := themed(w)
	runs := e.completionRuns(row, t)
	runs = e.emojiRuns(runs, row.display)
	fontRuns := make([]text.FontRun, 0, len(runs))
	for _, r := range runs {
		id, ok := w.TextSystem().FontID(r.Font)
		if !ok {
			id, _ = w.TextSystem().FontID(font.New(e.fontFamily))
		}
		fontRuns = append(fontRuns, text.FontRun{Len: r.Len, FontID: id})
	}
	if len(fontRuns) == 0 {
		id, _ := w.TextSystem().FontID(font.New(e.fontFamily))
		fontRuns = append(fontRuns, text.FontRun{Len: len(row.display), FontID: id})
	}
	return w.TextSystem().LayoutLine(row.display, geometry.Px(e.fontSize), fontRuns)
}

// displayByteForX maps a pointer x inside a row's text to the nearest
// display byte, using the shaped glyph positions when available.
func (e *Editor) displayByteForX(w *gpui.Window, row editorRow, x float32) int {
	if lay := e.shapedRow(w, row); lay != nil && len(row.display) > 0 {
		return clampInt(lay.ClosestIndexForX(geometry.Px(x)), 0, len(row.display))
	}
	col := int(math.Round(float64(x / e.charW)))
	if col < 0 {
		col = 0
	}
	r := []rune(row.display)
	if col > len(r) {
		col = len(r)
	}
	return len(string(r[:col]))
}

// displayColumnForX maps a pointer x inside a row to a rune column in the
// display text, clamped to the row's length.
func (e *Editor) displayColumnForX(w *gpui.Window, row editorRow, x float32) int {
	disp := e.displayByteForX(w, row, x)
	if disp > len(row.display) {
		disp = len(row.display)
	}
	return utf8.RuneCountInString(row.display[:disp])
}

// offsetAtDisplayByte converts a display-text byte offset back into a
// document offset, undoing whitespace-marker expansion.
func (e *Editor) offsetAtDisplayByte(row editorRow, disp int) int {
	disp = clampInt(disp, 0, len(row.display))
	if len(row.mapping) == 0 {
		return row.segStart + disp
	}
	seg := e.value[row.segStart:row.segEnd]
	best := 0
	for i := 0; i < len(seg); {
		if row.mapping[i] <= disp {
			best = i
		} else {
			break
		}
		_, size := utf8.DecodeRuneInString(seg[i:])
		i += size
	}
	if disp >= row.mapping[len(seg)] {
		best = len(seg)
	}
	return row.segStart + best
}

// offsetAtDisplayColumn converts a rune column in a row's display text into
// a document offset.
func (e *Editor) offsetAtDisplayColumn(row editorRow, col int) int {
	r := []rune(row.display)
	if col < 0 {
		col = 0
	}
	if col > len(r) {
		col = len(r)
	}
	return e.offsetAtDisplayByte(row, len(string(r[:col])))
}

// selectWord selects the word under a pointer press.
func (e *Editor) selectWord(row editorRow, ev platform.MouseDownEvent, cell *elements.Div, w *gpui.Window) {
	b := w.ElementBounds(cell)
	e.setCaretAt(row, ev.Position.X.AsF32()-b.Origin.X.AsF32()-e.padding, w)
	start, end, ok := wordRangeAtText(e.value, e.caret)
	if !ok {
		e.anchor = e.caret
		e.wordSelOK = false
		e.extraSel = nil
		e.drag = true
		return
	}
	e.anchor = start
	e.caret = end
	e.wordSelOK = true
	e.wordSelA = start
	e.wordSelB = end
	e.extraSel = nil
	e.drag = true
}

// selectLine selects the whole logical line under row, including the newline,
// the way a triple click does in the original editor. The press itself already
// left the row visible, so the selection is not scrolled into view.
func (e *Editor) selectLine(row editorRow) {
	e.resetUndoRuns()
	start := e.lineStartAt(row.segStart)
	end := lineEndOf(e.value, start)
	if end < len(e.value) {
		end++
	}
	e.anchor = start
	e.caret = end
	e.preferredCol = -1
	e.extraSel = nil
	e.drag = false
	e.wordSelOK = false
	e.closeCompletions()
	e.closeActions()
	e.updateInline()
}

// ---------------------------------------------------------------------------
// context menu
// ---------------------------------------------------------------------------

// prepareContext records a right-click press. The caret moves only when the
// press falls outside the active selection, so right-clicking a selected run
// keeps the selection for Cut/Copy, as in the original input. The menu itself
// opens on release.
func (e *Editor) prepareContext(row editorRow, ev platform.MouseDownEvent, cell *elements.Div, w *gpui.Window) {
	e.closeCompletions()
	e.closeActions()
	b := w.ElementBounds(cell)
	x := ev.Position.X.AsF32() - b.Origin.X.AsF32() - e.padding
	off := e.offsetAtDisplayByte(row, e.displayByteForX(w, row, x))
	if !e.selectionContains(off) {
		e.setCaretAt(row, x, w)
		e.anchor = e.caret
		w.Refresh()
	}
	e.ctxPending = true
	e.ctxPendingPos = ev.Position
	e.ctxLine = row.line
	e.ctxColumn = x
	e.ctxWord = e.wordAt(row, ev.Position, cell, w)
}

// openContext opens the editor's right-click menu. Like the original editor
// it offers go-to-definition and code actions for a code editor, then the
// standard clipboard commands.
func (e *Editor) openContext(w *gpui.Window) {
	copyable := e.hasSelection()
	editable := !e.readOnly
	word := e.ctxWord

	items := make([]editorMenuItem, 0, 8)
	items = append(items,
		editorMenuItem{
			label:   "Go to Definition",
			enabled: e.defFn != nil && word != "",
			action: func(win *gpui.Window) {
				e.gotoDefinition(word, win)
			},
		},
		editorMenuItem{
			label:   "Show Code Actions",
			enabled: e.actionsFn != nil && editable,
			action: func(win *gpui.Window) {
				a, bb := e.selectionRange()
				e.openActionsRange(a, bb, win)
			},
		},
		editorMenuItem{separator: true},
		editorMenuItem{
			label:   "Cut",
			enabled: editable && copyable,
			action: func(win *gpui.Window) {
				if e.readOnly {
					return
				}
				texts := e.selectedTexts()
				if len(texts) == 0 {
					return
				}
				e.writeClipboard(strings.Join(texts, "\n"), win)
				e.deleteAtSelections(false, false, false)
				e.afterChange(win)
			},
		},
		editorMenuItem{
			label:   "Copy",
			enabled: copyable,
			action: func(win *gpui.Window) {
				if texts := e.selectedTexts(); len(texts) > 0 {
					e.writeClipboard(strings.Join(texts, "\n"), win)
				}
			},
		},
		editorMenuItem{
			label:   "Paste",
			enabled: editable,
			action: func(win *gpui.Window) {
				if e.readOnly {
					return
				}
				if text, ok := e.readClipboard(win); ok && text != "" {
					e.pasteClipboard(text)
					e.afterChange(win)
				}
			},
		},
		editorMenuItem{separator: true},
		editorMenuItem{
			label:   "Select All",
			enabled: true,
			action: func(win *gpui.Window) {
				e.selectAll(win)
			},
		},
	)
	e.ctxItems = items
	e.ctxIndex = e.firstContextItem()
	rb := w.ElementBounds(e.root)
	e.ctxX = clampF32(e.ctxPendingPos.X.AsF32()-rb.Origin.X.AsF32(), 8, maxF32(e.lastWidth-240, 8))
	e.ctxY = clampF32(e.ctxPendingPos.Y.AsF32()-rb.Origin.Y.AsF32(), 8, maxF32(e.lastHeight-220, 8))
	e.ctxOpen = true
	w.Refresh()
}

// firstContextItem returns the first selectable item index, or -1.
func (e *Editor) firstContextItem() int {
	for i, item := range e.ctxItems {
		if !item.separator && item.enabled {
			return i
		}
	}
	return -1
}

// moveContext moves the highlighted context-menu row, skipping separators and
// disabled entries.
func (e *Editor) moveContext(delta int) {
	n := len(e.ctxItems)
	if n == 0 {
		return
	}
	idx := e.ctxIndex
	for step := 0; step < n; step++ {
		idx = (idx + delta + n) % n
		if item := e.ctxItems[idx]; !item.separator && item.enabled {
			e.ctxIndex = idx
			return
		}
	}
}

func (e *Editor) closeContext() {
	e.ctxOpen = false
	e.ctxItems = nil
	e.ctxIndex = -1
}

// activateContext runs the highlighted context-menu item.
func (e *Editor) activateContext(w *gpui.Window) {
	if e.ctxIndex < 0 || e.ctxIndex >= len(e.ctxItems) {
		return
	}
	item := e.ctxItems[e.ctxIndex]
	e.closeContext()
	if item.action != nil && item.enabled {
		item.action(w)
	}
}

// gotoDefinition resolves a symbol through the definition provider.
func (e *Editor) gotoDefinition(word string, w *gpui.Window) {
	if word == "" || e.defFn == nil {
		return
	}
	target, ok := e.defFn(word, e.language)
	if !ok {
		return
	}
	if target.Offset >= 0 && target.Offset <= len(e.value) {
		e.caret = target.Offset
		e.anchor = target.Offset
		e.preferredCol = -1
		e.updateInline()
		e.scrollCaretIntoView()
	}
	if target.URL != "" && e.onOpenURL != nil {
		e.onOpenURL(target.URL, w)
	}
	if w != nil {
		w.Refresh()
	}
}

// selectAll selects the whole document.
func (e *Editor) selectAll(w *gpui.Window) {
	e.resetUndoRuns()
	e.anchor = 0
	e.caret = len(e.value)
	e.preferredCol = -1
	e.extraSel = nil
	e.drag = false
	e.closeCompletions()
	e.closeActions()
	e.updateInline()
	if w != nil {
		w.Refresh()
	}
}

// addImeMarked paints the thin underline the original uses for IME preedit
// text. The converted clause inside the preedit keeps the normal selection
// wash, because ReplaceAndMarkTextInRange moves the selection onto it.
func (e *Editor) addImeMarked(cell *elements.Div, w *gpui.Window, row editorRow) {
	if e.markedStart < 0 || e.markedEnd <= e.markedStart {
		return
	}
	if e.markedEnd <= row.segStart || e.markedStart >= row.segEnd {
		return
	}
	from := clampInt(e.markedStart, row.segStart, row.segEnd)
	to := clampInt(e.markedEnd, row.segStart, row.segEnd)
	df := e.mapIndex(row, from)
	dt := e.mapIndex(row, to)
	if dt <= df {
		return
	}
	x1, x2 := float32(df)*e.charW, float32(dt)*e.charW
	if lay := e.shapedRow(w, row); lay != nil {
		x1 = lay.XForIndex(df).AsF32()
		x2 = lay.XForIndex(dt).AsF32()
	}
	line := elements.NewDiv()
	line.StyleRef().Absolute()
	line.StyleRef().Left(px(x1))
	line.StyleRef().Bottom(px(1))
	line.StyleRef().W(px(x2 - x1))
	line.StyleRef().H(px(1))
	line.StyleRef().BgColor(themed(w).Foreground)
	cell.Child(line)
}

// addDiagnostics paints a wavy underline under every diagnostic on the row.
func (e *Editor) addDiagnostics(cell *elements.Div, w *gpui.Window, row editorRow, t *theme.Theme) {
	lay := e.shapedRow(w, row)
	for _, d := range e.diagnostic {
		if d.End <= row.segStart || d.Start >= row.segEnd {
			continue
		}
		from := clampInt(d.Start, row.segStart, row.segEnd)
		to := clampInt(d.End, row.segStart, row.segEnd)
		df := e.mapIndex(row, from)
		dt := e.mapIndex(row, to)
		if dt <= df {
			continue
		}
		color := diagnosticColor(t, d.Severity)
		x1, x2 := float32(df)*e.charW, float32(dt)*e.charW
		if lay != nil {
			x1 = lay.XForIndex(df).AsF32()
			x2 = lay.XForIndex(dt).AsF32()
		}
		line := elements.NewDiv()
		line.StyleRef().Absolute()
		line.StyleRef().Left(px(x1))
		line.StyleRef().Bottom(px(1))
		line.StyleRef().W(px(x2 - x1))
		line.StyleRef().H(px(1))
		line.StyleRef().BgColor(color)
		cell.Child(line)
	}
}

// addFoldPill paints the collapsed-block marker at the end of a folded line:
// a small gray pill holding an ellipsis and a chevron. Pressing it expands the
// block again, mirroring the original editor's fold placeholder.
func (e *Editor) addFoldPill(cell *elements.Div, w *gpui.Window, layout *editorLayout, row editorRow, t *theme.Theme) {
	if !e.folding {
		return
	}
	end, ok := layout.folds[row.line]
	if !ok || !e.folded[row.line] || end <= row.line+1 {
		return
	}
	// The pill sits after the last glyph of the fold's opening line, on its
	// final wrapped segment.
	lineEnd := lineEndOf(e.value, layout.lineStarts[row.line])
	if row.segEnd < lineEnd {
		return
	}
	textEnd := float32(utf8.RuneCountInString(row.display)) * e.charW
	if lay := e.shapedRow(w, row); lay != nil {
		textEnd = lay.XForIndex(clampInt(len(row.display), 0, len(row.display))).AsF32()
	}

	pill := elements.NewDiv()
	pill.Gap(def(2))
	ps := pill.StyleRef()
	ps.Absolute()
	ps.Left(px(textEnd + 5))
	ps.Top(px(3))
	ps.H(px(e.lineHeight - 6))
	ps.Flex()
	ps.ItemsCenter()
	ps.Px(def(3))
	ps.Rounded(abs((e.lineHeight - 6) / 2))
	ps.BgColor(t.Border)
	ps.CursorPointer()
	pill.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.MutedForeground.Opacity(0.18)) })

	// Three small dots read as an ellipsis while staying vertically centered
	// inside the pill, unlike period glyphs which sit on the text baseline.
	dotRow := elements.NewDiv()
	dotRow.StyleRef().Flex()
	dotRow.StyleRef().ItemsCenter()
	dotRow.Gap(def(2))
	for i := 0; i < 3; i++ {
		dot := elements.NewDiv()
		dst := dot.StyleRef()
		dst.W(px(2))
		dst.H(px(2))
		dst.Rounded(abs(1))
		dst.BgColor(t.MutedForeground)
		dotRow.Child(dot)
	}
	pill.Child(dotRow)
	pill.Child(icons.Svg(icons.IconChevronRight, 12, t.MutedForeground))

	line := row.line
	pill.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
		w.StopPropagation()
		delete(e.folded, line)
		w.Focus(e.handle)
		w.Refresh()
	})
	e.foldPill = pill
	cell.Child(pill)
}

// openActions opens the code-action menu for the current selection or the
// clicked line.
func (e *Editor) openActions(row editorRow, ev platform.MouseDownEvent, cell *elements.Div, w *gpui.Window) {
	b := w.ElementBounds(cell)
	e.setCaretAt(row, ev.Position.X.AsF32()-b.Origin.X.AsF32()-e.padding, w)
	a, bb := e.selectionRange()
	if a == bb {
		// Use the clicked line as the action range.
		a = e.lineStartAt(row.segStart)
		bb = lineEndOf(e.value, a)
	}
	e.openActionsRange(a, bb, w)
	if e.actionOpen {
		rb := w.ElementBounds(e.root)
		e.actionX = clampF32(ev.Position.X.AsF32()-rb.Origin.X.AsF32(), 8, maxF32(e.lastWidth-220, 8))
		e.actionY = clampF32(ev.Position.Y.AsF32()-rb.Origin.Y.AsF32(), 8, maxF32(e.lastHeight-60, 8))
	}
}

// openActionsAtCaret opens the code-action menu for the current selection
// (the Ctrl+. action). A collapsed caret yields an empty range; providers
// decide which quick fixes apply there.
func (e *Editor) openActionsAtCaret(w *gpui.Window) {
	a, b := e.selectionRange()
	e.openActionsRange(a, b, w)
}

// wordRangeAt returns the byte range of the word around offset.
func wordRangeAt(value string, offset int) (int, int) {
	start := offset
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(value[:start])
		if !isWordRune(r) {
			break
		}
		start -= size
	}
	end := offset
	for end < len(value) {
		r, size := utf8.DecodeRuneInString(value[end:])
		if !isWordRune(r) {
			break
		}
		end += size
	}
	return start, end
}

// indentLines indents or outdents every selected line. With no selection the
// current line is changed.
func (e *Editor) indentLines(outdent bool) {
	if e.readOnly {
		return
	}
	starts := lineStartsOf(e.value)
	if len(starts) == 0 {
		return
	}
	indent := strings.Repeat(" ", e.tabSize)

	// Every line touched by any cursor is indented once.
	rowSet := map[int]bool{}
	for _, sel := range normalizeSelections(e.selections()) {
		a, b := sel.caret, sel.anchor
		if a > b {
			a, b = b, a
		}
		startLine := lineIndexAtOffset(starts, a)
		endLine := lineIndexAtOffset(starts, b)
		// A selection that ends exactly at a line start does not include that
		// line; otherwise selecting a trailing newline would indent the empty
		// line after it.
		if endLine > startLine && starts[endLine] == b {
			endLine--
		}
		if endLine >= len(starts) {
			endLine = len(starts) - 1
		}
		for line := startLine; line <= endLine; line++ {
			rowSet[line] = true
		}
	}
	rows := make([]int, 0, len(rowSet))
	for line := range rowSet {
		rows = append(rows, line)
	}
	sort.Ints(rows)

	type lineEdit struct {
		pos int
		del int
		ins string
	}
	edits := make([]lineEdit, 0, len(rows))
	for _, line := range rows {
		pos := starts[line]
		if outdent {
			if strings.HasPrefix(e.value[pos:], indent) {
				edits = append(edits, lineEdit{pos, len(indent), ""})
			}
		} else {
			edits = append(edits, lineEdit{pos, 0, indent})
		}
	}
	if len(edits) == 0 {
		return
	}

	e.pushUndo()
	e.autoPairs = nil
	var b strings.Builder
	last := 0
	for _, ed := range edits {
		b.WriteString(e.value[last:ed.pos])
		b.WriteString(ed.ins)
		last = ed.pos + ed.del
	}
	b.WriteString(e.value[last:])
	e.value = b.String()

	mapOffset := func(offset int) int {
		if !outdent {
			before := 0
			for _, ed := range edits {
				if ed.pos <= offset {
					before++
				}
			}
			return offset + before*len(indent)
		}
		preceding := 0
		partial := 0
		for _, ed := range edits {
			if ed.pos+ed.del <= offset {
				preceding++
				continue
			}
			if offset > ed.pos && offset < ed.pos+ed.del {
				partial = offset - ed.pos
			}
			break
		}
		return offset - preceding*len(indent) - partial
	}

	sels := normalizeSelections(e.selections())
	for i := range sels {
		sels[i].caret = mapOffset(sels[i].caret)
		sels[i].anchor = mapOffset(sels[i].anchor)
		sels[i].preferredCol = -1
	}
	e.setSelections(sels)
	e.closeCompletions()
	e.closeActions()
	e.closeContext()
	e.updateInline()
	e.scrollCaretIntoView()
}

// adjustRemove keeps an offset valid after n bytes were removed at pos.
func adjustRemove(offset *int, pos, n int) {
	switch {
	case *offset <= pos:
	case *offset < pos+n:
		*offset = pos
	default:
		*offset -= n
	}
}

// lineIndexAtOffset returns the logical line containing offset.
func lineIndexAtOffset(starts []int, offset int) int {
	if offset < 0 {
		return 0
	}
	for i := len(starts) - 1; i >= 0; i-- {
		if starts[i] <= offset {
			return i
		}
	}
	return 0
}

func (e *Editor) openActionsRange(a, b int, w *gpui.Window) {
	if e.actionsFn == nil || e.readOnly {
		return
	}
	if a > b {
		a, b = b, a
	}
	if a < 0 {
		a = 0
	}
	if b > len(e.value) {
		b = len(e.value)
	}
	e.actionStart, e.actionEnd = a, b
	e.actions = e.actionsFn(e.value[a:b], e.language, a, b)
	if len(e.actions) == 0 {
		e.actionOpen = false
		return
	}
	layout := e.computeLayout(themed(w), w)
	x, below, rowTop := e.caretPopupAnchor(w, layout)
	height := float32(len(e.actions))*25 + 8
	e.actionX = clampF32(x, 8, maxF32(e.lastWidth-e.actionWidth()-8, 8))
	e.actionY = clampF32(e.fitPopupOrigin(below, rowTop, height), 8, maxF32(e.lastHeight-height-8, 8))
	e.actionIndex = 0
	e.actionOpen = true
	e.actionAnchor = e.anchor
	if w != nil {
		w.Refresh()
	}
}

// actionWidth sizes the code-action menu from its longest title, clamped
// like the original popover.
func (e *Editor) actionWidth() float32 {
	maxLen := 0
	for _, act := range e.actions {
		if n := len([]rune(act.Title)); n > maxLen {
			maxLen = n
		}
	}
	width := float32(maxLen)*7 + 26
	if width < 120 {
		width = 120
	}
	if width > 320 {
		width = 320
	}
	return width
}

func (e *Editor) closeActions() {
	e.actionOpen = false
	e.actions = nil
	e.actionIndex = 0
}

func (e *Editor) applyAction(i int, w *gpui.Window) {
	if i < 0 || i >= len(e.actions) {
		return
	}
	act := e.actions[i]
	start, end := e.actionStart, e.actionEnd
	if act.Start < act.End {
		start, end = act.Start, act.End
	}
	if start < 0 {
		start = 0
	}
	if end > len(e.value) {
		end = len(e.value)
	}
	if start > end {
		start, end = end, start
	}
	if e.actionAnchor >= 0 {
		e.anchor = e.actionAnchor
	}
	_ = e.actionAnchor
	selected := e.value[start:end]
	repl := selected
	if act.Apply != nil {
		repl = act.Apply(selected)
	}
	e.pushUndo()
	e.value = e.value[:start] + repl + e.value[end:]
	e.caret = start + len(repl)
	e.anchor = e.caret
	e.closeActions()
	e.afterChange(w)
	e.scrollCaretIntoView()
	w.Refresh()
}

func (e *Editor) addIndentGuides(cell *elements.Div, row editorRow, t *theme.Theme) {
	line := e.lineAt(row.line)
	lead := 0
	for _, r := range line {
		if r == ' ' {
			lead++
			continue
		}
		if r == '\t' {
			lead += e.tabSize
			continue
		}
		break
	}
	for level := e.tabSize; level <= lead; level += e.tabSize {
		g := elements.NewDiv()
		g.StyleRef().Absolute()
		g.StyleRef().Top(px(0))
		g.StyleRef().Bottom(px(0))
		g.StyleRef().Left(px(float32(level)*e.charW - 0.5))
		g.StyleRef().W(px(1))
		g.StyleRef().BgColor(t.Border)
		cell.Child(g)
	}
}

// documentColorRuns paints the literal of every hex color with its own color
// as the background, the way the original editor's document-color provider
// marks color values in the text.
func (e *Editor) documentColorRuns(runs []text.TextRun, row editorRow) []text.TextRun {
	for _, span := range hexColorSpans(row.display) {
		c, ok := parseHexColor(span.text)
		if !ok {
			continue
		}
		// Hex literals are ASCII, so the rune offset is also a byte offset.
		runs = overlayRunBackground(runs, span.start, span.start+len(span.text), c)
	}
	return runs
}

type hexSpan struct {
	start int
	text  string
}

func hexColorSpans(s string) []hexSpan {
	var out []hexSpan
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		if r[i] != '#' {
			continue
		}
		j := i + 1
		for j < len(r) && isHexRune(r[j]) {
			j++
		}
		n := j - i - 1
		if n == 3 || n == 6 || n == 8 {
			out = append(out, hexSpan{start: i, text: string(r[i:j])})
		}
		i = j - 1
	}
	return out
}

func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func parseHexColor(s string) (gc.Hsla, bool) {
	c, err := gc.ParseRgba(s)
	if err != nil {
		return gc.Hsla{}, false
	}
	return c.Hsla(), true
}

// monochromeEmojiFamily returns the first registered symbol family whose
// glyphs are ordinary outlines. The shaper prefers color emoji faces for
// pictographs, and those faces often have no glyf outline the rasterizer can
// draw, which paints a blank cell. A monochrome symbol face supplies the same
// pictographs as outlines.
func monochromeEmojiFamily(w *gpui.Window) string {
	candidates := []string{
		"Segoe UI Symbol", "Noto Sans Symbols2", "Noto Emoji",
		"Apple Symbols", "Segoe UI Emoji",
	}
	sys := w.TextSystem()
	for _, family := range candidates {
		id, ok := sys.FontID(font.New(family))
		if !ok {
			continue
		}
		if !sys.IsEmojiFont(id) {
			return family
		}
	}
	return ""
}

// isEmojiRune reports whether a rune belongs to a pictographic emoji cluster.
func isEmojiRune(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF:
		return true
	case r >= 0x2600 && r <= 0x27BF:
		return true
	case r >= 0x2B00 && r <= 0x2BFF:
		return true
	case r == 0x200D || r == 0xFE0F || r == 0x20E3:
		return true
	}
	return false
}

// emojiRuns splits the highlight runs at emoji boundaries and gives those
// spans a monochrome symbol face, so pictographs render as outlines instead of
// blank color-font cells. Weight and style carry over from the source run.
func (e *Editor) emojiRuns(runs []text.TextRun, display string) []text.TextRun {
	if e.emojiFamily == "" {
		return runs
	}
	symbol := font.New(e.emojiFamily)
	out := make([]text.TextRun, 0, len(runs)+4)
	pos := 0
	for _, run := range runs {
		start := pos
		pos += run.Len
		if pos > len(display) {
			pos = len(display)
		}
		if start > pos {
			break
		}
		segStart := start
		inEmoji := false
		for i := start; i < pos; {
			r, size := utf8.DecodeRuneInString(display[i:pos])
			em := isEmojiRune(r)
			if em != inEmoji {
				if i > segStart {
					out = append(out, sliceRun(run, segStart, i, inEmoji, symbol))
				}
				segStart = i
				inEmoji = em
			}
			i += size
		}
		if pos > segStart {
			out = append(out, sliceRun(run, segStart, pos, inEmoji, symbol))
		}
	}
	return out
}

// whitespaceRuns recolors the visible space and tab markers with the theme's
// editor.invisible color, leaving the rest of the line untouched.
func (e *Editor) whitespaceRuns(runs []text.TextRun, display string, t *theme.Theme) []text.TextRun {
	if !e.showWhitespaces {
		return runs
	}
	out := make([]text.TextRun, 0, len(runs)+8)
	pos := 0
	for _, run := range runs {
		start := pos
		pos += run.Len
		if pos > len(display) {
			pos = len(display)
		}
		if start > pos {
			break
		}
		segStart := start
		inMarker := false
		for i := start; i < pos; {
			r, size := utf8.DecodeRuneInString(display[i:pos])
			marker := r == '\u00b7' || r == '\u2192'
			if marker != inMarker {
				if i > segStart {
					out = append(out, recolorRun(run, segStart, i, inMarker, t.EditorInvisible))
				}
				segStart = i
				inMarker = marker
			}
			i += size
		}
		if pos > segStart {
			out = append(out, recolorRun(run, segStart, pos, inMarker, t.EditorInvisible))
		}
	}
	return out
}

// recolorRun copies a run cut to [start,end), stamping color when recolor is
// set so the copied span can be split out of the surrounding run.
func recolorRun(run text.TextRun, start, end int, recolor bool, color gc.Hsla) text.TextRun {
	out := run
	out.Len = end - start
	if recolor {
		out.Color = color
	}
	return out
}

// sliceRun copies a run with its length cut to [start,end) and, for emoji
// spans, the symbol font stamped in.
func sliceRun(run text.TextRun, start, end int, emoji bool, symbol font.Font) text.TextRun {
	seg := run
	seg.Len = end - start
	if emoji {
		weight, style := run.Font.Weight, run.Font.Style
		seg.Font = symbol
		seg.Font.Weight = weight
		seg.Font.Style = style
	}
	return seg
}

// completionRuns colors a row and rewrites the highlight font to the editor's
// monospace family. Rows are sliced from the cached whole-document chroma
// spans when available, so multi-line constructs keep their color.
func (e *Editor) completionRuns(row editorRow, t *theme.Theme) []text.TextRun {
	var runs []text.TextRun
	if e.hlValue == e.value && e.hlLang == e.language && len(e.hlSpans) > 0 {
		runs = docSyntaxRuns(e.hlSpans, e.hlStarts, row, row.display, t)
	} else {
		runs = Highlight(row.display, e.language, t)
	}
	f := font.New(e.fontFamily)
	for i := range runs {
		weight, style := runs[i].Font.Weight, runs[i].Font.Style
		runs[i].Font = f
		runs[i].Font.Weight = weight
		runs[i].Font.Style = style
	}
	return runs
}

// ensureSyntaxCache re-lexes the document when the text or language changed.
func (e *Editor) ensureSyntaxCache() {
	if e.hlLang == e.language && e.hlValue == e.value {
		return
	}
	e.hlLang = e.language
	e.hlValue = e.value
	e.hlSpans = nil
	e.hlStarts = nil
	spans, ok := chromaDocSpans(e.value, e.language)
	if !ok || len(spans) == 0 {
		return
	}
	e.hlSpans = spans
	e.hlStarts = make([]int, len(spans))
	pos := 0
	for i, span := range spans {
		e.hlStarts[i] = pos
		pos += span.Len
	}
}

// selectionRuns overlays the current selection background on the runs.
// searchRuns overlays the search highlight on the completion runs of a row.
func (e *Editor) searchRuns(runs []text.TextRun, row editorRow, t *theme.Theme) []text.TextRun {
	if !e.searchActive || len(e.searchMatches) == 0 {
		return runs
	}
	for i, m := range e.searchMatches {
		if m.end <= row.segStart || m.start >= row.segEnd {
			continue
		}
		from := clampInt(m.start, row.segStart, row.segEnd)
		to := clampInt(m.end, row.segStart, row.segEnd)
		df := e.mapIndex(row, from)
		dt := e.mapIndex(row, to)
		if dt <= df {
			continue
		}
		bg := t.Selection
		if i != e.searchIndex {
			// Upstream paints inactive matches with a desaturated selection
			// and the active one with the selection color itself.
			bg.S = 0.1
		}
		runs = overlayRunBackground(runs, df, dt, bg)
	}
	return runs
}

// selectionRuns overlays the selection highlight on the completion runs of a
// row.
func (e *Editor) hoverRuns(runs []text.TextRun, row editorRow, t *theme.Theme) []text.TextRun {
	// The symbol under the pointer gets the same faint wash the original
	// editor paints behind a hovered word.
	if e.hoverOK && e.hoverStart < e.hoverEnd && e.hoverEnd > row.segStart && e.hoverStart < row.segEnd {
		from, to := e.hoverStart, e.hoverEnd
		if from < row.segStart {
			from = row.segStart
		}
		if to > row.segEnd {
			to = row.segEnd
		}
		hb := t.Selection
		hb.S = 0.1
		runs = overlayRunBackground(runs, e.mapIndex(row, from), e.mapIndex(row, to), hb)
	}
	return runs
}

// editorQuad is one selection rectangle in a display row, measured from the
// row's text origin.
type editorQuad struct {
	x float32
	w float32
}

// selectionQuads computes the selection rectangles for a display row. Every
// selected glyph run gets a rectangle; a row whose newline is part of the
// selection also gets a one-space cell past its last glyph, so a multi-line
// selection reads as one continuous block instead of stopping at the text.
func (e *Editor) selectionQuads(w *gpui.Window, row editorRow, _ *theme.Theme) []editorQuad {
	// Like the original input, a selection is only visible while the editor
	// holds focus; moving focus to a dialog or another field hides the wash
	// without discarding the selection itself.
	if w != nil && !caretVisible(w, e) {
		return nil
	}
	var lay *text.LineLayout
	if w != nil && w.TextSystem() != nil {
		lay = e.shapedRow(w, row)
	}
	xFor := func(disp int) float32 {
		disp = clampInt(disp, 0, len(row.display))
		if lay != nil {
			return lay.XForIndex(disp).AsF32()
		}
		return float32(utf8.RuneCountInString(row.display[:disp])) * e.charW
	}
	atLineEnd := row.segEnd >= lineEndOf(e.value, e.lineStartAt(row.segStart))
	var quads []editorQuad
	for _, sel := range e.selections() {
		a, b := sel.caret, sel.anchor
		if a > b {
			a, b = b, a
		}
		if a == b {
			continue
		}
		if b <= row.segStart || a > row.segEnd {
			continue
		}
		from := clampInt(a, row.segStart, row.segEnd)
		to := clampInt(b, row.segStart, row.segEnd)
		newline := atLineEnd && a <= row.segEnd && b > row.segEnd
		if from == to && !newline {
			continue
		}
		x0 := xFor(e.mapIndex(row, from))
		x1 := xFor(e.mapIndex(row, to))
		if newline {
			x1 = xFor(len(row.display)) + e.charW
		}
		if x1 > x0 {
			quads = append(quads, editorQuad{x: x0, w: x1 - x0})
		}
	}
	return quads
}

// definitionRuns paints the Ctrl-hovered symbol with the link color and a
// one-pixel underline, over any selection wash on the row.
func (e *Editor) definitionRuns(runs []text.TextRun, row editorRow, t *theme.Theme) []text.TextRun {
	if !e.defHoverOK || e.defHoverStart >= e.defHoverEnd {
		return runs
	}
	if e.defHoverEnd <= row.segStart || e.defHoverStart >= row.segEnd {
		return runs
	}
	from := clampInt(e.defHoverStart, row.segStart, row.segEnd)
	to := clampInt(e.defHoverEnd, row.segStart, row.segEnd)
	df := e.mapIndex(row, from)
	dt := e.mapIndex(row, to)
	if dt <= df {
		return runs
	}
	return overlayRunUnderline(runs, df, dt, definitionLinkColor(t), 1)
}

// definitionLinkColor picks the link color of the active family: the theme's
// link token in dark mode and the blue accent in light mode, matching the
// highlight palette the original editor uses for hovered definitions.
func definitionLinkColor(t *theme.Theme) gc.Hsla {
	if t.IsDark() {
		return t.Link
	}
	return t.Blue
}

// selections returns the primary caret first, followed by the extra cursors.
func (e *Editor) selections() []editorSelection {
	out := make([]editorSelection, 0, 1+len(e.extraSel))
	out = append(out, editorSelection{caret: e.caret, anchor: e.anchor, preferredCol: e.preferredCol})
	out = append(out, e.extraSel...)
	return out
}

// setSelections writes a selection list back, keeping the first entry as the
// primary caret.
func (e *Editor) setSelections(sels []editorSelection) {
	if len(sels) == 0 {
		e.clearExtraCursors()
		return
	}
	e.caret = sels[0].caret
	e.anchor = sels[0].anchor
	e.preferredCol = sels[0].preferredCol
	e.extraSel = append(e.extraSel[:0], sels[1:]...)
}

// selectionContains reports whether off lies inside any selection. Adding a
// cursor on top of an existing selection is a no-op, matching the upstream
// behavior.
func (e *Editor) selectionContains(off int) bool {
	for _, sel := range e.selections() {
		a, b := sel.caret, sel.anchor
		if a > b {
			a, b = b, a
		}
		if a == b {
			if a == off {
				return true
			}
			continue
		}
		if off >= a && off < b {
			return true
		}
	}
	return false
}

// clearExtraCursors drops every cursor except the primary one.
func (e *Editor) clearExtraCursors() {
	e.extraSel = nil
}

func (e *Editor) mapIndex(row editorRow, orig int) int {
	if len(row.mapping) == 0 {
		return orig - row.segStart
	}
	i := orig - row.segStart
	if i < 0 {
		i = 0
	}
	if i >= len(row.mapping) {
		return len(row.display)
	}
	return row.mapping[i]
}

// overlayRunBackground paints a background color over a byte range of text
// runs, splitting the run at the range edges.
func overlayRunBackground(runs []text.TextRun, from, to int, c gc.Hsla) []text.TextRun {
	if from >= to {
		return runs
	}
	out := make([]text.TextRun, 0, len(runs)+2)
	pos := 0
	color := c
	for _, run := range runs {
		start := pos
		end := pos + run.Len
		pos = end
		if end <= from || start >= to {
			out = append(out, run)
			continue
		}
		if start < from {
			pre := run
			pre.Len = from - start
			out = append(out, pre)
			start = from
		}
		mid := run
		midEnd := end
		if midEnd > to {
			midEnd = to
		}
		mid.Len = midEnd - start
		mid.BackgroundColor = &color
		out = append(out, mid)
		if end > to {
			post := run
			post.Len = end - to
			out = append(out, post)
		}
	}
	return out
}

// overlayRunUnderline recolors a byte range of text runs and gives it a
// straight underline, splitting the run at the range edges.
func overlayRunUnderline(runs []text.TextRun, from, to int, c gc.Hsla, thickness float32) []text.TextRun {
	if from >= to {
		return runs
	}
	out := make([]text.TextRun, 0, len(runs)+2)
	pos := 0
	color := c
	ul := &style.UnderlineStyle{Thickness: thickness, Color: &color}
	for _, run := range runs {
		start := pos
		end := pos + run.Len
		pos = end
		if end <= from || start >= to {
			out = append(out, run)
			continue
		}
		if start < from {
			pre := run
			pre.Len = from - start
			out = append(out, pre)
			start = from
		}
		mid := run
		midEnd := end
		if midEnd > to {
			midEnd = to
		}
		mid.Len = midEnd - start
		mid.Color = color
		mid.Underline = ul
		out = append(out, mid)
		if end > to {
			post := run
			post.Len = end - to
			out = append(out, post)
		}
	}
	return out
}

// buildContextMenu renders the right-click menu.
func (e *Editor) buildContextMenu(t *theme.Theme) *elements.Div {
	width := float32(220)
	height := float32(8)
	for _, item := range e.ctxItems {
		if item.separator {
			height += 7
		} else {
			height += 25
		}
	}
	e.addMenuRect(e.ctxX, e.ctxY, width, height)
	box := elements.NewDiv()
	box.ID(idFor("editor-context", nil))
	st := box.StyleRef()
	st.Absolute()
	st.Left(px(e.ctxX))
	st.Top(px(e.ctxY))
	st.W(px(width))
	st.FlexCol()
	st.SetGap(def(1))
	st.P(def(4))
	st.Rounded(abs(t.Radius))
	st.BgColor(t.PopoverBackground)
	st.SetBorderColor(t.Border)
	st.Border_1()
	st.ShadowMd()
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	for i, item := range e.ctxItems {
		if item.separator {
			sep := elements.NewDiv()
			sep.StyleRef().H(px(1))
			sep.StyleRef().My(px(3))
			sep.StyleRef().BgColor(t.Border)
			box.Child(sep)
			continue
		}
		row := elements.NewDiv()
		row.ID(idFor("editor-context-item", i))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.H(px(24))
		rst.Px(def(8))
		rst.Rounded(abs(t.RadiusSm))
		if item.enabled {
			rst.CursorPointer()
		}
		if i == e.ctxIndex && item.enabled {
			rst.BgColor(t.ListActiveBackground)
		} else if item.enabled {
			row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.ListHoverBackground) })
		}
		lbl := elements.NewText(item.label)
		if item.enabled {
			lbl.WithTextColor(t.PopoverForeground)
		} else {
			lbl.WithTextColor(t.MutedForeground)
		}
		row.Child(lbl)
		idx := i
		if item.enabled {
			row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				e.ctxIndex = idx
				e.activateContext(w)
			})
		}
		box.Child(row)
	}
	return box
}

func (e *Editor) buildActions(t *theme.Theme) *elements.Div {
	width := e.actionWidth()
	height := float32(len(e.actions))*25 + 8
	if height > 480 {
		height = 480
	}
	e.addMenuRect(e.actionX, e.actionY, width, height)
	box := elements.NewDiv()
	box.ID(idFor("editor-actions", nil))
	st := box.StyleRef()
	st.Absolute()
	st.Left(px(e.actionX))
	st.Top(px(e.actionY))
	st.W(px(width))
	st.FlexCol()
	st.SetGap(def(1))
	st.P(def(4))
	st.Rounded(abs(t.Radius))
	st.BgColor(t.PopoverBackground)
	st.SetBorderColor(t.Border)
	st.Border_1()
	st.ShadowMd()
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	for i, act := range e.actions {
		row := elements.NewDiv()
		row.ID(idFor("editor-action", i))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.H(px(24))
		rst.Px(def(8))
		rst.Rounded(abs(t.RadiusSm))
		rst.CursorPointer()
		if i == e.actionIndex {
			rst.BgColor(t.ListActiveBackground)
		} else {
			row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.ListHoverBackground) })
		}
		lbl := elements.NewText(act.Title)
		lbl.WithTextColor(t.PopoverForeground)
		row.Child(lbl)
		idx := i
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.applyAction(idx, w) })
		box.Child(row)
	}
	return box
}

func (e *Editor) buildCompletions(w *gpui.Window, t *theme.Theme, layout *editorLayout) *elements.Div {
	// Size the menu to the longest label/detail pair, clamped like the
	// original popover (minimum 120 px, maximum 320 px).
	maxLen := 0
	for _, item := range e.completions {
		n := len([]rune(item.Label)) + len([]rune(item.Detail))
		if item.Detail != "" {
			n += 3
		}
		if n > maxLen {
			maxLen = n
		}
	}
	x, top, width := e.completionGeometry(w, layout, maxLen)
	menuH := float32(len(e.completions))*28 + 8
	if menuH > 240 {
		menuH = 240
	}
	e.addMenuRect(x, top, width, menuH)

	query := e.compQuery

	box := elements.NewDiv()
	box.ID(idFor("editor-completions", nil))
	st := box.StyleRef()
	st.Absolute()
	st.Left(px(x))
	st.Top(px(top))
	st.W(px(width))
	st.FlexCol()
	st.SetGap(def(1))
	st.P(def(4))
	st.MaxH(px(240))
	st.OverflowYScroll()
	st.Rounded(abs(t.Radius))
	st.BgColor(t.PopoverBackground)
	st.SetBorderColor(t.Border)
	st.Border_1()
	st.ShadowMd()
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))

	for i, item := range e.completions {
		row := elements.NewDiv()
		row.ID(idFor("editor-completion", i))
		rst := row.StyleRef()
		rst.Flex()
		rst.ItemsCenter()
		rst.JustifyBetween()
		rst.H(px(26))
		rst.Px(def(8))
		rst.Mb(px(2))
		rst.Rounded(abs(t.RadiusSm))
		rst.CursorPointer()
		if item.Deprecated {
			rst.LineThrough()
		}
		if i == e.compIndex {
			rst.BgColor(t.ListActiveBackground)
		} else {
			row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.ListHoverBackground) })
		}

		labelBox := elements.NewDiv()
		labelBox.StyleRef().Flex()
		labelBox.StyleRef().W_Full()
		labelBox.StyleRef().ItemsCenter()
		labelBox.StyleRef().JustifyBetween()
		labelBox.StyleRef().SetGap(def(3))
		labelBox.Child(completionLabel(item.Label, query, t))
		if item.Detail != "" {
			detail := elements.NewText(item.Detail)
			f := font.New(e.fontFamily)
			f.Style = font.StyleItalic
			detail.WithRuns([]text.TextRun{{Len: len(item.Detail), Font: f, Color: t.MutedForeground}})
			labelBox.Child(detail)
		}
		row.Child(labelBox)
		idx := i
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			e.compIndex = idx
			e.acceptCompletion(w)
		})
		box.Child(row)
	}

	// Documentation card for the selected item, placed beside the menu when
	// there is room and below it otherwise.
	return box
}

// buildCompletionDoc renders the documentation popover for the selected
// completion, beside the menu when there is room and below it otherwise.
func (e *Editor) buildCompletionDoc(w *gpui.Window, t *theme.Theme, layout *editorLayout) *elements.Div {
	if e.compIndex < 0 || e.compIndex >= len(e.completions) {
		return elements.NewDiv()
	}
	doc := e.completions[e.compIndex].Documentation
	if doc == "" {
		return elements.NewDiv()
	}
	maxLen := 0
	for _, item := range e.completions {
		n := len([]rune(item.Label)) + len([]rune(item.Detail))
		if item.Detail != "" {
			n += 3
		}
		if n > maxLen {
			maxLen = n
		}
	}
	x, top, width := e.completionGeometry(w, layout, maxLen)
	docW := float32(320)
	docX := x + width + 4
	docTop := top
	menuH := float32(len(e.completions))*28 + 8
	if menuH > 240 {
		menuH = 240
	}
	if docX+docW > e.lastWidth-8 {
		docX = x
		docTop = top + menuH + 4
	}
	e.addMenuRect(docX, docTop, docW, 240)
	card := elements.NewDiv()
	card.ID(idFor("editor-completion-doc", nil))
	cst := card.StyleRef()
	cst.Absolute()
	cst.Left(px(docX))
	cst.Top(px(docTop))
	cst.W(px(docW))
	cst.MaxH(px(240))
	cst.OverflowYScroll()
	cst.WhitespaceNormal()
	cst.Px(def(8))
	cst.Py(def(6))
	cst.Rounded(abs(t.Radius))
	cst.BgColor(t.PopoverBackground)
	cst.SetBorderColor(t.Border)
	cst.Border_1()
	cst.ShadowMd()
	cst.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	card.Child(Markdown(w, doc))
	return card
}

// caretPopupAnchor returns the popup origin just below the caret, nudged
// left by the caret gap, matching the editor's caret-anchored overlays.
func (e *Editor) caretPopupAnchor(w *gpui.Window, layout *editorLayout) (x, below, rowTop float32) {
	x = layout.gutterW + e.padding + e.caretXInRow(w, layout) - e.scroller.Handle().Left().AsF32() - 4
	rowTop = editorPadY + float32(e.caretRow)*e.lineHeight - e.scroller.Handle().Top().AsF32()
	below = rowTop + e.lineHeight + 4
	return x, below, rowTop
}

// fitPopupOrigin moves a popup that does not fit below its anchor above it,
// when there is more room there.
func (e *Editor) fitPopupOrigin(below, rowTop, height float32) float32 {
	spaceBelow := e.lastHeight - below
	spaceAbove := rowTop - 4
	if height <= spaceBelow || spaceAbove <= spaceBelow {
		return below
	}
	y := spaceAbove - height
	if y < 0 {
		y = 0
	}
	return y
}

// completionGeometry resolves the menu origin and width for the current
// completion list.
func (e *Editor) completionGeometry(w *gpui.Window, layout *editorLayout, maxLen int) (x, top, width float32) {
	width = float32(maxLen)*7 + 28
	if width < 120 {
		width = 120
	}
	if width > 320 {
		width = 320
	}
	x, below, rowTop := e.caretPopupAnchor(w, layout)
	// The menu shrinks to the space left of the right edge instead of
	// sliding away from the caret.
	if maxW := e.lastWidth - 8 - x; e.lastWidth > 40 && width > maxW {
		width = maxW
	}
	if width < 120 {
		width = 120
	}
	menuH := float32(len(e.completions))*28 + 8
	if menuH > 240 {
		menuH = 240
	}
	top = e.fitPopupOrigin(below, rowTop, menuH)
	if top < 4 {
		top = 4
	}
	return x, top, width
}

// completionLabel paints the matched prefix of a completion label blue.
func completionLabel(label, query string, t *theme.Theme) gpui.Element {
	n := len(query)
	if n > len(label) {
		n = len(label)
	}
	for n > 0 && n < len(label) && !utf8.RuneStart(label[n]) {
		n--
	}
	if n <= 0 {
		txt := elements.NewText(label)
		txt.WithTextColor(t.PopoverForeground)
		return txt
	}
	wrap := elements.NewDiv()
	wrap.StyleRef().Flex()
	wrap.StyleRef().ItemsCenter()
	strong := elements.NewText(label[:n])
	strong.WithTextColor(t.Blue)
	wrap.Child(strong)
	if n < len(label) {
		rest := elements.NewText(label[n:])
		rest.WithTextColor(t.PopoverForeground)
		wrap.Child(rest)
	}
	return wrap
}

func (e *Editor) caretColDisplay(layout *editorLayout) int {
	row := e.rowForOffset(layout, e.caret)
	if row == nil {
		return 0
	}
	start := e.lineStartAt(e.caret)
	if e.caret == start && len(row.display) == 0 {
		return 0
	}
	return utf8.RuneCountInString(row.display[:clampInt(row.caret, 0, len(row.display))])
}

// computeLayout flattens logical lines into display rows, honoring folding
// and soft wrap.
func (e *Editor) computeLayout(t *theme.Theme, w *gpui.Window) *editorLayout {
	e.foldPill = nil
	e.ensureSyntaxCache()
	starts := lineStartsOf(e.value)
	lines := make([]string, len(starts))
	for i, start := range starts {
		end := lineEndOf(e.value, start)
		lines[i] = e.value[start:end]
	}
	folds := map[int]int{}
	if e.folding {
		folds = foldRanges(lines)
	}
	layout := &editorLayout{lineStarts: starts, lineCount: len(starts), folds: folds}
	layout.charW = e.charW
	layout.gutterW = e.gutterWidth(layout)

	budget := 0
	if e.softWrap {
		avail := e.lastWidth - layout.gutterW - e.padding*2 - 12
		if avail > 0 {
			budget = int(avail / e.charW)
		}
		if budget < 8 {
			budget = 8
		}
	}

	activeRow := 0
	maxCells := 0
	rowIndex := 0
	for i := 0; i < len(lines); i++ {
		segments := [][2]int{{0, len(lines[i])}}
		if budget > 0 {
			segments = wrapSegments(lines[i], budget, e.tabSize)
		}
		for _, seg := range segments {
			text := lines[i][seg[0]:seg[1]]
			disp, mapping := displayText(text, e.showWhitespaces, e.tabSize)
			row := editorRow{
				line:     i,
				key:      rowIndex,
				segStart: starts[i] + seg[0],
				segEnd:   starts[i] + seg[1],
				display:  disp,
				mapping:  mapping,
				caret:    -1,
			}
			if e.caret >= row.segStart && (e.caret < row.segEnd || (e.caret == row.segEnd && seg[1] == len(lines[i]))) {
				if e.handle.IsValid() && w.Focused() == e.handle {
					row.caret = e.mapIndex(row, e.caret)
				}
				activeRow = rowIndex
			}
			layout.rows = append(layout.rows, row)
			cells := displayCells(disp, e.tabSize)
			// Room for the fold pill after a collapsed block's opening line.
			if end, ok := folds[i]; ok && e.folded[i] && end > i+1 && seg[1] == len(lines[i]) {
				cells += 8
			}
			if cells > maxCells {
				maxCells = cells
			}
			rowIndex++
		}
		// A fold hides only the lines between its opening and closing line;
		// both ends stay visible so the gutter chevron can unfold it again.
		if end, ok := folds[i]; ok && e.folded[i] && end > i+1 {
			i = end - 1
		}
	}
	layout.activeRow = activeRow
	layout.totalRows = len(layout.rows) + e.scrollBeyondRows()
	if e.handle.IsValid() && w.Focused() == e.handle {
		for _, sel := range e.extraSel {
			if row := layout.rowForCaret(sel.caret); row != nil {
				row.extra = append(row.extra, e.mapIndex(*row, sel.caret))
			}
		}
	}
	// The scrollable body sits to the right of the gutter, so its content
	// width is body-relative: the widest row plus padding, and at least the
	// body viewport (editor width minus gutter). Including the gutter here
	// would manufacture a phantom horizontal overflow of gutterW pixels
	// even for documents that fit.
	contentW := e.padding*2 + float32(maxCells+4)*e.charW
	if bodyW := e.lastWidth - layout.gutterW; contentW < bodyW {
		contentW = bodyW
	}
	layout.contentW = contentW
	e.caretRow = activeRow
	return layout
}

func (e *Editor) activeLine() int {
	return len(strings.Split(e.value[:e.lineStartAt(e.caret)], "\n")) - 1
}

func (e *Editor) lineAt(line int) string {
	starts := lineStartsOf(e.value)
	if line < 0 || line >= len(starts) {
		return ""
	}
	start := starts[line]
	return e.value[start:lineEndOf(e.value, start)]
}

func (e *Editor) lineStartAt(offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset > len(e.value) {
		offset = len(e.value)
	}
	if i := strings.LastIndex(e.value[:offset], "\n"); i >= 0 {
		return i + 1
	}
	return 0
}

func (e *Editor) rowForOffset(layout *editorLayout, offset int) *editorRow {
	for i := range layout.rows {
		row := &layout.rows[i]
		if offset >= row.segStart && offset <= row.segEnd {
			return row
		}
	}
	return nil
}

// rowForCaret returns the visual row the caret at offset is drawn on. When the
// offset is a wrap boundary the later row wins.
func (l *editorLayout) rowForCaret(offset int) *editorRow {
	var fallback *editorRow
	for i := range l.rows {
		row := &l.rows[i]
		if offset >= row.segStart && offset < row.segEnd {
			return row
		}
		if offset == row.segEnd {
			fallback = row
		}
	}
	return fallback
}

// ---------------------------------------------------------------------------
// editing
// ---------------------------------------------------------------------------

// addCursor adds a caret one line above or below every existing cursor, at
// the same column. Cursors that cannot move or that would duplicate another
// cursor are skipped, and the newest cursor is scrolled into view. This backs
// Ctrl+Alt+Up/Down.
func (e *Editor) addCursor(dir int) {
	e.resetUndoRuns()
	sels := e.selections()
	offsets := make(map[int]bool, len(sels))
	for _, sel := range sels {
		offsets[sel.caret] = true
	}
	newest := -1
	for _, sel := range sels {
		target, col := e.verticalTargetAt(sel.caret, sel.preferredCol, dir)
		if target == sel.caret || offsets[target] {
			continue
		}
		// A cursor must stay on a real line: a target outside the document is
		// rejected rather than clamped onto the first or last line.
		if target < 0 || target > len(e.value) {
			continue
		}
		offsets[target] = true
		e.extraSel = append(e.extraSel, editorSelection{caret: target, anchor: target, preferredCol: col})
		newest = target
	}
	if newest >= 0 {
		e.scrollRowIntoView(e.displayRowForOffset(newest))
	}
}

// normalizeSelections sorts selections by caret, drops duplicates and keeps at
// least one entry.
func normalizeSelections(sels []editorSelection) []editorSelection {
	sort.SliceStable(sels, func(i, j int) bool { return sels[i].caret < sels[j].caret })
	out := sels[:0]
	last := -1
	for _, sel := range sels {
		if sel.caret == last {
			continue
		}
		out = append(out, sel)
		last = sel.caret
	}
	return out
}

// multiKey handles the editing keys while more than one cursor is active. It
// reports whether the key was consumed.
func (e *Editor) multiKey(ev platform.KeyDownEvent, w *gpui.Window) bool {
	k := ev.Keystroke
	shift := k.Modifiers.Shift
	ctrl := k.Modifiers.Control || k.Modifiers.Platform
	cmd := k.Modifiers.Platform
	wordMod := k.Modifiers.Control || k.Modifiers.Platform || (macOS && k.Modifiers.Alt)

	switch k.Key {
	case "escape":
		e.clearExtraCursors()
		w.Refresh()
		return true
	case "a":
		if ctrl {
			e.selectAll(w)
			return true
		}
	case "c":
		if ctrl {
			if texts := e.selectedTexts(); len(texts) > 0 {
				e.writeClipboard(strings.Join(texts, "\n"), w)
			}
			return true
		}
	case "x":
		if ctrl && !e.readOnly {
			if texts := e.selectedTexts(); len(texts) > 0 {
				e.writeClipboard(strings.Join(texts, "\n"), w)
				e.deleteAtSelections(false, false, false)
				e.afterChange(w)
			}
			return true
		}
	case "v":
		if ctrl && !e.readOnly {
			if text, ok := e.readClipboard(w); ok && text != "" {
				e.pasteClipboard(text)
				e.afterChange(w)
			}
			return true
		}
	case "left", "right", "up", "down", "home", "end", "pageup", "pagedown":
		sels := e.selections()
		for i := range sels {
			sel := &sels[i]
			switch k.Key {
			case "left":
				sel.caret = leftTargetAt(e.value, sel.caret, ctrl)
				sel.preferredCol = -1
			case "right":
				sel.caret = rightTargetAt(e.value, sel.caret, ctrl)
				sel.preferredCol = -1
			case "up":
				sel.caret, sel.preferredCol = e.verticalTargetAt(sel.caret, sel.preferredCol, -1)
			case "down":
				sel.caret, sel.preferredCol = e.verticalTargetAt(sel.caret, sel.preferredCol, 1)
			case "home":
				if ctrl {
					sel.caret = 0
				} else {
					sel.caret = e.lineStartAt(sel.caret)
				}
				sel.preferredCol = -1
			case "end":
				if ctrl {
					sel.caret = len(e.value)
				} else {
					sel.caret = lineEndOf(e.value, e.lineStartAt(sel.caret))
				}
				sel.preferredCol = -1
			case "pageup":
				sel.caret, sel.preferredCol = e.pageTargetAt(sel.caret, sel.preferredCol, -1)
			case "pagedown":
				sel.caret, sel.preferredCol = e.pageTargetAt(sel.caret, sel.preferredCol, 1)
			}
			if !shift {
				sel.anchor = sel.caret
			}
		}
		e.setSelections(normalizeSelections(sels))
		e.closeCompletions()
		e.closeActions()
		e.updateInline()
		e.scrollCaretIntoView()
		w.Refresh()
		return true
	case "backspace":
		if e.readOnly {
			return true
		}
		e.deleteAtSelections(true, cmd, wordMod)
		e.afterChange(w)
		e.triggerCompletionsAt(e.caret)
		return true
	case "delete":
		if e.readOnly {
			return true
		}
		e.deleteAtSelections(false, cmd, wordMod)
		e.afterChange(w)
		e.triggerCompletionsAt(e.caret)
		return true
	case "enter":
		if e.readOnly || ctrl {
			return true
		}
		e.insertAtSelections(true)
		e.afterChange(w)
		return true
	case "tab":
		if e.readOnly {
			return true
		}
		if shift {
			e.indentLines(true)
		} else {
			e.insertAtSelections(false)
		}
		e.afterChange(w)
		return true
	case "[", "]":
		if ctrl && !e.readOnly {
			e.indentLines(k.Key == "[")
			e.afterChange(w)
			return true
		}
	}

	ch := k.KeyChar
	if ch == "" && k.Key == "space" {
		ch = " "
	}
	if ch == "" && len(k.Key) == 1 {
		ch = k.Key
		if shift {
			ch = strings.ToUpper(ch)
		}
	}
	if ch != "" && !ctrl && !e.readOnly {
		e.insertAtSelections(false, ch)
		e.afterChange(w)
		return true
	}

	// Anything else acts on the primary caret only.
	e.clearExtraCursors()
	return false
}

// insertAtSelections replaces every selection with the given text. With
// newline set the text becomes an indented newline for each cursor.
func (e *Editor) insertAtSelections(newline bool, text ...string) {
	if newline || len(text) == 0 {
		e.insertTextsAtSelections(nil, newline)
		return
	}
	texts := make([]string, len(e.selections()))
	for i := range texts {
		texts[i] = text[0]
	}
	e.insertTextsAtSelections(texts, false)
}

// insertTextsAtSelections replaces each selection with its matching text. A
// newline edit ignores the texts and inserts an indented newline everywhere.
func (e *Editor) insertTextsAtSelections(texts []string, newline bool) {
	sels := normalizeSelections(e.selections())
	e.pushUndo()
	e.autoPairs = nil
	var b strings.Builder
	out := make([]editorSelection, 0, len(sels))
	pos := 0
	for i, sel := range sels {
		a, z := sel.caret, sel.anchor
		if a > z {
			a, z = z, a
		}
		a = clampInt(a, pos, len(e.value))
		z = clampInt(z, a, len(e.value))
		b.WriteString(e.value[pos:a])
		insert := ""
		if newline {
			insert = "\n" + e.indentForEnterAt(a)
		} else if i < len(texts) {
			insert = texts[i]
		}
		at := b.Len()
		b.WriteString(insert)
		out = append(out, editorSelection{caret: at + len(insert), anchor: at + len(insert), preferredCol: -1})
		pos = z
	}
	b.WriteString(e.value[pos:])
	e.value = b.String()
	e.setSelections(out)
	e.updateInline()
	e.scrollCaretIntoView()
}

// pasteClipboard inserts clipboard text the way the original editor does: when
// there are several cursors and the clipboard has exactly one line per
// selection, each line replaces its selection; otherwise the whole text is
// inserted at every cursor.
func (e *Editor) pasteClipboard(text string) {
	if text == "" || e.readOnly {
		return
	}
	sels := normalizeSelections(e.selections())
	if len(sels) > 1 {
		if lines := strings.Split(text, "\n"); len(lines) == len(sels) {
			e.insertTextsAtSelections(lines, false)
			return
		}
		e.insertAtSelections(false, text)
		return
	}
	a, z := e.selectionRange()
	e.replaceRange(a, z, text)
}

// deleteAtSelections applies backspace or delete at every selection.
func (e *Editor) deleteAtSelections(backspace, cmd, wordMod bool) {
	type delRange struct{ start, end int }
	sels := normalizeSelections(e.selections())
	ranges := make([]delRange, 0, len(sels))
	for _, sel := range sels {
		a, z := sel.caret, sel.anchor
		if a > z {
			a, z = z, a
		}
		if a == z {
			if backspace {
				if a == 0 {
					continue
				}
				from := prevRune(e.value, a)
				if cmd {
					from = e.lineStartAt(a)
				} else if wordMod {
					from = wordLeft(e.value, a)
				}
				a = from
			} else {
				if z >= len(e.value) {
					continue
				}
				to := nextRune(e.value, z)
				if cmd {
					to = lineEndOf(e.value, z)
				} else if wordMod {
					to = wordRight(e.value, z)
				}
				z = to
			}
		}
		ranges = append(ranges, delRange{a, z})
	}
	if len(ranges) == 0 {
		return
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	merged := ranges[:0]
	for _, r := range ranges {
		if len(merged) > 0 && r.start <= merged[len(merged)-1].end {
			if r.end > merged[len(merged)-1].end {
				merged[len(merged)-1].end = r.end
			}
			continue
		}
		merged = append(merged, r)
	}
	e.pushUndo()
	e.autoPairs = nil
	var b strings.Builder
	out := make([]editorSelection, 0, len(merged))
	pos := 0
	for _, r := range merged {
		r.start = clampInt(r.start, pos, len(e.value))
		r.end = clampInt(r.end, r.start, len(e.value))
		b.WriteString(e.value[pos:r.start])
		at := b.Len()
		out = append(out, editorSelection{caret: at, anchor: at, preferredCol: -1})
		pos = r.end
	}
	b.WriteString(e.value[pos:])
	e.value = b.String()
	e.setSelections(out)
	e.updateInline()
	e.scrollCaretIntoView()
}

// keyDown handles a key press on the editor surface.
func (e *Editor) keyDown(ev platform.KeyDownEvent, w *gpui.Window) {
	k := ev.Keystroke
	if k.IsModifierKey() {
		return
	}
	e.blinkOn = true
	e.blockActive = false
	prevTyping, prevBack, prevDelete := e.typingRun, e.backRun, e.deleteRun
	e.typingRun, e.backRun, e.deleteRun = false, false, false
	shift := k.Modifiers.Shift
	ctrl := k.Modifiers.Control || k.Modifiers.Platform
	cmd := k.Modifiers.Platform
	wordMod := k.Modifiers.Control || k.Modifiers.Platform || (macOS && k.Modifiers.Alt)

	if e.ctxOpen {
		switch k.Key {
		case "up":
			e.moveContext(-1)
			w.Refresh()
			return
		case "down":
			e.moveContext(1)
			w.Refresh()
			return
		case "enter":
			e.activateContext(w)
			return
		case "escape":
			e.closeContext()
			w.Refresh()
			return
		}
	}

	if e.actionOpen {
		switch k.Key {
		case "up":
			e.actionIndex--
			if e.actionIndex < 0 {
				e.actionIndex = len(e.actions) - 1
			}
			w.Refresh()
			return
		case "down":
			e.actionIndex++
			if e.actionIndex >= len(e.actions) {
				e.actionIndex = 0
			}
			w.Refresh()
			return
		case "enter":
			e.applyAction(e.actionIndex, w)
			return
		case "escape":
			e.closeActions()
			w.Refresh()
			return
		}
	}

	if e.compOpen {
		switch k.Key {
		case "up":
			e.compIndex--
			if e.compIndex < 0 {
				e.compIndex = len(e.completions) - 1
			}
			w.Refresh()
			return
		case "down":
			e.compIndex++
			if e.compIndex >= len(e.completions) {
				e.compIndex = 0
			}
			w.Refresh()
			return
		case "enter", "tab":
			e.acceptCompletion(w)
			return
		case "escape":
			e.closeCompletions()
			w.Refresh()
			return
		}
	}

	changed, moved := false, false
	old := e.caret
	selA, selB := e.selectionRange()

	if (k.Modifiers.Control || k.Modifiers.Platform) && k.Modifiers.Alt {
		switch k.Key {
		case "up":
			e.addCursor(-1)
			w.Refresh()
			return
		case "down":
			e.addCursor(1)
			w.Refresh()
			return
		}
	}

	if len(e.extraSel) > 0 && e.multiKey(ev, w) {
		return
	}

	switch k.Key {
	case "backspace":
		if e.readOnly {
			break
		}
		simpleBack := false
		if selA != selB {
			e.replaceRange(selA, selB, "")
			changed = true
		} else if e.caret > 0 {
			if start, end, ok := e.autoPairAtBackspace(); ok {
				e.replaceRange(start, end, "")
			} else {
				from := prevRune(e.value, e.caret)
				if cmd {
					from = e.lineStartAt(e.caret)
				} else if wordMod {
					from = wordLeft(e.value, e.caret)
				} else {
					simpleBack = true
					if prevBack {
						e.skipUndo = true
					}
				}
				e.replaceRange(from, e.caret, "")
			}
			changed = true
		}
		e.backRun = simpleBack
	case "delete":
		if e.readOnly {
			break
		}
		simpleDelete := false
		if selA != selB {
			e.replaceRange(selA, selB, "")
			changed = true
		} else if e.caret < len(e.value) {
			to := nextRune(e.value, e.caret)
			if cmd {
				to = lineEndOf(e.value, e.caret)
			} else if wordMod {
				to = wordRight(e.value, e.caret)
			} else {
				simpleDelete = true
				if prevDelete {
					e.skipUndo = true
				}
			}
			e.replaceRange(e.caret, to, "")
			changed = true
		}
		e.deleteRun = simpleDelete
	case "left":
		e.moveCaret(e.leftTarget(ctrl), shift)
		moved = true
	case "right":
		e.moveCaret(e.rightTarget(ctrl), shift)
		moved = true
	case "up":
		e.moveCaretKeepColumn(e.verticalTarget(-1), shift)
		moved = true
	case "down":
		e.moveCaretKeepColumn(e.verticalTarget(1), shift)
		moved = true
	case "home":
		if ctrl {
			e.moveCaret(0, shift)
		} else {
			e.moveCaret(e.lineStartAt(e.caret), shift)
		}
		moved = true
	case "end":
		if ctrl {
			e.moveCaret(len(e.value), shift)
		} else {
			e.moveCaret(lineEndOf(e.value, e.lineStartAt(e.caret)), shift)
		}
		moved = true
	case "pageup":
		e.moveCaretKeepColumn(e.pageTarget(-1), shift)
		moved = true
	case "pagedown":
		e.moveCaretKeepColumn(e.pageTarget(1), shift)
		moved = true
	case "enter":
		if e.readOnly || ctrl {
			break
		}
		indent := leadingWhitespace(e.value[e.lineStartAt(e.caret):e.caret])
		if selA == selB && e.caret > 0 && e.caret < len(e.value) &&
			matchingPair(e.value[e.caret-1], e.value[e.caret]) {
			// The caret sits between an auto-inserted pair: open a new
			// indented line and keep the closing character on its own line.
			inner := "\n" + indent + strings.Repeat(" ", e.tabSize)
			tail := "\n" + indent
			e.replaceRange(e.caret, e.caret, inner+tail)
			e.caret -= len(tail)
			e.anchor = e.caret
		} else {
			e.replaceRange(selA, selB, "\n"+e.indentForEnterAt(selA))
		}
		changed = true
	case "tab":
		if e.readOnly {
			break
		}
		if e.inline != "" && selA == selB {
			e.replaceRange(e.caret, e.caret, e.inline)
			e.inline = ""
			changed = true
		} else if selA != selB {
			e.indentLines(shift)
			changed = true
		} else if shift {
			e.unindentLine()
			changed = true
		} else {
			e.replaceRange(e.caret, e.caret, strings.Repeat(" ", e.tabSize))
			changed = true
		}
	case "escape":
		// Escape dismisses one surface per press, from the topmost down:
		// hover card, diagnostic card, definition underline, extra cursors,
		// ghost text, then the selection.
		switch {
		case e.hoverOK:
			e.clearHoverState()
		case e.diagOK:
			e.clearDiagState()
		case e.defHoverOK:
			e.clearDefHoverState()
		case len(e.extraSel) > 0:
			e.extraSel = nil
		case e.inline != "":
			e.inline = ""
		default:
			e.anchor = e.caret
			e.preferredCol = -1
		}
		w.Refresh()
		return
	default:
		if ctrl {
			switch strings.ToLower(k.Key) {
			case "a":
				if shift {
					// Ctrl+Shift+A selects to the line start only on macOS;
					// elsewhere the key is unbound.
					if macOS && !k.Modifiers.Platform {
						e.moveCaret(e.lineStartAt(e.caret), true)
						moved = true
					}
					break
				}
				e.anchor = 0
				e.caret = len(e.value)
				e.extraSel = nil
				e.preferredCol = -1
				w.Refresh()
				return
			case "e":
				if shift {
					if macOS && !k.Modifiers.Platform {
						e.moveCaret(lineEndOf(e.value, e.lineStartAt(e.caret)), true)
						moved = true
					}
					break
				}
				return
			case "c":
				if texts := e.selectedTexts(); len(texts) > 0 {
					e.writeClipboard(strings.Join(texts, "\n"), w)
				}
				return
			case "x":
				if !e.readOnly {
					if texts := e.selectedTexts(); len(texts) > 0 {
						e.writeClipboard(strings.Join(texts, "\n"), w)
						e.deleteAtSelections(false, false, false)
						changed = true
					}
				}
				if !changed {
					return
				}
			case "v":
				if e.readOnly {
					return
				}
				if text, ok := e.readClipboard(w); ok && text != "" {
					e.pasteClipboard(text)
					changed = true
				}
				if !changed {
					return
				}
			case "z":
				if shift {
					e.redoEdit()
				} else {
					e.undoEdit()
				}
				changed = true
			case "y":
				e.redoEdit()
				changed = true
			case ".":
				e.closeContext()
				e.openActionsAtCaret(w)
				return
			case "o":
				if e.onOpenFile != nil {
					e.closeContext()
					e.closeActions()
					e.closeCompletions()
					e.onOpenFile(w)
				}
				return
			case "f":
				if e.onSearch != nil {
					e.closeContext()
					e.onSearch(false, w)
				}
				return
			case "h":
				if e.onSearch != nil {
					e.closeContext()
					e.onSearch(true, w)
				}
				return
			case "]":
				if !e.readOnly {
					e.indentLines(false)
					changed = true
				}
			case "[":
				if !e.readOnly {
					e.indentLines(true)
					changed = true
				}
			case "space":
				_, start := wordPrefix(e.value, e.caret)
				e.triggerCompletionsAt(start)
				e.updateInline()
				w.Refresh()
				return
			case "home":
				e.moveCaret(0, shift)
				moved = true
			case "end":
				e.moveCaret(len(e.value), shift)
				moved = true
			}
			if changed {
				break
			}
			if moved {
				if e.caret != old {
					e.scrollCaretIntoView()
				}
				e.updateInline()
				w.Refresh()
				return
			}
			return
		}
		ch := k.KeyChar
		if ch == "" && k.Key == "space" {
			ch = " "
		}
		if ch == "" && len(k.Key) == 1 {
			ch = k.Key
			if shift {
				ch = strings.ToUpper(ch)
			}
		}
		if ch == "" {
			return
		}
		if e.readOnly {
			return
		}
		if selA == selB {
			if target, ok := e.skipOverTarget(ch); ok {
				e.caret = target
				e.anchor = target
				e.updateInline()
				e.scrollCaretIntoView()
				w.Refresh()
				return
			}
			if closer, ok := e.autoCloseTarget(ch); ok {
				start := e.caret
				e.replaceRange(start, start, ch+closer)
				e.caret = start + len(ch)
				e.anchor = e.caret
				e.autoPairs = append(e.autoPairs, autoPair{
					openStart:  start,
					openLen:    len(ch),
					closeStart: start + len(ch),
					closeLen:   len(closer),
				})
				changed = true
				break
			}
		}
		simpleType := selA == selB && !strings.ContainsAny(ch, "\r\n")
		if simpleType && prevTyping {
			e.skipUndo = true
		}
		e.replaceRange(selA, selB, ch)
		e.typingRun = simpleType
		changed = true
	}

	if changed {
		e.afterChange(w)
		if ch := lastInsertedChar(ev, shift); ch != "" {
			e.afterTyped(ch, w)
		} else {
			e.triggerCompletionsAt(e.caret)
		}
	} else if moved {
		e.closeCompletions()
		e.closeActions()
		e.updateInline()
		if e.caret != old {
			e.scrollCaretIntoView()
		}
		w.Refresh()
	} else if !shift {
		e.anchor = e.caret
	}
}

// clipboardWindow is the optional clipboard capability of a platform window.
type clipboardWindow interface {
	ReadClipboard() (platform.ClipboardItem, bool)
	WriteClipboard(platform.ClipboardItem)
}

// readClipboard returns the platform clipboard text when available.
func (e *Editor) readClipboard(w *gpui.Window) (string, bool) {
	if w == nil {
		return "", false
	}
	cw, ok := w.PlatformWindow().(clipboardWindow)
	if !ok {
		return "", false
	}
	item, ok := cw.ReadClipboard()
	if !ok || item.Text == "" {
		return "", false
	}
	return item.Text, true
}

// writeClipboard stores text on the platform clipboard when available.
func (e *Editor) writeClipboard(text string, w *gpui.Window) {
	if w == nil {
		return
	}
	cw, ok := w.PlatformWindow().(clipboardWindow)
	if !ok {
		return
	}
	cw.WriteClipboard(platform.ClipboardItem{Text: text})
}

// ---------------------------------------------------------------------------
// IME composition
// ---------------------------------------------------------------------------

// editorIME adapts the editor to the platform's IME contract. Ranges cross the
// boundary in UTF-16 code units, the unit every platform backend uses.
type editorIME struct {
	e *Editor
	w *gpui.Window
}

func (h *editorIME) SelectedTextRange(ignoreDisabledInput bool) (start, end int, reversed bool, ok bool) {
	e := h.e
	if ignoreDisabledInput && e.readOnly {
		return 0, 0, false, false
	}
	a, c := e.anchor, e.caret
	if a > c {
		a, c = c, a
	}
	return byteToUTF16(e.value, a), byteToUTF16(e.value, c), e.caret < e.anchor, true
}

func (h *editorIME) MarkedTextRange() (start, end int, ok bool) {
	e := h.e
	if e.markedStart < 0 || e.markedEnd <= e.markedStart {
		return 0, 0, false
	}
	return byteToUTF16(e.value, e.markedStart), byteToUTF16(e.value, e.markedEnd), true
}

func (h *editorIME) TextForRange(start, end int) (string, bool) {
	e := h.e
	a := utf16ToByte(e.value, start)
	b := utf16ToByte(e.value, end)
	if a > b {
		a, b = b, a
	}
	return e.value[a:b], true
}

func (h *editorIME) ReplaceTextInRange(start, end int, newText string) {
	e := h.e
	if e.readOnly {
		return
	}
	composing := e.imeBase != nil
	a, b := e.imeReplaceRange(start, end, newText)
	if !composing {
		e.pushUndo()
	}
	e.imeReplace(a, b, newText)
	e.imeCommit()
	e.afterChange(h.w)
}

func (h *editorIME) ReplaceAndMarkTextInRange(start, end int, newText string, newSelectedStart, newSelectedEnd int) {
	e := h.e
	if e.readOnly {
		return
	}
	if e.imeBase == nil {
		snap := editorSnapshot{value: e.value, caret: e.caret, anchor: e.anchor}
		e.imeBase = &snap
	}
	a, b := e.imeReplaceRange(start, end, newText)
	if newText == "" {
		// An empty preedit cancels the composition: the range loses its
		// contents (which are the previous preedit) and no undo entry is
		// kept.
		e.adjustAutoPairs(a, b, 0)
		e.value = e.value[:a] + e.value[b:]
		e.caret = a
		e.anchor = a
		e.clearMarked()
		e.imeBase = nil
		e.preferredCol = -1
		e.closeCompletions()
		e.closeActions()
		e.updateInline()
		e.scrollCaretIntoView()
		if h.w != nil {
			h.w.Refresh()
		}
		return
	}
	e.adjustAutoPairs(a, b, len(newText))
	e.value = e.value[:a] + newText + e.value[b:]
	e.markedStart = a
	e.markedEnd = a + len(newText)
	// The platform's selected clause is expressed in UTF-16 units of the
	// new preedit; convert it to bytes and shift it into the document.
	sa := utf16ToByte(newText, newSelectedStart)
	sb := utf16ToByte(newText, newSelectedEnd)
	if sa > sb {
		sa, sb = sb, sa
	}
	e.markSelA = a + sa
	e.markSelB = a + sb
	e.anchor = e.markSelA
	e.caret = e.markSelB
	e.preferredCol = -1
	e.closeCompletions()
	e.closeActions()
	e.clearHoverState()
	e.clearDefHoverState()
	e.RecomposeSearch()
	e.scrollCaretIntoView()
	if h.w != nil {
		h.w.Refresh()
	}
}

func (h *editorIME) UnmarkText() {
	e := h.e
	if e.markedStart < 0 {
		return
	}
	e.clearMarked()
	e.imeCommit()
	e.afterChange(h.w)
}

func (h *editorIME) BoundsForRange(start, end int) (geometry.Bounds[geometry.Pixels], bool) {
	e := h.e
	if h.w == nil {
		return geometry.Bounds[geometry.Pixels]{}, false
	}
	a := utf16ToByte(e.value, start)
	b := utf16ToByte(e.value, end)
	if a > b {
		a, b = b, a
	}
	layout := e.computeLayout(themed(h.w), h.w)
	row, idx := e.rowAtOffset(layout, a)
	if row == nil {
		return geometry.Bounds[geometry.Pixels]{}, false
	}
	x1 := float32(e.mapIndex(*row, clampInt(a, row.segStart, row.segEnd))) * e.charW
	x2 := float32(e.mapIndex(*row, clampInt(b, row.segStart, row.segEnd))) * e.charW
	if lay := e.shapedRow(h.w, *row); lay != nil {
		x1 = lay.XForIndex(e.mapIndex(*row, clampInt(a, row.segStart, row.segEnd))).AsF32()
		x2 = lay.XForIndex(e.mapIndex(*row, clampInt(b, row.segStart, row.segEnd))).AsF32()
	}
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	top := e.scroller.Handle().Top().AsF32()
	left := e.scroller.Handle().Left().AsF32()
	originX := e.frameOrigin.X.AsF32() + layout.gutterW + e.padding + x1 - left
	originY := e.frameOrigin.Y.AsF32() + editorPadY + float32(idx)*e.lineHeight - top
	return geometry.BoundsPixels(originX, originY, x2-x1, e.lineHeight), true
}

func (h *editorIME) AcceptsTextInput() bool {
	e := h.e
	if !e.handle.IsValid() || e.readOnly {
		return false
	}
	return h.w == nil || h.w.Focused() == e.handle
}

func (h *editorIME) TextLength() int { return byteToUTF16(h.e.value, len(h.e.value)) }

// imeReplaceRange resolves the range an IME call replaces: the explicit
// platform range when given (negative means none), else the active preedit,
// else the caret selection.
func (e *Editor) imeReplaceRange(start, end int, _ string) (int, int) {
	if start >= 0 && end >= 0 && start <= end {
		a := utf16ToByte(e.value, start)
		b := utf16ToByte(e.value, end)
		if a > b {
			a, b = b, a
		}
		return a, b
	}
	if e.markedStart >= 0 {
		return e.markedStart, e.markedEnd
	}
	a, b := e.selectionRange()
	return a, b
}

// imeReplace replaces [a,b) with text without pushing a separate undo step;
// the composition snapshot recorded by imeBase covers the whole session.
func (e *Editor) imeReplace(a, b int, text string) {
	e.adjustAutoPairs(a, b, len(text))
	e.value = e.value[:a] + text + e.value[b:]
	e.caret = a + len(text)
	e.anchor = e.caret
	e.preferredCol = -1
	e.clearMarked()
}

// clearMarked drops the preedit marker without touching the text.
func (e *Editor) clearMarked() {
	e.markedStart = -1
	e.markedEnd = -1
	e.markSelA = 0
	e.markSelB = 0
}

// imeCommit ends a composition, recording the document as it was before the
// first preedit as one undo step (unless it is unchanged).
func (e *Editor) imeCommit() {
	if e.imeBase == nil {
		return
	}
	base := e.imeBase
	e.imeBase = nil
	if base.value == e.value && base.caret == e.caret && base.anchor == e.anchor {
		return
	}
	e.undo = append(e.undo, *base)
	if len(e.undo) > 200 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.resetUndoRuns()
}

// rowAtOffset returns the display row containing a byte offset and its index
// in the visible layout.
func (e *Editor) rowAtOffset(layout *editorLayout, offset int) (*editorRow, int) {
	for i := range layout.rows {
		row := &layout.rows[i]
		if offset >= row.segStart && offset <= row.segEnd {
			return row, i
		}
	}
	return nil, 0
}

// byteToUTF16 converts a byte offset in s to UTF-16 code units.
func byteToUTF16(s string, offset int) int {
	if offset <= 0 {
		return 0
	}
	if offset > len(s) {
		offset = len(s)
	}
	for offset > 0 && offset < len(s) && !utf8.RuneStart(s[offset]) {
		offset--
	}
	n := 0
	for _, r := range s[:offset] {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// utf16ToByte converts a UTF-16 code-unit offset in s to a byte offset,
// clamping inside surrogate pairs to the start of the rune.
func utf16ToByte(s string, offset int) int {
	if offset <= 0 {
		return 0
	}
	n := 0
	for i, r := range s {
		if n >= offset {
			return i
		}
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		if n+units > offset {
			return i
		}
		n += units
	}
	return len(s)
}

// replaceRange replaces [start,end) and moves the caret to the end.
func (e *Editor) replaceRange(start, end int, s string) {
	if start > end {
		start, end = end, start
	}
	e.pushUndo()
	e.adjustAutoPairs(start, end, len(s))
	e.value = e.value[:start] + s + e.value[end:]
	e.caret = start + len(s)
	e.anchor = e.caret
	e.preferredCol = -1
}

// adjustAutoPairs keeps recorded bracket pairs valid across an edit that
// replaces [start,end) with newLen bytes, dropping pairs the edit touched.
func (e *Editor) adjustAutoPairs(start, end, newLen int) {
	if len(e.autoPairs) == 0 {
		return
	}
	delta := newLen - (end - start)
	out := e.autoPairs[:0]
	for _, p := range e.autoPairs {
		openEnd := p.openStart + p.openLen
		closeEnd := p.closeStart + p.closeLen
		switch {
		case end <= p.openStart:
			p.openStart += delta
			p.closeStart += delta
		case start >= closeEnd:
			// Entirely before the edit.
		case start >= openEnd && end <= p.closeStart:
			p.closeStart += delta
		default:
			// The edit overlaps a delimiter: forget the pair.
			continue
		}
		out = append(out, p)
	}
	e.autoPairs = out
}

// autoPairAtBackspace reports the range of an automatically inserted pair when
// the caret sits between its halves.
func (e *Editor) autoPairAtBackspace() (int, int, bool) {
	for i := len(e.autoPairs) - 1; i >= 0; i-- {
		p := e.autoPairs[i]
		if p.openStart+p.openLen == e.caret && p.closeStart == e.caret {
			return p.openStart, p.closeStart + p.closeLen, true
		}
	}
	return 0, 0, false
}

// skipOverTarget reports the caret position after moving over an existing
// closer, or false when the typed character is not a closer.
func (e *Editor) skipOverTarget(ch string) (int, bool) {
	if ch == "" || e.caret > len(e.value) || !strings.HasPrefix(e.value[e.caret:], ch) {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(ch)
	if !strings.ContainsRune(")]}\"'", r) {
		return 0, false
	}
	if e.isEscapedAt(e.caret) {
		return 0, false
	}
	return e.caret + len(ch), true
}

// autoCloseTarget returns the closer to insert after the typed opener.
func (e *Editor) autoCloseTarget(ch string) (string, bool) {
	closer, ok := autoCloseCloser(ch)
	if !ok {
		return "", false
	}
	if e.caret < len(e.value) {
		r, _ := utf8.DecodeRuneInString(e.value[e.caret:])
		if !unicode.IsSpace(r) && !strings.ContainsRune(";:.,=}])>", r) {
			return "", false
		}
	}
	if ch == "\"" || ch == "'" {
		if e.isEscapedAt(e.caret) {
			return "", false
		}
		if e.caret > 0 {
			prev, _ := utf8.DecodeLastRuneInString(e.value[:e.caret])
			if unicode.IsLetter(prev) || unicode.IsDigit(prev) || prev == '_' {
				return "", false
			}
		}
	}
	return closer, true
}

// autoCloseCloser maps an opener to its closing character.
func autoCloseCloser(ch string) (string, bool) {
	switch ch {
	case "(":
		return ")", true
	case "[":
		return "]", true
	case "{":
		return "}", true
	case "\"", "'":
		return ch, true
	}
	return "", false
}

// isEscapedAt reports whether the character at offset is escaped by an odd
// number of preceding backslashes.
func (e *Editor) isEscapedAt(offset int) bool {
	n := 0
	for i := offset - 1; i >= 0 && e.value[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

// matchingPair reports whether open and close form a bracket pair that Enter
// splits onto two lines.
func matchingPair(open, close byte) bool {
	switch open {
	case '(':
		return close == ')'
	case '[':
		return close == ']'
	case '{':
		return close == '}'
	}
	return false
}

func (e *Editor) afterChange(w *gpui.Window) {
	if e.onChange != nil {
		e.onChange(e.value, w)
	}
	e.preferredCol = -1
	e.clearHoverState()
	e.clearDefHoverState()
	e.updateInline()
	e.RecomposeSearch()
	e.scrollCaretIntoView()
	if w != nil {
		w.Refresh()
	}
}

// updateInline recomputes the ghost-text suggestion for the caret line.
func (e *Editor) updateInline() {
	if e.inlineFn == nil {
		e.inline = ""
		return
	}
	start := e.lineStartAt(e.caret)
	e.inline = e.inlineFn(e.value[start:e.caret], e.language)
}

// triggerCompletionsAt opens the completion menu for the query that starts at
// the current edit. The menu's start offset latches across successive edits
// while the text between it and the edit still reads as a prefix of the last
// query, so typing refines one word instead of restarting at each character.
func (e *Editor) triggerCompletionsAt(start int) {
	if e.provider == nil {
		e.closeCompletions()
		return
	}
	if start < 0 {
		start = 0
	}
	if start > e.caret || e.caret > len(e.value) {
		return
	}
	startOffset := start
	if e.compStart >= 0 && e.compStart <= start && start <= e.compStart+len(e.compQuery) &&
		strings.HasPrefix(e.compQuery, e.value[e.compStart:start]) {
		startOffset = e.compStart
	}
	if e.caret < startOffset {
		return
	}
	query := strings.TrimSpace(e.value[startOffset:e.caret])
	e.compStart = startOffset
	e.compQuery = query
	if query == "" {
		e.completions = nil
		e.compOpen = false
		e.compIndex = 0
		return
	}
	items := e.provider(query, e.language)
	if len(items) == 0 {
		e.completions = nil
		e.compOpen = false
		e.compIndex = 0
		return
	}
	if len(items) > 10 {
		items = items[:10]
	}
	e.completions = items
	e.compIndex = 0
	e.compOpen = true
}

func (e *Editor) afterTyped(ch string, w *gpui.Window) {
	e.triggerCompletionsAt(e.caret - len(ch))
	if w != nil {
		w.Refresh()
	}
}

func (e *Editor) acceptCompletion(w *gpui.Window) {
	if !e.compOpen || e.compIndex < 0 || e.compIndex >= len(e.completions) {
		return
	}
	item := e.completions[e.compIndex]
	ins := item.Insert
	if ins == "" {
		ins = item.Label
	}
	e.pushUndo()
	if item.InsertAtCaret {
		e.value = e.value[:e.caret] + ins + e.value[e.caret:]
		e.caret += len(ins)
	} else {
		e.value = e.value[:e.compStart] + ins + e.value[e.caret:]
		e.caret = e.compStart + len(ins)
	}
	e.anchor = e.caret
	e.closeCompletions()
	e.afterChange(w)
}

func (e *Editor) closeCompletions() {
	e.compOpen = false
	e.completions = nil
	e.compIndex = 0
	e.compStart = 0
	e.compQuery = ""
}

func (e *Editor) selectionRange() (int, int) {
	a, b := e.caret, e.anchor
	if a > b {
		return b, a
	}
	return a, b
}

// selectedTexts returns the text of every non-empty selection, ordered by
// start offset. Copy and cut join these with a newline, so a multi-cursor or
// block selection copies one line per selection.
func (e *Editor) selectedTexts() []string {
	type span struct{ start, end int }
	spans := make([]span, 0, 1+len(e.extraSel))
	for _, sel := range e.selections() {
		a, b := sel.caret, sel.anchor
		if a > b {
			a, b = b, a
		}
		if a != b {
			spans = append(spans, span{a, b})
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	out := make([]string, 0, len(spans))
	for _, s := range spans {
		out = append(out, e.value[s.start:s.end])
	}
	return out
}

// hasSelection reports whether any selection is non-empty.
func (e *Editor) hasSelection() bool {
	if a, b := e.selectionRange(); a != b {
		return true
	}
	for _, sel := range e.extraSel {
		if sel.caret != sel.anchor {
			return true
		}
	}
	return false
}

func (e *Editor) moveCaret(to int, extend bool) {
	e.preferredCol = -1
	e.moveCaretKeepColumn(to, extend)
}

// moveCaretKeepColumn moves the caret without forgetting the preferred
// column, so consecutive vertical moves stay in the same screen column even
// across short lines.
func (e *Editor) moveCaretKeepColumn(to int, extend bool) {
	if to < 0 {
		to = 0
	}
	if to > len(e.value) {
		to = len(e.value)
	}
	if extend {
		e.caret = to
	} else {
		e.caret = to
		e.anchor = to
	}
	e.clearHoverState()
	e.clearDefHoverState()
}

func (e *Editor) leftTarget(ctrl bool) int {
	return leftTargetAt(e.value, e.caret, ctrl)
}

func (e *Editor) rightTarget(ctrl bool) int {
	return rightTargetAt(e.value, e.caret, ctrl)
}

// leftTargetAt returns the offset one position left, or one word left when
// ctrl is set.
func leftTargetAt(value string, caret int, ctrl bool) int {
	if caret <= 0 {
		return 0
	}
	if ctrl {
		return wordLeft(value, caret)
	}
	return prevRune(value, caret)
}

// rightTargetAt returns the offset one position right, or one word right when
// ctrl is set.
func rightTargetAt(value string, caret int, ctrl bool) int {
	if caret >= len(value) {
		return len(value)
	}
	if ctrl {
		return wordRight(value, caret)
	}
	return nextRune(value, caret)
}

// verticalTargetAt moves offset by dir logical lines, keeping the preferred
// column when one is given. It returns the new offset and the preferred column
// it settled on. Folded lines are skipped: only the opening and closing line of
// a fold are navigable.
func (e *Editor) verticalTargetAt(offset, preferred, dir int) (int, int) {
	start := e.lineStartAt(offset)
	line := len(strings.Split(e.value[:start], "\n")) - 1
	goal := preferred
	if goal < 0 {
		goal = utf8.RuneCountInString(e.value[start:offset])
	}
	col := goal
	starts := lineStartsOf(e.value)
	target := e.visibleLineSteps(starts, line, dir)
	ts := starts[target]
	te := lineEndOf(e.value, ts)
	r := []rune(e.value[ts:te])
	if col > len(r) {
		col = len(r)
	}
	return ts + len(string(r[:col])), goal
}

// visibleLineSteps moves a buffer line by steps visible lines, skipping the
// interior lines of folded ranges. Movement clamps at the document edges.
func (e *Editor) visibleLineSteps(starts []int, line, steps int) int {
	if steps == 0 || len(starts) == 0 {
		return line
	}
	hidden := e.foldHiddenLines()
	dir := 1
	if steps < 0 {
		dir = -1
		steps = -steps
	}
	for steps > 0 {
		next := line + dir
		for next >= 0 && next < len(starts) && hidden[next] {
			next += dir
		}
		if next < 0 || next >= len(starts) {
			break
		}
		line = next
		steps--
	}
	if line < 0 {
		return 0
	}
	if line >= len(starts) {
		return len(starts) - 1
	}
	return line
}

// foldHiddenLines returns the buffer lines hidden by active folds. The opening
// and closing line of a fold stay visible, matching the original editor.
func (e *Editor) foldHiddenLines() map[int]bool {
	if !e.folding || len(e.folded) == 0 {
		return nil
	}
	folds := e.detectedFolds()
	hidden := map[int]bool{}
	for start, end := range folds {
		if !e.folded[start] {
			continue
		}
		for i := start + 1; i < end; i++ {
			hidden[i] = true
		}
	}
	return hidden
}

// detectedFolds finds the foldable brace ranges of the current text.
func (e *Editor) detectedFolds() map[int]int {
	if !e.folding {
		return nil
	}
	starts := lineStartsOf(e.value)
	lines := make([]string, len(starts))
	for i := range starts {
		lines[i] = lineAtSlice(e.value, starts, i)
	}
	return foldRanges(lines)
}

func (e *Editor) verticalTarget(dir int) int {
	offset, col := e.verticalTargetAt(e.caret, e.preferredCol, dir)
	e.preferredCol = col
	return offset
}

// pageTargetAt moves offset by dir pages, keeping the preferred column.
func (e *Editor) pageTargetAt(offset, preferred, dir int) (int, int) {
	start := e.lineStartAt(offset)
	line := len(strings.Split(e.value[:start], "\n")) - 1
	goal := preferred
	if goal < 0 {
		goal = utf8.RuneCountInString(e.value[start:offset])
	}
	col := goal
	step := int(e.lastHeight / e.lineHeight)
	if step < 1 {
		step = 1
	}
	starts := lineStartsOf(e.value)
	target := e.visibleLineSteps(starts, line, dir*step)
	ts := starts[target]
	te := lineEndOf(e.value, ts)
	r := []rune(e.value[ts:te])
	if col > len(r) {
		col = len(r)
	}
	return ts + len(string(r[:col])), goal
}

func (e *Editor) pageTarget(dir int) int {
	offset, col := e.pageTargetAt(e.caret, e.preferredCol, dir)
	e.preferredCol = col
	return offset
}

func (e *Editor) unindentLine() {
	start := e.lineStartAt(e.caret)
	n := 0
	for n < e.tabSize && start+n < len(e.value) && e.value[start+n] == ' ' {
		n++
	}
	if n == e.tabSize {
		e.replaceRange(start, start+n, "")
	}
}

func (e *Editor) pushUndo() {
	if e.skipUndo {
		e.skipUndo = false
		return
	}
	e.undo = append(e.undo, editorSnapshot{value: e.value, caret: e.caret, anchor: e.anchor})
	if len(e.undo) > 200 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
}

// resetUndoRuns ends the current coalesced typing, backspace or delete run.
func (e *Editor) resetUndoRuns() {
	e.typingRun = false
	e.backRun = false
	e.deleteRun = false
	e.skipUndo = false
}

func (e *Editor) undoEdit() {
	if len(e.undo) == 0 {
		return
	}
	e.resetUndoRuns()
	last := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.redo = append(e.redo, editorSnapshot{value: e.value, caret: e.caret, anchor: e.anchor})
	e.value = last.value
	e.caret = last.caret
	e.anchor = last.anchor
	e.preferredCol = -1
	e.folded = map[int]bool{}
	e.autoPairs = nil
	e.scrollCaretIntoView()
}

func (e *Editor) redoEdit() {
	if len(e.redo) == 0 {
		return
	}
	e.resetUndoRuns()
	last := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.undo = append(e.undo, editorSnapshot{value: e.value, caret: e.caret, anchor: e.anchor})
	e.value = last.value
	e.caret = last.caret
	e.anchor = last.anchor
	e.preferredCol = -1
	e.folded = map[int]bool{}
	e.autoPairs = nil
	e.scrollCaretIntoView()
}

// clearHoverState hides the hover documentation card.
func (e *Editor) clearHoverState() {
	e.hover = ""
	e.hoverOK = false
	e.hoverStart = 0
	e.hoverEnd = 0
}

// clearDiagState hides the diagnostic message card.
func (e *Editor) clearDiagState() {
	e.diagOK = false
	e.diagMessage = ""
	e.diagStart = 0
	e.diagEnd = 0
}

// clearDefHoverState removes the definition underline.
func (e *Editor) clearDefHoverState() {
	e.defHoverOK = false
	e.defHoverStart = 0
	e.defHoverEnd = 0
}

// diagnosticColor maps a severity to the color used by its squiggle and card.
func diagnosticColor(t *theme.Theme, sev DiagnosticSeverity) gc.Hsla {
	switch sev {
	case DiagnosticError:
		return t.Red
	case DiagnosticInfo:
		return t.Blue
	case DiagnosticHint:
		return t.Magenta
	}
	return t.Yellow
}

// diagnosticAt returns the first diagnostic covering the byte offset.
func (e *Editor) diagnosticAt(off int) (Diagnostic, bool) {
	for _, d := range e.diagnostic {
		if d.Start <= off && off < d.End {
			return d, true
		}
	}
	return Diagnostic{}, false
}

// setDiagPopup opens the message card for the diagnostic under the pointer.
// It reports whether the visible card changed.
func (e *Editor) setDiagPopup(row editorRow, d Diagnostic, b geometry.Bounds[geometry.Pixels], w *gpui.Window) bool {
	from := clampInt(d.Start, row.segStart, row.segEnd)
	to := clampInt(d.End, row.segStart, row.segEnd)
	df := e.mapIndex(row, from)
	dt := e.mapIndex(row, to)
	if dt <= df {
		return false
	}
	x0, x1 := float32(df)*e.charW, float32(dt)*e.charW
	if lay := e.shapedRow(w, row); lay != nil {
		x0 = lay.XForIndex(df).AsF32()
		x1 = lay.XForIndex(dt).AsF32()
	}
	if x1-x0 < e.charW {
		x1 = x0 + e.charW
	}
	rect := geometry.Bounds[geometry.Pixels]{
		Origin: geometry.PointPixels(b.Origin.X.AsF32()+e.padding+x0, b.Origin.Y.AsF32()),
		Size:   geometry.SizePixels(x1-x0, e.lineHeight),
	}
	changed := !e.diagOK || e.diagStart != d.Start || e.diagEnd != d.End ||
		e.diagMessage != d.Message || e.diagSeverity != d.Severity || e.diagLine != row.line
	e.diagStart = d.Start
	e.diagEnd = d.End
	e.diagMessage = d.Message
	e.diagSeverity = d.Severity
	e.diagLine = row.line
	e.diagRect = rect
	e.diagOK = true
	return changed
}

func (e *Editor) updateHover(row editorRow, ev platform.MouseMoveEvent, b geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	hadHover := e.hoverOK
	hadDiag := e.diagOK
	hadDef := e.defHoverOK

	// The word and definition hovers are mutually exclusive and both step
	// aside for the block-selection modifier.
	if ev.Modifiers.Alt {
		e.clearHoverState()
		e.clearDiagState()
		e.clearDefHoverState()
		if (hadHover || hadDiag || hadDef) && w != nil {
			w.Refresh()
		}
		return
	}
	if (ev.Modifiers.Control || ev.Modifiers.Platform) && !ev.Modifiers.Alt {
		e.clearHoverState()
		e.clearDiagState()
		word, start, end := e.wordSpanAt(row, ev.Position, b, w)
		if word != "" && e.defFn != nil {
			if _, ok := e.defFn(word, e.language); ok {
				changed := !e.defHoverOK || e.defHoverStart != start || e.defHoverEnd != end
				e.defHoverOK = true
				e.defHoverStart = start
				e.defHoverEnd = end
				e.defHoverLine = row.line
				if (changed || hadHover || hadDiag) && w != nil {
					w.Refresh()
				}
				return
			}
		}
		e.clearDefHoverState()
		if (hadHover || hadDiag || hadDef) && w != nil {
			w.Refresh()
		}
		return
	}
	e.clearDefHoverState()

	pos := ev.Position
	x := pos.X.AsF32() - b.Origin.X.AsF32() - e.padding
	disp := e.displayByteForX(w, row, x)
	off := e.offsetAtDisplayByte(row, disp)
	if d, ok := e.diagnosticAt(off); ok {
		changed := e.setDiagPopup(row, d, b, w)
		e.clearHoverState()
		if (changed || hadHover || hadDef) && w != nil {
			w.Refresh()
		}
		return
	}
	e.clearDiagState()
	col := utf8.RuneCountInString(row.display[:clampInt(disp, 0, len(row.display))])
	r := []rune(row.display)
	if col > len(r) {
		col = len(r)
	}
	start := col - 1
	if start < 0 {
		start = 0
	}
	left, right := start, col
	for left > 0 && isWordRune(r[left-1]) {
		left--
	}
	for right < len(r) && isWordRune(r[right]) {
		right++
	}
	if left >= right {
		e.clearHoverState()
		if (hadDiag || hadDef) && w != nil {
			w.Refresh()
		}
		return
	}
	word := string(r[left:right])
	if doc, ok := e.lookupDoc(word); ok {
		dispStart := 0
		for i := 0; i < left; i++ {
			dispStart += utf8.RuneLen(r[i])
		}
		dispEnd := dispStart
		for i := left; i < right; i++ {
			dispEnd += utf8.RuneLen(r[i])
		}
		e.hoverStart = e.offsetAtDisplayByte(row, dispStart)
		e.hoverEnd = e.offsetAtDisplayByte(row, dispEnd)
		x0, x1 := float32(0), float32(0)
		if lay := e.shapedRow(w, row); lay != nil {
			x0 = lay.XForIndex(dispStart).AsF32()
			x1 = lay.XForIndex(dispEnd).AsF32()
		} else {
			x0 = float32(left) * e.charW
			x1 = float32(right) * e.charW
		}
		if x1-x0 < e.charW {
			x1 = x0 + e.charW
		}
		e.hoverRect = geometry.Bounds[geometry.Pixels]{
			Origin: geometry.PointPixels(b.Origin.X.AsF32()+e.padding+x0, b.Origin.Y.AsF32()),
			Size:   geometry.SizePixels(x1-x0, e.lineHeight),
		}
		changed := e.hover != doc || e.hoverLine != row.line || !e.hoverOK
		e.hover = doc
		e.hoverOK = true
		e.hoverLine = row.line
		if (changed || hadDiag || hadDef) && w != nil {
			w.Refresh()
		}
	} else {
		e.clearHoverState()
		if (hadDiag || hadDef) && w != nil {
			w.Refresh()
		}
	}
}

func (e *Editor) lookupDoc(word string) (string, bool) {
	if e.provider == nil || word == "" {
		return "", false
	}
	items := e.provider(word, e.language)
	for _, item := range items {
		if item.Label == word && item.Documentation != "" {
			return item.Documentation, true
		}
	}
	return "", false
}

func (e *Editor) definitionClick(row editorRow, ev platform.MouseDownEvent, cell *elements.Div, w *gpui.Window) {
	word := e.wordAt(row, ev.Position, cell, w)
	if word == "" || e.defFn == nil {
		return
	}
	target, ok := e.defFn(word, e.language)
	if !ok {
		return
	}
	if target.Offset >= 0 && target.Offset <= len(e.value) {
		e.caret = target.Offset
		e.anchor = target.Offset
		e.preferredCol = -1
		e.updateInline()
		e.scrollCaretIntoView()
	}
	if target.URL != "" && e.onOpenURL != nil {
		e.onOpenURL(target.URL, w)
	}
	if w != nil {
		w.Refresh()
	}
}

// wordAt resolves the word under a pointer position on a rendered row.
func (e *Editor) wordAt(row editorRow, pos geometry.Point[geometry.Pixels], cell *elements.Div, w *gpui.Window) string {
	b := w.ElementBounds(cell)
	word, _, _ := e.wordSpanAt(row, pos, b, w)
	return word
}

// wordSpanAt resolves the word under a pointer position together with the
// document offsets of its first and last byte. The Ctrl-hover underline uses
// the span as the symbol range.
func (e *Editor) wordSpanAt(row editorRow, pos geometry.Point[geometry.Pixels], b geometry.Bounds[geometry.Pixels], w *gpui.Window) (string, int, int) {
	x := pos.X.AsF32() - b.Origin.X.AsF32() - e.padding
	if x < 0 {
		return "", 0, 0
	}
	disp := e.displayByteForX(w, row, x)
	col := utf8.RuneCountInString(row.display[:clampInt(disp, 0, len(row.display))])
	r := []rune(row.display)
	if col > len(r) {
		col = len(r)
	}
	left, right := col, col
	for left > 0 && isWordRune(r[left-1]) {
		left--
	}
	for right < len(r) && isWordRune(r[right]) {
		right++
	}
	if left >= right {
		return "", 0, 0
	}
	dispStart := 0
	for i := 0; i < left; i++ {
		dispStart += utf8.RuneLen(r[i])
	}
	dispEnd := dispStart
	for i := left; i < right; i++ {
		dispEnd += utf8.RuneLen(r[i])
	}
	return string(r[left:right]), e.offsetAtDisplayByte(row, dispStart), e.offsetAtDisplayByte(row, dispEnd)
}

// ---------------------------------------------------------------------------
// scrolling and helpers
// ---------------------------------------------------------------------------

func (e *Editor) scrollCaretIntoView() {
	e.scrollRowIntoView(e.caretDisplayRow())

	if !e.softWrap {
		left := e.scroller.Handle().Left().AsF32()
		viewW := e.lastWidth - e.gutterWidth(&editorLayout{lineCount: len(lineStartsOf(e.value)), charW: e.charW}) - 16
		if viewW < 40 {
			return
		}
		x := e.caretDisplayColumn()*e.charW + e.padding*2
		if x-8 < left {
			left = x - 8
		}
		if x+e.charW+8 > left+viewW {
			left = x + e.charW + 8 - viewW
		}
		if left < 0 {
			left = 0
		}
		e.scroller.Handle().SetLeft(geometry.Px(left))
	}
}

// scrollRowIntoView reveals one flattened display row, keeping the configured
// surrounding-line margin above and below it.
func (e *Editor) scrollRowIntoView(row int) {
	top := e.scroller.Handle().Top().AsF32()
	vh := e.lastHeight
	if vh <= 0 {
		return
	}
	margin := float32(e.surroundingRows()) * e.lineHeight
	y := editorPadY + float32(row)*e.lineHeight
	if y-margin < top {
		top = y - margin
	}
	if y+e.lineHeight+margin > top+vh {
		top = y + e.lineHeight + margin - vh
	}
	if top < 0 {
		top = 0
	}
	e.scroller.Handle().SetTop(geometry.Px(top))
}

// caretDisplayColumn returns the horizontal display column of the caret,
// expanding tabs to the editor's tab size and counting wide characters as two
// cells.
func (e *Editor) caretDisplayColumn() float32 {
	start := e.lineStartAt(e.caret)
	col := 0
	for _, r := range e.value[start:e.caret] {
		if r == '\t' {
			if e.tabSize < 1 {
				col++
			} else {
				col += e.tabSize - col%e.tabSize
			}
			continue
		}
		col += runeCells(r, e.tabSize)
	}
	return float32(col)
}

// runeCells returns the number of monospace cells a rune occupies. Tabs
// advance by the editor's tab size; East Asian wide characters and emoji take
// two cells; everything else takes one.
func runeCells(r rune, tabSize int) int {
	if r == '\t' {
		if tabSize < 1 {
			return 1
		}
		return tabSize
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

// displayCells measures a display string in monospace cells.
func displayCells(s string, tabSize int) int {
	if tabSize < 1 {
		tabSize = 8
	}
	n, col := 0, 0
	for _, r := range s {
		w := 1
		if r == '\t' {
			w = tabSize - col%tabSize
		} else if isWideRune(r) {
			w = 2
		}
		col += w
		n += w
	}
	return n
}

// isWideRune reports whether r occupies two cells in a typical monospace
// font: CJK, Hangul, fullwidth forms and emoji.
func isWideRune(r rune) bool {
	switch {
	case r < 0x1100:
		return false
	case r <= 0x115F, // Hangul Jamo init
		r == 0x2329, r == 0x232A,
		r >= 0x2E80 && r <= 0x303E,
		r >= 0x3041 && r <= 0x33FF,
		r >= 0x3400 && r <= 0x4DBF,
		r >= 0x4E00 && r <= 0x9FFF,
		r >= 0xA000 && r <= 0xA4CF,
		r >= 0xA960 && r <= 0xA97F,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE10 && r <= 0xFE19,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F,
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x1FA70 && r <= 0x1FAFF,
		r >= 0x20000 && r <= 0x3FFFD:
		return true
	}
	return false
}

func (e *Editor) caretDisplayRow() int {
	return e.displayRowForOffset(e.caret)
}

// displayRowForOffset maps a byte offset to its flattened display row,
// honoring folding and soft wrap. An offset inside a folded range is shown at
// the end of the fold's opening line, the nearest visible row before it.
func (e *Editor) displayRowForOffset(offset int) int {
	starts := lineStartsOf(e.value)
	line := 0
	for i, start := range starts {
		if start > offset {
			break
		}
		line = i
	}
	hidden := e.foldHiddenLines()
	if hidden[line] {
		for start, end := range e.detectedFolds() {
			if e.folded[start] && line > start && line < end {
				line = start
				break
			}
		}
	}
	budget := 0
	if e.softWrap {
		avail := e.lastWidth - e.gutterWidth(&editorLayout{lineCount: len(starts), charW: e.charW}) - e.padding*2 - 12
		if avail > 0 {
			budget = int(avail / e.charW)
		}
	}
	row := 0
	for i := 0; i < line; i++ {
		if hidden[i] {
			continue
		}
		lineText := lineAtSlice(e.value, starts, i)
		if budget > 0 {
			row += len(wrapSegments(lineText, budget, e.tabSize))
			continue
		}
		row++
	}
	if budget > 0 && line >= 0 && line < len(starts) {
		lineText := lineAtSlice(e.value, starts, line)
		col := offset - starts[line]
		if col < 0 {
			col = 0
		}
		if col > len(lineText) {
			col = len(lineText)
		}
		segments := wrapSegments(lineText, budget, e.tabSize)
		for i, seg := range segments {
			if col < seg[1] || i == len(segments)-1 {
				return row + i
			}
		}
	}
	return row
}

func lineStartsOf(s string) []int {
	starts := []int{0}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func lineAtSlice(s string, starts []int, line int) string {
	if line < 0 || line >= len(starts) {
		return ""
	}
	return s[starts[line]:lineEndOf(s, starts[line])]
}

func lineEndOf(s string, start int) int {
	if start > len(s) {
		return len(s)
	}
	if i := strings.IndexByte(s[start:], '\n'); i >= 0 {
		return start + i
	}
	return len(s)
}

func prevRune(s string, i int) int {
	if i <= 0 {
		return 0
	}
	_, size := utf8.DecodeLastRuneInString(s[:i])
	return i - size
}

func nextRune(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	_, size := utf8.DecodeRuneInString(s[i:])
	return i + size
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// charKind mirrors the original word selector's character classes. Only ASCII
// alphanumerics, a few Latin/Cyrillic ranges, combining marks and the
// underscore join into a word; other scripts and punctuation are selected one
// character at a time.
type charKind uint8

const (
	kindWord charKind = iota
	kindWhitespace
	kindNewline
	kindOther
)

func charKindOf(r rune) charKind {
	switch {
	case r == '_' ||
		r >= '0' && r <= '9' ||
		r >= 'a' && r <= 'z' ||
		r >= 'A' && r <= 'Z' ||
		r >= '\u00C0' && r <= '\u024F' ||
		r >= '\u0400' && r <= '\u04FF' ||
		r >= '\u1E00' && r <= '\u1EFF' ||
		r >= '\u0300' && r <= '\u036F':
		return kindWord
	case r == '\n' || r == '\r':
		return kindNewline
	case unicode.IsSpace(r):
		return kindWhitespace
	default:
		return kindOther
	}
}

// wordRangeAtText returns the byte range of the word, whitespace run or single
// other character under offset, following the original double-click rules.
func wordRangeAtText(text string, offset int) (int, int, bool) {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(text) {
		return 0, 0, false
	}
	for offset > 0 && !utf8.RuneStart(text[offset]) {
		offset--
	}
	r, size := utf8.DecodeRuneInString(text[offset:])
	if r == utf8.RuneError && size == 0 {
		return 0, 0, false
	}
	kind := charKindOf(r)
	connects := func(next rune) bool {
		nk := charKindOf(next)
		return (kind == kindWord && nk == kindWord) || (kind == kindWhitespace && nk == kindWhitespace)
	}
	start := offset
	for n := 0; start > 0 && n < 128; n++ {
		pr, psize := utf8.DecodeLastRuneInString(text[:start])
		if !connects(pr) {
			break
		}
		start -= psize
	}
	end := offset + size
	for n := 0; end < len(text) && n < 128; n++ {
		nr, nsize := utf8.DecodeRuneInString(text[end:])
		if !connects(nr) {
			break
		}
		end += nsize
	}
	return start, end, true
}

// previousWordStart returns the start of the word segment before offset using
// Unicode word boundaries, matching the original input's Ctrl+Left/Backspace
// behavior (punctuation and spaces are words of their own).
func previousWordStart(s string, offset int) int {
	if offset <= 0 {
		return 0
	}
	if offset > len(s) {
		offset = len(s)
	}
	left := s[:offset]
	target := 0
	pos := 0
	rest := left
	state := -1
	for len(rest) > 0 {
		word, next, nextState := uniseg.FirstWordInString(rest, state)
		if strings.IndexFunc(word, func(r rune) bool { return !unicode.IsSpace(r) }) >= 0 {
			target = pos
		}
		pos += len(word)
		rest = next
		state = nextState
	}
	return target
}

// nextWordEnd returns the end of the first non-space word segment after offset
// using Unicode word boundaries.
func nextWordEnd(s string, offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(s) {
		return len(s)
	}
	pos := offset
	rest := s[offset:]
	state := -1
	for len(rest) > 0 {
		word, next, nextState := uniseg.FirstWordInString(rest, state)
		if strings.IndexFunc(word, func(r rune) bool { return !unicode.IsSpace(r) }) >= 0 {
			return pos + len(word)
		}
		pos += len(word)
		rest = next
		state = nextState
	}
	return len(s)
}

func wordLeft(s string, i int) int {
	return previousWordStart(s, i)
}

func wordRight(s string, i int) int {
	return nextWordEnd(s, i)
}

func wordPrefix(s string, caret int) (string, int) {
	start := caret
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:start])
		if !isWordRune(r) && r != '/' {
			break
		}
		start -= size
	}
	return s[start:caret], start
}

func leadingWhitespace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[:i]
}

// indentForEnterAt returns the indentation for a new line inserted at offset,
// following the editor's smart-indent rules: inherit a deeper following line,
// add a level after an opening bracket, and drop one before a closing bracket.
func (e *Editor) indentForEnterAt(offset int) string {
	lineStart := e.lineStartAt(offset)
	lineEnd := lineEndOf(e.value, lineStart)
	current := leadingWhitespace(e.value[lineStart:lineEnd])

	nextStart := lineEnd + 1
	if nextStart <= len(e.value) {
		next := leadingWhitespace(e.value[nextStart:])
		if len(next) > len(current) {
			return next
		}
	}
	before := strings.TrimRight(e.value[lineStart:offset], " \t\r")
	if before != "" && strings.ContainsRune("([{", rune(before[len(before)-1])) {
		return current + strings.Repeat(" ", e.tabSize)
	}
	after := strings.TrimLeft(e.value[offset:lineEnd], " \t")
	if after != "" && strings.ContainsRune(")]}", rune(after[0])) && len(current) >= e.tabSize {
		current = current[:len(current)-e.tabSize]
	}
	return current
}

func lastInsertedChar(ev platform.KeyDownEvent, shift bool) string {
	k := ev.Keystroke
	if k.Key == "backspace" || k.Key == "delete" || k.Key == "enter" || k.Key == "tab" ||
		k.Key == "left" || k.Key == "right" || k.Key == "up" || k.Key == "down" ||
		k.Key == "home" || k.Key == "end" || k.Key == "pageup" || k.Key == "pagedown" {
		return ""
	}
	ch := k.KeyChar
	if ch == "" && len(k.Key) == 1 {
		ch = k.Key
		if shift {
			ch = strings.ToUpper(ch)
		}
	}
	return ch
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func displayText(s string, show bool, tabSize int) (string, []int) {
	if tabSize < 1 {
		tabSize = 1
	}
	var out strings.Builder
	out.Grow(len(s) + 8)
	mapping := make([]int, len(s)+1)
	col := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		mapping[i] = out.Len()
		switch r {
		case '\t':
			w := tabSize - col%tabSize
			if show {
				out.WriteString("→")
				for j := 1; j < w; j++ {
					out.WriteByte(' ')
				}
			} else {
				for j := 0; j < w; j++ {
					out.WriteByte(' ')
				}
			}
			col += w
		case ' ':
			if show {
				out.WriteString("·")
			} else {
				out.WriteByte(' ')
			}
			col++
		case '\r':
			// Carriage returns from CRLF documents are not rendered; the
			// mapping entry above keeps following byte offsets aligned.
		default:
			out.WriteString(s[i : i+size])
			col += runeCells(r, tabSize)
		}
		for j := 1; j < size; j++ {
			mapping[i+j] = out.Len()
		}
		i += size
	}
	mapping[len(s)] = out.Len()
	return out.String(), mapping
}

func wrapSegments(s string, budget, tabSize int) [][2]int {
	if budget <= 0 || len(s) == 0 {
		return [][2]int{{0, len(s)}}
	}
	var segs [][2]int
	start := 0
	cols := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		w := 1
		if r == '\t' {
			w = tabSize - cols%tabSize
		} else if isWideRune(r) {
			w = 2
		}
		if cols+w > budget && i > start {
			segs = append(segs, [2]int{start, i})
			start = i
			cols = 0
		}
		cols += w
		i += size
	}
	segs = append(segs, [2]int{start, len(s)})
	return segs
}

// foldRanges pairs opening and closing braces by line.
func foldRanges(lines []string) map[int]int {
	out := map[int]int{}
	var stack []int
	for i, line := range lines {
		inString := byte(0)
		escaped := false
		for j := 0; j < len(line); j++ {
			c := line[j]
			if inString != 0 {
				if escaped {
					escaped = false
					continue
				}
				if c == '\\' {
					escaped = true
					continue
				}
				if c == inString {
					inString = 0
				}
				continue
			}
			if c == '"' || c == '\'' || c == '`' {
				inString = c
				continue
			}
			if c == '/' && j+1 < len(line) && line[j+1] == '/' {
				break
			}
			switch c {
			case '{':
				stack = append(stack, i)
			case '}':
				if len(stack) > 0 {
					start := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if start != i {
						if old, ok := out[start]; !ok || i > old {
							out[start] = i
						}
					}
				}
			}
		}
	}
	return out
}
