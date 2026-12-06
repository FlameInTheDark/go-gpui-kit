package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/text"
)

// tokenKind enumerates the syntax classes the minimal tokenizer knows. The
// scanner covers keywords, strings, comments, numbers and builtins.
type tokenKind int

// Syntax token kinds.
const (
	tokenPlain tokenKind = iota
	tokenKeyword
	tokenString
	tokenComment
	tokenNumber
	tokenType
	tokenBold
	tokenHeading
)

// highlightLang describes the tokenizer rules of one language.
type highlightLang struct {
	keywords    map[string]bool
	builtins    map[string]bool
	lineComment []string
	blockStart  string
	blockEnd    string
	strSingle   bool
	strDouble   bool
	strBacktick bool
	triple      bool // python-style """ / ''' strings
	isMarkdown  bool
	isJSON      bool
}

var (
	hlGo = highlightLang{
		keywords: setOf(
			"break", "case", "chan", "const", "continue", "default", "defer", "else",
			"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
			"map", "package", "range", "return", "select", "struct", "switch", "type",
			"var", "true", "false", "nil", "iota",
		),
		builtins: setOf(
			"append", "cap", "close", "complex", "copy", "delete", "imag", "len", "make",
			"new", "panic", "print", "println", "real", "recover",
			"bool", "byte", "rune", "string", "error", "any", "comparable",
			"int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
			"float32", "float64", "complex64", "complex128",
		),
		lineComment: []string{"//"},
		blockStart:  "/*",
		blockEnd:    "*/",
		strSingle:   true,
		strDouble:   true,
		strBacktick: true,
	}
	hlJSON = highlightLang{
		keywords:  setOf("true", "false", "null"),
		strDouble: true,
		isJSON:    true,
	}
	hlJavaScript = highlightLang{
		keywords: setOf(
			"async", "await", "break", "case", "catch", "class", "const", "continue",
			"debugger", "default", "delete", "do", "else", "enum", "export", "extends",
			"false", "finally", "for", "function", "if", "implements", "import", "in",
			"instanceof", "interface", "let", "new", "null", "of", "package", "private",
			"protected", "public", "return", "static", "super", "switch", "this", "throw",
			"true", "try", "typeof", "undefined", "var", "void", "while", "with", "yield",
		),
		builtins: setOf(
			"console", "document", "window", "Math", "JSON", "Object", "Array", "String",
			"Number", "Boolean", "Promise", "Map", "Set",
		),
		lineComment: []string{"//"},
		blockStart:  "/*",
		blockEnd:    "*/",
		strSingle:   true,
		strDouble:   true,
		strBacktick: true,
	}
	hlPython = highlightLang{
		keywords: setOf(
			"and", "as", "assert", "async", "await", "break", "class", "continue", "def",
			"del", "elif", "else", "except", "False", "finally", "for", "from", "global",
			"if", "import", "in", "is", "lambda", "None", "nonlocal", "not", "or", "pass",
			"raise", "return", "True", "try", "while", "with", "yield",
		),
		builtins: setOf(
			"print", "len", "range", "str", "int", "float", "list", "dict", "set", "tuple",
			"bool", "enumerate", "zip", "map", "filter", "open", "type", "self", "cls",
		),
		lineComment: []string{"#"},
		strSingle:   true,
		strDouble:   true,
		triple:      true,
	}
	hlRust = highlightLang{
		keywords: setOf(
			"as", "async", "await", "break", "const", "continue", "crate", "dyn", "else",
			"enum", "extern", "false", "fn", "for", "if", "impl", "in", "let", "loop",
			"match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static",
			"struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while",
			"yield",
		),
		builtins: setOf(
			"String", "Vec", "Option", "Result", "Box", "Some", "None", "Ok", "Err",
			"i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64", "usize", "isize",
			"f32", "f64", "bool", "str", "println", "format", "derive",
		),
		lineComment: []string{"//"},
		blockStart:  "/*",
		blockEnd:    "*/",
		strSingle:   true,
		strDouble:   true,
	}
	hlToml = highlightLang{
		keywords:    setOf("true", "false"),
		lineComment: []string{"#"},
		strSingle:   true,
		strDouble:   true,
	}
)

func setOf(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// langFor resolves a language name (with common aliases) to its tokenizer
// rules; nil means the unknown-language case (plain runs only).
func langFor(name string) *highlightLang {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "go", "golang":
		l := hlGo
		return &l
	case "json":
		l := hlJSON
		return &l
	case "js", "javascript", "typescript", "ts":
		l := hlJavaScript
		return &l
	case "py", "python":
		l := hlPython
		return &l
	case "rust", "rs":
		l := hlRust
		return &l
	case "toml":
		l := hlToml
		return &l
	case "md", "markdown":
		return &highlightLang{isMarkdown: true}
	default:
		return nil
	}
}

// Highlight tokenizes code into colored text runs. Languages with a chroma
// lexer use it for full token coverage; the built-in scanner is the fallback
// for unknown languages. Colors come from the theme's highlight.syntax block.
func Highlight(code, lang string, t *theme.Theme) []text.TextRun {
	if t == nil {
		t = theme.Global()
	}
	if spans, ok := chromaLineSpans(code, lang); ok {
		return chromaRuns(spans, t)
	}
	cfg := langFor(lang)
	if cfg == nil {
		return []text.TextRun{{Len: len(code), Font: highlightFont(), Color: t.EditorForeground}}
	}
	kinds := highlightKinds(code, cfg)
	return highlightRuns(code, kinds, t)
}

// highlightFont returns the font the highlight runs use (the system UI
// font; go-gpui has no bundled mono face to select by name).
func highlightFont() font.Font { return font.New(".SystemUIFont") }

// highlightKinds computes the token kind of every byte of code.
func highlightKinds(code string, cfg *highlightLang) []tokenKind {
	if cfg.isMarkdown {
		return markdownKinds(code)
	}
	kinds := make([]tokenKind, len(code))
	i := 0
	for i < len(code) {
		matched := false
		for _, m := range cfg.lineComment {
			if strings.HasPrefix(code[i:], m) {
				end := highlightLineEnd(code, i)
				markRange(kinds, i, end, tokenComment)
				i = end
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if cfg.blockStart != "" && strings.HasPrefix(code[i:], cfg.blockStart) {
			rest := code[i+len(cfg.blockStart):]
			rel := strings.Index(rest, cfg.blockEnd)
			end := len(code)
			if rel >= 0 {
				end = i + len(cfg.blockStart) + rel + len(cfg.blockEnd)
			}
			markRange(kinds, i, end, tokenComment)
			i = end
			continue
		}
		if cfg.triple && (strings.HasPrefix(code[i:], `"""`) || strings.HasPrefix(code[i:], "'''")) {
			marker := code[i : i+3]
			rel := strings.Index(code[i+3:], marker)
			end := len(code)
			if rel >= 0 {
				end = i + 3 + rel + 3
			}
			markRange(kinds, i, end, tokenString)
			i = end
			continue
		}
		switch {
		case cfg.strDouble && code[i] == '"':
			i = markDelimitedString(code, kinds, i, '"')
			continue
		case cfg.strBacktick && code[i] == '`':
			i = markDelimitedString(code, kinds, i, '`')
			continue
		case cfg.strSingle && code[i] == '\'':
			i = markDelimitedString(code, kinds, i, '\'')
			continue
		}
		if isHLNumberStart(code, i) {
			j := i
			for j < len(code) && isHLNumberByte(code[j]) {
				j++
			}
			markRange(kinds, i, j, tokenNumber)
			i = j
			continue
		}
		if isHLIdentStart(code[i]) {
			j := i
			for j < len(code) && isHLIdentByte(code[j]) {
				j++
			}
			word := code[i:j]
			switch {
			case cfg.keywords[word]:
				markRange(kinds, i, j, tokenKeyword)
			case cfg.builtins[word]:
				markRange(kinds, i, j, tokenType)
			}
			i = j
			continue
		}
		i++
	}
	if cfg.isJSON {
		markJSONKeys(code, kinds)
	}
	return kinds
}

// markDelimitedString marks a quoted string starting at i (the opening
// delimiter), honoring backslash escapes; raw backtick strings may span
// lines, quoted ones stop at the line end when unterminated.
func markDelimitedString(code string, kinds []tokenKind, i int, delim byte) int {
	j := i + 1
	for j < len(code) {
		switch {
		case code[j] == '\\' && delim != '`':
			j += 2
			continue
		case code[j] == delim:
			j++
			markRange(kinds, i, j, tokenString)
			return j
		case code[j] == '\n' && delim != '`':
			markRange(kinds, i, j, tokenString)
			return j
		}
		j++
	}
	if j > len(code) {
		j = len(code)
	}
	markRange(kinds, i, j, tokenString)
	return j
}

// markJSONKeys recolors strings followed by a colon as keys (tokenType).
func markJSONKeys(code string, kinds []tokenKind) {
	i := 0
	for i < len(code) {
		if code[i] != '"' || kinds[i] != tokenString {
			i++
			continue
		}
		// Walk to the closing quote of this string run.
		end := i
		for end < len(code) && kinds[end] == tokenString {
			end++
		}
		k := end
		for k < len(code) && (code[k] == ' ' || code[k] == '\t' || code[k] == '\n' || code[k] == '\r') {
			k++
		}
		if k < len(code) && code[k] == ':' {
			markRange(kinds, i, end, tokenType)
		}
		i = end
	}
}

// markdownKinds tokenizes markdown: fenced code blocks, headings, inline
// code spans and bold runs.
func markdownKinds(code string) []tokenKind {
	kinds := make([]tokenKind, len(code))
	fenced := false
	lineStart := 0
	for lineStart <= len(code) {
		lineEnd := highlightLineEnd(code, lineStart)
		line := code[lineStart:lineEnd]
		switch {
		case strings.HasPrefix(line, "```"):
			markRange(kinds, lineStart, lineEnd, tokenString)
			fenced = !fenced
		case fenced:
			markRange(kinds, lineStart, lineEnd, tokenString)
		case isMarkdownHeading(line):
			markRange(kinds, lineStart, lineEnd, tokenHeading)
		default:
			markdownInline(kinds, line, lineStart)
		}
		if lineEnd >= len(code) {
			break
		}
		lineStart = lineEnd + 1
	}
	return kinds
}

// isMarkdownHeading reports whether a line is an ATX heading (# to ######).
func isMarkdownHeading(line string) bool {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	return n >= 1 && n <= 6 && (n == len(line) || line[n] == ' ' || line[n] == '\t')
}

// markdownInline marks inline code spans and bold runs of one line; byte
// offsets are rebased onto the whole document.
func markdownInline(kinds []tokenKind, line string, base int) {
	i := 0
	for i < len(line) {
		switch {
		case line[i] == '`':
			rel := strings.IndexByte(line[i+1:], '`')
			if rel < 0 {
				i++
				continue
			}
			end := i + 1 + rel + 1
			markRange(kinds, base+i, base+end, tokenString)
			i = end
		case strings.HasPrefix(line[i:], "**"):
			rel := strings.Index(line[i+2:], "**")
			if rel < 0 {
				i++
				continue
			}
			end := i + 2 + rel + 2
			markRange(kinds, base+i, base+end, tokenBold)
			i = end
		default:
			i++
		}
	}
}

// highlightRuns segments the per-byte kinds into consecutive runs and gives
// each kind its theme color and font treatment.
func highlightRuns(code string, kinds []tokenKind, t *theme.Theme) []text.TextRun {
	base := highlightFont()
	runs := make([]text.TextRun, 0, 16)
	i := 0
	for i < len(code) {
		k := kinds[i]
		j := i + 1
		for j < len(code) && kinds[j] == k {
			j++
		}
		r := text.TextRun{Len: j - i, Font: base, Color: highlightColorFor(k, t)}
		if style, ok := t.SyntaxStyleOf(syntaxNameFor(k)); ok {
			if style.Bold {
				r.Font.Weight = font.WeightBold
			}
			if style.Italic {
				r.Font.Style = font.StyleOblique
			}
		}
		runs = append(runs, r)
		i = j
	}
	if len(runs) == 0 {
		runs = append(runs, text.TextRun{Len: len(code), Font: base, Color: t.EditorForeground})
	}
	return runs
}

// highlightColorFor maps a token kind to its theme color.
func highlightColorFor(k tokenKind, t *theme.Theme) gc.Hsla {
	return t.SyntaxColor(syntaxNameFor(k))
}

// syntaxNameFor maps a token kind to the theme highlight.syntax key.
func syntaxNameFor(k tokenKind) string {
	switch k {
	case tokenKeyword:
		return "keyword"
	case tokenString:
		return "string"
	case tokenComment:
		return "comment"
	case tokenNumber:
		return "number"
	case tokenType:
		return "type"
	case tokenBold:
		return "emphasis.strong"
	case tokenHeading:
		return "title"
	default:
		return ""
	}
}

func markRange(kinds []tokenKind, start, end int, k tokenKind) {
	if start < 0 {
		start = 0
	}
	if end > len(kinds) {
		end = len(kinds)
	}
	for i := start; i < end; i++ {
		kinds[i] = k
	}
}

// highlightLineEnd returns the index of the newline terminating the line
// that contains i (or len(code) for the last line).
func highlightLineEnd(code string, i int) int {
	if nl := strings.IndexByte(code[i:], '\n'); nl >= 0 {
		return i + nl
	}
	return len(code)
}

func isHLNumberStart(code string, i int) bool {
	if i < len(code) && code[i] >= '0' && code[i] <= '9' {
		return true
	}
	return i+1 < len(code) && code[i] == '.' && code[i+1] >= '0' && code[i+1] <= '9'
}

func isHLNumberByte(b byte) bool {
	switch {
	case b >= '0' && b <= '9':
		return true
	case b >= 'a' && b <= 'f', b >= 'A' && b <= 'F': // hex digits + e/p exponents
		return true
	case b == 'x', b == 'X', b == 'o', b == 'O', b == 'b', 'p' == b, 'P' == b:
		return true
	case b == '_', b == '.':
		return true
	}
	return false
}

func isHLIdentStart(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b >= 0x80
}

func isHLIdentByte(b byte) bool {
	return isHLIdentStart(b) || (b >= '0' && b <= '9')
}

// CodeBlock renders a source-code block with syntax-colored runs (the kit
// code surfaces): a muted rounded panel whose text is produced by Highlight
// for the configured language.
type CodeBlock struct {
	code     string
	lang     string
	width    float32
	hasWidth bool

	root *elements.Div
}

// NewCodeBlock creates a CodeBlock for the given source (no language:
// plain-colored text until Language is set).
func NewCodeBlock(code string) *CodeBlock { return &CodeBlock{code: code} }

// Language selects the highlighter language ("go", "json", "md",
// "javascript", "python"; unknown names render plain).
func (c *CodeBlock) Language(s string) *CodeBlock { c.lang = s; return c }

// Width fixes the block width in logical pixels (default: full width).
func (c *CodeBlock) Width(px float32) *CodeBlock { c.width = px; c.hasWidth = true; return c }

// ElementID implements gpui.Element.
func (c *CodeBlock) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *CodeBlock) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *CodeBlock) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *CodeBlock) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *CodeBlock) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	outer := elements.NewDiv()
	outer.ID(idFor("code-block", c.lang))
	st := outer.StyleRef()
	st.Flex()
	st.FlexCol()
	st.P(def(10))
	st.Rounded(abs(t.RadiusMd))
	st.BgColor(t.MutedBackground)
	st.OverflowHidden()
	if c.hasWidth {
		st.W(px(c.width))
	} else {
		st.W_Full()
	}
	st.MinW_0()
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))

	// One row per source line: the Text primitive soft-wraps within a line,
	// so a long line wraps at the block width instead of being clipped. A
	// newline inside a single Text is not a reliable hard break once wrapping
	// is on, so logical lines stay separate rows.
	runs := Highlight(c.code, c.lang, t)
	offset := 0
	for _, line := range strings.Split(c.code, "\n") {
		row := elements.NewDiv().Flex().FlexNone().MinW_0().W_Full()
		txt := elements.NewText(line)
		if lineRuns := sliceRuns(runs, offset, offset+len(line)); len(lineRuns) > 0 {
			txt.WithRuns(lineRuns)
		}
		row.Child(txt)
		outer.Child(row)
		offset += len(line) + 1
	}
	return outer
}

// sliceRuns returns the runs covering code[from:to], rebased to that slice.
// TextRun carries only a byte length, so the runs are walked in order.
func sliceRuns(runs []text.TextRun, from, to int) []text.TextRun {
	if from >= to {
		return nil
	}
	out := make([]text.TextRun, 0, len(runs))
	pos := 0
	for _, r := range runs {
		start, end := pos, pos+r.Len
		pos = end
		if end <= from || start >= to {
			continue
		}
		if start < from {
			start = from
		}
		if end > to {
			end = to
		}
		nr := r
		nr.Len = end - start
		out = append(out, nr)
	}
	return out
}
