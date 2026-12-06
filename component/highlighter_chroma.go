package component

import (
	"sort"
	"strings"
	"sync"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/text"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// hlSpan is one syntax-colored span of a document. Name is a theme
// highlight.syntax key; an empty name means the editor foreground.
type hlSpan struct {
	Len  int
	Name string
}

// chromaAlias maps the kit's language identifiers onto chroma lexer aliases.
func chromaAlias(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "go", "golang":
		return "go"
	case "rs", "rust":
		return "rust"
	case "js", "javascript":
		return "javascript"
	case "ts", "typescript":
		return "typescript"
	case "py", "python":
		return "python"
	case "md", "markdown":
		return "markdown"
	case "json":
		return "json"
	case "toml":
		return "toml"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

// chromaCache keeps the spans of recently lexed documents. Lexing is
// deterministic for a (language, text) pair, so the cache removes the cost of
// re-tokenizing every visible row on each frame.
var chromaCache = struct {
	sync.Mutex
	items map[string][]hlSpan
}{items: map[string][]hlSpan{}}

const chromaCacheLimit = 512

// normaliseCRLF removes the carriage return of every CRLF pair before lexing.
// Chroma normalises line endings in its tokens, which would shift every span
// after the first CR; orig maps each normalised byte boundary back to the
// original document so spans can be re-anchored.
func normaliseCRLF(code string) (string, []int) {
	if !strings.Contains(code, "\r\n") {
		return code, nil
	}
	var b strings.Builder
	b.Grow(len(code))
	orig := make([]int, 0, len(code)+1)
	for i := 0; i < len(code); {
		if code[i] == '\r' && i+1 < len(code) && code[i+1] == '\n' {
			orig = append(orig, i)
			b.WriteByte('\n')
			i += 2
			continue
		}
		orig = append(orig, i)
		b.WriteByte(code[i])
		i++
	}
	orig = append(orig, len(code))
	return b.String(), orig
}

// lexWithChroma tokenizes code with the lexer alias, caching the result. Spans
// always cover the original document byte-for-byte, CRLF included.
func lexWithChroma(code, alias, kind string) ([]hlSpan, bool) {
	key := kind + "\x00" + alias + "\x00" + code
	chromaCache.Lock()
	if cached, hit := chromaCache.items[key]; hit {
		chromaCache.Unlock()
		return cached, true
	}
	chromaCache.Unlock()

	lexer := lexers.Get(alias)
	if lexer == nil {
		return nil, false
	}
	lexer = chroma.Coalesce(lexer)
	lexCode, orig := normaliseCRLF(code)
	it, err := lexer.Tokenise(nil, lexCode)
	if err != nil {
		return nil, false
	}
	out := make([]hlSpan, 0, 16)
	pos := 0
	for tok := it(); tok != chroma.EOF; tok = it() {
		if tok.Value == "" {
			continue
		}
		if pos+len(tok.Value) > len(lexCode) {
			break
		}
		name := chromaSyntaxName(tok.Type, tok.Value, alias)
		if n := len(out); n > 0 && out[n-1].Name == name {
			out[n-1].Len += len(tok.Value)
		} else {
			out = append(out, hlSpan{Len: len(tok.Value), Name: name})
		}
		pos += len(tok.Value)
	}
	if pos < len(lexCode) {
		if n := len(out); n > 0 && out[n-1].Name == "" {
			out[n-1].Len += len(lexCode) - pos
		} else {
			out = append(out, hlSpan{Len: len(lexCode) - pos})
		}
	}
	if orig != nil {
		out = reanchorSpans(out, orig)
	}

	chromaCache.Lock()
	if len(chromaCache.items) >= chromaCacheLimit {
		chromaCache.items = map[string][]hlSpan{}
	}
	chromaCache.items[key] = out
	chromaCache.Unlock()
	return out, true
}

// reanchorSpans maps spans tokenised on a normalised document back onto the
// original byte offsets, so each CR removed by normalisation joins the newline
// span that replaced it.
func reanchorSpans(spans []hlSpan, orig []int) []hlSpan {
	out := make([]hlSpan, 0, len(spans))
	pos := 0
	for _, span := range spans {
		start := orig[pos]
		end := orig[pos+span.Len]
		pos += span.Len
		if n := len(out); n > 0 && out[n-1].Name == span.Name {
			out[n-1].Len += end - start
		} else {
			out = append(out, hlSpan{Len: end - start, Name: span.Name})
		}
	}
	if pos < len(orig)-1 {
		end := orig[len(orig)-1]
		if n := len(out); n > 0 {
			out[n-1].Len += end - orig[pos]
		}
	}
	return out
}

// chromaDocSpans tokenizes a whole document, preserving multi-line constructs
// such as block comments and template strings.
func chromaDocSpans(code, lang string) ([]hlSpan, bool) {
	alias := chromaAlias(lang)
	if alias == "" {
		return nil, false
	}
	return lexWithChroma(code, alias, "doc")
}

// chromaLineSpans tokenizes one line with chroma. ok is false when no lexer is
// available for the language or lexing failed, in which case the caller falls
// back to the built-in tokenizer.
func chromaLineSpans(code, lang string) ([]hlSpan, bool) {
	alias := chromaAlias(lang)
	if alias == "" {
		return nil, false
	}
	return lexWithChroma(code, alias, "line")
}

// chromaSyntaxName maps a chroma token type to a theme highlight.syntax key.
// alias is the lexer alias, so Markdown-only tokens (inline code spans, list
// bullets) can use the kit's Markdown classes instead of their generic ones.
func chromaSyntaxName(tt chroma.TokenType, value, alias string) string {
	if alias == "markdown" {
		switch {
		case tt == chroma.LiteralStringBacktick:
			return "text.literal"
		case tt == chroma.Keyword && value == "-":
			return ""
		}
	}
	switch {
	case tt.InCategory(chroma.Comment):
		if tt == chroma.CommentPreproc {
			return "preproc"
		}
		return "comment"
	case tt.InCategory(chroma.Keyword):
		switch tt {
		case chroma.KeywordType:
			return "type"
		case chroma.KeywordConstant:
			return "constant"
		case chroma.KeywordPseudo:
			return ""
		}
		return "keyword"
	case tt.InCategory(chroma.Name):
		switch tt {
		case chroma.NameFunction, chroma.NameFunctionMagic, chroma.NameBuiltin, chroma.NameBuiltinPseudo:
			return "function"
		case chroma.NameClass, chroma.NameException, chroma.NameNamespace:
			return "type"
		case chroma.NameConstant:
			return "constant"
		case chroma.NameAttribute:
			return "attribute"
		case chroma.NameVariable, chroma.NameVariableClass, chroma.NameVariableGlobal, chroma.NameVariableInstance, chroma.NameVariableMagic:
			return "variable"
		case chroma.NameTag:
			return "tag"
		case chroma.NameDecorator:
			return "attribute"
		}
		return "property"
	case tt.InCategory(chroma.Literal):
		switch tt {
		case chroma.LiteralStringEscape:
			return "string.escape"
		case chroma.LiteralStringRegex:
			return "string.regex"
		case chroma.LiteralStringSymbol:
			return "string.special.symbol"
		case chroma.LiteralStringDoc:
			return "comment.doc"
		case chroma.LiteralStringChar:
			return "string"
		}
		if tt.InSubCategory(chroma.LiteralString) {
			return "string"
		}
		if tt.InSubCategory(chroma.LiteralNumber) {
			return "number"
		}
		return "constant"
	case tt.InCategory(chroma.Operator):
		return "operator"
	case tt.InCategory(chroma.Punctuation):
		return "punctuation"
	}
	switch tt {
	case chroma.GenericHeading, chroma.GenericSubheading:
		return "title"
	case chroma.GenericEmph:
		return "emphasis"
	case chroma.GenericStrong:
		return "emphasis.strong"
	case chroma.GenericInserted:
		return "created"
	case chroma.GenericDeleted:
		return "deleted"
	}
	return ""
}

// syntaxRun builds one theme-colored run of n bytes.
func syntaxRun(n int, name string, t *theme.Theme, base font.Font) text.TextRun {
	r := text.TextRun{Len: n, Font: base, Color: t.EditorForeground}
	if name == "" {
		return r
	}
	r.Color = t.SyntaxColor(name)
	if style, ok := t.SyntaxStyleOf(name); ok {
		if style.Bold {
			r.Font.Weight = font.WeightBold
		}
		if style.Italic {
			r.Font.Style = font.StyleOblique
		}
	}
	return r
}

// chromaRuns converts cached spans into theme-colored runs.
func chromaRuns(spans []hlSpan, t *theme.Theme) []text.TextRun {
	base := highlightFont()
	runs := make([]text.TextRun, 0, len(spans))
	for _, span := range spans {
		if span.Len <= 0 {
			continue
		}
		runs = append(runs, syntaxRun(span.Len, span.Name, t, base))
	}
	if len(runs) == 0 {
		runs = append(runs, text.TextRun{Len: 0, Font: base, Color: t.EditorForeground})
	}
	return runs
}

// docSyntaxRuns slices whole-document chroma spans down to the display text of
// one editor row. Spans are converted from source-byte offsets to display-byte
// offsets with the row's mapping so tab expansion and whitespace markers stay
// aligned.
func docSyntaxRuns(spans []hlSpan, starts []int, row editorRow, display string, t *theme.Theme) []text.TextRun {
	base := highlightFont()
	if len(spans) == 0 {
		return []text.TextRun{syntaxRun(len(display), "", t, base)}
	}
	i := sort.Search(len(spans), func(i int) bool {
		return starts[i]+spans[i].Len > row.segStart
	})
	out := make([]text.TextRun, 0, 16)
	pos := 0
	for ; i < len(spans); i++ {
		s := starts[i]
		e := s + spans[i].Len
		if s >= row.segEnd {
			break
		}
		a := s
		if a < row.segStart {
			a = row.segStart
		}
		b := e
		if b > row.segEnd {
			b = row.segEnd
		}
		if b <= a {
			continue
		}
		ds := row.mapping[a-row.segStart]
		de := row.mapping[b-row.segStart]
		if ds > len(display) {
			ds = len(display)
		}
		if de > len(display) {
			de = len(display)
		}
		if ds > pos {
			out = append(out, syntaxRun(ds-pos, "", t, base))
		}
		if de > ds {
			out = append(out, syntaxRun(de-ds, spans[i].Name, t, base))
			pos = de
		}
	}
	if pos < len(display) {
		out = append(out, syntaxRun(len(display)-pos, "", t, base))
	}
	if len(out) == 0 {
		out = append(out, syntaxRun(len(display), "", t, base))
	}
	return out
}
