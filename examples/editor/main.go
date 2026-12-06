// Command editor is a full-featured code editor demo: a resizable file tree,
// a syntax-highlighted editor with line numbers, folding, diagnostics, hover
// docs, completions, code actions and a status bar of editor toggles.
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	core "github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

//go:embed fixtures
var fixtureFS embed.FS

// completionEntry mirrors one record of fixtures/completion_items.json.
type completionEntry struct {
	Label         string `json:"label"`
	Detail        string `json:"detail"`
	Documentation string `json:"documentation"`
}

// fileInfo is the data attached to a tree row.
type fileInfo struct {
	Path string
	Dir  bool
}

// example holds the editor demo state.
type example struct {
	editor    *component.Editor
	tree      *component.Tree
	layout    *component.ResizablePanelGroup
	dialog    *component.Dialog
	goTo      *component.Input
	goToFocus core.FocusHandle

	searchOpen    bool
	searchReplace bool
	searchCase    bool
	search        *component.Input
	replace       *component.Input
	searchFocus   core.FocusHandle
	replaceFocus  core.FocusHandle
	searchWidth   float32

	language string
	langName string
	filePath string
	fileName string

	lineNumber      bool
	indentGuides    bool
	softWrap        bool
	showWhitespaces bool
	folding         bool
	readOnly        bool
	scrollBeyond    int
	surrounding     int

	completions []completionEntry
	files       map[string]fileInfo
	focused     bool
}

// newExample builds the demo state from the embedded fixture tree. It does
// not need a window, which keeps the behaviour testable.
func newExample() *example {
	e := &example{
		language:     "rust",
		langName:     "Rust",
		lineNumber:   true,
		indentGuides: true,
		folding:      true,
		scrollBeyond: -1,
		surrounding:  -1,
	}
	data, err := fixtureFS.ReadFile("fixtures/completion_items.json")
	if err == nil {
		_ = json.Unmarshal(data, &e.completions)
	}

	e.editor = component.NewEditor("rust", "").
		Placeholder("Enter your code here...").
		LineNumbers(true).
		IndentGuides(true).
		SoftWrap(false).
		Folding(true).
		TabSize(4)
	e.editor.SetCompletionProvider(e.complete).
		SetInlineProvider(e.inlineSuggestion).
		SetCodeActionProvider(e.codeActions).
		SetDefinitionProvider(e.definition).
		SetOpenURL(func(url string, w *gpui.Window) bool {
			if url == "" {
				return false
			}
			return openExternal(url) == nil
		}).
		SetOpenFileHandler(e.openOpenDialog).
		SetSearchHandler(e.openSearch).
		OnChange(func(string, *gpui.Window) { e.lint() })

	roots := buildTree("fixtures")
	e.files = map[string]fileInfo{}
	indexTree(roots, e.files)
	e.tree = component.NewTree(roots).
		Indent(16).
		IconSize(14).
		OnChange(func(id string, w *gpui.Window) {
			info, ok := e.files[id]
			if !ok || info.Dir {
				w.Refresh()
				return
			}
			if e.openFile(info.Path) {
				w.Refresh()
			}
		})

	e.layout = component.NewResizablePanelGroup(
		component.ResizablePanel{
			ID:        "files",
			Size:      240,
			Min:       160,
			Max:       480,
			ContentFn: func(w *gpui.Window) gpui.Element { return e.renderTree(w) },
		},
		component.ResizablePanel{
			ID:   "editor",
			Size: 0,
			ContentFn: func(w *gpui.Window) gpui.Element {
				return e.renderEditorPane(w)
			},
		},
	)

	e.goToFocus = core.NewFocusHandle()
	e.goTo = component.NewInput().
		FillWidth().
		Placeholder("line[:column]").
		Focus(e.goToFocus).
		OnPressEnter(func(w *gpui.Window) { e.confirmGoTo(w) })

	e.searchFocus = core.NewFocusHandle()
	e.search = component.NewInput().
		FillWidth().
		Size(component.SizeSm).
		FocusBordered(false).
		Focus(e.searchFocus).
		OnChange(func(v string, w *gpui.Window) {
			e.editor.Search(v, !e.searchCase)
			w.Refresh()
		}).
		OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
			k := ev.Keystroke
			ctrl := k.Modifiers.Control || k.Modifiers.Platform
			switch {
			case k.Key == "escape":
				e.closeSearch(w)
				w.StopPropagation()
			case k.Key == "enter":
				if k.Modifiers.Shift {
					e.editor.SearchPrevious()
				} else {
					e.editor.SearchNext()
				}
				w.Refresh()
				w.StopPropagation()
			case k.Key == "tab":
				// Tab and Shift-Tab cycle between the two panel fields.
				if e.searchReplace {
					w.Focus(e.replaceFocus)
					w.Refresh()
				}
				w.StopPropagation()
			case ctrl && k.Key == "f":
				w.Focus(e.searchFocus)
				w.Refresh()
				w.StopPropagation()
			case ctrl && k.Key == "h":
				e.toggleReplace(w)
				w.StopPropagation()
			}
		})

	e.replaceFocus = core.NewFocusHandle()
	e.replace = component.NewInput().
		FillWidth().
		Size(component.SizeSm).
		FocusBordered(false).
		Focus(e.replaceFocus).
		OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
			k := ev.Keystroke
			ctrl := k.Modifiers.Control || k.Modifiers.Platform
			switch {
			case k.Key == "escape":
				e.closeSearch(w)
				w.StopPropagation()
			case k.Key == "enter":
				// Enter navigates the matches; the Replace button performs the
				// replacement, as the built-in panel does.
				if k.Modifiers.Shift {
					e.editor.SearchPrevious()
				} else {
					e.editor.SearchNext()
				}
				w.Refresh()
				w.StopPropagation()
			case k.Key == "tab":
				w.Focus(e.searchFocus)
				w.Refresh()
				w.StopPropagation()
			case ctrl && k.Key == "f":
				w.Focus(e.searchFocus)
				w.Refresh()
				w.StopPropagation()
			case ctrl && k.Key == "h":
				e.toggleReplace(w)
				w.StopPropagation()
			}
		})

	goToBody := elements.NewDiv().FlexCol().Gap_2().W_Full().Children(
		e.goTo,
	)
	goToFooter := elements.NewDiv().Flex().JustifyCenter().Gap_2().Children(
		component.NewButton("go-to-ok").Label("OK").
			OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.confirmGoTo(w) }),
	)
	e.dialog = component.NewDialog("Go to line").
		Content(goToBody).
		Footer(goToFooter).
		CloseButton(false).
		OverlayClosable(false).
		Keyboard(true).
		OnOpenChange(func(open bool, w *gpui.Window) {
			if !open {
				w.Focus(e.editor.FocusHandle())
				w.Refresh()
			}
		})

	e.openFile("fixtures/test.rs")
	return e
}

// buildTree reads the embedded fixture directory into tree nodes.
func buildTree(root string) []*component.TreeNode {
	entries, err := fs.ReadDir(fixtureFS, root)
	if err != nil {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})
	nodes := make([]*component.TreeNode, 0, len(entries))
	for _, entry := range entries {
		path := root + "/" + entry.Name()
		node := &component.TreeNode{
			ID:    path,
			Label: entry.Name(),
			Data:  fileInfo{Path: path, Dir: entry.IsDir()},
		}
		if entry.IsDir() {
			node.Icon = "folder"
			node.Children = buildTree(path)
		} else {
			node.Icon = "file"
		}
		nodes = append(nodes, node)
	}
	return nodes
}

// indexTree records every node's file information for click handling.
func indexTree(nodes []*component.TreeNode, out map[string]fileInfo) {
	for _, n := range nodes {
		if info, ok := n.Data.(fileInfo); ok {
			out[n.ID] = info
		}
		indexTree(n.Children, out)
	}
}

// languageFor maps a fixture extension to the highlighter key and label.
func languageFor(path string) (key, label string) {
	ext := strings.ToLower(path[strings.LastIndex(path, ".")+1:])
	switch ext {
	case "rs":
		return "rust", "Rust"
	case "go":
		return "go", "Go"
	case "js":
		return "javascript", "JavaScript"
	case "ts":
		return "typescript", "TypeScript"
	case "py":
		return "python", "Python"
	case "json":
		return "json", "JSON"
	case "toml":
		return "toml", "TOML"
	case "md":
		return "markdown", "Markdown"
	}
	return "text", "Plain Text"
}

// openFile loads an embedded file into the editor and updates the chrome.
func (e *example) openFile(path string) bool {
	data, err := fixtureFS.ReadFile(path)
	if err != nil {
		return false
	}
	key, label := languageFor(path)
	e.language = key
	e.langName = label
	e.filePath = path
	e.fileName = path[strings.LastIndex(path, "/")+1:]
	e.editor.Language(key)
	e.editor.SetValue(string(data))
	e.editor.SetInlineProvider(e.inlineSuggestion)
	e.lint()
	return true
}

// openOpenDialog is the Ctrl/Cmd+O handler: it asks the platform for a file
// and loads it into the editor, matching the original example's Open action.
func (e *example) openOpenDialog(w *gpui.Window) {
	p := demo.Platform()
	if p == nil {
		return
	}
	paths, ok := p.PromptForPaths(platform.FileDialogOptions{
		Files:       true,
		Directories: true,
		Multiple:    false,
		Prompt:      "Select a source file",
	})
	if !ok || len(paths) == 0 {
		return
	}
	if e.openPath(paths[0]) {
		w.Focus(e.editor.FocusHandle())
		w.Refresh()
	}
}

// openPath loads a file from disk. The file tree only lists the embedded
// fixtures, so no row is selected for an externally opened file.
func (e *example) openPath(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	key, label := languageFor(path)
	e.language = key
	e.langName = label
	e.filePath = path
	e.fileName = filepath.Base(path)
	e.editor.Language(key)
	e.editor.SetValue(string(data))
	e.lint()
	return true
}

// ---------------------------------------------------------------------------
// language features
// ---------------------------------------------------------------------------

// complete returns completion candidates for the typed prefix.
func (e *example) complete(prefix, language string) []component.CompletionItem {
	if prefix == "" {
		return nil
	}
	if strings.HasPrefix(prefix, "/") {
		commands := []struct {
			label string
			text  string
			doc   string
		}{
			{"/date", time.Now().Format("2006-01-02"), "Insert current date"},
			{"/thanks", "Thank you!", "Insert Thank you!"},
			{"/+1", "\U0001F44D", "Insert \U0001F44D"},
			{"/-1", "\U0001F44E", "Insert \U0001F44E"},
			{"/smile", "\U0001F60A", "Insert \U0001F60A"},
			{"/sad", "\U0001F622", "Insert \U0001F622"},
			{"/launch", "\U0001F680", "Insert \U0001F680"},
		}
		// The command list is not filtered by the query: once a slash opens
		// it, every command stays available, matching the demo provider.
		out := make([]component.CompletionItem, 0, len(commands))
		for _, cmd := range commands {
			out = append(out, component.CompletionItem{
				Label:         cmd.label,
				Insert:        cmd.text,
				Documentation: cmd.doc,
			})
		}
		return out
	}
	var out []component.CompletionItem
	for _, item := range e.completions {
		if len(out) == 10 {
			break
		}
		if strings.HasPrefix(item.Label, prefix) {
			out = append(out, component.CompletionItem{
				Label:         item.Label,
				Detail:        item.Detail,
				Documentation: item.Documentation,
				Insert:        strings.ReplaceAll(item.Label, prefix, ""),
				InsertAtCaret: true,
			})
		}
	}
	return out
}

// inlineSuggestion supplies ghost text for a freshly typed function header.
func (e *example) inlineSuggestion(beforeCaret, language string) string {
	if language != "rust" {
		return ""
	}
	trimmed := strings.TrimLeft(beforeCaret, " \t")
	if strings.HasPrefix(trimmed, "fn ") && !strings.Contains(beforeCaret, "{") {
		return "() {\n    // Write your code here..\n}"
	}
	return ""
}

// definition resolves go-to-definition clicks.
func (e *example) definition(word, language string) (component.DefinitionTarget, bool) {
	if word == "Duration" {
		text := e.editor.Text()
		lines := strings.Split(text, "\n")
		if len(lines) > 2 {
			offset := len(strings.Join(lines[:2], "\n")) + 1 + 4
			if offset <= len(text) {
				return component.DefinitionTarget{Offset: offset}, true
			}
		}
	}
	if url, ok := rustDocURL(word); ok {
		return component.DefinitionTarget{Offset: -1, URL: url}, true
	}
	return component.DefinitionTarget{}, false
}

// rustDocURL returns the standard-library documentation page for a symbol.
func rustDocURL(word string) (string, bool) {
	base := "https://doc.rust-lang.org/std/"
	docs := map[string]string{
		"String":   "string/struct.String.html",
		"Debug":    "fmt/trait.Debug.html",
		"Clone":    "clone/trait.Clone.html",
		"Option":   "option/enum.Option.html",
		"Result":   "result/enum.Result.html",
		"Vec":      "vec/struct.Vec.html",
		"HashMap":  "collections/hash_map/struct.HashMap.html",
		"HashSet":  "collections/hash_set/struct.HashSet.html",
		"Arc":      "sync/struct.Arc.html",
		"RwLock":   "sync/struct.RwLock.html",
		"Duration": "time/struct.Duration.html",
	}
	page, ok := docs[word]
	if !ok {
		return "", false
	}
	return base + page, true
}

// codeActions offers quick fixes for typos overlapping the selection range
// plus refactors for the selected text. It mirrors the original example's two
// providers: the language store's spelling fixes come first, then the text
// converter's case refactors (which need a non-empty selection).
func (e *example) codeActions(selected, language string, start, end int) []component.CodeAction {
	var actions []component.CodeAction
	for _, span := range typoSpans(e.editor.Text()) {
		if start < span.start || end > span.end {
			continue
		}
		fix := span.entry.fix
		actions = append(actions, component.CodeAction{
			Title: fmt.Sprintf("Change to '%s'", fix),
			Start: span.start,
			End:   span.end,
			Apply: func(string) string { return fix },
		})
	}
	if selected == "" {
		return actions
	}
	actions = append(actions,
		component.CodeAction{Title: "Convert to Uppercase", Apply: strings.ToUpper},
		component.CodeAction{Title: "Convert to Lowercase", Apply: strings.ToLower},
		component.CodeAction{Title: "Titleize", Apply: titleize},
		component.CodeAction{Title: "Capitalize", Apply: capitalize},
		component.CodeAction{Title: "Convert to snake_case", Apply: snakeCase},
	)
	return actions
}

// typoFix is one autocorrect dictionary entry: the replacement text and the
// severity the demo reports for it.
type typoFix struct {
	fix      string
	severity component.DiagnosticSeverity
}

// typoFixes is the tiny autocorrect dictionary used by the demo. The
// severities mirror the demo lint's mapping from its own error classes.
var typoFixes = map[string]typoFix{
	"recieve":    {"receive", component.DiagnosticWarning},
	"teh":        {"the", component.DiagnosticHint},
	"adress":     {"address", component.DiagnosticHint},
	"seperate":   {"separate", component.DiagnosticHint},
	"occured":    {"occurred", component.DiagnosticHint},
	"definately": {"definitely", component.DiagnosticHint},
}

// typoSpan is one misspelled word found in the document.
type typoSpan struct {
	start int
	end   int
	entry typoFix
}

// typoSpans finds every whole-word typo in text, ordered by position.
func typoSpans(text string) []typoSpan {
	lower := asciiLower(text)
	var spans []typoSpan
	for typo, entry := range typoFixes {
		start := 0
		for {
			i := strings.Index(lower[start:], typo)
			if i < 0 {
				break
			}
			at := start + i
			if wordAtBothEnds(text, at, at+len(typo)) {
				spans = append(spans, typoSpan{start: at, end: at + len(typo), entry: entry})
			}
			start = at + len(typo)
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	return spans
}

// lint collects diagnostics for the known typos in the current document.
func (e *example) lint() {
	var diags []component.Diagnostic
	for _, span := range typoSpans(e.editor.Text()) {
		diags = append(diags, component.Diagnostic{
			Start:    span.start,
			End:      span.end,
			Message:  "AutoCorrect: " + span.entry.fix,
			Severity: span.entry.severity,
		})
	}
	e.editor.SetDiagnostics(diags)
}

// asciiLower lowercases ASCII letters only, keeping byte offsets stable for
// the ASCII typo dictionary.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// wordAtBothEnds reports whether the range [start,end) is a whole word.
func wordAtBothEnds(s string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:start])
		if isWordByteRune(r) {
			return false
		}
	}
	if end < len(s) {
		r, _ := utf8.DecodeRuneInString(s[end:])
		if isWordByteRune(r) {
			return false
		}
	}
	return true
}

func isWordByteRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func titleize(s string) string {
	words := strings.Fields(s)
	for i, word := range words {
		r, size := utf8.DecodeRuneInString(word)
		words[i] = string(unicode.ToUpper(r)) + word[size:]
	}
	return strings.Join(words, " ")
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func snakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i != 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isWordByte(b byte) bool {
	return b == '_' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// openSearch shows the search panel (replace selects the replacement row) and
// seeds the query from the current selection.
func (e *example) openSearch(replace bool, w *gpui.Window) {
	e.searchOpen = true
	e.searchReplace = replace && !e.readOnly
	query := e.search.Text()
	if sel, ok := e.editor.Selection(); ok && sel != "" {
		query = sel
	}
	e.search.SetText(query)
	e.editor.Search(query, !e.searchCase)
	e.search.SelectAll()
	if e.searchReplace {
		w.Focus(e.replaceFocus)
	} else {
		w.Focus(e.searchFocus)
	}
	w.Refresh()
}

// toggleReplace shows or hides the replacement row, moving focus to the field
// that becomes active.
func (e *example) toggleReplace(w *gpui.Window) {
	if e.readOnly {
		return
	}
	e.searchReplace = !e.searchReplace
	if e.searchReplace {
		w.Focus(e.replaceFocus)
	} else {
		w.Focus(e.searchFocus)
	}
	w.Refresh()
}

// closeSearch hides the panel and clears the match highlights.
func (e *example) closeSearch(w *gpui.Window) {
	e.searchOpen = false
	e.searchReplace = false
	e.editor.CloseSearch()
	w.Focus(e.editor.FocusHandle())
	w.Refresh()
}

// toggleSearchCase flips between case-insensitive and case-sensitive search.
func (e *example) toggleSearchCase(w *gpui.Window) {
	e.searchCase = !e.searchCase
	e.editor.Search(e.search.Text(), !e.searchCase)
	w.Refresh()
}

// replaceAll replaces every match of the current query.
func (e *example) replaceAll(w *gpui.Window) {
	e.editor.ReplaceAllSearch(e.replace.Text(), w)
	w.Refresh()
}

// searchPanel renders the editor's search (and optional replace) bar.
func (e *example) searchPanel(w *gpui.Window) gpui.Element {
	t := theme.Active(w)
	if e.readOnly {
		e.searchReplace = false
	}
	current, total := e.editor.SearchStatus()
	has := total > 0
	panel := elements.NewDiv().FlexCol().W_Full().Gap_1().Py_2().Px_3()
	pst := panel.StyleRef()
	pst.ItemsCenter()
	pst.BgColor(t.PopoverBackground)
	pst.SetBorderColor(t.Border)
	pst.BorderB(geometry.PixelsLength(geometry.Px(1)))
	pst.Rounded(geometry.PixelsLength(geometry.Px(t.Radius / 2)))

	row := elements.NewDiv().Flex().ItemsCenter().Gap_2().W_Full()

	caseBtn := component.NewButton("").
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Compact().
		Icon(icons.IconCaseSensitive).
		// The case control is highlighted while matching is case-sensitive, as
		// in the search panel's toggled case button.
		Selected(e.searchCase)
	caseBtn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.toggleSearchCase(w) })
	e.search.Suffix(caseBtn)
	searchBox := elements.NewDiv().Flex1().MinW_0().Child(e.search)
	searchBox.OnChildrenPrepainted(func(bounds []geometry.Bounds[geometry.Pixels], _ *gpui.Window) {
		// Remember the search field width for the replace row, like the
		// original panel's on_prepaint handler.
		if len(bounds) > 0 && bounds[0].Size.Width.AsF32() > 0 {
			e.searchWidth = bounds[0].Size.Width.AsF32()
		}
	})
	row.Child(searchBox)

	if !e.readOnly {
		replaceBtn := component.NewButton("").
			Variant(component.ButtonGhost).
			Size(component.SizeXs).
			Compact().
			Icon(icons.IconReplace).
			Selected(e.searchReplace)
		replaceBtn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.toggleReplace(w) })
		row.Child(replaceBtn)
	}

	prev := component.NewButton("").
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Compact().
		Icon(icons.IconChevronLeft)
	prev.SetDisabled(!has)
	prev.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		e.editor.SearchPrevious()
		w.Refresh()
	})
	row.Child(prev)

	next := component.NewButton("").
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Compact().
		Icon(icons.IconChevronRight)
	next.SetDisabled(!has)
	next.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		e.editor.SearchNext()
		w.Refresh()
	})
	row.Child(next)

	count := component.NewLabel(fmt.Sprintf("%d/%d", current, total)).Size(component.SizeXs)
	if !has {
		count.Muted()
	}
	row.Child(elements.NewDiv().MinW(gpui.Px(64)).Child(count))

	row.Child(elements.NewDiv().W(gpui.Px(28)))

	closeBtn := component.NewButton("").
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Compact().
		Icon(icons.IconClose)
	closeBtn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.closeSearch(w) })
	row.Child(closeBtn)
	panel.Child(row)

	if e.searchReplace {
		rrow := elements.NewDiv().Flex().ItemsCenter().Gap_2().W_Full()
		rw := e.searchWidth
		if rw <= 0 {
			rw = 240
		}
		// The replacement field is as wide as the search field, so the
		// action buttons line up with the first row's controls.
		rrow.Child(elements.NewDiv().W(gpui.Px(rw)).Child(e.replace))
		one := component.NewButton("search-replace").
			Size(component.SizeSm).
			Label("Replace")
		one.SetDisabled(!has)
		one.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			e.editor.ReplaceSearch(e.replace.Text(), w)
			w.Refresh()
		})
		rrow.Child(one)
		all := component.NewButton("search-replace-all").
			Size(component.SizeSm).
			Label("Replace All")
		all.SetDisabled(!has)
		all.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.replaceAll(w) })
		rrow.Child(all)
		panel.Child(rrow)
	}
	return panel
}

// confirmGoTo applies the go-to-line query and closes the dialog.
func (e *example) confirmGoTo(w *gpui.Window) {
	parts := strings.Split(e.goTo.Text(), ":")
	line := 0
	if _, err := fmt.Sscanf(strings.TrimSpace(parts[0]), "%d", &line); err != nil {
		return
	}
	col := 1
	if len(parts) > 1 {
		if _, err := fmt.Sscanf(strings.TrimSpace(parts[1]), "%d", &col); err != nil {
			col = 1
		}
	}
	// The input is one-based, but zero is accepted and lands on the first
	// line/column, like the original dialog.
	line--
	if line < 0 {
		line = 0
	}
	col--
	if col < 0 {
		col = 0
	}
	e.editor.SetCursorPosition(line, col)
	e.dialog.SetOpen(false)
	w.Focus(e.editor.FocusHandle())
	w.Refresh()
}

// openExternal opens a URL with the operating system's default handler.
func openExternal(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

// openGoTo opens the go-to-line dialog seeded with the current position.
func (e *example) openGoTo(w *gpui.Window) {
	line, col, _ := e.editor.CursorPosition()
	e.goTo.Placeholder(fmt.Sprintf("%d:%d", line-1, col-1))
	e.dialog.SetOpen(true)
	w.Focus(e.goToFocus)
	w.Refresh()
}

// ---------------------------------------------------------------------------
// rendering
// ---------------------------------------------------------------------------

func (e *example) renderTree(w *gpui.Window) gpui.Element {
	t := theme.Active(w)
	side := elements.NewDiv().FlexCol().Size_Full().P_1()
	st := side.StyleRef()
	st.BgColor(t.SidebarBackground)
	st.TextColor(t.SidebarForeground)
	side.Child(e.tree)
	return side
}

func (e *example) renderEditorPane(w *gpui.Window) gpui.Element {
	pane := elements.NewDiv().FlexCol().Size_Full().MinW_0()
	if e.searchOpen {
		pane.Child(e.searchPanel(w))
	}
	body := elements.NewDiv().Flex1().MinH_0().W_Full().Child(e.editor)
	pane.Child(body)
	pane.Child(e.statusBar(w))
	return pane
}

// toggleIconButton builds a ghost icon-only status-bar toggle: the icon is
// the button, the tooltip carries the label, and the selected highlight
// shows the on state. Icon-only keeps the bar usable at narrow widths
// where eight text buttons would overflow and overlap.
func toggleIconButton(id string, icon icons.IconName, tooltip string, on bool, toggle func()) gpui.Element {
	b := component.NewButton(id).
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Label("").
		Icon(icon).
		Tooltip(tooltip).
		Selected(on)
	b.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		toggle()
		w.Refresh()
	})
	return b
}

func (e *example) statusBar(w *gpui.Window) gpui.Element {
	rowsLabel := func(v int) string {
		if v < 0 {
			return "default"
		}
		return fmt.Sprint(v)
	}
	readOnlyIcon := icons.IconLockOpen
	if e.readOnly {
		readOnlyIcon = icons.IconLock
	}
	bar := component.NewStatusBar().
		Left(toggleIconButton("line-number", icons.IconListOrdered, "Line Number", e.lineNumber, func() {
			e.lineNumber = !e.lineNumber
			e.editor.LineNumbers(e.lineNumber)
		})).
		Left(toggleIconButton("soft-wrap", icons.IconTextWrap, "Soft Wrap", e.softWrap, func() {
			e.softWrap = !e.softWrap
			e.editor.SoftWrap(e.softWrap)
		})).
		Left(toggleIconButton("show-whitespace", icons.IconPilcrow, "Show Whitespaces", e.showWhitespaces, func() {
			e.showWhitespaces = !e.showWhitespaces
			e.editor.ShowWhitespaces(e.showWhitespaces)
		})).
		Left(toggleIconButton("indent-guides", icons.IconListIndentIncrease, "Indent Guides", e.indentGuides, func() {
			e.indentGuides = !e.indentGuides
			e.editor.IndentGuides(e.indentGuides)
		})).
		Left(toggleIconButton("folding", icons.IconFoldVertical, "Folding", e.folding, func() {
			e.folding = !e.folding
			e.editor.Folding(e.folding)
		})).
		Left(toggleIconButton("readonly", readOnlyIcon, "Read only", e.readOnly, func() {
			e.readOnly = !e.readOnly
			e.editor.ReadOnly(e.readOnly)
			if e.readOnly {
				e.searchReplace = false
			}
		})).
		Left(toggleIconButton("scroll-beyond-last-line", icons.IconArrowDownToLine, "Scroll Beyond Last Line: "+rowsLabel(e.scrollBeyond), false, func() {
			e.scrollBeyond = cycleRows(e.scrollBeyond)
			e.editor.ScrollBeyond(e.scrollBeyond)
		})).
		Left(toggleIconButton("cursor-surrounding-lines", icons.IconChevronsUpDown, "Cursor Surrounding Lines: "+rowsLabel(e.surrounding), false, func() {
			e.surrounding = cycleRows(e.surrounding)
			e.editor.CursorSurrounding(e.surrounding)
		}))

	line, col, offset := e.editor.CursorPosition()
	goTo := component.NewButton("line-column").
		Variant(component.ButtonGhost).
		Size(component.SizeXs).
		Label(fmt.Sprintf("%d:%d (%d byte)", line, col, offset)).
		Tooltip("Go to Line/Column").
		OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { e.openGoTo(w) })
	return bar.Right(goTo)
}

// cycleRows cycles the row-count demo values: default → 0 → 3 → 8 → default.
func cycleRows(v int) int {
	switch v {
	case -1:
		return 0
	case 0:
		return 3
	case 3:
		return 8
	}
	return -1
}

// render builds the complete example tree for one frame.
func (e *example) render(w *gpui.Window) gpui.Element {
	if !e.focused {
		e.focused = true
		w.Focus(e.editor.FocusHandle())
	}
	root := elements.NewDiv().Flex().Size_Full()
	root.Child(e.layout)
	// The dialog hosts a window-sized deferred overlay; keep its element box at
	// the window origin so the overlay is not offset by the flex row.
	dialogHost := elements.NewDiv()
	dialogHost.StyleRef().Absolute()
	dialogHost.StyleRef().Left(gpui.Px(0))
	dialogHost.StyleRef().Top(gpui.Px(0))
	dialogHost.StyleRef().W(gpui.Px(0))
	dialogHost.StyleRef().H(gpui.Px(0))
	dialogHost.Child(e.dialog)
	root.Child(dialogHost)
	return demo.WindowPage(w, root)
}

func main() {
	demo.Run("Editor", 1200, 750, func(w *gpui.Window) gpui.Element {
		return current.render(w)
	})
}

// current is the process-wide demo state; the editor keeps its scroll and
// layout state across frames.
var current = newExample()
